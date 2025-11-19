package analyzer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	astanalyzer "bugsearch4/internal/analyzer/ast"
	"bugsearch4/internal/core"

	"gopkg.in/yaml.v3"
)

type Analyzer struct {
	Rules       []core.Rule
	OnProgress  func(file string, current, total int)
	ASTAnalyzer *astanalyzer.ASTAnalyzer
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		Rules:       make([]core.Rule, 0),
		ASTAnalyzer: astanalyzer.NewASTAnalyzer(),
	}
}

func (a *Analyzer) LoadRules(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		return a.loadRuleFile(path)
	}

	return filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(filePath))
		if ext == ".yaml" || ext == ".yml" || ext == ".json" {
			// Ignore errors from individual files to continue loading
			_ = a.loadRuleFile(filePath)
		}
		return nil
	})
}

func (a *Analyzer) loadRuleFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var rules []core.Rule
	ext := strings.ToLower(filepath.Ext(path))

	if ext == ".json" {
		// Smart Review Skills format
		var wrapper struct {
			Patterns []core.Rule `json:"patterns"`
			Rules    []core.Rule `json:"rules"`
		}
		if err := json.Unmarshal(data, &wrapper); err == nil {
			if len(wrapper.Patterns) > 0 {
				rules = wrapper.Patterns
			} else if len(wrapper.Rules) > 0 {
				rules = wrapper.Rules
			}
		}

		if len(rules) == 0 {
			var rulesList []core.Rule
			if err := json.Unmarshal(data, &rulesList); err == nil {
				rules = rulesList
			}
		}
	} else {
		// YAML - check if AST-based
		var astCheck struct {
			ASTBased bool `yaml:"ast_based"`
		}
		if err := yaml.Unmarshal(data, &astCheck); err == nil && astCheck.ASTBased {
			// Skip AST-based rules
			return nil
		}

		// Try single rule object
		var singleRule core.Rule
		if err := yaml.Unmarshal(data, &singleRule); err == nil && singleRule.ID != "" {
			rules = []core.Rule{singleRule}
		} else {
			// Try wrapper
			var rulesWrapper struct {
				Rules []core.Rule `yaml:"rules"`
			}
			if err := yaml.Unmarshal(data, &rulesWrapper); err == nil && len(rulesWrapper.Rules) > 0 {
				rules = rulesWrapper.Rules
			} else {
				// Try list
				var rulesList []core.Rule
				if err := yaml.Unmarshal(data, &rulesList); err != nil {
					return fmt.Errorf("failed to parse yaml %s: %w", path, err)
				}
				rules = rulesList
			}
		}
	}

	// Post-processing
	for i := range rules {
		// Merge Recommendation into Suggestion
		if rules[i].Suggestion == "" && rules[i].Recommendation != "" {
			rules[i].Suggestion = rules[i].Recommendation
		}

		// Infer category from directory
		if rules[i].Category == "" {
			dir := filepath.Base(filepath.Dir(path))
			if dir != "rules" && dir != "." {
				rules[i].Category = dir
			}
		}

		// Default enabled to true if not specified
		if !rules[i].Enabled {
			rules[i].Enabled = true
		}
	}

	a.Rules = append(a.Rules, rules...)
	return nil
}

func (a *Analyzer) Analyze(rootPath string) (*core.AnalysisRun, error) {
	run := &core.AnalysisRun{
		RootPath:  rootPath,
		Status:    "running",
		CreatedAt: time.Now(),
		Files:     make([]core.File, 0),
		Issues:    make([]core.Issue, 0),
	}

	// Pass 1: Count files
	totalFiles := 0
	_ = filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			if info != nil && info.IsDir() && strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if detectLanguage(ext) != "" {
			totalFiles++
		}
		return nil
	})
	run.TotalFiles = totalFiles

	// Pass 2: Analyze
	currentFileCount := 0
	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		lang := detectLanguage(ext)
		if lang == "" {
			return nil
		}

		currentFileCount++
		if a.OnProgress != nil {
			a.OnProgress(info.Name(), currentFileCount, totalFiles)
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", path, err)
		}

		file := core.File{
			Path:         path,
			Name:         info.Name(),
			Language:     lang,
			Size:         info.Size(),
			LastModified: info.ModTime(),
		}

		fileIssues := a.analyzeFile(string(content), file, lang)
		file.Issues = fileIssues

		run.Files = append(run.Files, file)
		run.Issues = append(run.Issues, fileIssues...)
		run.TotalIssues += len(fileIssues)

		return nil
	})

	if err != nil {
		run.Status = "failed"
		return run, err
	}

	run.Status = "completed"
	run.DurationMs = time.Since(run.CreatedAt).Milliseconds()

	return run, nil
}

