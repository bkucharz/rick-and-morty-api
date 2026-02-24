package handlers

import (
	"context"

	"github.com/bkucharz/rick-and-morty-api/internal/rickmorty"
)

type mockHandlerClient struct {
	searchEpisodesFn   func(context.Context, string) ([]rickmorty.Episode, error)
	searchLocationsFn  func(context.Context, string) ([]rickmorty.Location, error)
	searchCharactersFn func(context.Context, string) ([]rickmorty.Character, error)
	getCharactersFn    func(context.Context, []string) ([]rickmorty.Character, error)
}

func (m *mockHandlerClient) SearchCharacters(ctx context.Context, term string) ([]rickmorty.Character, error) {
	if m.searchCharactersFn == nil {
		return nil, nil
	}
	return m.searchCharactersFn(ctx, term)
}

func (m *mockHandlerClient) SearchLocations(ctx context.Context, term string) ([]rickmorty.Location, error) {
	if m.searchLocationsFn == nil {
		return nil, nil
	}
	return m.searchLocationsFn(ctx, term)
}

func (m *mockHandlerClient) SearchEpisodes(ctx context.Context, term string) ([]rickmorty.Episode, error) {
	if m.searchEpisodesFn == nil {
		return nil, nil
	}
	return m.searchEpisodesFn(ctx, term)
}

func (m *mockHandlerClient) GetCharacters(ctx context.Context, ids []string) ([]rickmorty.Character, error) {
	if m.getCharactersFn == nil {
		return nil, nil
	}
	return m.getCharactersFn(ctx, ids)
}

func generateEpisodeWith21Pairs() []rickmorty.Episode {
	return []rickmorty.Episode{
		{Characters: []string{
			"https://rickandmortyapi.com/api/character/1",
			"https://rickandmortyapi.com/api/character/2",
			"https://rickandmortyapi.com/api/character/3",
			"https://rickandmortyapi.com/api/character/4",
			"https://rickandmortyapi.com/api/character/5",
			"https://rickandmortyapi.com/api/character/6",
			"https://rickandmortyapi.com/api/character/7",
		}},
	}
}
