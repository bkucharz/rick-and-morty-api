package rickmorty

type Character struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	URL      string   `json:"url"`
	Episodes []string `json:"episode"`
}

type Location struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Episode struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	URL        string   `json:"url"`
	Characters []string `json:"characters"`
}

type paginatedResponse[T any] struct {
	Info struct {
		Next string `json:"next"`
	} `json:"info"`
	Results []T `json:"results"`
}
