package file

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupTestTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	mustWrite := func(rel string, content string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("README.md", "# hello")
	mustWrite("file2.txt", "two")
	mustWrite("file10.txt", "ten")
	mustWrite("app.log", "log")
	mustWrite(".env", "SECRET=1")
	mustWrite(".git/config", "git")
	mustWrite("node_modules/pkg/index.js", "js")
	mustWrite("src/main.go", "package main")
	mustWrite("src/sub/deep/leaf.txt", "leaf")

	return root
}

func TestGenerateTree_DepthAndSorting(t *testing.T) {
	root := setupTestTree(t)
	svc := NewFileService()

	res, err := svc.GenerateTree(TreeOptions{
		RootPath:     root,
		MaxDepth:     2,
		IncludeFiles: true,
		IncludeDirs:  true,
		ShowHidden:   false,
		ShowSize:     true,
		ExcludeDirs:  []string{"node_modules", ".git"},
		ExcludeFiles: []string{"*.log"},
	})
	if err != nil {
		t.Fatalf("GenerateTree failed: %v", err)
	}

	// Depth 2: src (depth 1) -> main.go, sub (depth 2); deep (depth 3) should not be expanded.
	if res.DirCount != 2 {
		t.Fatalf("expected 2 dirs (src, sub), got %d", res.DirCount)
	}
	if res.FileCount != 4 {
		t.Fatalf("expected 4 files (file2.txt, file10.txt, README.md, main.go), got %d", res.FileCount)
	}

	children := res.Root.Children
	if len(children) != 4 {
		t.Fatalf("expected 4 root children, got %d", len(children))
	}
	// Directory first: src
	if !children[0].IsDir || children[0].Name != "src" {
		t.Fatalf("expected first child to be dir 'src', got %+v", children[0])
	}
	// Natural sort: file2.txt before file10.txt before README.md
	if children[1].Name != "file2.txt" || children[2].Name != "file10.txt" || children[3].Name != "README.md" {
		t.Fatalf("unexpected natural sort order: %s, %s, %s", children[1].Name, children[2].Name, children[3].Name)
	}
}

func TestGenerateTree_ShowHiddenAndExcludePrecedence(t *testing.T) {
	root := setupTestTree(t)
	svc := NewFileService()

	res, err := svc.GenerateTree(TreeOptions{
		RootPath:     root,
		MaxDepth:     0, // unlimited
		IncludeFiles: true,
		IncludeDirs:  true,
		ShowHidden:   true,
		ExcludeDirs:  []string{".git", "node_modules"},
	})
	if err != nil {
		t.Fatalf("GenerateTree failed: %v", err)
	}

	text := svc.ExportText(res, false)
	if !strings.Contains(text, ".env") {
		t.Fatalf("expected .env to be shown when ShowHidden=true, got:\n%s", text)
	}
	if strings.Contains(text, ".git") {
		t.Fatalf("expected .git to remain excluded even when ShowHidden=true, got:\n%s", text)
	}
	if !strings.Contains(text, "leaf.txt") {
		t.Fatalf("expected leaf.txt in unlimited depth mode, got:\n%s", text)
	}
}

func TestGenerateTree_RejectsRootPath(t *testing.T) {
	svc := NewFileService()
	rootPath := string(filepath.Separator)
	if vol := filepath.VolumeName(os.TempDir()); vol != "" {
		rootPath = vol + string(os.PathSeparator)
	}

	if _, err := svc.GenerateTree(TreeOptions{RootPath: rootPath, IncludeFiles: true, IncludeDirs: true}); err == nil {
		t.Fatalf("expected error when scanning filesystem root %q", rootPath)
	}
}

func TestExportFormats(t *testing.T) {
	root := setupTestTree(t)
	svc := NewFileService()

	res, err := svc.GenerateTree(TreeOptions{
		RootPath:     root,
		MaxDepth:     1,
		IncludeFiles: true,
		IncludeDirs:  true,
		ShowSize:     true,
		ExcludeDirs:  []string{"node_modules", ".git"},
	})
	if err != nil {
		t.Fatalf("GenerateTree failed: %v", err)
	}

	txt := svc.ExportText(res, true)
	if !strings.Contains(txt, "├── ") || !strings.Contains(txt, "└── ") {
		t.Fatalf("expected tree connectors in TXT export:\n%s", txt)
	}
	if !strings.Contains(txt, " B)") {
		t.Fatalf("expected file sizes in TXT export:\n%s", txt)
	}

	md := svc.ExportMarkdown(res, false)
	if !strings.HasPrefix(md, "# ") || !strings.Contains(md, "```text\n") {
		t.Fatalf("unexpected Markdown export:\n%s", md)
	}

	js, err := svc.ExportJSON(res)
	if err != nil {
		t.Fatalf("ExportJSON failed: %v", err)
	}
	if !strings.Contains(js, `"dirCount"`) || !strings.Contains(js, `"fileCount"`) {
		t.Fatalf("unexpected JSON export:\n%s", js)
	}
}
