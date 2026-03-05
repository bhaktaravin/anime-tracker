package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"anime-tracker/anilist"
	animeSync "anime-tracker/sync"
	"anime-tracker/tracker"
	"anime-tracker/ui"
)

var (
	client    *anilist.Client
	watchlist *tracker.Watchlist
	reader    *bufio.Reader
)

func main() {
	client = anilist.NewClient()

	var err error
	watchlist, err = tracker.NewWatchlist()
	if err != nil {
		fmt.Printf("Error loading watchlist: %v\n", err)
		os.Exit(1)
	}

	reader = bufio.NewReader(os.Stdin)

	fmt.Println(ui.Bold + ui.BrightCyan + "\n  ┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓" + ui.Reset)
	fmt.Println(ui.Bold + ui.BrightCyan + "  ┃" + ui.Reset + ui.Bold + "    🎌 Anime Tracker CLI       " + ui.Bold + ui.BrightCyan + " ┃" + ui.Reset)
	fmt.Println(ui.Bold + ui.BrightCyan + "  ┃" + ui.Reset + ui.Dim + "     Powered by AniList API    " + ui.Bold + ui.BrightCyan + " ┃" + ui.Reset)
	fmt.Println(ui.Bold + ui.BrightCyan + "  ┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛" + ui.Reset)
	fmt.Println()

	for {
		printMenu()
		choice := readInput("> ")

		switch choice {
		case "1":
			handleSearch()
		case "2":
			handleTopAnime()
		case "3":
			handleTrendingAnime()
		case "4":
			handleSeasonalAnime()
		case "5":
			handleViewWatchlist()
		case "6":
			handleWatchlistStats()
		case "7":
			handleUpdateAnime()
		case "8":
			handleRemoveAnime()
		case "9":
			handleAnimeDetails()
		case "10":
			handleSync()
		case "11":
			fmt.Println(ui.Success("\nSee you next time! 👋"))
			os.Exit(0)
		default:
			fmt.Println(ui.Warning("\n⚠ Invalid choice. Please enter 1-11."))
		}
	}
}

func printMenu() {
	fmt.Println()
	fmt.Println(ui.SectionHeader("Main Menu"))
	fmt.Println(ui.BrightCyan + "   1." + ui.Reset + " Search anime")
	fmt.Println(ui.BrightCyan + "   2." + ui.Reset + " Top anime")
	fmt.Println(ui.BrightCyan + "   3." + ui.Reset + " Trending anime")
	fmt.Println(ui.BrightCyan + "   4." + ui.Reset + " Seasonal anime")
	fmt.Println(ui.BrightCyan + "   5." + ui.Reset + " View watchlist")
	fmt.Println(ui.BrightCyan + "   6." + ui.Reset + " Watchlist stats")
	fmt.Println(ui.BrightCyan + "   7." + ui.Reset + " Update anime status")
	fmt.Println(ui.BrightCyan + "   8." + ui.Reset + " Remove from watchlist")
	fmt.Println(ui.BrightCyan + "   9." + ui.Reset + " Anime details (by ID)")
	fmt.Println(ui.BrightCyan + "  10." + ui.Reset + " " + ui.Bold + "Sync watchlist" + ui.Reset + ui.Dim + " (fetch latest from API)" + ui.Reset)
	fmt.Println(ui.BrightCyan + "  11." + ui.Reset + " Exit")
	fmt.Println(ui.Divider())
}

