package service

import (
	"context"
	"fmt"

	"github.com/bkucharz/rick-and-morty-api/internal/model"
	"github.com/bkucharz/rick-and-morty-api/internal/rickmorty"
)

type SearchService struct {
	client rickmorty.Client
}

func NewSearchService(client rickmorty.Client) *SearchService {
	return &SearchService{client: client}
}

func (s *SearchService) Search(ctx context.Context, term string, limit int) ([]model.SearchResult, error) {
	characters, err := s.client.SearchCharacters(ctx, term)
	if err != nil {
		return nil, fmt.Errorf("search characters: %w", err)
	}

	locations, err := s.client.SearchLocations(ctx, term)
	if err != nil {
		return nil, fmt.Errorf("search locations: %w", err)
	}

	episodes, err := s.client.SearchEpisodes(ctx, term)
	if err != nil {
		return nil, fmt.Errorf("search episodes: %w", err)
	}

	results := make([]model.SearchResult, 0, len(characters)+len(locations)+len(episodes))
	for _, character := range characters {
		results = append(results, model.SearchResult{
			Name: character.Name,
			Type: "character",
			URL:  character.URL,
		})
	}

	for _, location := range locations {
		results = append(results, model.SearchResult{
			Name: location.Name,
			Type: "location",
			URL:  location.URL,
		})
	}

	for _, episode := range episodes {
		results = append(results, model.SearchResult{
			Name: episode.Name,
			Type: "episode",
			URL:  episode.URL,
		})
	}

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}
