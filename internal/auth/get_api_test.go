package auth

import (
	"reflect"
	"testing"
	"net/http"
)

func TestGetAPIKey(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "ApiKey abc123")
	
	got, err := GetAPIKey(headers)
	want := "abc123"

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual( got, want) {
		t.Fatalf("expected: %q, got: %q", want, got)
	}
	
}
