package converter

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	"gopkg.in/yaml.v3"
)

// ConverterService provides JSON/YAML and Number Base conversion.
type ConverterService struct{}

// NewConverterService creates a new ConverterService.
func NewConverterService() *ConverterService {
	return &ConverterService{}
}

// JSONToYAML converts JSON text to YAML.
func (s *ConverterService) JSONToYAML(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", nil
	}
	var data any
	if err := json.Unmarshal([]byte(trimmed), &data); err != nil {
		return "", fmt.Errorf("JSON 解析失败: %w", err)
	}
	out, err := yaml.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("YAML 序列化失败: %w", err)
	}
	return string(out), nil
}

// YAMLToJSON converts YAML text to formatted JSON.
func (s *ConverterService) YAMLToJSON(input string, indent int) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", nil
	}
	var data any
	if err := yaml.Unmarshal([]byte(trimmed), &data); err != nil {
		return "", fmt.Errorf("YAML 解析失败: %w", err)
	}
	if indent <= 0 {
		indent = 2
	}
	out, err := json.MarshalIndent(data, "", strings.Repeat(" ", indent))
	if err != nil {
		return "", fmt.Errorf("JSON 序列化失败: %w", err)
	}
	return string(out), nil
}

// FormatYAML normalizes indentation and validates YAML syntax.
func (s *ConverterService) FormatYAML(input string, indent int) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", nil
	}
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(trimmed), &node); err != nil {
		return "", fmt.Errorf("YAML 语法错误: %w", err)
	}
	if indent <= 0 {
		indent = 2
	}
	var sb strings.Builder
	enc := yaml.NewEncoder(&sb)
	enc.SetIndent(indent)
	if err := enc.Encode(&node); err != nil {
		return "", fmt.Errorf("YAML 格式化失败: %w", err)
	}
	_ = enc.Close()
	return sb.String(), nil
}

// NumberBaseResult contains representations in binary, octal, decimal, and hex.
type NumberBaseResult struct {
	Binary  string `json:"binary"`
	Octal   string `json:"octal"`
	Decimal string `json:"decimal"`
	Hex     string `json:"hex"`
}

// ConvertNumberBase converts an integer string from `fromBase` (2, 8, 10, 16) to all bases.
func (s *ConverterService) ConvertNumberBase(input string, fromBase int) (*NumberBaseResult, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return &NumberBaseResult{}, nil
	}
	cleaned := strings.ReplaceAll(trimmed, "_", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")

	val := new(big.Int)
	if _, ok := val.SetString(cleaned, fromBase); !ok {
		return nil, fmt.Errorf("无法按 %d 进制解析数值 %q", fromBase, input)
	}

	return &NumberBaseResult{
		Binary:  val.Text(2),
		Octal:   val.Text(8),
		Decimal: val.Text(10),
		Hex:     strings.ToUpper(val.Text(16)),
	}, nil
}
