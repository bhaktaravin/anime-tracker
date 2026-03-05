package anilist

// Anime represents a single anime entry, matching the previous Jikan model
// so the rest of the app can use it without changes.
type Anime struct {
	MalID    int     `json:"mal_id"`
	URL      string  `json:"url"`
	Title    string  `json:"title"`
	TitleJap string  `json:"title_japanese"`
	Type     string  `json:"type"`
	Episodes int     `json:"episodes"`
	Status   string  `json:"status"`
	Score    float64 `json:"score"`
	Synopsis string  `json:"synopsis"`
	Year     int     `json:"year"`
	Genres   []Genre `json:"genres"`
}

// Genre represents an anime genre.
type Genre struct {
	Name string `json:"name"`
}

// SearchResponse wraps a list of anime results.
type SearchResponse struct {
	Data []Anime
}

// --- Internal GraphQL response models ---

type graphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

type pageResponse struct {
	Data struct {
		Page struct {
			Media []mediaEntry `json:"media"`
		} `json:"Page"`
	} `json:"data"`
	Errors []graphQLError `json:"errors,omitempty"`
}

type singleResponse struct {
	Data struct {
		Media mediaEntry `json:"Media"`
	} `json:"data"`
	Errors []graphQLError `json:"errors,omitempty"`
}

type graphQLError struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

type mediaEntry struct {
	ID           int        `json:"id"`
	IDMal        *int       `json:"idMal"`
	Title        mediaTitle `json:"title"`
	Format       string     `json:"format"`
	Episodes     *int       `json:"episodes"`
	Status       string     `json:"status"`
	AverageScore *int       `json:"averageScore"`
	Description  string     `json:"description"`
	SeasonYear   *int       `json:"seasonYear"`
	SiteURL      string     `json:"siteUrl"`
	Genres       []string   `json:"genres"`
}

type mediaTitle struct {
	Romaji  string `json:"romaji"`
	English string `json:"english"`
	Native  string `json:"native"`
}

// toAnime converts an AniList media entry to our public Anime model.
func (m *mediaEntry) toAnime() Anime {
	malID := m.ID
	if m.IDMal != nil {
		malID = *m.IDMal
	}

	title := m.Title.English
	if title == "" {
		title = m.Title.Romaji
	}

	episodes := 0
	if m.Episodes != nil {
		episodes = *m.Episodes
	}

	score := 0.0
	if m.AverageScore != nil {
		score = float64(*m.AverageScore) / 10.0 // AniList uses 0-100, convert to 0-10
	}

	year := 0
	if m.SeasonYear != nil {
		year = *m.SeasonYear
	}

	var genres []Genre
	for _, g := range m.Genres {
		genres = append(genres, Genre{Name: g})
	}

	// Map AniList status to human-readable form
	statusMap := map[string]string{
		"FINISHED":         "Finished Airing",
		"RELEASING":        "Currently Airing",
		"NOT_YET_RELEASED": "Not yet aired",
		"CANCELLED":        "Cancelled",
		"HIATUS":           "On Hiatus",
	}
	status := m.Status
	if mapped, ok := statusMap[status]; ok {
		status = mapped
	}

	// Map AniList format to short type label
	formatMap := map[string]string{
		"TV":       "TV",
		"TV_SHORT": "TV Short",
		"MOVIE":    "Movie",
		"SPECIAL":  "Special",
		"OVA":      "OVA",
		"ONA":      "ONA",
		"MUSIC":    "Music",
	}
	animeType := m.Format
	if mapped, ok := formatMap[animeType]; ok {
		animeType = mapped
	}

	return Anime{
		MalID:    malID,
		URL:      m.SiteURL,
		Title:    title,
		TitleJap: m.Title.Native,
		Type:     animeType,
		Episodes: episodes,
		Status:   status,
		Score:    score,
		Synopsis: m.Description,
		Year:     year,
		Genres:   genres,
	}
}
