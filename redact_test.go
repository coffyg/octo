package octo

import "testing"

func TestRedactIPs(t *testing.T) {
	cases := map[string]string{
		"Route not found: /v1/api/x":                                 "Route not found: /v1/api/x",
		"dial tcp 10.0.0.5:5432: connect: connection refused":        "dial tcp [ip]: connect: connection refused",
		"Get \"http://192.0.2.7:8080/x\": context deadline exceeded": "Get \"http://[ip]/x\": context deadline exceeded",
		"dial tcp [fd00::1]:5432: i/o timeout":                       "dial tcp [ip]: i/o timeout",
		"lookup db on [::1]:53: no such host":                        "lookup db on [ip]: no such host",
		"peer 2001:db8::8a2e:370:7334 refused":                       "peer [ip] refused",
		"peer 2001:db8:0:0:0:8a2e:370:7334 refused":                  "peer [ip] refused",
		"my_slug_error, at 12:30:45":                                 "my_slug_error, at 12:30:45",
		"err_invalid: field a.b.c is missing":                        "err_invalid: field a.b.c is missing",
		"two: 10.1.2.3 and 10.9.9.9:80":                              "two: [ip] and [ip]",
		"":                                                           "",
	}
	for in, want := range cases {
		if got := RedactIPs(in); got != want {
			t.Errorf("RedactIPs(%q) = %q, want %q", in, got, want)
		}
	}
}
