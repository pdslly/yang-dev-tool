package file

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"unicode"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// TreeOptions configures how a local directory tree is scanned.
type TreeOptions struct {
	RootPath     string   `json:"rootPath"`
	MaxDepth     int      `json:"maxDepth"` // 0 means unlimited
	IncludeFiles bool     `json:"includeFiles"`
	IncludeDirs  bool     `json:"includeDirs"`
	ShowHidden   bool     `json:"showHidden"`
	ShowSize     bool     `json:"showSize"`
	ExcludeDirs  []string `json:"excludeDirs"`
	ExcludeFiles []string `json:"excludeFiles"`
}

// TreeNode represents a single directory or file in the scanned tree.
type TreeNode struct {
	Name     string      `json:"name"`
	Path     string      `json:"path"`
	IsDir    bool        `json:"isDir"`
	Size     int64       `json:"size,omitempty"`
	Children []*TreeNode `json:"children,omitempty"`
}

// TreeResult holds the scanned directory tree and summary counts.
type TreeResult struct {
	Root      *TreeNode `json:"root"`
	DirCount  int       `json:"dirCount"`
	FileCount int       `json:"fileCount"`
}

// SelectDirectory opens a native directory picker dialog.
func (s *FileService) SelectDirectory() (string, error) {
	if s.ctx == nil {
		return "", errors.New("application context is not initialized")
	}
	return wailsRuntime.OpenDirectoryDialog(s.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要扫描的文件夹",
	})
}

// CancelTreeScan cancels any currently running directory scan.
func (s *FileService) CancelTreeScan() {
	s.scanMu.Lock()
	defer s.scanMu.Unlock()
	if s.cancelScan != nil {
		s.cancelScan()
		s.cancelScan = nil
	}
}

// GenerateTree scans the selected directory according to opts and returns a TreeResult.
func (s *FileService) GenerateTree(opts TreeOptions) (*TreeResult, error) {
	rawRoot := strings.TrimSpace(opts.RootPath)
	if rawRoot == "" {
		return nil, errors.New("请先选择要扫描的本地文件夹")
	}

	cleanRoot := filepath.Clean(rawRoot)
	if isFilesystemRoot(cleanRoot) {
		return nil, errors.New("出于安全限制，不允许直接扫描磁盘根目录，请选择具体的子目录")
	}

	info, err := os.Lstat(cleanRoot)
	if err != nil {
		return nil, fmt.Errorf("无法访问目标目录: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("出于安全限制，不支持扫描符号链接目录")
	}
	if !info.IsDir() {
		return nil, errors.New("所选路径不是有效的文件夹")
	}

	baseCtx := s.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}

	s.scanMu.Lock()
	if s.cancelScan != nil {
		s.cancelScan()
	}
	scanCtx, cancel := context.WithCancel(baseCtx)
	s.cancelScan = cancel
	s.scanMu.Unlock()

	defer func() {
		cancel()
		s.scanMu.Lock()
		s.cancelScan = nil
		s.scanMu.Unlock()
	}()

	rootName := filepath.Base(cleanRoot)
	rootNode := &TreeNode{
		Name:  rootName,
		Path:  cleanRoot,
		IsDir: true,
	}

	result := &TreeResult{
		Root: rootNode,
	}

	excludeDirs := normalizePatterns(opts.ExcludeDirs)
	excludeFiles := normalizePatterns(opts.ExcludeFiles)

	if err := s.scanDir(scanCtx, rootNode, 0, opts, excludeDirs, excludeFiles, result); err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, errors.New("目录扫描已取消")
		}
		return nil, err
	}

	return result, nil
}

