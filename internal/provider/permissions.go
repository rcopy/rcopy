package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func authGet(endpoint string, headers http.Header, result any) (http.Header, error) {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header = headers.Clone()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("HTTP 401 Unauthorized. Check that the stored token is valid and has not expired.")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return nil, fmt.Errorf("invalid response: %w", err)
		}
	}
	return resp.Header, nil
}

func hasScope(scopes, want string) bool {
	for _, scope := range strings.FieldsFunc(scopes, func(r rune) bool { return r == ',' || r == ' ' }) {
		if scope == want {
			return true
		}
	}
	return false
}

type Permission struct{ Scope, Reason string }

type Report struct {
	Scopes, Expiration, Repository string
	List, Read, Write, Create      Permission
}

func tokenExpiration(value, layout string, now time.Time) string {
	expires, err := time.Parse(layout, value)
	if err != nil {
		return "unavailable"
	}
	date := expires.Format(time.DateOnly)
	if !expires.After(now) {
		return date + " (expired)"
	}
	today := now.UTC().Truncate(24 * time.Hour)
	days := int(expires.Sub(today) / (24 * time.Hour))
	if days == 1 {
		return date + " (1 day remaining)"
	}
	return fmt.Sprintf("%s (%d days remaining)", date, days)
}
