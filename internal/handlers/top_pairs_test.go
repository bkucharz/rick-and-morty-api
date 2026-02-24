package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bkucharz/rick-and-morty-api/internal/rickmorty"
	"github.com/bkucharz/rick-and-morty-api/internal/service"
)

func TestTopPairsHandler_BadMin(t *testing.T) {
	h := NewTopPairsHandler(service.NewTopPairsService(&mockHandlerClient{}))
	req := httptest.NewRequest(http.MethodGet, "/top-pairs?min=abc", nil)
	res := httptest.NewRecorder()

	h.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", res.Code)
	}
}

func TestTopPairsHandler_MinGreaterThanMax(t *testing.T) {
	h := NewTopPairsHandler(service.NewTopPairsService(&mockHandlerClient{}))
	req := httptest.NewRequest(http.MethodGet, "/top-pairs?min=10&max=2", nil)
	res := httptest.NewRecorder()

	h.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", res.Code)
	}
}

func TestTopPairsHandler_MapsUpstreamErrorTo502(t *testing.T) {
	client := &mockHandlerClient{
		searchEpisodesFn: func(ctx context.Context, term string) ([]rickmorty.Episode, error) {
			return nil, fmt.Errorf("fetch episodes: %w", rickmorty.ErrUpstream)
		},
	}

	h := NewTopPairsHandler(service.NewTopPairsService(client))
	req := httptest.NewRequest(http.MethodGet, "/top-pairs", nil)
	res := httptest.NewRecorder()

	h.ServeHTTP(res, req)

	if res.Code != http.StatusBadGateway {
		t.Fatalf("expected status 502, got %d", res.Code)
	}
}

func TestTopPairsHandler_DefaultLimit20(t *testing.T) {
	client := &mockHandlerClient{
		searchEpisodesFn: func(ctx context.Context, term string) ([]rickmorty.Episode, error) {
			return generateEpisodeWith21Pairs(), nil
		},
		getCharactersFn: func(ctx context.Context, ids []string) ([]rickmorty.Character, error) {
			return []rickmorty.Character{
				{Name: "A", URL: "https://rickandmortyapi.com/api/character/1"},
				{Name: "B", URL: "https://rickandmortyapi.com/api/character/2"},
				{Name: "C", URL: "https://rickandmortyapi.com/api/character/3"},
				{Name: "D", URL: "https://rickandmortyapi.com/api/character/4"},
				{Name: "E", URL: "https://rickandmortyapi.com/api/character/5"},
				{Name: "F", URL: "https://rickandmortyapi.com/api/character/6"},
				{Name: "G", URL: "https://rickandmortyapi.com/api/character/7"},
			}, nil
		},
	}
	h := NewTopPairsHandler(service.NewTopPairsService(client))
	req := httptest.NewRequest(http.MethodGet, "/top-pairs", nil)
	res := httptest.NewRecorder()

	h.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}

	var payload []map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response json: %v", err)
	}

	if len(payload) != 20 {
		t.Fatalf("expected default limit 20, got %d", len(payload))
	}
}
