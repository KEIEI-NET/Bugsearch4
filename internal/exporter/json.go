package exporter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"bugsearch4/internal/core"
)

// JSONExporter exports analysis results to JSON file
type JSONExporter struct{}

// NewJSONExporter creates a new JSON exporter
func NewJSONExporter() *JSONExporter {
	return &JSONExporter{}
}

// Export saves the analysis run to a JSON file
func (e *JSONExporter) Export(run *core.AnalysisRun, outputPath string) error {
	// Create output directory if it doesn't exist
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Marshal to JSON with indentation
	data, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal analysis run: %w", err)
	}

	// Write to file
	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write JSON file: %w", err)
	}

	return nil
}

// ExportSummary creates a human-readable summary file
func (e *JSONExporter) ExportSummary(run *core.AnalysisRun, outputPath string) error {
	// Create output directory if it doesn't exist
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create summary file: %w", err)
	}
	defer file.Close()

	// Write header
	fmt.Fprintf(file, "BugSearch4 Analysis Report\n")
	fmt.Fprintf(file, "==========================\n\n")
	fmt.Fprintf(file, "Analysis Date: %s\n", run.CreatedAt.Format(time.RFC3339))
	fmt.Fprintf(file, "Root Path: %s\n", run.RootPath)
	fmt.Fprintf(file, "Status: %s\n", run.Status)
	fmt.Fprintf(file, "Duration: %dms\n\n", run.DurationMs)

	// Summary statistics
	fmt.Fprintf(file, "Summary\n")
	fmt.Fprintf(file, "-------\n")
	fmt.Fprintf(file, "Total Files Analyzed: %d\n", run.TotalFiles)
	fmt.Fprintf(file, "Total Issues Found: %d\n\n", run.TotalIssues)

	// Severity breakdown
	severityCounts := make(map[string]int)
	categoryCounts := make(map[string]int)

	for _, issue := range run.Issues {
		severityCounts[issue.Severity]++
		categoryCounts[issue.Category]++
	}

	fmt.Fprintf(file, "Issues by Severity\n")
	fmt.Fprintf(file, "------------------\n")
	for severity, count := range severityCounts {
		fmt.Fprintf(file, "  %s: %d\n", severity, count)
	}
	fmt.Fprintf(file, "\n")

	fmt.Fprintf(file, "Issues by Category\n")
	fmt.Fprintf(file, "------------------\n")
	for category, count := range categoryCounts {
		fmt.Fprintf(file, "  %s: %d\n", category, count)
	}
	fmt.Fprintf(file, "\n")

	// Detailed issues
	fmt.Fprintf(file, "Detailed Issues\n")
	fmt.Fprintf(file, "===============\n\n")

	for i, issue := range run.Issues {
		fmt.Fprintf(file, "%d. [%s] %s\n", i+1, issue.Severity, issue.RuleName)
		fmt.Fprintf(file, "   Rule ID: %s\n", issue.RuleID)
		fmt.Fprintf(file, "   Category: %s\n", issue.Category)
		fmt.Fprintf(file, "   Location: File ID %d, Line %d\n", issue.FileID, issue.LineNumber)
		fmt.Fprintf(file, "   Message: %s\n", issue.Message)
		if issue.Suggestion != "" {
			fmt.Fprintf(file, "   Suggestion: %s\n", issue.Suggestion)
		}
		if issue.Snippet != "" {
			fmt.Fprintf(file, "   Code: %s\n", issue.Snippet)
		}
		fmt.Fprintf(file, "\n")
	}

	// File list
	fmt.Fprintf(file, "Analyzed Files\n")
	fmt.Fprintf(file, "==============\n\n")
	for i, f := range run.Files {
		issueCount := 0
		for _, issue := range run.Issues {
			if issue.FileID == f.ID {
				issueCount++
			}
		}
		fmt.Fprintf(file, "%d. %s (%s) - %d issues\n", i+1, f.Name, f.Language, issueCount)
	}

	return nil
}
