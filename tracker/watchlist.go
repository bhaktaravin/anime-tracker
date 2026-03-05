package tracker

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const dataFile = "watchlist.json"

// WatchStatus represents the viewing status of an anime.
type WatchStatus string

const (
	StatusPlanToWatch WatchStatus = "Plan to Watch"
	StatusWatching    WatchStatus = "Watching"
	StatusCompleted   WatchStatus = "Completed"
	StatusDropped     WatchStatus = "Dropped"
	StatusOnHold      WatchStatus = "On Hold"
)

// TrackedAnime is an anime entry in the user's personal watchlist.
type TrackedAnime struct {
	MalID         int         `json:"mal_id"`
	Title         string      `json:"title"`
	Type          string      `json:"type"`
	TotalEpisodes int         `json:"total_episodes"`
	WatchedEps    int         `json:"watched_episodes"`
	Score         float64     `json:"api_score"`
	UserScore     int         `json:"user_score"`
	Status        WatchStatus `json:"status"`
	AiringStatus  string      `json:"airing_status"`
	Notes         string      `json:"notes"`
	AddedAt       time.Time   `json:"added_at"`
	LastUpdated   time.Time   `json:"last_updated"`
}

// Watchlist manages the user's collection of tracked anime.
type Watchlist struct {
	Anime    []TrackedAnime `json:"anime"`
	filePath string
}

// NewWatchlist loads or creates a watchlist from disk.
func NewWatchlist() (*Watchlist, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("could not find home directory: %w", err)
	}

	dir := filepath.Join(homeDir, ".anime-tracker")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("could not create data directory: %w", err)
	}

	fp := filepath.Join(dir, dataFile)
	wl := &Watchlist{filePath: fp}

	if _, err := os.Stat(fp); err == nil {
		data, err := os.ReadFile(fp)
		if err != nil {
			return nil, fmt.Errorf("could not read watchlist: %w", err)
		}
		if err := json.Unmarshal(data, &wl.Anime); err != nil {
			return nil, fmt.Errorf("could not parse watchlist: %w", err)
		}
	}

	return wl, nil
}

// Save persists the watchlist to disk.
func (wl *Watchlist) Save() error {
	data, err := json.MarshalIndent(wl.Anime, "", "  ")
	if err != nil {
		return fmt.Errorf("could not serialize watchlist: %w", err)
	}
	return os.WriteFile(wl.filePath, data, 0644)
}

// Add adds an anime to the watchlist.
func (wl *Watchlist) Add(anime TrackedAnime) error {
	for _, a := range wl.Anime {
		if a.MalID == anime.MalID {
			return fmt.Errorf("anime '%s' (ID: %d) is already in your watchlist", a.Title, a.MalID)
		}
	}
	anime.AddedAt = time.Now()
	anime.LastUpdated = time.Now()
	wl.Anime = append(wl.Anime, anime)
	return wl.Save()
}

// Remove removes an anime from the watchlist by MAL ID.
func (wl *Watchlist) Remove(malID int) error {
	for i, a := range wl.Anime {
		if a.MalID == malID {
			wl.Anime = append(wl.Anime[:i], wl.Anime[i+1:]...)
			return wl.Save()
		}
	}
	return fmt.Errorf("anime with ID %d not found in watchlist", malID)
}

// UpdateStatus updates the watch status and episode count for an anime.
func (wl *Watchlist) UpdateStatus(malID int, status WatchStatus, watchedEps int) error {
	for i, a := range wl.Anime {
		if a.MalID == malID {
			wl.Anime[i].Status = status
			wl.Anime[i].WatchedEps = watchedEps
			wl.Anime[i].LastUpdated = time.Now()
			return wl.Save()
		}
	}
	return fmt.Errorf("anime with ID %d not found in watchlist", malID)
}

// SetUserScore sets the user's personal score for an anime.
func (wl *Watchlist) SetUserScore(malID int, score int) error {
	if score < 0 || score > 10 {
		return fmt.Errorf("score must be between 0 and 10")
	}
	for i, a := range wl.Anime {
		if a.MalID == malID {
			wl.Anime[i].UserScore = score
			wl.Anime[i].LastUpdated = time.Now()
			return wl.Save()
		}
	}
	return fmt.Errorf("anime with ID %d not found in watchlist", malID)
}

// ListByStatus returns all anime matching a given status. Pass "" for all.
func (wl *Watchlist) ListByStatus(status WatchStatus) []TrackedAnime {
	if status == "" {
		return wl.Anime
	}
	var filtered []TrackedAnime
	for _, a := range wl.Anime {
		if a.Status == status {
			filtered = append(filtered, a)
		}
	}
	return filtered
}

// FindByID returns a tracked anime by its MAL ID.
func (wl *Watchlist) FindByID(malID int) (*TrackedAnime, error) {
	for _, a := range wl.Anime {
		if a.MalID == malID {
			return &a, nil
		}
	}
	return nil, fmt.Errorf("anime with ID %d not found in watchlist", malID)
}

// WatchlistStats holds computed statistics about the user's watchlist.
type WatchlistStats struct {
	TotalAnime       int
	TotalEpisodes    int
	MeanScore        float64
	StatusCounts     map[WatchStatus]int
	GenreCount       int // number of unique genres would require genre data; omitted for now
	ByType           map[string]int
	ScoredCount      int
	CompletedCount   int
	WatchingCount    int
	PlanToWatchCount int
	DroppedCount     int
	OnHoldCount      int
}

// Stats computes statistics from the watchlist.
func (wl *Watchlist) Stats() WatchlistStats {
	stats := WatchlistStats{
		TotalAnime:   len(wl.Anime),
		StatusCounts: make(map[WatchStatus]int),
		ByType:       make(map[string]int),
	}

	var scoreSum float64

	for _, a := range wl.Anime {
		stats.TotalEpisodes += a.WatchedEps
		stats.StatusCounts[a.Status]++

		if a.Type != "" {
			stats.ByType[a.Type]++
		}

		if a.UserScore > 0 {
			scoreSum += float64(a.UserScore)
			stats.ScoredCount++
		}
	}

	stats.CompletedCount = stats.StatusCounts[StatusCompleted]
	stats.WatchingCount = stats.StatusCounts[StatusWatching]
	stats.PlanToWatchCount = stats.StatusCounts[StatusPlanToWatch]
	stats.DroppedCount = stats.StatusCounts[StatusDropped]
	stats.OnHoldCount = stats.StatusCounts[StatusOnHold]

	if stats.ScoredCount > 0 {
		stats.MeanScore = scoreSum / float64(stats.ScoredCount)
	}

	return stats
}

// UpdateFromRemote updates locally cached API fields (score, episodes, title,
// airing status) from fresh remote data. User-specific fields (watch status,
// watched eps, user score) are not touched.
func (wl *Watchlist) UpdateFromRemote(malID int, title string, episodes int, score float64, airingStatus string) error {
	for i, a := range wl.Anime {
		if a.MalID == malID {
			wl.Anime[i].Title = title
			wl.Anime[i].TotalEpisodes = episodes
			wl.Anime[i].Score = score
			wl.Anime[i].AiringStatus = airingStatus
			wl.Anime[i].LastUpdated = time.Now()
			return wl.Save()
		}
	}
	return fmt.Errorf("anime with ID %d not found in watchlist", malID)
}
