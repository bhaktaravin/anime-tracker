// Package sync provides a concurrent sync engine that fetches the latest
// data from AniList for every entry in the user's watchlist, diffs it
// against local state, and reports what changed.
//
// Architecture:
//   - A pool of N worker goroutines pulls jobs from a shared channel
//   - A rate limiter (token bucket) ensures we respect AniList's API limits
//   - Results are collected via a results channel using fan-out/fan-in
//   - The diff engine compares remote vs. local fields and builds a report
package sync

import (
	"fmt"
	"math"
	"sync"
	"time"

	"anime-tracker/anilist"
	"anime-tracker/tracker"
)

const (
	// workerCount is the number of concurrent goroutines fetching from the API.
	workerCount = 3

	// rateInterval is the minimum time between API requests (AniList allows
	// ~90 req/min; we use ~1 req/700ms to stay well within limits).
	rateInterval = 700 * time.Millisecond
)

// ChangeType categorizes what changed for an anime.
type ChangeType string

const (
	ChangeNewEpisodes  ChangeType = "new_episodes"
	ChangeScoreChanged ChangeType = "score_changed"
	ChangeStatusChange ChangeType = "status_changed"
	ChangeTitleChanged ChangeType = "title_changed"
)

// Change represents a single detected difference between local and remote data.
type Change struct {
	Type     ChangeType
	Field    string
	OldValue string
	NewValue string
}

// AnimeChange groups all changes for a single anime entry.
type AnimeChange struct {
	MalID   int
	Title   string
	Changes []Change
}

// FetchError records an error when fetching a specific anime.
type FetchError struct {
	MalID int
	Title string
	Err   error
}

// Report is the complete result of a sync operation.
type Report struct {
	TotalChecked int
	TotalChanged int
	TotalErrors  int
	Duration     time.Duration
	Changes      []AnimeChange
	Errors       []FetchError
}

// job is the unit of work sent to a worker.
type job struct {
	anime tracker.TrackedAnime
}

// result is the output of a single fetch+diff operation.
type result struct {
	change *AnimeChange
	err    *FetchError
}

// Engine orchestrates the concurrent sync process.
type Engine struct {
	client  *anilist.Client
	limiter <-chan time.Time
}

// NewEngine creates a sync engine with the given API client.
func NewEngine(client *anilist.Client) *Engine {
	return &Engine{
		client:  client,
		limiter: time.Tick(rateInterval),
	}
}

// ProgressFunc is called after each anime is processed.
// completed is the number done so far, total is the watchlist size.
type ProgressFunc func(completed, total int)

// Run syncs the entire watchlist concurrently and returns a diff report.
// The optional progress callback is invoked after each anime is processed.
func (e *Engine) Run(wl *tracker.Watchlist, onProgress ProgressFunc) Report {
	start := time.Now()

	if len(wl.Anime) == 0 {
		return Report{Duration: time.Since(start)}
	}

	jobs := make(chan job, len(wl.Anime))
	results := make(chan result, len(wl.Anime))

	// Fan-out: start worker pool
	var wg sync.WaitGroup
	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e.worker(jobs, results)
		}()
	}

	// Send all jobs
	for _, a := range wl.Anime {
		jobs <- job{anime: a}
	}
	close(jobs)

	// Close results channel once all workers finish
	go func() {
		wg.Wait()
		close(results)
	}()

	// Fan-in: collect results
	report := Report{TotalChecked: len(wl.Anime)}
	completed := 0

	for r := range results {
		completed++

		if r.err != nil {
			report.Errors = append(report.Errors, *r.err)
			report.TotalErrors++
		}

		if r.change != nil && len(r.change.Changes) > 0 {
			report.Changes = append(report.Changes, *r.change)
			report.TotalChanged++
		}

		if onProgress != nil {
			onProgress(completed, len(wl.Anime))
		}
	}

	report.Duration = time.Since(start)
	return report
}

// worker processes jobs from the jobs channel, respecting the rate limiter.
func (e *Engine) worker(jobs <-chan job, results chan<- result) {
	for j := range jobs {
		// Wait for rate limiter token
		<-e.limiter

		remote, err := e.client.GetAnimeByID(j.anime.MalID)
		if err != nil {
			results <- result{
				err: &FetchError{
					MalID: j.anime.MalID,
					Title: j.anime.Title,
					Err:   err,
				},
			}
			continue
		}

		changes := diff(j.anime, remote)
		results <- result{
			change: &AnimeChange{
				MalID:   j.anime.MalID,
				Title:   j.anime.Title,
				Changes: changes,
			},
		}
	}
}

// diff compares local tracked anime against the remote API data and returns
// a list of meaningful changes.
func diff(local tracker.TrackedAnime, remote *anilist.Anime) []Change {
	var changes []Change

	// Episode count changed (anime got more episodes listed)
	if remote.Episodes > 0 && remote.Episodes != local.TotalEpisodes {
		changes = append(changes, Change{
			Type:     ChangeNewEpisodes,
			Field:    "Episodes",
			OldValue: fmt.Sprintf("%d", local.TotalEpisodes),
			NewValue: fmt.Sprintf("%d", remote.Episodes),
		})
	}

	// AniList score changed significantly (more than 0.1 difference)
	if remote.Score > 0 && math.Abs(remote.Score-local.Score) >= 0.1 {
		changes = append(changes, Change{
			Type:     ChangeScoreChanged,
			Field:    "Score",
			OldValue: fmt.Sprintf("%.1f", local.Score),
			NewValue: fmt.Sprintf("%.1f", remote.Score),
		})
	}

	// Airing status changed (e.g. "Currently Airing" → "Finished Airing")
	if remote.Status != "" && local.AiringStatus != "" && remote.Status != local.AiringStatus {
		changes = append(changes, Change{
			Type:     ChangeStatusChange,
			Field:    "Airing Status",
			OldValue: local.AiringStatus,
			NewValue: remote.Status,
		})
	}

	// Title changed (AniList sometimes updates English titles)
	if remote.Title != "" && remote.Title != local.Title {
		changes = append(changes, Change{
			Type:     ChangeTitleChanged,
			Field:    "Title",
			OldValue: local.Title,
			NewValue: remote.Title,
		})
	}

	return changes
}
