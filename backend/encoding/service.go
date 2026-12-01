package encoding

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// EncodingService handles Base64, URL, HTML, Unicode, and JWT decoding.
type EncodingService struct{}

// NewEncodingService creates a new EncodingService.
func NewEncodingService() *EncodingService {
	return &EncodingService{}
}

// Base64Encode encodes UTF-8 text to Base64.
func (s *EncodingService) Base64Encode(input string, urlSafe bool) string {
	if urlSafe {
		return base64.URLEncoding.EncodeToString([]byte(input))
	}
	return base64.StdEncoding.EncodeToString([]byte(input))
}

// Base64Decode decodes Base64 (standard or URL-safe, with or without padding) to UTF-8 text.
func (s *EncodingService) Base64Decode(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", nil
	}
	decoders := []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	}
	for _, dec := range decoders {
		if b, err := dec.DecodeString(trimmed); err == nil {
			if !utf8.Valid(b) {
				return "", fmt.Errorf("解码结果不是有效的 UTF-8 文本（可能为二进制数据）")
			}
			return string(b), nil
		}
	}
	return "", fmt.Errorf("无效的 Base64 编码字符串")
}

// URLEncode encodes text for URLs.
func (s *EncodingService) URLEncode(input string, component bool) string {
	if component {
		return url.QueryEscape(input)
	}
	return (&url.URL{Path: input}).EscapedPath()
}

// URLDecode decodes URL-encoded text.
func (s *EncodingService) URLDecode(input string, component bool) (string, error) {
	if component {
		return url.QueryUnescape(input)
	}
	return url.PathUnescape(input)
}

// QueryParam represents a single key-value pair from a URL query string.
type QueryParam struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// ParseQueryString parses a full URL or query string into key-value pairs.
func (s *EncodingService) ParseQueryString(input string) ([]QueryParam, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return []QueryParam{}, nil
	}
	rawQuery := trimmed
	if strings.Contains(trimmed, "?") {
		u, err := url.Parse(trimmed)
		if err != nil {
			return nil, fmt.Errorf("URL 解析失败: %w", err)
		}
		rawQuery = u.RawQuery
	}
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return nil, fmt.Errorf("Query String 解析失败: %w", err)
	}
	var params []QueryParam
	for k, list := range values {
		for _, v := range list {
			params = append(params, QueryParam{Key: k, Value: v})
		}
	}
	return params, nil
}

// JWTResult contains decoded JWT parts and parsed timestamps.
type JWTResult struct {
	Header    string            `json:"header"`
	Payload   string            `json:"payload"`
	Signature string            `json:"signature"`
	Claims    map[string]string `json:"claims"`
	Expired   bool              `json:"expired"`
	HasExp    bool              `json:"hasExp"`
}

// DecodeJWT decodes a JWT token without verifying its signature.
func (s *EncodingService) DecodeJWT(token string) (*JWTResult, error) {
	trimmed := strings.TrimSpace(token)
	trimmed = strings.TrimPrefix(trimmed, "Bearer ")
	trimmed = strings.TrimSpace(trimmed)
	if trimmed == "" {
		return nil, fmt.Errorf("请输入 JWT Token")
	}

	parts := strings.Split(trimmed, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return nil, fmt.Errorf("无效的 JWT 格式：应包含 2 或 3 段（由 '.' 分隔）")
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("Header Base64 解码失败: %w", err)
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("Payload Base64 解码失败: %w", err)
	}

	headerJSON, err := indentJSON(headerBytes)
	if err != nil {
		return nil, fmt.Errorf("Header 不是有效 JSON: %w", err)
	}
	payloadJSON, err := indentJSON(payloadBytes)
	if err != nil {
		return nil, fmt.Errorf("Payload 不是有效 JSON: %w", err)
	}

	claims := make(map[string]string)
	var payloadMap map[string]any
	hasExp := false
	expired := false
	if err := json.Unmarshal(payloadBytes, &payloadMap); err == nil {
		for _, key := range []string{"iat", "nbf", "exp"} {
			if raw, ok := payloadMap[key]; ok {
				if num, ok := raw.(float64); ok {
					t := time.Unix(int64(num), 0).Local()
					claims[key] = t.Format("2006-01-02 15:04:05 MST")
					if key == "exp" {
						hasExp = true
						expired = time.Now().After(t)
					}
				}
			}
		}
	}

	sig := ""
	if len(parts) == 3 {
		sig = parts[2]
	}

	return &JWTResult{
		Header:    headerJSON,
		Payload:   payloadJSON,
		Signature: sig,
		Claims:    claims,
		Expired:   expired,
		HasExp:    hasExp,
	}, nil
}

func indentJSON(b []byte) (string, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, b, "", "  "); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// HTMLEncode escapes special HTML characters.
func (s *EncodingService) HTMLEncode(input string) string {
	return html.EscapeString(input)
}

// HTMLDecode unescapes HTML entities.
func (s *EncodingService) HTMLDecode(input string) string {
	return html.UnescapeString(input)
}

// UnicodeEncode converts non-ASCII characters to \uXXXX escape sequences.
func (s *EncodingService) UnicodeEncode(input string, encodeASCII bool) string {
	var sb strings.Builder
	for _, r := range input {
		if r < 128 && !encodeASCII {
			sb.WriteRune(r)
		} else if r <= 0xFFFF {
			sb.WriteString(fmt.Sprintf("\\u%04x", r))
		} else {
			// Surrogate pair for characters above BMP
			r1 := 0xD800 + ((r - 0x10000) >> 10)
			r2 := 0xDC00 + ((r - 0x10000) & 0x3FF)
			sb.WriteString(fmt.Sprintf("\\u%04x\\u%04x", r1, r2))
		}
	}
	return sb.String()
}

// UnicodeDecode converts \uXXXX sequences back into readable UTF-8 text.
func (s *EncodingService) UnicodeDecode(input string) (string, error) {
	// Use strconv.Unquote on a JSON-escaped string representation
	escaped := strings.ReplaceAll(input, `"`, `\"`)
	unquoted, err := strconv.Unquote(`"` + escaped + `"`)
	if err != nil {
		return "", fmt.Errorf("Unicode 解码失败: %w", err)
	}
	return unquoted, nil
}
