package rickmorty

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultBaseURL = "https://rickandmortyapi.com/api"

var ErrUpstream = errors.New("upstream rickandmorty api error")

type Client interface {
	SearchCharacters(ctx context.Context, term string) ([]Character, error)
	SearchLocations(ctx context.Context, term string) ([]Location, error)
	SearchEpisodes(ctx context.Context, term string) ([]Episode, error)
	GetCharacters(ctx context.Context, ids []string) ([]Character, error)
}

type HTTPClient struct {
	baseURL *url.URL
	client  *http.Client
}

func NewHTTPClient(rawBaseURL string, httpClient *http.Client) (*HTTPClient, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}

	if rawBaseURL == "" {
		rawBaseURL = defaultBaseURL
	}

	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		return nil, fmt.Errorf("parsing base url: %w", err)
	}

	return &HTTPClient{
		baseURL: baseURL,
		client:  httpClient,
	}, nil
}

func (client *HTTPClient) SearchCharacters(ctx context.Context, term string) ([]Character, error) {
	requestURL := client.baseURL.JoinPath("character")
	q := url.Values{}
	q.Set("name", term)
	requestURL.RawQuery = q.Encode()
	return fetchAllPages[Character](ctx, client, requestURL)
}

func (client *HTTPClient) GetCharacters(ctx context.Context, ids []string) ([]Character, error) {
	requestURL := client.baseURL.JoinPath("character")
	if len(ids) > 0 {
		requestURL = requestURL.JoinPath(fmt.Sprintf("[%s]", strings.Join(ids, ",")))
		return fetchByIds[Character](ctx, client, requestURL)
	}
	return fetchAllPages[Character](ctx, client, requestURL)
}

func (client *HTTPClient) SearchLocations(ctx context.Context, term string) ([]Location, error) {
	requestURL := client.baseURL.JoinPath("location")
	q := url.Values{}
	q.Set("name", term)
	requestURL.RawQuery = q.Encode()
	return fetchAllPages[Location](ctx, client, requestURL)
}

func (client *HTTPClient) SearchEpisodes(ctx context.Context, term string) ([]Episode, error) {
	requestURL := client.baseURL.JoinPath("episode")
	q := url.Values{}
	q.Set("name", term)
	requestURL.RawQuery = q.Encode()
	return fetchAllPages[Episode](ctx, client, requestURL)
}

func (c *HTTPClient) doRequest(ctx context.Context, requestURL *url.URL) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return nil, 0, fmt.Errorf("build request: %w", err)
	}

	res, err := c.client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("call rickandmorty api: %w", err)
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("read rickandmorty response: %w", err)
	}

	return resBody, res.StatusCode, nil
}

func fetchPage[T any](ctx context.Context, client *HTTPClient, requestURL *url.URL) (paginatedResponse[T], error) {
	responseBody, statusCode, err := client.doRequest(ctx, requestURL)
	if err != nil {
		return paginatedResponse[T]{}, fmt.Errorf("fetch page: %w", err)
	}

	if statusCode != http.StatusOK {
		if statusCode == http.StatusNotFound {
			return paginatedResponse[T]{
				Results: []T{},
			}, nil
		}

		return paginatedResponse[T]{}, fmt.Errorf("%w: status %d for %s", ErrUpstream, statusCode, requestURL.String())
	}

	data := paginatedResponse[T]{}
	err = json.Unmarshal(responseBody, &data)
	if err != nil {
		return paginatedResponse[T]{}, fmt.Errorf("decode paginated response for %s: %w", requestURL.String(), err)
	}

	return data, nil
}

func fetchAllPages[T any](ctx context.Context, client *HTTPClient, requestURL *url.URL) ([]T, error) {
	results := make([]T, 0)
	nextURL := requestURL

	for {
		pageResponse, err := fetchPage[T](ctx, client, nextURL)
		if err != nil {
			return nil, err
		}

		results = append(results, pageResponse.Results...)

		if pageResponse.Info.Next == "" {
			break
		}

		nextURL, err = url.Parse(pageResponse.Info.Next)
		if err != nil {
			return nil, fmt.Errorf("parse next page url: %s: %w", pageResponse.Info.Next, err)
		}
	}
	return results, nil
}

func fetchByIds[T any](ctx context.Context, client *HTTPClient, requestURL *url.URL) ([]T, error) {
	responseBody, statusCode, err := client.doRequest(ctx, requestURL)
	if err != nil {
		return []T{}, fmt.Errorf("fetch page: %w", err)
	}

	if statusCode != http.StatusOK {
		if statusCode == http.StatusNotFound {
			return []T{}, nil
		}

		return []T{}, fmt.Errorf("%w: status %d for %s", ErrUpstream, statusCode, requestURL.String())
	}

	data := []T{}
	err = json.Unmarshal(responseBody, &data)
	if err != nil {
		return []T{}, fmt.Errorf("decode paginated response for %s: %w", requestURL.String(), err)
	}

	return data, nil
}
