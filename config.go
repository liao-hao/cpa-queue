package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

type config struct {
	PerAccount int               `yaml:"max_account_concurrency"`
	Max        int               `yaml:"max_concurrency"`
	Queue      int               `yaml:"max_queue"`
	Wait       time.Duration     `yaml:"wait_timeout"`
	Timezone   string            `yaml:"timezone"`
	Aliases    map[string]string `yaml:"caller_aliases"`
}

func defaults() config {
	return config{Max: 10, Queue: 10, Wait: 5 * time.Second, Timezone: "UTC"}
}

func parseConfig(raw []byte) (config, error) {
	c := defaults()
	if err := yaml.Unmarshal(raw, &c); err != nil {
		return c, errors.New("invalid field type or duration")
	}
	return c, nil
}

func (c config) location() (*time.Location, error) {
	name := strings.TrimSpace(c.Timezone)
	switch {
	case c.PerAccount < 0 || c.PerAccount > 1000:
		return nil, errors.New("max_account_concurrency must be 0..1000")
	case c.Max < 1 || c.Max > 1000:
		return nil, errors.New("max_concurrency must be 1..1000")
	case c.Queue < 0 || c.Queue > 1000:
		return nil, errors.New("max_queue must be 0..1000")
	case c.Wait < 0 || c.Wait > 30*time.Second || c.Wait%time.Millisecond != 0:
		return nil, errors.New("wait_timeout must be 0..30s in whole milliseconds")
	case name == "" || len(name) > 80 || strings.EqualFold(name, "local"):
		return nil, errors.New("expected an IANA timezone or UTC offset")
	case len(c.Aliases) > 4096:
		return nil, errors.New("too many caller aliases")
	}
	for key, label := range c.Aliases {
		if len(key) != 12 || !hexOnly(key) || strings.TrimSpace(label) == "" || utf8.RuneCountInString(label) > 48 || strings.IndexFunc(label, unicode.IsControl) >= 0 || secretLike(label) {
			return nil, errors.New("each alias requires a 12-character lowercase hex ID and a short display name")
		}
	}
	if parts := zoneOffset.FindStringSubmatch(name); parts != nil {
		hours, _ := strconv.Atoi(parts[2])
		minutes, _ := strconv.Atoi(parts[3])
		offset := hours*60 + minutes
		sign := parts[1]
		if sign == "-" {
			offset = -offset
		}
		if minutes > 59 || offset < -12*60 || offset > 14*60 {
			return nil, errors.New("invalid timezone offset")
		}
		if offset == 0 {
			sign = "+"
		}
		label := fmt.Sprintf("UTC%s%d", sign, hours)
		if minutes != 0 {
			label += fmt.Sprintf(":%02d", minutes)
		}
		return time.FixedZone(label, offset*60), nil
	}
	zone, err := time.LoadLocation(name)
	if err != nil {
		return nil, errors.New("unknown timezone")
	}
	return zone, nil
}

var zoneOffset = regexp.MustCompile(`(?i)^(?:UTC|GMT)?([+-])([0-9]{1,2})(?::([0-9]{2}))?$`)

func hexOnly(value string) bool {
	for _, r := range value {
		if !(r >= 'a' && r <= 'f' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// Only accept the SDK's opaque caller scope. Never use raw request headers.
func callerCode(scope string) string {
	if len(scope) != 64 || !hexOnly(scope) {
		return ""
	}
	return strings.Clone(scope[:12])
}

var skPattern = regexp.MustCompile(`(^|[^a-zA-Z0-9])[sS][kK]-[a-zA-Z0-9_-]{6,}`)

func secretLike(s string) bool {
	if skPattern.MatchString(s) {
		return true
	}
	s = strings.ToLower(s)
	return strings.Contains(s, "bearer ") || strings.HasPrefix(s, "eyj") || strings.Contains(s, "ghp_") || strings.Contains(s, "github_pat_")
}

func modelLabel(model string) string {
	if model == "" || len(model) > 96 || secretLike(model) {
		return "—"
	}
	for _, r := range model {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("-_.:/()+@", r) {
			return "—"
		}
	}
	return strings.Clone(model)
}
