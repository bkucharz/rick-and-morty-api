package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/bkucharz/rick-and-morty-api/internal/rickmorty"
)

func TestTopPairs_CountsAndNames(t *testing.T) {
	episodes := []rickmorty.Episode{
		{Characters: []string{"https://rickandmortyapi.com/api/character/1", "https://rickandmortyapi.com/api/character/2", "https://rickandmortyapi.com/api/character/3"}},
		{Characters: []string{"https://rickandmortyapi.com/api/character/1", "https://rickandmortyapi.com/api/character/2"}},
		{Characters: []string{"https://rickandmortyapi.com/api/character/1", "https://rickandmortyapi.com/api/character/3"}},
	}

	client := &mockClient{
		searchEpisodesFn: func(ctx context.Context, term string) ([]rickmorty.Episode, error) {
			return episodes, nil
		},
		getCharactersFn: func(ctx context.Context, ids []string) ([]rickmorty.Character, error) {
			return []rickmorty.Character{
				{Name: "Rick", URL: "https://rickandmortyapi.com/api/character/1"},
				{Name: "Morty", URL: "https://rickandmortyapi.com/api/character/2"},
				{Name: "Summer", URL: "https://rickandmortyapi.com/api/character/3"},
			}, nil
		},
	}

	svc := NewTopPairsService(client)
	got, err := svc.TopPairs(context.Background(), 2, 2, 10)
	if err != nil {
		t.Fatalf("TopPairs() returned error: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 pairs, got %d", len(got))
	}

	seen := map[string]bool{}
	for _, pair := range got {
		if pair.Episodes != 2 {
			t.Fatalf("expected pair episodes=2, got %d", pair.Episodes)
		}
		if pair.Character1.Name == "" || pair.Character2.Name == "" {
			t.Fatalf("expected not empty names, got %+v", pair)
		}
		key := fmt.Sprintf("%s|%s", pair.Character1.URL, pair.Character2.URL)
		seen[key] = true
	}

	expectedA := "https://rickandmortyapi.com/api/character/1|https://rickandmortyapi.com/api/character/2"
	expectedB := "https://rickandmortyapi.com/api/character/1|https://rickandmortyapi.com/api/character/3"
	if !seen[expectedA] || !seen[expectedB] {
		t.Fatalf("expected top pairs %q and %q, got %+v", expectedA, expectedB, got)
	}
}

func TestTopPairs_AppliesLimit(t *testing.T) {
	client := &mockClient{
		searchEpisodesFn: func(ctx context.Context, term string) ([]rickmorty.Episode, error) {
			return []rickmorty.Episode{
				{Characters: []string{"https://rickandmortyapi.com/api/character/1", "https://rickandmortyapi.com/api/character/2", "https://rickandmortyapi.com/api/character/3"}},
				{Characters: []string{"https://rickandmortyapi.com/api/character/1", "https://rickandmortyapi.com/api/character/2"}},
				{Characters: []string{"https://rickandmortyapi.com/api/character/1", "https://rickandmortyapi.com/api/character/3"}},
			}, nil
		},
		getCharactersFn: func(ctx context.Context, ids []string) ([]rickmorty.Character, error) {
			return []rickmorty.Character{
				{Name: "Rick", URL: "https://rickandmortyapi.com/api/character/1"},
				{Name: "Morty", URL: "https://rickandmortyapi.com/api/character/2"},
				{Name: "Summer", URL: "https://rickandmortyapi.com/api/character/3"},
			}, nil
		},
	}

	svc := NewTopPairsService(client)
	got, err := svc.TopPairs(context.Background(), 1, 100, 1)
	if err != nil {
		t.Fatalf("TopPairs() returned error: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 pair, got %d", len(got))
	}
}

func TestTopPairs_SkipsCharacterFetchWhenNoPairs(t *testing.T) {
	getCharactersCalled := false
	client := &mockClient{
		searchEpisodesFn: func(ctx context.Context, term string) ([]rickmorty.Episode, error) {
			return []rickmorty.Episode{{Characters: []string{"https://rickandmortyapi.com/api/character/1"}}}, nil
		},
		getCharactersFn: func(ctx context.Context, ids []string) ([]rickmorty.Character, error) {
			getCharactersCalled = true
			return nil, nil
		},
	}

	svc := NewTopPairsService(client)
	got, err := svc.TopPairs(context.Background(), 1, 100, 20)
	if err != nil {
		t.Fatalf("TopPairs() returned error: %v", err)
	}

	if len(got) != 0 {
		t.Fatalf("expected empty result, got %d", len(got))
	}

	if getCharactersCalled {
		t.Fatalf("expected GetCharacters not to be called when there are no pairs")
	}
}

func TestTopPairs_SortedResult(t *testing.T) {
	client := &mockClient{
		searchEpisodesFn: func(ctx context.Context, term string) ([]rickmorty.Episode, error) {
			return []rickmorty.Episode{
				{Characters: []string{"https://rickandmortyapi.com/api/character/1", "https://rickandmortyapi.com/api/character/2"}},
				{Characters: []string{"https://rickandmortyapi.com/api/character/1", "https://rickandmortyapi.com/api/character/2"}},
				{Characters: []string{"https://rickandmortyapi.com/api/character/1", "https://rickandmortyapi.com/api/character/3"}},
			}, nil
		},
		getCharactersFn: func(ctx context.Context, ids []string) ([]rickmorty.Character, error) {
			return []rickmorty.Character{
				{Name: "Rick", URL: "https://rickandmortyapi.com/api/character/1"},
				{Name: "Morty", URL: "https://rickandmortyapi.com/api/character/2"},
				{Name: "Summer", URL: "https://rickandmortyapi.com/api/character/3"},
			}, nil
		},
	}

	svc := NewTopPairsService(client)
	got, err := svc.TopPairs(context.Background(), 1, 100, 20)
	if err != nil {
		t.Fatalf("TopPairs() returned error: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 pairs, got %d", len(got))
	}

	if got[0].Episodes != 2 || got[1].Episodes != 1 {
		t.Fatalf("expected pairs to be sorted by episodes desc, got %+v", got)
	}
}