func readInput(prompt string) string {
	fmt.Print(ui.BrightYellow + prompt + ui.Reset)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func handleSearch() {
	query := readInput("\nSearch anime: ")
	if query == "" {
		return
	}

	stop := ui.Spinner("Searching...")
	results, err := client.SearchAnime(query)
	stop()
	if err != nil {
		fmt.Println(ui.Error("Error: " + err.Error()))
		return
	}

	if len(results.Data) == 0 {
		fmt.Println(ui.Warning("No results found."))
		return
	}

	printAnimeList(results, "Search Results")
	promptAddFromResults(results)
}

func promptAddFromResults(results *anilist.SearchResponse) {
	addChoice := readInput("\nAdd to watchlist? Enter number (or 'n' to skip): ")
	if addChoice == "n" || addChoice == "" {
		return
	}

	idx, err := strconv.Atoi(addChoice)
	if err != nil || idx < 1 || idx > len(results.Data) {
		fmt.Println(ui.Warning("Invalid selection."))
		return
	}

	anime := results.Data[idx-1]
	tracked := tracker.TrackedAnime{
		MalID:         anime.MalID,
		Title:         anime.Title,
		Type:          anime.Type,
		TotalEpisodes: anime.Episodes,
		Score:         anime.Score,
		AiringStatus:  anime.Status,
		Status:        tracker.StatusPlanToWatch,
	}

	if err := watchlist.Add(tracked); err != nil {
		fmt.Println(ui.Error("Error: " + err.Error()))
		return
	}
	fmt.Println(ui.Success(fmt.Sprintf("\n✓ Added '%s' to watchlist as 'Plan to Watch'", anime.Title)))
}

func printAnimeList(results *anilist.SearchResponse, header string) {
	fmt.Println()
	fmt.Println(ui.SectionHeader(header))
	for i, anime := range results.Data {
		eps := ui.Dim + "? eps" + ui.Reset
		if anime.Episodes > 0 {
			eps = strconv.Itoa(anime.Episodes) + " eps"
		}
		fmt.Printf("  %s%2d.%s %s[%d]%s %s %s(%s, %s, %s)%s\n",
			ui.BrightCyan, i+1, ui.Reset,
			ui.Dim, anime.MalID, ui.Reset,
			ui.AnimeTitle(anime.Title),
			ui.Dim, ui.TypeBadge(anime.Type), eps, ui.ScoreColor(anime.Score), ui.Reset+ui.Dim+")"+ui.Reset)
	}
	fmt.Println(ui.Divider())
}

func handleTopAnime() {
	stop := ui.Spinner("Fetching top anime...")
	results, err := client.GetTopAnime(10)
	stop()
	if err != nil {
		fmt.Println(ui.Error("Error: " + err.Error()))
		return
	}

	if len(results.Data) == 0 {
		fmt.Println(ui.Warning("No results found."))
		return
	}

	printAnimeList(results, "Top Anime")
	promptAddFromResults(results)
}

func handleTrendingAnime() {
	stop := ui.Spinner("Fetching trending anime...")
	results, err := client.GetTrendingAnime(10)
	stop()
	if err != nil {
		fmt.Println(ui.Error("Error: " + err.Error()))
		return
	}

	if len(results.Data) == 0 {
		fmt.Println(ui.Warning("No results found."))
		return
	}

	printAnimeList(results, "Trending Anime")
	promptAddFromResults(results)
}

func handleSeasonalAnime() {
	fmt.Println("\nSelect season:")
	fmt.Println("  1. Winter (Jan-Mar)")
	fmt.Println("  2. Spring (Apr-Jun)")
	fmt.Println("  3. Summer (Jul-Sep)")
	fmt.Println("  4. Fall   (Oct-Dec)")

	choice := readInput("> ")
	var season string
	switch choice {
	case "1":
		season = "WINTER"
	case "2":
		season = "SPRING"
	case "3":
		season = "SUMMER"
	case "4":
		season = "FALL"
	default:
		fmt.Println(ui.Warning("Invalid choice."))
		return
	}

	yearStr := readInput("Year (e.g. 2026): ")
	year, err := strconv.Atoi(yearStr)
	if err != nil || year < 1970 || year > 2100 {
		fmt.Println(ui.Warning("Invalid year."))
		return
	}

	seasonNames := map[string]string{
		"WINTER": "Winter", "SPRING": "Spring",
		"SUMMER": "Summer", "FALL": "Fall",
	}

	fmt.Printf("\nFetching %s %d anime...\n", seasonNames[season], year)
	stop := ui.Spinner(fmt.Sprintf("Loading %s %d...", seasonNames[season], year))
	results, err := client.GetSeasonalAnime(season, year, 15)
	stop()
	if err != nil {
		fmt.Println(ui.Error("Error: " + err.Error()))
		return
	}

	if len(results.Data) == 0 {
		fmt.Println(ui.Warning("No anime found for that season."))
		return
	}

	printAnimeList(results, fmt.Sprintf("%s %d", seasonNames[season], year))
	promptAddFromResults(results)
}

func handleWatchlistStats() {
	stats := watchlist.Stats()

	if stats.TotalAnime == 0 {
		fmt.Println(ui.Warning("\nYour watchlist is empty. Add some anime first!"))
		return
	}

	fmt.Println()
	fmt.Println(ui.SectionHeader("Watchlist Stats"))
	fmt.Printf("  Total anime:       %s%d%s\n", ui.Bold, stats.TotalAnime, ui.Reset)
	fmt.Printf("  Episodes watched:  %s%d%s\n", ui.Bold, stats.TotalEpisodes, ui.Reset)

	if stats.ScoredCount > 0 {
		fmt.Printf("  Mean score:        %s %.1f/10%s %s(%d scored)%s\n",
			ui.BrightYellow, stats.MeanScore, ui.Reset, ui.Dim, stats.ScoredCount, ui.Reset)
	} else {
		fmt.Println("  Mean score:        " + ui.Dim + "- (no scores yet)" + ui.Reset)
	}

	total := stats.TotalAnime
	barW := 20
	fmt.Println()
	fmt.Println("  " + ui.Bold + "By status:" + ui.Reset)
	fmt.Printf("    %s%-14s%s %s %s%d%s\n", ui.BrightBlue, "Watching", ui.Reset, ui.Bar(stats.WatchingCount, total, barW), ui.Bold, stats.WatchingCount, ui.Reset)
	fmt.Printf("    %s%-14s%s %s %s%d%s\n", ui.BrightGreen, "Completed", ui.Reset, ui.Bar(stats.CompletedCount, total, barW), ui.Bold, stats.CompletedCount, ui.Reset)
	fmt.Printf("    %s%-14s%s %s %s%d%s\n", ui.BrightCyan, "Plan to Watch", ui.Reset, ui.Bar(stats.PlanToWatchCount, total, barW), ui.Bold, stats.PlanToWatchCount, ui.Reset)
	fmt.Printf("    %s%-14s%s %s %s%d%s\n", ui.BrightYellow, "On Hold", ui.Reset, ui.Bar(stats.OnHoldCount, total, barW), ui.Bold, stats.OnHoldCount, ui.Reset)
	fmt.Printf("    %s%-14s%s %s %s%d%s\n", ui.BrightRed, "Dropped", ui.Reset, ui.Bar(stats.DroppedCount, total, barW), ui.Bold, stats.DroppedCount, ui.Reset)

	if len(stats.ByType) > 0 {
		fmt.Println()
		fmt.Println("  " + ui.Bold + "By type:" + ui.Reset)
		for t, count := range stats.ByType {
			fmt.Printf("    %s  %s%d%s\n", ui.TypeBadge(fmt.Sprintf("%-12s", t)), ui.Bold, count, ui.Reset)
		}
	}
	fmt.Println(ui.Divider())
}

func handleViewWatchlist() {
	fmt.Println("\nFilter by status:")
	fmt.Println("  0. All")
	fmt.Println("  1. Plan to Watch")
	fmt.Println("  2. Watching")
	fmt.Println("  3. Completed")
	fmt.Println("  4. On Hold")
	fmt.Println("  5. Dropped")

	choice := readInput("> ")
	var status tracker.WatchStatus
	switch choice {
	case "0":
		status = ""
	case "1":
		status = tracker.StatusPlanToWatch
	case "2":
		status = tracker.StatusWatching
	case "3":
		status = tracker.StatusCompleted
	case "4":
		status = tracker.StatusOnHold
	case "5":
		status = tracker.StatusDropped
	default:
		status = ""
	}

	list := watchlist.ListByStatus(status)
	if len(list) == 0 {
		fmt.Println(ui.Warning("\nYour watchlist is empty."))
		return
	}

	label := "All"
	if status != "" {
		label = string(status)
	}

	fmt.Printf("\n%s Watchlist: %s (%d) %s\n", ui.Bold+ui.Magenta+"──", label, len(list), strings.Repeat("─", 14)+ui.Reset)
	for _, a := range list {
		eps := ui.Dim + "?" + ui.Reset
		if a.TotalEpisodes > 0 {
			eps = strconv.Itoa(a.TotalEpisodes)
		}
		userScore := ui.Dim + "-" + ui.Reset
		if a.UserScore > 0 {
			userScore = fmt.Sprintf("%s%d/10%s", ui.BrightYellow, a.UserScore, ui.Reset)
		}
		fmt.Printf("  %s[%d]%s %s\n", ui.Dim, a.MalID, ui.Reset, ui.AnimeTitle(a.Title))
		fmt.Printf("    %s | Eps: %s%d%s/%s | Score: %s | %s\n",
			ui.StatusColor(string(a.Status)),
			ui.Bold, a.WatchedEps, ui.Reset, eps,
			userScore,
			ui.ScoreColor(a.Score))
	}
	fmt.Println(ui.Divider())
}

func handleUpdateAnime() {
	idStr := readInput("\nEnter anime MAL ID: ")
	malID, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println(ui.Warning("Invalid ID."))
		return
	}

	anime, err := watchlist.FindByID(malID)
	if err != nil {
		fmt.Println(ui.Error("Error: " + err.Error()))
		return
	}

	fmt.Printf("\nUpdating: %s (current: %s, %d eps watched)\n",
		ui.AnimeTitle(anime.Title), ui.StatusColor(string(anime.Status)), anime.WatchedEps)

	fmt.Println("\nSet status:")
	fmt.Println("  1. Plan to Watch")
	fmt.Println("  2. Watching")
	fmt.Println("  3. Completed")
	fmt.Println("  4. On Hold")
	fmt.Println("  5. Dropped")

	choice := readInput("> ")
	var status tracker.WatchStatus
	switch choice {
	case "1":
		status = tracker.StatusPlanToWatch
	case "2":
		status = tracker.StatusWatching
	case "3":
		status = tracker.StatusCompleted
	case "4":
		status = tracker.StatusOnHold
	case "5":
		status = tracker.StatusDropped
	default:
		fmt.Println(ui.Warning("Invalid choice."))
		return
	}

	epsStr := readInput("Episodes watched: ")
	watchedEps, err := strconv.Atoi(epsStr)
	if err != nil {
		watchedEps = anime.WatchedEps
	}

	if err := watchlist.UpdateStatus(malID, status, watchedEps); err != nil {
		fmt.Println(ui.Error("Error: " + err.Error()))
		return
	}
	fmt.Println(ui.Success(fmt.Sprintf("✓ Updated '%s' → %s (%d eps)", anime.Title, status, watchedEps)))

	scoreStr := readInput("Your score (1-10, or Enter to skip): ")
	if scoreStr != "" {
		score, err := strconv.Atoi(scoreStr)
		if err == nil {
			if err := watchlist.SetUserScore(malID, score); err != nil {
				fmt.Println(ui.Error("Error: " + err.Error()))
			} else {
				fmt.Println(ui.Success(fmt.Sprintf("✓ Score set to %d/10", score)))
			}
		}
	}
}

