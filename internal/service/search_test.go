package service

import (
	"context"
	"testing"

	"github.com/bkucharz/rick-and-morty-api/internal/rickmorty"
)

func TestSearch_Limit(t *testing.T) {
	characters := []rickmorty.Character{
		{Name: "Rick", URL: "https://rickandmortyapi.com/api/character/1"},
		{Name: "Morty", URL: "https://rickandmortyapi.com/api/character/2"},
	}

	client := &mockClient{
		searchCharactersFn: func(ctx context.Context, term string) ([]rickmorty.Character, error) {
			return characters, nil
		},
	}

	svc := NewSearchService(client)
	results, err := svc.Search(context.Background(), "rick", 1)
	if err != nil {
		t.Fatalf("Search() returned error: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
}

func TestSearch_Success(t *testing.T) {
	characters := []rickmorty.Character{
		{Name: "Rick", URL: "https://rickandmortyapi.com/api/character/1"},
	}
	locations := []rickmorty.Location{
		{Name: "Citadel of Ricks", URL: "https://rickandmortyapi.com/api/location/2"},
	}
	episodes := []rickmorty.Episode{
		{Name: "Evil Rick", URL: "https://rickandmortyapi.com/api/episode/1"},
	}

	client := &mockClient{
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

	svc := NewSearchService(client)
	results, err := svc.Search(context.Background(), "rick", 0)
	if err != nil {
		t.Fatalf("Search() returned error: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
}

func TestSearch_EmptyTerm(t *testing.T) {
	characters := []rickmorty.Character{{Name: "Rick", URL: "https://rickandmortyapi.com/api/character/1"}}
	client := &mockClient{
		searchCharactersFn: func(ctx context.Context, term string) ([]rickmorty.Character, error) {
			return characters, nil
		},
	}

	svc := NewSearchService(client)
	results, err := svc.Search(context.Background(), "", 0)
	if err != nil {
		t.Fatalf("Search() returned error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 results, got %d", len(results))
	}
}
