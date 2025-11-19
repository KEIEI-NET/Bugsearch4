package core

import (
	"time"

	"gorm.io/gorm"
)

// AnalysisRun represents a single execution of the analysis tool.
type AnalysisRun struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	RootPath    string  `json:"root_path"`
	Status      string  `json:"status"` // "running", "completed", "failed"
	DurationMs  int64   `json:"duration_ms"`
	TotalFiles  int     `json:"total_files"`
	TotalIssues int     `json:"total_issues"`
	Files       []File  `gorm:"foreignKey:AnalysisRunID" json:"files,omitempty"`
	Issues      []Issue `gorm:"foreignKey:AnalysisRunID" json:"issues,omitempty"`
}

// File represents a source code file analyzed during a run.
type File struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	AnalysisRunID uint      `gorm:"index" json:"analysis_run_id"`
	Path          string    `gorm:"index" json:"path"` // Relative path from root
	Name          string    `json:"name"`
	Language      string    `json:"language"`
	Size          int64     `json:"size"`
	Hash          string    `json:"hash"` // SHA256 hash for change detection
	LastModified  time.Time `json:"last_modified"`

	Issues []Issue `gorm:"foreignKey:FileID" json:"issues,omitempty"`
}

// Issue represents a specific problem found in a file.
type Issue struct {
	ID            uint `gorm:"primaryKey" json:"id"`
	AnalysisRunID uint `gorm:"index" json:"analysis_run_id"`
	FileID        uint `gorm:"index" json:"file_id"`

	RuleID     string `gorm:"index" json:"rule_id"`
	RuleName   string `json:"rule_name"`
	Category   string `gorm:"index" json:"category"` // security, quality, debug, docs
	Severity   string `gorm:"index" json:"severity"` // critical, high, medium, low, info
	Message    string `json:"message"`
	Suggestion string `json:"suggestion"`

	LineNumber  int     `json:"line_number"`
	ColumnStart int     `json:"column_start"`
	ColumnEnd   int     `json:"column_end"`
	Snippet     string  `json:"snippet"`
	Confidence  float64 `json:"confidence"`
}

// Dependency represents a relationship between files (for graph generation).
type Dependency struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	AnalysisRunID uint   `gorm:"index" json:"analysis_run_id"`
	SourceFileID  uint   `gorm:"index" json:"source_file_id"`
	TargetFile    string `json:"target_file"` // Name or path of the target
	Type          string `json:"type"`        // import, inherit, call
}

// Rule represents a detection rule.
type Rule struct {
	ID             string      `yaml:"id" json:"id"`
	Name           string      `yaml:"name" json:"name"`
	Description    string      `yaml:"description" json:"description"`
	Severity       string      `yaml:"severity" json:"severity"`
	Category       string      `yaml:"category" json:"category"`
	Language       interface{} `yaml:"language" json:"language"` // string or []string
	Pattern        string      `yaml:"pattern" json:"pattern"`
	Message        string      `yaml:"message" json:"message"`
	Suggestion     string      `yaml:"suggestion" json:"suggestion"`
	Recommendation string      `yaml:"recommendation" json:"-"` // Support for BugSearch3 YAML format
	Confidence     float64     `yaml:"confidence" json:"confidence"`
	Enabled        bool        `yaml:"enabled" json:"enabled"`
}
