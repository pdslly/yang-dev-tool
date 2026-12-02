package file

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"sync"
)

// FileService provides file/text hashing and directory tree utilities.
type FileService struct {
	ctx        context.Context
	scanMu     sync.Mutex
	cancelScan context.CancelFunc
}

// NewFileService creates a new FileService.
func NewFileService() *FileService {
	return &FileService{}
}

// SetContext stores the Wails runtime context for native dialogs.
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

// HashBytes computes all standard hashes for raw byte slices (used by text & file hashing).
func (s *FileService) HashText(input string) *HashResult {
	b := []byte(input)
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
