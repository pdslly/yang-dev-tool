package timeutil

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"
)

// TimeService provides timestamp conversion and timezone utilities.
type TimeService struct{}

// NewTimeService creates a new TimeService.
func NewTimeService() *TimeService {
	return &TimeService{}
}

// TimestampResult represents converted date/time formats.
type TimestampResult struct {
	UnixSec   int64  `json:"unixSec"`
	UnixMilli int64  `json:"unixMilli"`
	LocalTime string `json:"localTime"`
	TargetTZ  string `json:"targetTime"`
	ISO8601   string `json:"iso8601"`
	UTC       string `json:"utc"`
}

func loadLocation(tz string) (*time.Location, error) {
	if tz == "" || tz == "Local" {
		return time.Local, nil
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("不支持的时区 %q: %w", tz, err)
	}
	return loc, nil
}

// FromTimestamp converts a Unix timestamp (seconds or milliseconds) to formatted strings.
func (s *TimeService) FromTimestamp(ts int64, unit string, tz string) (*TimestampResult, error) {
	loc, err := loadLocation(tz)
	if err != nil {
		return nil, err
	}

	var t time.Time
	if unit == "ms" {
		t = time.UnixMilli(ts)
	} else {
		t = time.Unix(ts, 0)
	}

	return &TimestampResult{
		UnixSec:   t.Unix(),
		UnixMilli: t.UnixMilli(),
		LocalTime: t.Local().Format("2006-01-02 15:04:05"),
		TargetTZ:  t.In(loc).Format("2006-01-02 15:04:05 MST"),
		ISO8601:   t.In(loc).Format(time.RFC3339),
		UTC:       t.UTC().Format("2006-01-02 15:04:05 UTC"),
	}, nil
}

// FromDateString parses a common date/time string in the given timezone and returns timestamps.
func (s *TimeService) FromDateString(dateStr string, tz string) (*TimestampResult, error) {
	trimmed := strings.TrimSpace(dateStr)
	if trimmed == "" {
		return nil, fmt.Errorf("请输入日期时间")
	}
	loc, err := loadLocation(tz)
	if err != nil {
		return nil, err
	}

	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02",
	}

	var parsed time.Time
	var parseErr error
	for _, layout := range layouts {
		if layout == time.RFC3339 {
			parsed, parseErr = time.Parse(layout, trimmed)
		} else {
			parsed, parseErr = time.ParseInLocation(layout, trimmed, loc)
		}
		if parseErr == nil {
			break
		}
	}
	if parseErr != nil {
		return nil, fmt.Errorf("无法解析日期格式，支持如 2026-12-01 12:00:00 或 ISO8601")
	}

	return &TimestampResult{
		UnixSec:   parsed.Unix(),
		UnixMilli: parsed.UnixMilli(),
		LocalTime: parsed.Local().Format("2006-01-02 15:04:05"),
		TargetTZ:  parsed.In(loc).Format("2006-01-02 15:04:05 MST"),
		ISO8601:   parsed.In(loc).Format(time.RFC3339),
		UTC:       parsed.UTC().Format("2006-01-02 15:04:05 UTC"),
	}, nil
}

// CommonTimezones returns a curated list of common IANA timezones.
func (s *TimeService) CommonTimezones() []string {
	return []string{
		"Local",
		"UTC",
		"Asia/Shanghai",
		"Asia/Tokyo",
		"Asia/Singapore",
		"Asia/Seoul",
		"America/New_York",
		"America/Los_Angeles",
		"America/Chicago",
		"Europe/London",
		"Europe/Paris",
		"Europe/Berlin",
		"Australia/Sydney",
	}
}