func handleRemoveAnime() {
	idStr := readInput("\nEnter anime MAL ID to remove: ")
	malID, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println(ui.Warning("Invalid ID."))
		return
	}

	anime, err := watchlist.FindByID(malID)
	if err != nil {
		fmt.Println(ui.Error("Error: " + err.Error()))
		return
	}

	confirm := readInput(fmt.Sprintf("Remove '%s'? (y/n): ", anime.Title))
	if strings.ToLower(confirm) != "y" {
		fmt.Println(ui.Subtle("Cancelled."))
		return
	}

	if err := watchlist.Remove(malID); err != nil {
		fmt.Println(ui.Error("Error: " + err.Error()))
		return
	}
	fmt.Println(ui.Success(fmt.Sprintf("✓ Removed '%s' from watchlist", anime.Title)))
}

func handleAnimeDetails() {
	idStr := readInput("\nEnter anime MAL ID: ")
	malID, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println(ui.Warning("Invalid ID."))
		return
	}

	fmt.Println()
	stop := ui.Spinner("Fetching details...")
	anime, err := client.GetAnimeByID(malID)
	stop()
	if err != nil {
		fmt.Println(ui.Error("Error: " + err.Error()))
		return
	}

	eps := "Unknown"
	if anime.Episodes > 0 {
		eps = strconv.Itoa(anime.Episodes)
	}

	var genres []string
	for _, g := range anime.Genres {
		genres = append(genres, g.Name)
	}
	genreStr := "N/A"
	if len(genres) > 0 {
		genreStr = strings.Join(genres, ", ")
	}

	fmt.Println()
	fmt.Println(ui.SectionHeader(anime.Title))
	if anime.TitleJap != "" {
		fmt.Printf("  %sJapanese:%s %s\n", ui.Dim, ui.Reset, anime.TitleJap)
	}
	fmt.Printf("  %sType:%s     %s\n", ui.Dim, ui.Reset, ui.TypeBadge(anime.Type))
	fmt.Printf("  %sEpisodes:%s %s\n", ui.Dim, ui.Reset, eps)
	fmt.Printf("  %sStatus:%s   %s\n", ui.Dim, ui.Reset, anime.Status)
	fmt.Printf("  %sScore:%s    %s\n", ui.Dim, ui.Reset, ui.ScoreColor(anime.Score))
	fmt.Printf("  %sYear:%s     %d\n", ui.Dim, ui.Reset, anime.Year)
	fmt.Printf("  %sGenres:%s   %s\n", ui.Dim, ui.Reset, genreStr)
	fmt.Printf("  %sURL:%s      %s%s%s\n", ui.Dim, ui.Reset, ui.Underline+ui.BrightBlue, anime.URL, ui.Reset)
	fmt.Println(ui.Divider())

	if anime.Synopsis != "" {
		fmt.Printf("\n  %sSynopsis:%s\n  %s\n", ui.Bold, ui.Reset, wrapText(anime.Synopsis, 60))
	}

	addChoice := readInput("\nAdd to watchlist? (y/n): ")
	if strings.ToLower(addChoice) == "y" {
		tracked := tracker.TrackedAnime{
			MalID:         anime.MalID,
			Title:         anime.Title,
			Type:          anime.Type,
			TotalEpisodes: anime.Episodes,
			Score:         anime.Score,
			AiringStatus:  anime.Status,
			Status:        tracker.StatusPlanToWatch,
		}
		if err := watchlist.Add(tracked); err != nil {
			fmt.Println(ui.Error("Error: " + err.Error()))
		} else {
			fmt.Println(ui.Success(fmt.Sprintf("✓ Added '%s' to watchlist", anime.Title)))
		}
	}
}

