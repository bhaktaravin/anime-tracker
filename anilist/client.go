package anilist

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

const (
	apiURL     = "https://graphql.anilist.co"
	maxRetries = 3
)

const mediaFields = `
	id
	idMal
	title { romaji english native }
	format
	episodes
	status
	averageScore
	description(asHtml: false)
	seasonYear
	siteUrl
	genres
`

const searchQuery = `
query ($search: String, $perPage: Int) {
	Page(perPage: $perPage) {
		media(search: $search, type: ANIME) {` + mediaFields + `}
	}
}
`

const topQuery = `
query ($perPage: Int) {
	Page(perPage: $perPage) {
		media(type: ANIME, sort: SCORE_DESC) {` + mediaFields + `}
	}
}
`

const getByIDQuery = `
query ($malId: Int) {
	Media(idMal: $malId, type: ANIME) {` + mediaFields + `}
}
`

const trendingQuery = `
query ($perPage: Int) {
	Page(perPage: $perPage) {
		media(type: ANIME, sort: TRENDING_DESC) {` + mediaFields + `}
	}
}
`

const seasonQuery = `
query ($season: MediaSeason, $seasonYear: Int, $perPage: Int) {
	Page(perPage: $perPage) {
		media(type: ANIME, season: $season, seasonYear: $seasonYear, sort: POPULARITY_DESC) {` + mediaFields + `}
	}
}
`

// Client handles communication with the AniList GraphQL API.
type Client struct {
	httpClient *http.Client
}

// NewClient creates a new AniList API client.
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// doWithRetry performs the GraphQL request with retries on 5xx and 429 errors.
func (c *Client) doWithRetry(body []byte) (*http.Response, error) {
	var resp *http.Response
	var err error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(attempt) * time.Second
			time.Sleep(backoff)
		}

		resp, err = c.httpClient.Post(apiURL, "application/json", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			resp.Body.Close()
			continue
		}

		return resp, nil
	}

	return resp, err
}

// SearchAnime searches for anime by query string.
func (c *Client) SearchAnime(query string) (*SearchResponse, error) {
	gql := graphQLRequest{
		Query: searchQuery,
		Variables: map[string]interface{}{
			"search":  query,
			"perPage": 10,
		},
	}

	body, _ := json.Marshal(gql)
	resp, err := c.doWithRetry(body)
	if err != nil {
		return nil, fmt.Errorf("failed to search anime: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("AniList API returned status %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var parsed pageResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(parsed.Errors) > 0 {
		return nil, fmt.Errorf("AniList error: %s", parsed.Errors[0].Message)
	}

	result := &SearchResponse{}
	for _, m := range parsed.Data.Page.Media {
		a := m.toAnime()
		a.Synopsis = stripHTMLTags(a.Synopsis)
		result.Data = append(result.Data, a)
	}
	return result, nil
}

// GetAnimeByID fetches a single anime by its MAL ID.
func (c *Client) GetAnimeByID(id int) (*Anime, error) {
	gql := graphQLRequest{
		Query: getByIDQuery,
		Variables: map[string]interface{}{
			"malId": id,
		},
	}

	body, _ := json.Marshal(gql)
	resp, err := c.doWithRetry(body)
	if err != nil {
		return nil, fmt.Errorf("failed to get anime: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("AniList API returned status %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var parsed singleResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(parsed.Errors) > 0 {
		return nil, fmt.Errorf("AniList error: %s", parsed.Errors[0].Message)
	}

	anime := parsed.Data.Media.toAnime()
	anime.Synopsis = stripHTMLTags(anime.Synopsis)
	return &anime, nil
}

// GetTopAnime returns the current top-rated anime.
func (c *Client) GetTopAnime(limit int) (*SearchResponse, error) {
	gql := graphQLRequest{
		Query: topQuery,
		Variables: map[string]interface{}{
			"perPage": limit,
		},
	}

	body, _ := json.Marshal(gql)
	resp, err := c.doWithRetry(body)
	if err != nil {
		return nil, fmt.Errorf("failed to get top anime: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("AniList API returned status %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var parsed pageResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(parsed.Errors) > 0 {
		return nil, fmt.Errorf("AniList error: %s", parsed.Errors[0].Message)
	}

	result := &SearchResponse{}
	for _, m := range parsed.Data.Page.Media {
		a := m.toAnime()
		a.Synopsis = stripHTMLTags(a.Synopsis)
		result.Data = append(result.Data, a)
	}
	return result, nil
}

// GetTrendingAnime returns currently trending anime.
func (c *Client) GetTrendingAnime(limit int) (*SearchResponse, error) {
	gql := graphQLRequest{
		Query: trendingQuery,
		Variables: map[string]interface{}{
			"perPage": limit,
		},
	}

	body, _ := json.Marshal(gql)
	resp, err := c.doWithRetry(body)
	if err != nil {
		return nil, fmt.Errorf("failed to get trending anime: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("AniList API returned status %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var parsed pageResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(parsed.Errors) > 0 {
		return nil, fmt.Errorf("AniList error: %s", parsed.Errors[0].Message)
	}

	result := &SearchResponse{}
	for _, m := range parsed.Data.Page.Media {
		a := m.toAnime()
		a.Synopsis = stripHTMLTags(a.Synopsis)
		result.Data = append(result.Data, a)
	}
	return result, nil
}

// GetSeasonalAnime returns anime for a given season and year.
// season must be one of: WINTER, SPRING, SUMMER, FALL
func (c *Client) GetSeasonalAnime(season string, year, limit int) (*SearchResponse, error) {
	gql := graphQLRequest{
		Query: seasonQuery,
		Variables: map[string]interface{}{
			"season":     season,
			"seasonYear": year,
			"perPage":    limit,
		},
	}

	body, _ := json.Marshal(gql)
	resp, err := c.doWithRetry(body)
	if err != nil {
		return nil, fmt.Errorf("failed to get seasonal anime: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("AniList API returned status %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var parsed pageResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(parsed.Errors) > 0 {
		return nil, fmt.Errorf("AniList error: %s", parsed.Errors[0].Message)
	}

	result := &SearchResponse{}
	for _, m := range parsed.Data.Page.Media {
		a := m.toAnime()
		a.Synopsis = stripHTMLTags(a.Synopsis)
		result.Data = append(result.Data, a)
	}
	return result, nil
}

var htmlTagRe = regexp.MustCompile(`<[^>]*>`)

// stripHTMLTags removes HTML tags from AniList descriptions.
func stripHTMLTags(s string) string {
	return htmlTagRe.ReplaceAllString(s, "")
}
