package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/edwildson/go-movies-microservice/services/gateway/internal/application"
	"github.com/edwildson/go-movies-microservice/services/gateway/internal/domain"
)

type Handler struct {
	service *application.MovieService
}

func NewHandler(service *application.MovieService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /movies", h.listMovies)
	mux.HandleFunc("GET /movies/{id}", h.getMovie)
	mux.HandleFunc("POST /movies", h.createMovie)
	mux.HandleFunc("DELETE /movies/{id}", h.deleteMovie)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	h.registerDocs(mux)
	return mux
}

func (h *Handler) listMovies(w http.ResponseWriter, r *http.Request) {
	page, pageSize, err := parsePagination(r)
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	movies, err := h.service.ListMovies(r.Context(), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, movies)
}

func (h *Handler) getMovie(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, domain.ErrInvalidID)
		return
	}
	movie, err := h.service.GetMovie(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, movie)
}

type createMovieRequest struct {
	Title string `json:"title"`
	Year  string `json:"year"`
}

func (h *Handler) createMovie(w http.ResponseWriter, r *http.Request) {
	var req createMovieRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	accepted, err := h.service.CreateMovie(r.Context(), req.Title, req.Year)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, accepted)
}

func (h *Handler) deleteMovie(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, domain.ErrInvalidID)
		return
	}
	accepted, err := h.service.DeleteMovie(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, accepted)
}

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func parsePagination(r *http.Request) (int32, int32, error) {
	page, err := parseOptionalInt32(r.URL.Query().Get("page"))
	if err != nil {
		return 0, 0, err
	}
	pageSize, err := parseOptionalInt32(r.URL.Query().Get("page_size"))
	if err != nil {
		return 0, 0, err
	}
	return page, pageSize, nil
}

func parseOptionalInt32(raw string) (int32, error) {
	if raw == "" {
		return 0, nil
	}
	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || value < 0 {
		return 0, domain.ErrInvalidInput
	}
	return int32(value), nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrInvalidInput), errors.Is(err, domain.ErrInvalidID):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}
}