// wrapText wraps a long string to a given width for display.
func wrapText(text string, width int) string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return ""
	}

	var lines []string
	currentLine := words[0]

	for _, word := range words[1:] {
		if len(currentLine)+1+len(word) > width {
			lines = append(lines, currentLine)
			currentLine = "  " + word
		} else {
			currentLine += " " + word
		}
	}
	lines = append(lines, currentLine)
	return strings.Join(lines, "\n")
}

func handleSync() {
	if len(watchlist.Anime) == 0 {
		fmt.Println(ui.Warning("\nYour watchlist is empty. Add some anime first!"))
		return
	}

	fmt.Printf("\n%s\n", ui.Info(fmt.Sprintf("Syncing %d anime with AniList...", len(watchlist.Anime))))
	fmt.Println(ui.Dim + fmt.Sprintf("  Using %d concurrent workers with rate limiting", 3) + ui.Reset)
	fmt.Println()

	engine := animeSync.NewEngine(client)

	// Live progress bar
	progress := func(completed, total int) {
		pct := (completed * 100) / total
		barWidth := 30
		filled := (completed * barWidth) / total
		bar := ui.BrightCyan + strings.Repeat("█", filled) + ui.Dim + strings.Repeat("░", barWidth-filled) + ui.Reset
		fmt.Fprintf(os.Stderr, "\r  %s %s%3d%%%s  %s(%d/%d)%s",
			bar, ui.Bold, pct, ui.Reset, ui.Dim, completed, total, ui.Reset)
	}

	report := engine.Run(watchlist, progress)

	// Clear progress line
	fmt.Fprintf(os.Stderr, "\r%s\r", strings.Repeat(" ", 60))

	// Summary header
	fmt.Println(ui.SectionHeader("Sync Report"))
	fmt.Printf("  %sChecked:%s  %d anime in %s\n", ui.Dim, ui.Reset, report.TotalChecked, report.Duration.Round(time.Millisecond))
	fmt.Printf("  %sChanged:%s  %s%d%s\n", ui.Dim, ui.Reset, ui.BrightYellow, report.TotalChanged, ui.Reset)
	if report.TotalErrors > 0 {
		fmt.Printf("  %sErrors:%s   %s%d%s\n", ui.Dim, ui.Reset, ui.BrightRed, report.TotalErrors, ui.Reset)
	}

	// Show changes
	if len(report.Changes) > 0 {
		fmt.Println()
		fmt.Println("  " + ui.Bold + "Changes detected:" + ui.Reset)
		for _, ac := range report.Changes {
			fmt.Printf("\n  %s %s\n", ui.AnimeTitle(ac.Title), ui.Dim+fmt.Sprintf("[%d]", ac.MalID)+ui.Reset)
			for _, c := range ac.Changes {
				icon := changeIcon(c.Type)
				fmt.Printf("    %s %s: %s%s%s → %s%s%s\n",
					icon, c.Field,
					ui.Dim, c.OldValue, ui.Reset,
					ui.BrightGreen, c.NewValue, ui.Reset)
			}
		}
	} else if report.TotalErrors == 0 {
		fmt.Println()
		fmt.Println("  " + ui.Success("✓ Everything is up to date!"))
	}

	// Show errors
	if len(report.Errors) > 0 {
		fmt.Println()
		fmt.Println("  " + ui.Bold + ui.BrightRed + "Errors:" + ui.Reset)
		for _, fe := range report.Errors {
			fmt.Printf("    %s %s: %s\n", ui.Error("✗"), fe.Title, ui.Dim+fe.Err.Error()+ui.Reset)
		}
	}

	fmt.Println(ui.Divider())

	// Offer to apply updates
	if len(report.Changes) > 0 {
		applyChoice := readInput("\nApply updates to local watchlist? (y/n): ")
		if strings.ToLower(applyChoice) == "y" {
			applied := 0
			for _, ac := range report.Changes {
				// Re-fetch to get the complete remote data for updating
				remote, err := client.GetAnimeByID(ac.MalID)
				if err != nil {
					fmt.Printf("  %s Could not update %s: %v\n", ui.Error("✗"), ac.Title, err)
					continue
				}
				if err := watchlist.UpdateFromRemote(ac.MalID, remote.Title, remote.Episodes, remote.Score, remote.Status); err != nil {
					fmt.Printf("  %s Could not update %s: %v\n", ui.Error("✗"), ac.Title, err)
					continue
				}
				applied++
			}
			fmt.Println(ui.Success(fmt.Sprintf("\n✓ Updated %d anime in watchlist", applied)))
		} else {
			fmt.Println(ui.Subtle("No changes applied."))
		}
	}
}

func changeIcon(ct animeSync.ChangeType) string {
	switch ct {
	case animeSync.ChangeNewEpisodes:
		return ui.BrightBlue + "📺" + ui.Reset
	case animeSync.ChangeScoreChanged:
		return ui.BrightYellow + "⭐" + ui.Reset
	case animeSync.ChangeStatusChange:
		return ui.BrightGreen + "📡" + ui.Reset
	case animeSync.ChangeTitleChanged:
		return ui.BrightMagenta + "✏️" + ui.Reset
	default:
		return "•"
	}
}
