package ast

import (
	"go/ast"
	"go/token"
)

// NullCheckAnalyzer detects potential nil pointer dereferences
type NullCheckAnalyzer struct {
	fset *token.FileSet
}

// NewNullCheckAnalyzer creates a new null check analyzer
func NewNullCheckAnalyzer(fset *token.FileSet) *NullCheckAnalyzer {
	return &NullCheckAnalyzer{fset: fset}
}

// DetectNullDereference finds potential nil pointer dereferences
func (n *NullCheckAnalyzer) DetectNullDereference(file *ast.File) []NullIssue {
	issues := []NullIssue{}

	// Track variables that might be nil
	nilVars := make(map[string]bool)

	ast.Inspect(file, func(node ast.Node) bool {
		switch stmt := node.(type) {
		case *ast.AssignStmt:
			// Track nil assignments
			for i, rhs := range stmt.Rhs {
				if ident, ok := rhs.(*ast.Ident); ok && ident.Name == "nil" {
					if i < len(stmt.Lhs) {
						if lhsIdent, ok := stmt.Lhs[i].(*ast.Ident); ok {
							nilVars[lhsIdent.Name] = true
						}
					}
				}
			}

		case *ast.SelectorExpr:
			// Check if we're dereferencing a potentially nil variable
			if ident, ok := stmt.X.(*ast.Ident); ok {
				if nilVars[ident.Name] {
					pos := n.fset.Position(stmt.Pos())
					issues = append(issues, NullIssue{
						Line:    pos.Line,
						Column:  pos.Column,
						VarName: ident.Name,
						Message: "Potential nil pointer dereference",
					})
				}
			}

		case *ast.IfStmt:
			// Remove variables from nil tracking if they're checked
			if binExpr, ok := stmt.Cond.(*ast.BinaryExpr); ok {
				if binExpr.Op == token.NEQ || binExpr.Op == token.EQL {
					if ident, ok := binExpr.X.(*ast.Ident); ok {
						if rhsIdent, ok := binExpr.Y.(*ast.Ident); ok && rhsIdent.Name == "nil" {
							// This variable is being checked against nil
							delete(nilVars, ident.Name)
						}
					}
				}
			}
		}
		return true
	})

	return issues
}

// NullIssue represents a potential nil pointer dereference
type NullIssue struct {
	Line    int
	Column  int
	VarName string
	Message string
}
