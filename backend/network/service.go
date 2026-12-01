package network

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// NetworkService provides Ping, DNS Lookup, TCP testing, and HTTP Client capabilities.
type NetworkService struct{}

// NewNetworkService creates a new NetworkService.
func NewNetworkService() *NetworkService {
	return &NetworkService{}
}

// PingResult holds ping output and latency summary.
type PingResult struct {
	Host      string `json:"host"`
	Success   bool   `json:"success"`
	Output    string `json:"output"`
	LatencyMs int64  `json:"latencyMs"`
}

// PingHost runs a system ping against the target host.
func (s *NetworkService) PingHost(host string, count int) (*PingResult, error) {
	h := strings.TrimSpace(host)
	if h == "" {
		return nil, fmt.Errorf("请输入主机名或 IP 地址")
	}
	if count <= 0 || count > 10 {
		count = 4
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "ping", "-n", fmt.Sprintf("%d", count), h)
	} else {
		cmd = exec.CommandContext(ctx, "ping", "-c", fmt.Sprintf("%d", count), h)
	}
	configureCmdWindow(cmd)

	start := time.Now()
	out, err := cmd.CombinedOutput()
	elapsed := time.Since(start).Milliseconds()

	return &PingResult{
		Host:      h,
		Success:   err == nil,
		Output:    decodeConsoleOutput(out),
		LatencyMs: elapsed,
	}, nil
}

func decodeConsoleOutput(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	if decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(b); err == nil {
		return string(decoded)
	}
	return string(b)
}

// DNSResult holds queried DNS records for a domain.
type DNSResult struct {
	Domain string   `json:"domain"`
	A      []string `json:"a"`
	AAAA   []string `json:"aaaa"`
	CNAME  string   `json:"cname"`
	MX     []string `json:"mx"`
	TXT    []string `json:"txt"`
	NS     []string `json:"ns"`
}

// DNSLookup queries A, AAAA, CNAME, MX, TXT, and NS records for a domain.
func (s *NetworkService) DNSLookup(domain string) (*DNSResult, error) {
	d := strings.TrimSpace(domain)
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	d = strings.Split(d, "/")[0]
	if d == "" {
		return nil, fmt.Errorf("请输入域名")
	}

	res := &DNSResult{Domain: d}

	if ips, err := net.LookupIP(d); err == nil {
		for _, ip := range ips {
			if ip.To4() != nil {
				res.A = append(res.A, ip.String())
			} else {
				res.AAAA = append(res.AAAA, ip.String())
			}
		}
	}

	if cname, err := net.LookupCNAME(d); err == nil {
		res.CNAME = cname
	}
	if mxs, err := net.LookupMX(d); err == nil {
		for _, mx := range mxs {
			res.MX = append(res.MX, fmt.Sprintf("%s (优先级 %d)", mx.Host, mx.Pref))
		}
	}
	if txts, err := net.LookupTXT(d); err == nil {
		res.TXT = txts
	}
	if nss, err := net.LookupNS(d); err == nil {
		for _, ns := range nss {
			res.NS = append(res.NS, ns.Host)
		}
	}

	return res, nil
}

// TCPTestResult represents the result of a TCP connection test.
type TCPTestResult struct {
	Connected bool   `json:"connected"`
	LatencyMs int64  `json:"latencyMs"`
	Response  string `json:"response"`
	Error     string `json:"error"`
}

// TCPTest dials a TCP host:port, optionally sends a payload, and reads any immediate response.
func (s *NetworkService) TCPTest(host string, port int, payload string, timeoutSec int) *TCPTestResult {
	if timeoutSec <= 0 || timeoutSec > 30 {
		timeoutSec = 5
	}
	addr := net.JoinHostPort(strings.TrimSpace(host), fmt.Sprintf("%d", port))
	start := time.Now()
	conn, err := net.DialTimeout("tcp", addr, time.Duration(timeoutSec)*time.Second)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return &TCPTestResult{
			Connected: false,
			LatencyMs: latency,
			Error:     err.Error(),
		}
	}
	defer conn.Close()

	var respText string
	if payload != "" {
		_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
		if _, err := conn.Write([]byte(payload)); err != nil {
			return &TCPTestResult{
				Connected: true,
				LatencyMs: latency,
				Error:     fmt.Sprintf("发送数据失败: %v", err),
			}
		}
		buf := make([]byte, 4096)
		n, _ := conn.Read(buf)
		if n > 0 {
			respText = string(buf[:n])
		}
	}

	return &TCPTestResult{
		Connected: true,
		LatencyMs: latency,
		Response:  respText,
	}
}

// HTTPRequest describes an outgoing HTTP call.
type HTTPRequest struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// HTTPResponse describes the received HTTP response.
type HTTPResponse struct {
	StatusCode int               `json:"statusCode"`
	Status     string            `json:"status"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	DurationMs int64             `json:"durationMs"`
	SizeBytes  int               `json:"sizeBytes"`
}

// SendHTTPRequest executes an HTTP request and returns response metadata and body.
func (s *NetworkService) SendHTTPRequest(req HTTPRequest) (*HTTPResponse, error) {
	targetURL := strings.TrimSpace(req.URL)
	if targetURL == "" {
		return nil, fmt.Errorf("请输入请求 URL")
	}
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		targetURL = "http://" + targetURL
	}

	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = "GET"
	}

	var bodyReader io.Reader
	if req.Body != "" && method != "GET" && method != "HEAD" {
		bodyReader = bytes.NewBufferString(req.Body)
	}

	httpReq, err := http.NewRequest(method, targetURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("构建请求失败: %w", err)
	}
	for k, v := range req.Headers {
		if strings.TrimSpace(k) != "" {
			httpReq.Header.Set(k, v)
		}
	}

	client := &http.Client{Timeout: 30 * time.Second}
	start := time.Now()
	resp, err := client.Do(httpReq)
	duration := time.Since(start).Milliseconds()
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	// Cap response read at 5 MB to keep UI responsive
	rawBody, err := io.ReadAll(io.LimitReader(resp.Body, 5*1024*1024))
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %w", err)
	}

	headers := make(map[string]string, len(resp.Header))
	for k, vals := range resp.Header {
		headers[k] = strings.Join(vals, ", ")
	}

	return &HTTPResponse{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Headers:    headers,
		Body:       string(rawBody),
		DurationMs: duration,
		SizeBytes:  len(rawBody),
	}, nil
}
