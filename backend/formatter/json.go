package formatter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// JSONService provides JSON formatting, minification, and validation.
type JSONService struct{}

// NewJSONService creates a new JSONService.
func NewJSONService() *JSONService {
	return &JSONService{}
}

// Format formats a JSON string with the specified indentation spaces (2 or 4).
// If sortKeys is true, object keys are sorted alphabetically.
func (s *JSONService) Format(input string, indent int, sortKeys bool) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", nil
	}
	if indent <= 0 {
		indent = 2
	}
	if indent > 8 {
		indent = 8
	}
	indentStr := strings.Repeat(" ", indent)

	if sortKeys {
		var parsed any
		dec := json.NewDecoder(strings.NewReader(trimmed))
		dec.UseNumber()
		if err := dec.Decode(&parsed); err != nil {
			return "", fmt.Errorf("JSON 语法错误: %w", err)
		}
		if dec.More() {
			return "", fmt.Errorf("JSON 语法错误: 存在多余内容")
		}
		out, err := json.MarshalIndent(parsed, "", indentStr)
		if err != nil {
			return "", err
		}
		return string(out), nil
	}

	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(trimmed), "", indentStr); err != nil {
		return "", fmt.Errorf("JSON 语法错误: %w", err)
	}
	return buf.String(), nil
}

// Minify compacts a JSON string by removing whitespace.
func (s *JSONService) Minify(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", nil
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, []byte(trimmed)); err != nil {
		return "", fmt.Errorf("JSON 语法错误: %w", err)
	}
	return buf.String(), nil
}

// Validate checks whether the input is valid JSON and returns a status summary.
func (s *JSONService) Validate(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", fmt.Errorf("请输入 JSON 内容")
	}
	var parsed any
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return "", fmt.Errorf("无效的 JSON: %w", err)
	}
	return "JSON 语法校验通过", nil
}
