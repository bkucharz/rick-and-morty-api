package service

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"path"
	"slices"

	"github.com/bkucharz/rick-and-morty-api/internal/model"
	"github.com/bkucharz/rick-and-morty-api/internal/rickmorty"
)

type TopPairsService struct {
	client rickmorty.Client
}

func NewTopPairsService(client rickmorty.Client) *TopPairsService {
	return &TopPairsService{client: client}
}

type pair struct {
	c1 string
	c2 string
}

func (s *TopPairsService) TopPairs(ctx context.Context, minimum int, maximum int, limit int) ([]model.TopPairsResult, error) {
	allEpisodes, err := s.client.SearchEpisodes(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("get episodes: %w", err)
	}

	pairCount := make(map[pair]int)
	for _, episode := range allEpisodes {
		characters := episode.Characters
		slices.Sort(characters)
		for i, c1 := range characters {
			for _, c2 := range characters[i+1:] {
				newPair := pair{c1, c2}
				pairCount[newPair] += 1
			}
		}
	}

	filteredPairs := make([]model.TopPairsResult, 0)
	for p, count := range pairCount {
		if count >= minimum && count <= maximum {
			c1 := model.Character{URL: p.c1}
			c2 := model.Character{URL: p.c2}
			filteredPairs = append(filteredPairs, model.NewTopPairsResult(c1, c2, count))
		}
	}

	sortPairs(filteredPairs)

	filteredPairs = filteredPairs[:min(len(filteredPairs), limit)]
	if len(filteredPairs) == 0 {
		return filteredPairs, nil
	}

	ids := make(map[string]struct{}, len(filteredPairs))
	for _, p := range filteredPairs {
		id1 := path.Base(p.Character1.URL)
		ids[id1] = struct{}{}
		id2 := path.Base(p.Character2.URL)
		ids[id2] = struct{}{}
	}

	characters, err := s.client.GetCharacters(ctx, slices.Collect(maps.Keys(ids)))
	if err != nil {
		return nil, fmt.Errorf("get character: %w", err)
	}
	urlToName := make(map[string]string, len(characters))
	for _, c := range characters {
		urlToName[c.URL] = c.Name
	}

	for i, p := range filteredPairs {
		filteredPairs[i].Character1.Name = urlToName[p.Character1.URL]
		filteredPairs[i].Character2.Name = urlToName[p.Character2.URL]
	}
	return filteredPairs, nil
}

func sortPairs(pairs []model.TopPairsResult) {
	slices.SortStableFunc(pairs, func(a, b model.TopPairsResult) int {
		if cmp := -cmp.Compare(a.Episodes, b.Episodes); cmp != 0 {
			return cmp
		}
		if cmp := cmp.Compare(a.Character1.URL, b.Character1.URL); cmp != 0 {
			return cmp
		}
		return cmp.Compare(a.Character2.URL, b.Character2.URL)
	})
}
