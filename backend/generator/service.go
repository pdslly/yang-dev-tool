package generator

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"github.com/google/uuid"
)

// GeneratorService provides UUID, random string, password, and placeholder text generation.
type GeneratorService struct{}

// NewGeneratorService creates a new GeneratorService.
func NewGeneratorService() *GeneratorService {
	return &GeneratorService{}
}

// GenerateUUIDs generates `count` UUID v4 strings.
func (s *GeneratorService) GenerateUUIDs(count int, uppercase bool, hyphens bool) ([]string, error) {
	if count <= 0 {
		count = 1
	}
	if count > 1000 {
		return nil, fmt.Errorf("单次最多生成 1000 个 UUID")
	}
	res := make([]string, count)
	for i := 0; i < count; i++ {
		id := uuid.New().String()
		if !hyphens {
			id = strings.ReplaceAll(id, "-", "")
		}
		if uppercase {
			id = strings.ToUpper(id)
		}
		res[i] = id
	}
	return res, nil
}

// GenerateRandomStrings generates `count` random strings of length `length` from `charset`.
func (s *GeneratorService) GenerateRandomStrings(count int, length int, charset string) ([]string, error) {
	if count <= 0 {
		count = 1
	}
	if count > 500 {
		return nil, fmt.Errorf("单次最多生成 500 条")
	}
	if length <= 0 || length > 2048 {
		return nil, fmt.Errorf("长度需在 1 ~ 2048 之间")
	}
	runes := []rune(charset)
	if len(runes) == 0 {
		return nil, fmt.Errorf("字符集不能为空")
	}

	res := make([]string, count)
	maxIdx := big.NewInt(int64(len(runes)))
	for i := 0; i < count; i++ {
		var sb strings.Builder
		sb.Grow(length)
		for j := 0; j < length; j++ {
			n, err := rand.Int(rand.Reader, maxIdx)
			if err != nil {
				return nil, fmt.Errorf("随机数生成失败: %w", err)
			}
			sb.WriteRune(runes[n.Int64()])
		}
		res[i] = sb.String()
	}
	return res, nil
}
