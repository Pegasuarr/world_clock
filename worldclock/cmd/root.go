package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"worldclock/internal/display"
	"worldclock/internal/storage"
	"worldclock/internal/timezone"
)

// Execute is the entry point for the CLI application.
func Execute() error {
	display.PrintBanner()

	store := storage.New()
	reader := bufio.NewReader(os.Stdin)

	for {
		display.PrintMenu()
		fmt.Print("  Choose an option: ")

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		fmt.Println()

		switch choice {
		case "1":
			runLookupTime(reader)
		case "2":
			runCompareZones(reader)
		case "3":
			runAddFavorite(reader, store)
		case "4":
			runListFavorites(store)
		case "5":
			runRemoveFavorite(reader, store)
		case "6":
			runWorldClock()
		case "7":
			runSearchTimezone(reader)
		case "0":
			fmt.Println("  Goodbye! 👋")
			return nil
		default:
			display.PrintError("Invalid option. Please choose 0–7.")
		}

		fmt.Println()
	}
}

// runLookupTime prompts for a timezone and prints current time there.
func runLookupTime(reader *bufio.Reader) {
	fmt.Print("  Enter timezone (e.g. America/New_York, Asia/Tokyo): ")
	input, _ := reader.ReadString('\n')
	tz := strings.TrimSpace(input)

	t, err := timezone.GetTime(tz)
	if err != nil {
		display.PrintError(fmt.Sprintf("Invalid timezone: %q", tz))
		return
	}

	display.PrintTimeCard(tz, t)
}

// runCompareZones compares time across multiple timezones.
func runCompareZones(reader *bufio.Reader) {
	fmt.Println("  Enter timezones separated by commas:")
	fmt.Print("  > ")
	input, _ := reader.ReadString('\n')
	parts := strings.Split(strings.TrimSpace(input), ",")

	var zones []string
	for _, p := range parts {
		z := strings.TrimSpace(p)
		if z != "" {
			zones = append(zones, z)
		}
	}

	if len(zones) < 2 {
		display.PrintError("Please enter at least 2 timezones.")
		return
	}

	results, errs := timezone.GetMultipleTimes(zones)
	if len(errs) > 0 {
		for _, e := range errs {
			display.PrintError(e.Error())
		}
	}

	display.PrintComparisonTable(results)
}

// runAddFavorite saves a timezone to the favorites list.
func runAddFavorite(reader *bufio.Reader, store *storage.Store) {
	fmt.Print("  Enter timezone to save as favorite: ")
	input, _ := reader.ReadString('\n')
	tz := strings.TrimSpace(input)

	if _, err := timezone.GetTime(tz); err != nil {
		display.PrintError(fmt.Sprintf("Invalid timezone: %q", tz))
		return
	}

	if store.Add(tz) {
		display.PrintSuccess(fmt.Sprintf("Added %q to favorites.", tz))
	} else {
		display.PrintWarning(fmt.Sprintf("%q is already in favorites.", tz))
	}
}

// runListFavorites displays all saved favorite timezones with current times.
func runListFavorites(store *storage.Store) {
	favorites := store.List()
	if len(favorites) == 0 {
		display.PrintWarning("No favorites saved yet. Use option 3 to add some.")
		return
	}

	results, errs := timezone.GetMultipleTimes(favorites)
	if len(errs) > 0 {
		for _, e := range errs {
			display.PrintError(e.Error())
		}
	}

	fmt.Println("  ⭐  Your Favorite Timezones:")
	display.PrintComparisonTable(results)
}

// runRemoveFavorite removes a timezone from the favorites list.
func runRemoveFavorite(reader *bufio.Reader, store *storage.Store) {
	favorites := store.List()
	if len(favorites) == 0 {
		display.PrintWarning("No favorites to remove.")
		return
	}

	fmt.Println("  Current favorites:")
	for i, f := range favorites {
		fmt.Printf("    [%d] %s\n", i+1, f)
	}

	fmt.Print("\n  Enter timezone name to remove: ")
	input, _ := reader.ReadString('\n')
	tz := strings.TrimSpace(input)

	if store.Remove(tz) {
		display.PrintSuccess(fmt.Sprintf("Removed %q from favorites.", tz))
	} else {
		display.PrintError(fmt.Sprintf("%q not found in favorites.", tz))
	}
}

// runWorldClock prints time for a curated set of major world cities.
func runWorldClock() {
	cities := timezone.MajorCities()
	results, _ := timezone.GetMultipleTimes(cities)

	fmt.Println("  🌍  World Clock — Major Cities:")
	display.PrintComparisonTable(results)
}

// runSearchTimezone searches for timezones matching a keyword.
func runSearchTimezone(reader *bufio.Reader) {
	fmt.Print("  Enter keyword to search (e.g. 'paris', 'us', 'pacific'): ")
	input, _ := reader.ReadString('\n')
	keyword := strings.TrimSpace(input)

	matches := timezone.Search(keyword)
	if len(matches) == 0 {
		display.PrintWarning(fmt.Sprintf("No timezones found matching %q.", keyword))
		return
	}

	fmt.Printf("  Found %d timezone(s) matching %q:\n\n", len(matches), keyword)
	for _, m := range matches {
		fmt.Printf("    • %s\n", m)
	}
}