func (a *Analyzer) analyzeFile(content string, file core.File, lang string) []core.Issue {
	issues := make([]core.Issue, 0)
	lines := strings.Split(content, "\n")

	// AST-based analysis for Go files
	if lang == "go" {
		astIssues := a.performASTAnalysis(content, file)
		issues = append(issues, astIssues...)
	}

	// Pattern-based analysis (existing logic)
	for _, rule := range a.Rules {
		// Skip disabled rules
		if !rule.Enabled {
			continue
		}

		// Check language match
		if !matchLanguage(rule.Language, lang) {
			continue
		}

		// Skip rules without pattern (AST-only)
		if rule.Pattern == "" {
			continue
		}

		// Compile regex
		re, err := regexp.Compile(rule.Pattern)
		if err != nil {
			continue
		}

		// Find matches
		matches := re.FindAllStringIndex(content, -1)
		for _, match := range matches {
			start, end := match[0], match[1]

			// Calculate line number
			lineNum := strings.Count(content[:start], "\n") + 1

			// Get snippet
			snippet := ""
			if lineNum-1 < len(lines) {
				snippet = strings.TrimSpace(lines[lineNum-1])
			}

			issue := core.Issue{
				RuleID:      rule.ID,
				RuleName:    rule.Name,
				Category:    rule.Category,
				Severity:    rule.Severity,
				Message:     rule.Message,
				Suggestion:  rule.Suggestion,
				LineNumber:  lineNum,
				ColumnStart: start,
				ColumnEnd:   end,
				Snippet:     snippet,
				Confidence:  rule.Confidence,
			}
			issues = append(issues, issue)
		}
	}
	return issues
}

// performASTAnalysis performs AST-based analysis on Go code
func (a *Analyzer) performASTAnalysis(content string, file core.File) []core.Issue {
	issues := make([]core.Issue, 0)

	// Parse the Go file
	astFile, err := a.ASTAnalyzer.ParseFile(file.Path, content)
	if err != nil {
		// If parsing fails, skip AST analysis
		return issues
	}

	// Dead code detection
	deadCodeIssues := a.ASTAnalyzer.DetectDeadCode(astFile)
	for _, dci := range deadCodeIssues {
		issues = append(issues, core.Issue{
			RuleID:      "AST_CFG001",
			RuleName:    "Dead Code Detection",
			Category:    "quality",
			Severity:    "medium",
			Message:     dci.Message,
			Suggestion:  "Remove unreachable code",
			LineNumber:  dci.Line,
			ColumnStart: dci.Column,
			Snippet:     "",
			Confidence:  0.9,
		})
	}

	return issues
}

func detectLanguage(ext string) string {
	switch ext {
	case ".py":
		return "python"
	case ".js":
		return "javascript"
	case ".ts":
		return "typescript"
	case ".go":
		return "go"
	case ".java":
		return "java"
	case ".c":
		return "c"
	case ".cpp", ".cc", ".cxx":
		return "cpp"
	case ".cs":
		return "csharp"
	case ".php":
		return "php"
	case ".swift":
		return "swift"
	default:
		return ""
	}
}

func matchLanguage(ruleLang interface{}, targetLang string) bool {
	if ruleLang == nil {
		return false
	}

	switch v := ruleLang.(type) {
	case string:
		return v == "*" || v == targetLang
	case []interface{}: // YAML parsing gives []interface{}
		for _, l := range v {
			if s, ok := l.(string); ok && (s == "*" || s == targetLang) {
				return true
			}
		}
	case []string:
		for _, l := range v {
			if l == "*" || l == targetLang {
				return true
			}
		}
	}
	return false
}
