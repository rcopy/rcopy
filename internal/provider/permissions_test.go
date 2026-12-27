package provider

import (
	"testing"
	"time"
)

func TestTokenExpiration(t *testing.T) {
	now := time.Date(2028, 2, 28, 23, 59, 0, 0, time.UTC)
	for _, tc := range []struct{ value, want string }{
		{"2028-03-01 00:01:00 UTC", "2028-03-01 (2 days remaining)"},
		{"2028-02-29 12:00:00 UTC", "2028-02-29 (1 day remaining)"},
		{"2028-02-28 23:59:59 UTC", "2028-02-28 (0 days remaining)"},
		{"2028-02-27 12:00:00 UTC", "2028-02-27 (expired)"},
		{"invalid", "unavailable"},
		{"", "unavailable"},
	} {
		if got := tokenExpiration(tc.value, time.DateTime+" UTC", now); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.value, got, tc.want)
		}
	}
}
