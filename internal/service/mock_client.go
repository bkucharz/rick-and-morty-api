package service

import (
	"context"

	"github.com/bkucharz/rick-and-morty-api/internal/rickmorty"
)

type mockClient struct {
	searchCharactersFn func(ctx context.Context, term string) ([]rickmorty.Character, error)
	searchLocationsFn  func(ctx context.Context, term string) ([]rickmorty.Location, error)
	searchEpisodesFn   func(ctx context.Context, term string) ([]rickmorty.Episode, error)
	getCharactersFn    func(ctx context.Context, ids []string) ([]rickmorty.Character, error)
}

func (m *mockClient) SearchCharacters(ctx context.Context, term string) ([]rickmorty.Character, error) {
	if m.searchCharactersFn == nil {
		return nil, nil
	}
	return m.searchCharactersFn(ctx, term)
}

func (m *mockClient) SearchLocations(ctx context.Context, term string) ([]rickmorty.Location, error) {
	if m.searchLocationsFn == nil {
		return nil, nil
	}
	return m.searchLocationsFn(ctx, term)
}

func (m *mockClient) SearchEpisodes(ctx context.Context, term string) ([]rickmorty.Episode, error) {
	if m.searchEpisodesFn == nil {
		return nil, nil
	}
	return m.searchEpisodesFn(ctx, term)
}

func (m *mockClient) GetCharacters(ctx context.Context, ids []string) ([]rickmorty.Character, error) {
	if m.getCharactersFn == nil {
		return nil, nil
	}
	return m.getCharactersFn(ctx, ids)
}
