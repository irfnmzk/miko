package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func moveToRepositoryRoot(t *testing.T) {
	t.Helper()
	t.Chdir(filepath.Join("..", ".."))
}

func TestTheTagCoversEveryPackageOfOursTheAgentIsBuiltFrom(t *testing.T) {
	moveToRepositoryRoot(t)
	packages, err := agentPackages()
	if err != nil {
		t.Fatalf("list packages: %v", err)
	}
	for _, path := range packages {
		folder := strings.TrimPrefix(path, modulePath+"/")
		if folder == "internal/api" || coveredFolder(folder) {
			continue
		}
		t.Errorf("the agent uses %s, which the image tag does not cover; add it to imageFolders", path)
	}
}

func coveredFolder(folder string) bool {
	for _, root := range imageFolders {
		if folder == root || strings.HasPrefix(folder, root+"/") {
			return true
		}
	}
	return false
}

func TestTheAgentUsesOnlyTheAPITypesTheTagCovers(t *testing.T) {
	moveToRepositoryRoot(t)
	covered := declaredNames(t, sharedFiles)
	for _, name := range apiNamesUsedBy(t, []string{"internal/agent", "cmd/miko-computer-agent"}) {
		if !covered[name] {
			t.Errorf("the agent uses api.%s; move it into %s so a change to it rebuilds the image", name, sharedFiles[0])
		}
	}
}

func declaredNames(t *testing.T, files []string) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	for _, path := range files {
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for name := range parsed.Scope.Objects {
			names[name] = true
		}
	}
	return names
}

func apiNamesUsedBy(t *testing.T, folders []string) []string {
	t.Helper()
	names := []string{}
	for _, folder := range folders {
		entries, err := os.ReadDir(folder)
		if err != nil {
			t.Fatalf("read %s: %v", folder, err)
		}
		for _, entry := range entries {
			if strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
				names = append(names, apiNamesIn(t, filepath.Join(folder, entry.Name()))...)
			}
		}
	}
	return names
}

func apiNamesIn(t *testing.T, path string) []string {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	names := []string{}
	ast.Inspect(parsed, func(node ast.Node) bool {
		selector, isSelector := node.(*ast.SelectorExpr)
		if !isSelector {
			return true
		}
		if owner, isName := selector.X.(*ast.Ident); isName && owner.Name == "api" {
			names = append(names, selector.Sel.Name)
		}
		return true
	})
	return names
}
