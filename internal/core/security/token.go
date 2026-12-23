package security

import (
	"crypto/subtle"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

const (
	maxTokenFileBytes = 64 * 1024
	unauthorizedBody  = `{"error":"unauthorized"}`
	tokenHeaderName   = "owo"
)

// LoadToken reads a single-line token from the given file and trims surrounding whitespace.
// TODO: yeah, yeah. Whatever. Make me do this better, I dare you.
func LoadToken(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("[security:LoadToken] open token file: %w", err)
	}
	defer file.Close()

	contents, err := io.ReadAll(io.LimitReader(file, maxTokenFileBytes+1))
	if err != nil {
		return "", fmt.Errorf("[security:LoadToken] read token file: %w", err)
	}
	if len(contents) > maxTokenFileBytes {
		return "", fmt.Errorf("[security:LoadToken] token file exceeds %d bytes", maxTokenFileBytes)
	}

	token := strings.TrimSpace(string(contents))
	if token == "" {
		return "", fmt.Errorf("[security:LoadToken] token file is empty")
	}
	if strings.ContainsAny(token, "\r\n") {
		return "", fmt.Errorf("[security:LoadToken] token file must contain a single line")
	}

	return token, nil
}

// RequireToken rejects requests whose owo header does not match the expected token.
func RequireToken(expectedToken string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			providedToken := request.Header.Get(tokenHeaderName)
			if subtle.ConstantTimeCompare([]byte(providedToken), []byte(expectedToken)) != 1 {
				writer.Header().Set("Content-Type", "application/json")
				writer.WriteHeader(http.StatusUnauthorized)
				_, _ = writer.Write([]byte(unauthorizedBody))

				return
			}

			next.ServeHTTP(writer, request)
		})
	}
}
