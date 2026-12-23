package security_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kumabrainz/internal/core/security"
)

func TestLoadToken(t *testing.T) {
	tests := []struct {
		name          string
		contents      string
		errorContains string
		want          string
	}{
		{
			name:     "valid token with newline",
			contents: "secret-token\n",
			want:     "secret-token",
		},
		{
			name:     "valid token with surrounding whitespace",
			contents: "  secret-token  \n",
			want:     "secret-token",
		},
		{
			name:          "empty file",
			contents:      "",
			errorContains: "empty",
		},
		{
			name:          "whitespace only",
			contents:      " \n\t\n",
			errorContains: "empty",
		},
		{
			name:          "multiple lines",
			contents:      "first-line\nsecond-line\n",
			errorContains: "single line",
		},
		{
			name:          "oversized file",
			contents:      strings.Repeat("a", 70*1024),
			errorContains: "exceeds",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "token")
			if err := os.WriteFile(path, []byte(test.contents), 0o600); err != nil {
				t.Fatalf("write token file: %v", err)
			}

			token, err := security.LoadToken(path)
			if test.errorContains != "" {
				if err == nil {
					t.Fatalf("LoadToken: got nil, want error containing %q", test.errorContains)
				}
				if !strings.Contains(err.Error(), test.errorContains) {
					t.Fatalf("LoadToken: got %q, want error containing %q", err.Error(), test.errorContains)
				}
				return
			}

			if err != nil {
				t.Fatalf("LoadToken: %v", err)
			}
			if token != test.want {
				t.Fatalf("token: got %q, want %q", token, test.want)
			}
		})
	}
}

func TestLoadToken_MissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing-token")

	_, err := security.LoadToken(path)
	if err == nil {
		t.Fatalf("LoadToken: got nil, want error")
	}
	if !strings.Contains(err.Error(), "open token file") {
		t.Fatalf("LoadToken: got %q, want open error", err.Error())
	}
}

func TestRequireToken(t *testing.T) {
	tests := []struct {
		name       string
		header     string
		wantStatus int
	}{
		{
			name:       "missing header",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "wrong token",
			header:     "wrong-token",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "correct token",
			header:     "secret-token",
			wantStatus: http.StatusOK,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			next := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				writer.WriteHeader(http.StatusOK)
			})
			handler := security.RequireToken("secret-token")(next)

			request := httptest.NewRequest(http.MethodGet, "/ws/2/recording/", nil)
			if test.header != "" {
				request.Header.Set("owo", test.header)
			}
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status: got %d, want %d", response.Code, test.wantStatus)
			}
		})
	}
}