func (s *FileService) scanDir(
	ctx context.Context,
	parent *TreeNode,
	depth int,
	opts TreeOptions,
	excludeDirs []string,
	excludeFiles []string,
	result *TreeResult,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if opts.MaxDepth > 0 && depth >= opts.MaxDepth {
		return nil
	}

	entries, err := os.ReadDir(parent.Path)
	if err != nil {
		return fmt.Errorf("读取目录 %s 失败: %w", parent.Path, err)
	}

	filtered := make([]os.DirEntry, 0, len(entries))
	for _, entry := range entries {
		// Never follow symlinks.
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}

		name := entry.Name()
		isDir := entry.IsDir()

		// Exclusion rules take precedence over ShowHidden.
		if isDir && matchesAnyPattern(name, excludeDirs) {
			continue
		}
		if !isDir && matchesAnyPattern(name, excludeFiles) {
			continue
		}

		if !opts.ShowHidden && strings.HasPrefix(name, ".") {
			continue
		}
		if isDir && !opts.IncludeDirs {
			continue
		}
		if !isDir && !opts.IncludeFiles {
			continue
		}

		filtered = append(filtered, entry)
	}

	sort.Slice(filtered, func(i, j int) bool {
		iDir := filtered[i].IsDir()
		jDir := filtered[j].IsDir()
		if iDir != jDir {
			return iDir
		}
		return naturalLess(filtered[i].Name(), filtered[j].Name())
	})

	if len(filtered) == 0 {
		return nil
	}

	children := make([]*TreeNode, 0, len(filtered))
	for _, entry := range filtered {
		if err := ctx.Err(); err != nil {
			return err
		}

		name := entry.Name()
		fullPath := filepath.Join(parent.Path, name)
		isDir := entry.IsDir()

		node := &TreeNode{
			Name:  name,
			Path:  fullPath,
			IsDir: isDir,
		}

		if isDir {
			result.DirCount++
			if err := s.scanDir(ctx, node, depth+1, opts, excludeDirs, excludeFiles, result); err != nil {
				return err
			}
		} else {
			result.FileCount++
			if opts.ShowSize {
				if info, infoErr := entry.Info(); infoErr == nil {
					node.Size = info.Size()
				}
			}
		}

		children = append(children, node)
	}

	parent.Children = children
	return nil
}

// ExportText renders a TreeResult as a standard Unicode tree string.
func (s *FileService) ExportText(result *TreeResult, showSize bool) string {
	if result == nil || result.Root == nil {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(result.Root.Name)
	if result.Root.IsDir {
		sb.WriteByte('/')
	}
	sb.WriteByte('\n')
	renderTreeLines(&sb, result.Root.Children, "", showSize)
	return strings.TrimRight(sb.String(), "\n")
}

// ExportMarkdown renders a TreeResult wrapped in a Markdown code block with header and stats.
func (s *FileService) ExportMarkdown(result *TreeResult, showSize bool) string {
	if result == nil || result.Root == nil {
		return ""
	}
	treeText := s.ExportText(result, showSize)
	var sb strings.Builder
	sb.WriteString("# ")
	sb.WriteString(result.Root.Name)
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("> 目录数: %d | 文件数: %d\n\n", result.DirCount, result.FileCount))
	sb.WriteString("```text\n")
	sb.WriteString(treeText)
	sb.WriteString("\n```")
	return sb.String()
}

// ExportJSON serializes a TreeResult into formatted JSON.
func (s *FileService) ExportJSON(result *TreeResult) (string, error) {
	if result == nil {
		return "{}", nil
	}
	b, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("序列化 JSON 失败: %w", err)
	}
	return string(b), nil
}

