package file

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"
)

// FileService provides text/file hashing and safe native file selection dialogs.
type FileService struct {
	ctx        context.Context
	scanMu     sync.Mutex
	cancelScan context.CancelFunc
}

// NewFileService creates a new FileService.
func NewFileService() *FileService {
	return &FileService{}
}

// SetContext stores the Wails runtime context for native file dialogs.
func (s *FileService) SetContext(ctx context.Context) {
	s.ctx = ctx
}

// HashResult holds MD5, SHA1, SHA256, and SHA512 digests.
type HashResult struct {
	MD5    string `json:"md5"`
	SHA1   string `json:"sha1"`
	SHA256 string `json:"sha256"`
	SHA512 string `json:"sha512"`
}

// PickedFile represents a locally selected file returned to the frontend.
type PickedFile struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Size       int64  `json:"size"`
	MimeType   string `json:"mimeType"`
	DataBase64 string `json:"dataBase64"`
}

// HashText computes all standard hashes for a UTF-8 string.
func (s *FileService) HashText(input string) *HashResult {
	return hashBytes([]byte(input))
}

func hashBytes(b []byte) *HashResult {
	m := md5.Sum(b)
	s1 := sha1.Sum(b)
	s256 := sha256.Sum256(b)
	s512 := sha512.Sum512(b)

	return &HashResult{
		MD5:    hex.EncodeToString(m[:]),
		SHA1:   hex.EncodeToString(s1[:]),
		SHA256: hex.EncodeToString(s256[:]),
		SHA512: hex.EncodeToString(s512[:]),
	}
}

func readPickedFile(path string) (*PickedFile, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("无法读取文件信息: %w", err)
	}
	const maxFileSize = 100 * 1024 * 1024 // 100 MB safety cap
	if info.Size() > maxFileSize {
		return nil, fmt.Errorf("文件过大（超过 100 MB 上限）")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}

	ext := filepath.Ext(path)
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		mimeType = http.DetectContentType(data)
	}

	return &PickedFile{
		Name:       filepath.Base(path),
		Path:       path,
		Size:       info.Size(),
		MimeType:   mimeType,
		DataBase64: base64.StdEncoding.EncodeToString(data),
	}, nil
}

// SelectFile opens a native OS file picker and returns the selected file's metadata and content.
func (s *FileService) SelectFile(title string, filterDisplay string, filterPattern string) (*PickedFile, error) {
	if s.ctx == nil {
		return nil, fmt.Errorf("Wails 上下文未初始化")
	}
	opts := wailsrt.OpenDialogOptions{
		Title: title,
	}
	if filterPattern != "" {
		opts.Filters = []wailsrt.FileFilter{
			{DisplayName: filterDisplay, Pattern: filterPattern},
		}
	}
	path, err := wailsrt.OpenFileDialog(s.ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("打开文件选择框失败: %w", err)
	}
	if path == "" {
		return nil, nil
	}
	return readPickedFile(path)
}

// SelectMultipleFiles opens a native OS multi-file picker and returns all selected files.
func (s *FileService) SelectMultipleFiles(title string, filterDisplay string, filterPattern string) ([]PickedFile, error) {
	if s.ctx == nil {
		return nil, fmt.Errorf("Wails 上下文未初始化")
	}
	opts := wailsrt.OpenDialogOptions{
		Title: title,
	}
	if filterPattern != "" {
		opts.Filters = []wailsrt.FileFilter{
			{DisplayName: filterDisplay, Pattern: filterPattern},
		}
	}
	paths, err := wailsrt.OpenMultipleFilesDialog(s.ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("打开文件选择框失败: %w", err)
	}
	if len(paths) == 0 {
		return []PickedFile{}, nil
	}
	out := make([]PickedFile, 0, len(paths))
	for _, p := range paths {
		pf, err := readPickedFile(p)
		if err != nil {
			return nil, err
		}
		out = append(out, *pf)
	}
	return out, nil
}
