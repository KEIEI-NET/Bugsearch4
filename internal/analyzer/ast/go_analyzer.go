package ast

import (
	"go/ast"
	"go/parser"
	"go/token"
)

// ASTAnalyzer provides AST-based code analysis for Go language
type ASTAnalyzer struct {
	fset *token.FileSet
}

// NewASTAnalyzer creates a new AST analyzer
func NewASTAnalyzer() *ASTAnalyzer {
	return &ASTAnalyzer{
		fset: token.NewFileSet(),
	}
}

// ParseFile parses a Go source file and returns the AST
func (a *ASTAnalyzer) ParseFile(filename string, src interface{}) (*ast.File, error) {
	return parser.ParseFile(a.fset, filename, src, parser.ParseComments)
}

// DetectDeadCode finds unreachable code after return, break, continue statements
func (a *ASTAnalyzer) DetectDeadCode(file *ast.File) []DeadCodeIssue {
	issues := []DeadCodeIssue{}

	ast.Inspect(file, func(n ast.Node) bool {
		// Check function bodies for dead code
		if fn, ok := n.(*ast.FuncDecl); ok && fn.Body != nil {
			issues = append(issues, a.checkBlockForDeadCode(fn.Body)...)
		}
		return true
	})

	return issues
}

// checkBlockForDeadCode checks a block statement for unreachable code
func (a *ASTAnalyzer) checkBlockForDeadCode(block *ast.BlockStmt) []DeadCodeIssue {
	issues := []DeadCodeIssue{}

	for i, stmt := range block.List {
		// Check if this statement terminates control flow
		if a.isTerminatingStmt(stmt) {
			// Any statements after this are dead code
			if i+1 < len(block.List) {
				nextStmt := block.List[i+1]
				pos := a.fset.Position(nextStmt.Pos())
				issues = append(issues, DeadCodeIssue{
					Line:    pos.Line,
					Column:  pos.Column,
					Message: "Unreachable code detected after terminating statement",
				})
			}
		}

		// Recursively check nested blocks
		switch s := stmt.(type) {
		case *ast.IfStmt:
			if s.Body != nil {
				issues = append(issues, a.checkBlockForDeadCode(s.Body)...)
			}
			if s.Else != nil {
				if elseBlock, ok := s.Else.(*ast.BlockStmt); ok {
					issues = append(issues, a.checkBlockForDeadCode(elseBlock)...)
				}
			}
		case *ast.ForStmt:
			if s.Body != nil {
				issues = append(issues, a.checkBlockForDeadCode(s.Body)...)
			}
		case *ast.RangeStmt:
			if s.Body != nil {
				issues = append(issues, a.checkBlockForDeadCode(s.Body)...)
			}
		case *ast.SwitchStmt:
			if s.Body != nil {
				for _, clause := range s.Body.List {
					if cc, ok := clause.(*ast.CaseClause); ok {
						issues = append(issues, a.checkStmtListForDeadCode(cc.Body)...)
					}
				}
			}
		}
	}

	return issues
}

// checkStmtListForDeadCode checks a list of statements for dead code
func (a *ASTAnalyzer) checkStmtListForDeadCode(stmts []ast.Stmt) []DeadCodeIssue {
	issues := []DeadCodeIssue{}

	for i, stmt := range stmts {
		if a.isTerminatingStmt(stmt) {
			if i+1 < len(stmts) {
				nextStmt := stmts[i+1]
				pos := a.fset.Position(nextStmt.Pos())
				issues = append(issues, DeadCodeIssue{
					Line:    pos.Line,
					Column:  pos.Column,
					Message: "Unreachable code detected in case clause",
				})
			}
		}
	}

	return issues
}

// isTerminatingStmt checks if a statement terminates control flow
func (a *ASTAnalyzer) isTerminatingStmt(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		// break, continue, goto, fallthrough
		return s.Tok == token.BREAK || s.Tok == token.CONTINUE || s.Tok == token.GOTO
	case *ast.ExprStmt:
		// Check for panic() calls
		if call, ok := s.X.(*ast.CallExpr); ok {
			if ident, ok := call.Fun.(*ast.Ident); ok {
				return ident.Name == "panic"
			}
		}
	}
	return false
}

// DeadCodeIssue represents a dead code detection result
type DeadCodeIssue struct {
	Line    int
	Column  int
	Message string
}
