package cluster

import (
	"regexp"
	"strings"
)

var (
	reUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	reIP   = regexp.MustCompile(`^\d{1,3}(\.\d{1,3}){3}$`)
	reHex  = regexp.MustCompile(`^0x[0-9a-fA-F]+$`)
)

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func hasDigit(s string) bool {
	for _, r := range s {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}

func hasAlpha(s string) bool {
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return true
		}
	}
	return false
}

// maskToken 把一个"词"替换为模板占位符 <*> 或原样保留。
func maskToken(tok string) string {
	if reUUID.MatchString(tok) || reIP.MatchString(tok) || reHex.MatchString(tok) {
		return "<*>"
	}
	if isAllDigits(tok) {
		return "<*>"
	}
	// 混合字母与数字（如 user123、req-9f、abc123）视为变量
	if hasDigit(tok) && hasAlpha(tok) {
		return "<*>"
	}
	return tok
}

func isSep(r rune) bool {
	switch r {
	case '=', ':', ',', ';', '<', '>', '[', ']', '(', ')', '{', '}', '|', '#', '@', '"', '\'':
		return true
	}
	return false
}

// templateOf 将一行日志抽象成模板：分隔符保留原字符，变量词替换为 <*>。
func templateOf(line string) string {
	tokens := make([]string, 0, 16)
	var word strings.Builder
	flush := func() {
		if word.Len() > 0 {
			tokens = append(tokens, maskToken(word.String()))
			word.Reset()
		}
	}
	for _, r := range line {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			flush()
			continue
		}
		if isSep(r) {
			flush()
			tokens = append(tokens, string(r))
			continue
		}
		word.WriteRune(r)
	}
	flush()
	return strings.Join(tokens, " ")
}
