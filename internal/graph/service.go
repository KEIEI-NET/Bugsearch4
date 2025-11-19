package graph

import (
	"fmt"
	"regexp"
	"strings"

	"bugsearch4/internal/core"
)

// DependencyGraph represents the dependency graph of the analyzed code.
type DependencyGraph struct {
	Nodes map[string]*Node
	Edges []*Edge
}

type Node struct {
	ID       string
	Type     string // file, package, class
	Language string
}

type Edge struct {
	Source string
	Target string
	Type   string // import, inherits, calls
}

func NewGraph() *DependencyGraph {
	return &DependencyGraph{
		Nodes: make(map[string]*Node),
		Edges: make([]*Edge, 0),
	}
}

func (g *DependencyGraph) AddNode(id, nodeType, language string) {
	if _, exists := g.Nodes[id]; !exists {
		g.Nodes[id] = &Node{ID: id, Type: nodeType, Language: language}
	}
}

func (g *DependencyGraph) AddEdge(source, target, edgeType string) {
	g.Edges = append(g.Edges, &Edge{Source: source, Target: target, Type: edgeType})
}

// AnalyzeDependencies scans files to build the dependency graph.
// This is a simplified implementation focusing on imports.
func (g *DependencyGraph) AnalyzeDependencies(files []core.File, fileContents map[string]string) {
	for _, file := range files {
		g.AddNode(file.Name, "file", file.Language)

		content, ok := fileContents[file.Path]
		if !ok {
			continue
		}

		imports := extractImports(content, file.Language)
		for _, imp := range imports {
			// In a real system, we would resolve 'imp' to a specific file or package node
			// Here we just create a node for the import target
			targetID := imp
			g.AddNode(targetID, "package", "unknown")
			g.AddEdge(file.Name, targetID, "import")
		}
	}
}

func extractImports(content, language string) []string {
	var imports []string

	switch language {
	case "python":
		// import x, from x import y
		reImport := regexp.MustCompile(`(?m)^(?:from|import)\s+([\w\.]+)`)
		matches := reImport.FindAllStringSubmatch(content, -1)
		for _, m := range matches {
			if len(m) > 1 {
				imports = append(imports, m[1])
			}
		}
	case "javascript", "typescript":
		// import ... from 'x', require('x')
		reImport := regexp.MustCompile(`(?m)(?:from|require\()\s*['"]([^'"]+)['"]`)
		matches := reImport.FindAllStringSubmatch(content, -1)
		for _, m := range matches {
			if len(m) > 1 {
				imports = append(imports, m[1])
			}
		}
	case "go":
		// import "x", import ( "x" )
		// Simplified regex for single line imports
		reImport := regexp.MustCompile(`(?m)^\s*import\s+"([^"]+)"`)
		matches := reImport.FindAllStringSubmatch(content, -1)
		for _, m := range matches {
			if len(m) > 1 {
				imports = append(imports, m[1])
			}
		}
	}

	return imports
}

// ExportToNeo4jCypher generates Cypher queries to insert the graph into Neo4j.
func (g *DependencyGraph) ExportToNeo4jCypher() string {
	var sb strings.Builder

	for _, node := range g.Nodes {
		sb.WriteString(fmt.Sprintf("MERGE (n:CodeNode {id: '%s', type: '%s', language: '%s'});\n",
			escape(node.ID), node.Type, node.Language))
	}

	for _, edge := range g.Edges {
		sb.WriteString(fmt.Sprintf("MATCH (a:CodeNode {id: '%s'}), (b:CodeNode {id: '%s'}) MERGE (a)-[:DEPENDS_ON {type: '%s'}]->(b);\n",
			escape(edge.Source), escape(edge.Target), edge.Type))
	}

	return sb.String()
}

func escape(s string) string {
	return strings.ReplaceAll(s, "'", "\\'")
}
