package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/bkucharz/rick-and-morty-api/internal/rickmorty"
	"github.com/bkucharz/rick-and-morty-api/internal/service"
)

type searchHandler struct {
	searchService *service.SearchService
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewSearchHandler(searchService *service.SearchService) http.HandlerFunc {
	handler := &searchHandler{
		searchService: searchService,
	}

	return handler.handle
}

func (handler *searchHandler) handle(w http.ResponseWriter, r *http.Request) {
	term := strings.TrimSpace(r.URL.Query().Get("term"))
	if term == "" {
		writeJSONError(w, http.StatusBadRequest, "query parameter 'term' is required")
		return
	}

	limit, err := parseLimitQuery(r)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	results, err := handler.searchService.Search(r.Context(), term, limit)
	if err != nil {
		log.Printf("search request failed: term=%q limit=%d err=%v", term, limit, err)

		if errors.Is(err, rickmorty.ErrUpstream) {
			writeJSONError(w, http.StatusBadGateway, "upstream API error")
			return
		}

		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(results); err != nil {
		log.Printf("encoding search results to json: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}
}

func parseLimitQuery(r *http.Request) (int, error) {
	rawLimit := strings.TrimSpace(r.URL.Query().Get("limit"))
	if rawLimit == "" {
		return 0, nil
	}

	limit, err := strconv.Atoi(rawLimit)
	if err != nil {
		return 0, errors.New("query parameter 'limit' must be an integer")
	}

	if limit <= 0 {
		return 0, errors.New("query parameter 'limit' must be greater than 0")
	}

	return limit, nil
}

func writeJSONError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(errorResponse{Error: message})
}
