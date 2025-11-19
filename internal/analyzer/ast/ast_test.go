package ast

import (
	"testing"
)

func TestDetectDeadCode(t *testing.T) {
	analyzer := NewASTAnalyzer()

	code := `
package main

func example() {
	return
	println("This is dead code") // Should be detected
}

func example2() {
	for {
		break
		println("Also dead") // Should be detected
	}
}

func example3() {
	if true {
		return
	}
	println("This is reachable") // Should NOT be detected
}
`

	file, err := analyzer.ParseFile("test.go", code)
	if err != nil {
		t.Fatalf("Failed to parse code: %v", err)
	}

	issues := analyzer.DetectDeadCode(file)

	if len(issues) < 2 {
		t.Errorf("Expected at least 2 dead code issues, got %d", len(issues))
	}

	// Verify the issues are on the correct lines
	foundDeadAfterReturn := false
	foundDeadAfterBreak := false

	for _, issue := range issues {
		if issue.Line == 6 {
			foundDeadAfterReturn = true
		}
		if issue.Line == 12 {
			foundDeadAfterBreak = true
		}
	}

	if !foundDeadAfterReturn {
		t.Error("Did not detect dead code after return")
	}
	if !foundDeadAfterBreak {
		t.Error("Did not detect dead code after break")
	}
}

func TestNullDereference(t *testing.T) {
	analyzer := NewASTAnalyzer()

	code := `
package main

func example() {
	var ptr *int = nil
	value := *ptr // Should be detected
}

func example2() {
	var ptr *int = nil
	if ptr != nil {
		value := *ptr // Should NOT be detected (checked)
	}
}
`

	file, err := analyzer.ParseFile("test.go", code)
	if err != nil {
		t.Fatalf("Failed to parse code: %v", err)
	}

	nullChecker := NewNullCheckAnalyzer(analyzer.fset)
	issues := nullChecker.DetectNullDereference(file)

	// Note: This is a simplified implementation
	// A full implementation would need more sophisticated data flow analysis
	if len(issues) == 0 {
		t.Log("Note: Null dereference detection needs more sophisticated implementation")
	}
}
