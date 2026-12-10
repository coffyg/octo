package octo

import "regexp"

// An error reply never carries an IP address: a wrapped error often names one ("dial tcp
// 10.0.0.5:5432: connect: connection refused"). The log keeps the message whole.
var (
	// 1.2.3.4 and 1.2.3.4:5432
	redactIPv4 = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}(?::\d{1,5})?\b`)
	// [fd00::1] and [fd00::1]:5432
	redactIPv6Bracket = regexp.MustCompile(`\[[0-9A-Fa-f:.%]*:[0-9A-Fa-f:.%]*\](?::\d{1,5})?`)
	// a bare IPv6 address: "::" in it, or all eight groups (a clock time has neither)
	redactIPv6Bare = regexp.MustCompile(`(?:[0-9A-Fa-f]{1,4}:){7}[0-9A-Fa-f]{1,4}|(?:[0-9A-Fa-f]{1,4}:){1,7}:(?:[0-9A-Fa-f]{1,4}(?::[0-9A-Fa-f]{1,4}){0,6})?|::(?:[0-9A-Fa-f]{1,4}:){0,6}[0-9A-Fa-f]{1,4}`)
)

const redactedIP = "[ip]"

// RedactIPs replaces every IPv4 and IPv6 address in s (with its port) by "[ip]".
func RedactIPs(s string) string {
	hasDigit, hasColon := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			hasDigit = true
		} else if c == ':' {
			hasColon = true
		}
	}
	if !hasDigit && !hasColon {
		return s
	}
	if hasColon {
		s = redactIPv6Bracket.ReplaceAllString(s, redactedIP)
	}
	if hasDigit {
		s = redactIPv4.ReplaceAllString(s, redactedIP)
	}
	if hasColon {
		s = redactIPv6Bare.ReplaceAllString(s, redactedIP)
	}
	return s
}
