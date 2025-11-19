package analyzer

import (
	"testing"

	"bugsearch4/internal/core"
)

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		ext      string
		expected string
	}{
		{".py", "python"},
		{".js", "javascript"},
		{".ts", "typescript"},
		{".go", "go"},
		{".txt", ""},
	}

	for _, test := range tests {
		result := detectLanguage(test.ext)
		if result != test.expected {
			t.Errorf("detectLanguage(%s) = %s; want %s", test.ext, result, test.expected)
		}
	}
}

func TestMatchLanguage(t *testing.T) {
	tests := []struct {
		ruleLang   interface{}
		targetLang string
		expected   bool
	}{
		{"python", "python", true},
		{"*", "python", true},
		{"javascript", "python", false},
		{[]string{"python", "go"}, "python", true},
		{[]string{"python", "go"}, "java", false},
		{nil, "python", false},
	}

	for _, test := range tests {
		result := matchLanguage(test.ruleLang, test.targetLang)
		if result != test.expected {
			t.Errorf("matchLanguage(%v, %s) = %v; want %v", test.ruleLang, test.targetLang, result, test.expected)
		}
	}
}

func TestAnalyzeFile(t *testing.T) {
	analyzer := NewAnalyzer()
	analyzer.Rules = []core.Rule{
		{
			ID:       "TEST001",
			Name:     "Test Rule",
			Pattern:  "eval\\(",
			Language: "python",
			Severity: "critical",
		},
	}

	content := `
def test():
    eval("print('hello')")
`
	file := core.File{Path: "test.py", Name: "test.py"}
	issues := analyzer.analyzeFile(content, file, "python")

	if len(issues) != 1 {
		t.Errorf("Expected 1 issue, got %d", len(issues))
	}

	if len(issues) > 0 && issues[0].RuleID != "TEST001" {
		t.Errorf("Expected rule ID TEST001, got %s", issues[0].RuleID)
	}
}
