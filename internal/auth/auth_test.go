package auth

import (
    "net/http"
    "testing"
)

func TestGetAPIKey(t *testing.T) {
    headers := make(http.Header)
    headers.Set("Authorization", "ApiKey abc123")

    got, err := GetAPIKey(headers)

    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }

    if got != "abc123" {
        t.Errorf("expected abc123, got %q", got)
    }
}