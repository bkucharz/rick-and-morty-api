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

type TopPairsHandler struct {
	topPairsService *service.TopPairsService
}

func NewTopPairsHandler(topPairsService *service.TopPairsService) http.HandlerFunc {
	handler := &TopPairsHandler{
		topPairsService: topPairsService,
	}

	return handler.handle
}

func (h *TopPairsHandler) handle(w http.ResponseWriter, r *http.Request) {
	minimum := 1
	minimumQuery := strings.TrimSpace(r.URL.Query().Get("min"))
	if minimumQuery != "" {
		var err error
		minimum, err = strconv.Atoi(minimumQuery)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "query parameter 'min' must be an integer")
			return
		}

		if minimum < 1 {
			writeJSONError(w, http.StatusBadRequest, "query parameter 'min' must be positive")
			return
		}

	}

	maxInt := int(^uint(0) >> 1)
	maximum := maxInt
	maximumQuery := strings.TrimSpace(r.URL.Query().Get("max"))
	if maximumQuery != "" {
		var err error
		maximum, err = strconv.Atoi(maximumQuery)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "query parameter 'max' must be an integer")
			return
		}
		if maximum < 1 {
			writeJSONError(w, http.StatusBadRequest, "query parameter 'max' must be positive")
			return
		}
	}

	if minimum > maximum {
		writeJSONError(w, http.StatusBadRequest, "query parameter 'min' must be less than or equal to 'max'")
		return
	}

	limit, err := parseLimitQuery(r)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if limit == 0 {
		limit = 20
	}

	topPairs, err := h.topPairsService.TopPairs(r.Context(), minimum, maximum, limit)
	if err != nil {
		log.Printf("top-pairs request failed: min=%d max=%d limit=%d err=%v", minimum, maximum, limit, err)

		if errors.Is(err, rickmorty.ErrUpstream) {
			writeJSONError(w, http.StatusBadGateway, "upstream API error")
			return
		}

		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(topPairs); err != nil {
		log.Printf("encoding top-pairs results to json: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}
}
