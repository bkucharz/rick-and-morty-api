package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bkucharz/rick-and-morty-api/internal/model"
	"github.com/bkucharz/rick-and-morty-api/internal/rickmorty"
	"github.com/bkucharz/rick-and-morty-api/internal/service"
)

func TestSearchHandler_NoTerm(t *testing.T) {
	h := NewSearchHandler(service.NewSearchService(&mockHandlerClient{}))
	req := httptest.NewRequest(http.MethodGet, "/search", nil)
	res := httptest.NewRecorder()

	h.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", res.Code)
	}
}

func TestSearchHandler_BadLimit(t *testing.T) {
	h := NewSearchHandler(service.NewSearchService(&mockHandlerClient{}))
	req := httptest.NewRequest(http.MethodGet, "/search?term=rick&limit=abc", nil)
	res := httptest.NewRecorder()

	h.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", res.Code)
	}
}

func TestSearchHandler_Success(t *testing.T) {
	characters := []rickmorty.Character{
		{Name: "Rick", URL: "https://rickandmortyapi.com/api/character/1"},
	}
	locations := []rickmorty.Location{
		{Name: "Citadel of Ricks", URL: "https://rickandmortyapi.com/api/location/2"},
	}
	episodes := []rickmorty.Episode{
		{Name: "Evil Rick", URL: "https://rickandmortyapi.com/api/episode/1"},
	}

	client := &mockHandlerClient{
		searchCharactersFn: func(ctx context.Context, term string) ([]rickmorty.Character, error) {
			return characters, nil
		},
		searchLocationsFn: func(ctx context.Context, term string) ([]rickmorty.Location, error) {
			return locations, nil
		},
		searchEpisodesFn: func(ctx context.Context, term string) ([]rickmorty.Episode, error) {
			return episodes, nil
		},
	}

	h := NewSearchHandler(service.NewSearchService(client))
	req := httptest.NewRequest(http.MethodGet, "/search?term=rick", nil)
	res := httptest.NewRecorder()

	h.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}

	var got []model.SearchResult
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(got) != 3 {
		t.Fatalf("expected 3 results, got %d", len(got))
	}
}

func TestSearchHandler_AppliesLimit(t *testing.T) {
	characters := []rickmorty.Character{
		{Name: "Rick", URL: "https://rickandmortyapi.com/api/character/1"},
	}
	locations := []rickmorty.Location{
		{Name: "Citadel of Ricks", URL: "https://rickandmortyapi.com/api/location/2"},
	}
	episodes := []rickmorty.Episode{
		{Name: "Evil Rick", URL: "https://rickandmortyapi.com/api/episode/1"},
	}

	client := &mockHandlerClient{
		searchCharactersFn: func(ctx context.Context, term string) ([]rickmorty.Character, error) {
			return characters, nil
		},
		searchLocationsFn: func(ctx context.Context, term string) ([]rickmorty.Location, error) {
			return locations, nil
		},
		searchEpisodesFn: func(ctx context.Context, term string) ([]rickmorty.Episode, error) {
			return episodes, nil
		},
	}

	h := NewSearchHandler(service.NewSearchService(client))
	req := httptest.NewRequest(http.MethodGet, "/search?term=rick&limit=2", nil)
	res := httptest.NewRecorder()

	h.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}

	var got []model.SearchResult
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 results, got %d", len(got))
	}
}

func assertJSONError(t *testing.T, res *httptest.ResponseRecorder, expectedMessage string) {
	t.Helper()

	var got struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if got.Error != expectedMessage {
		t.Fatalf("expected error message %q, got %q", expectedMessage, got.Error)
	}
}

func TestSerachHandler_MapsUpstreamErrorTo502(t *testing.T) {
	client := &mockHandlerClient{
		searchCharactersFn: func(ctx context.Context, term string) ([]rickmorty.Character, error) {
			return nil, fmt.Errorf("search characters: %w", rickmorty.ErrUpstream)
		},
	}

	h := NewSearchHandler(service.NewSearchService(client))
	req := httptest.NewRequest(http.MethodGet, "/search?term=rick", nil)
	res := httptest.NewRecorder()

	h.ServeHTTP(res, req)

	if res.Code != http.StatusBadGateway {
		t.Fatalf("expected status 502, got %d", res.Code)
	}

	assertJSONError(t, res, "upstream API error")
}