// SaveExportFile opens a native save dialog and writes the exported content to disk.
func (s *FileService) SaveExportFile(content string, defaultFilename string, format string) (string, error) {
	if s.ctx == nil {
		return "", errors.New("application context is not initialized")
	}

	var filters []wailsRuntime.FileFilter
	switch strings.ToLower(format) {
	case "markdown", "md":
		filters = []wailsRuntime.FileFilter{{DisplayName: "Markdown (*.md)", Pattern: "*.md"}}
	case "json":
		filters = []wailsRuntime.FileFilter{{DisplayName: "JSON (*.json)", Pattern: "*.json"}}
	case "html", "htm":
		filters = []wailsRuntime.FileFilter{{DisplayName: "HTML (*.html)", Pattern: "*.html"}}
	default:
		filters = []wailsRuntime.FileFilter{{DisplayName: "Text (*.txt)", Pattern: "*.txt"}}
	}

	targetPath, err := wailsRuntime.SaveFileDialog(s.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "导出目录树",
		DefaultFilename: defaultFilename,
		Filters:         filters,
	})
	if err != nil || targetPath == "" {
		return "", err
	}

	if err := os.WriteFile(targetPath, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("写入文件失败: %w", err)
	}
	return targetPath, nil
}

func renderTreeLines(sb *strings.Builder, nodes []*TreeNode, prefix string, showSize bool) {
	for i, node := range nodes {
		isLast := i == len(nodes)-1
		connector := "├── "
		childPrefix := prefix + "│   "
		if isLast {
			connector = "└── "
			childPrefix = prefix + "    "
		}

		sb.WriteString(prefix)
		sb.WriteString(connector)
		sb.WriteString(node.Name)
		if node.IsDir {
			sb.WriteByte('/')
		} else if showSize {
			sb.WriteString(" (")
			sb.WriteString(formatByteSize(node.Size))
			sb.WriteByte(')')
		}
		sb.WriteByte('\n')

		if len(node.Children) > 0 {
			renderTreeLines(sb, node.Children, childPrefix, showSize)
		}
	}
}

func formatByteSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	units := []string{"KB", "MB", "GB", "TB"}
	val := float64(bytes) / 1024.0
	for _, unit := range units {
		if val < 1024.0 || unit == "TB" {
			return fmt.Sprintf("%.1f %s", val, unit)
		}
		val /= 1024.0
	}
	return fmt.Sprintf("%d B", bytes)
}

func isFilesystemRoot(cleanPath string) bool {
	if cleanPath == string(os.PathSeparator) || cleanPath == "/" {
		return true
	}
	if runtime.GOOS == "windows" {
		vol := filepath.VolumeName(cleanPath)
		if vol != "" && (cleanPath == vol || cleanPath == vol+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

func normalizePatterns(patterns []string) []string {
	out := make([]string, 0, len(patterns))
	for _, p := range patterns {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func matchesAnyPattern(name string, patterns []string) bool {
	lowerName := strings.ToLower(name)
	for _, pattern := range patterns {
		if pattern == name || strings.EqualFold(pattern, name) {
			return true
		}
		if matched, err := filepath.Match(pattern, name); err == nil && matched {
			return true
		}
		if matched, err := filepath.Match(strings.ToLower(pattern), lowerName); err == nil && matched {
			return true
		}
	}
	return false
}

// naturalLess compares filenames naturally so "file2.txt" sorts before "file10.txt".
func naturalLess(a, b string) bool {
	ia, ib := 0, 0
	for ia < len(a) && ib < len(b) {
		ra, rb := rune(a[ia]), rune(b[ib])
		aDigit := unicode.IsDigit(ra)
		bDigit := unicode.IsDigit(rb)

		if aDigit && bDigit {
			ja := ia
			for ja < len(a) && unicode.IsDigit(rune(a[ja])) {
				ja++
			}
			jb := ib
			for jb < len(b) && unicode.IsDigit(rune(b[jb])) {
				jb++
			}
			na, _ := strconv.Atoi(a[ia:ja])
			nb, _ := strconv.Atoi(b[ib:jb])
			if na != nb {
				return na < nb
			}
			if ja-ia != jb-ib {
				return (ja - ia) < (jb - ib)
			}
			ia, ib = ja, jb
			continue
		}

		la := unicode.ToLower(ra)
		lb := unicode.ToLower(rb)
		if la != lb {
			return la < lb
		}
		ia++
		ib++
	}
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}
