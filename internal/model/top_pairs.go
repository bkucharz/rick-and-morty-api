package model

type TopPairsResult struct {
	Character1 Character `json:"character1"`
	Character2 Character `json:"character2"`
	Episodes   int       `json:"episodes"`
}

type Character struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func NewTopPairsResult(character1 Character, character2 Character, episodes int) TopPairsResult {
	return TopPairsResult{
		Character1: Character{
			Name: character1.Name,
			URL:  character1.URL,
		},
		Character2: Character{
			Name: character2.Name,
			URL:  character2.URL,
		},
		Episodes: episodes,
	}
}
