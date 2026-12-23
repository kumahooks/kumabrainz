// Package musicbrainz implements the MusicBrainz /ws/2 API handler.
package musicbrainz

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	musicbrainzservice "kumabrainz/internal/app/services/musicbrainz"
)

type Handler struct {
	service *musicbrainzservice.Service
}

// NewHandler returns a Handler backed by the given service.
func NewHandler(service *musicbrainzservice.Service) *Handler {
	return &Handler{service: service}
}

// Routes registers the MusicBrainz API routes on the given router.
func Routes(handler *Handler) func(chi.Router) {
	return func(router chi.Router) {
		router.Get("/ws/2/recording/", handler.SearchRecordings)
		router.Get("/ws/2/recording/{musicbrainzID}", handler.Recording)
		router.Get("/ws/2/release/{musicbrainzID}", handler.Release)
	}
}

func (handler *Handler) SearchRecordings(writer http.ResponseWriter, request *http.Request) {
	limit, err := parseLimit(request.URL.Query().Get("limit"))
	if err != nil {
		writeJSONError(writer, http.StatusBadRequest, "invalid limit")
		return
	}

	result, err := handler.service.SearchRecordings(
		request.Context(),
		request.URL.Query().Get("query"),
		limit,
	)
	if errors.Is(err, musicbrainzservice.ErrInvalidQuery) {
		writeJSONError(writer, http.StatusBadRequest, "invalid query")
		return
	}
	if err != nil {
		slog.ErrorContext(
			request.Context(),
			"search recordings",
			slog.String("caller", "musicbrainz:SearchRecordings"),
			slog.Any("err", err),
		)

		writeJSONError(writer, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(writer, http.StatusOK, result)
}

func (handler *Handler) Recording(writer http.ResponseWriter, request *http.Request) {
	musicbrainzID := chi.URLParam(request, "musicbrainzID")

	recording, err := handler.service.GetRecording(request.Context(), musicbrainzID)
	if errors.Is(err, musicbrainzservice.ErrRecordingNotFound) {
		writeJSONError(writer, http.StatusNotFound, "recording not found")
		return
	}
	if err != nil {
		slog.ErrorContext(
			request.Context(),
			"get recording",
			slog.String("caller", "musicbrainz:Recording"),
			slog.Any("err", err),
		)

		writeJSONError(writer, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(writer, http.StatusOK, recording)
}

func (handler *Handler) Release(writer http.ResponseWriter, request *http.Request) {
	musicbrainzID := chi.URLParam(request, "musicbrainzID")

	release, err := handler.service.GetRelease(request.Context(), musicbrainzID)
	if errors.Is(err, musicbrainzservice.ErrReleaseNotFound) {
		writeJSONError(writer, http.StatusNotFound, "release not found")
		return
	}
	if err != nil {
		slog.ErrorContext(
			request.Context(),
			"get release",
			slog.String("caller", "musicbrainz:Release"),
			slog.Any("err", err),
		)

		writeJSONError(writer, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(writer, http.StatusOK, release)
}

type errorResponse struct {
	Error string `json:"error"`
}

func parseLimit(rawLimit string) (int, error) {
	if rawLimit == "" {
		return musicbrainzservice.DefaultSearchLimit, nil
	}

	limit, err := strconv.Atoi(rawLimit)
	if err != nil || limit < 1 {
		return 0, fmt.Errorf("[musicbrainz:parseLimit] invalid limit %q", rawLimit)
	}
	if limit > musicbrainzservice.MaximumSearchLimit {
		limit = musicbrainzservice.MaximumSearchLimit
	}

	return limit, nil
}

func writeJSON(writer http.ResponseWriter, status int, payload any) {
	responseBody, err := json.Marshal(payload)
	if err != nil {
		http.Error(writer, "internal server error", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_, _ = writer.Write(responseBody)
}

func writeJSONError(writer http.ResponseWriter, status int, message string) {
	writeJSON(writer, status, errorResponse{Error: message})
}
