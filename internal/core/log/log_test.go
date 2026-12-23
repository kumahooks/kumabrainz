package log_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	logx "kumabrainz/internal/core/log"
)

func TestRequestIDMiddleware(t *testing.T) {
	tests := []struct {
		name              string
		inboundID         string
		expectedPreserved bool
	}{
		{name: "valid inbound id", inboundID: "client-request_42.abc", expectedPreserved: true},
		{name: "max length inbound id", inboundID: strings.Repeat("a", 64), expectedPreserved: true},
		{name: "empty inbound id", inboundID: ""},
		{name: "space rejected", inboundID: "bad id"},
		{name: "newline rejected", inboundID: "bad\nid"},
		{name: "control character rejected", inboundID: "bad\x1bid"},
		{name: "oversize inbound id", inboundID: strings.Repeat("a", 65)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var contextID string
			var contextFound bool

			handler := logx.RequestIDMiddleware(http.HandlerFunc(func(
				writer http.ResponseWriter,
				request *http.Request,
			) {
				contextID, contextFound = logx.RequestIDFromContext(request.Context())
			}))

			request := httptest.NewRequest(http.MethodGet, "/", nil)
			if test.inboundID != "" {
				request.Header.Set("X-Request-Id", test.inboundID)
			}
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, request)

			if !contextFound {
				t.Fatal("request ID missing from context")
			}
			if recorder.Header().Get("X-Request-Id") != contextID {
				t.Fatalf(
					"response request ID: got %q, want %q",
					recorder.Header().Get("X-Request-Id"),
					contextID,
				)
			}

			if test.expectedPreserved {
				if contextID != test.inboundID {
					t.Fatalf("request ID: got %q, want %q", contextID, test.inboundID)
				}
				return
			}

			if contextID == test.inboundID {
				t.Fatalf("request ID: got preserved inbound %q, want generated", contextID)
			}
			if len(contextID) != 32 {
				t.Fatalf("generated request ID length: got %d, want 32", len(contextID))
			}
			for index := 0; index < len(contextID); index++ {
				character := contextID[index]
				if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
					t.Fatalf("generated request ID %q contains invalid character %q", contextID, character)
				}
			}
		})
	}
}
