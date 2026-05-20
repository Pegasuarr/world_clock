package display

import (
	"fmt"
	"strings"
	"time"

	"worldclock/internal/timezone"
)

// ANSI color codes
const (
	reset   = "\033[0m"
	bold    = "\033[1m"
	cyan    = "\033[36m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	red     = "\033[31m"
	blue    = "\033[34m"
	magenta = "\033[35m"
	white   = "\033[97m"
	gray    = "\033[90m"
)

// PrintBanner prints the welcome header.
func PrintBanner() {
	fmt.Println()
	fmt.Println(cyan + bold + "  ╔══════════════════════════════════════╗" + reset)
	fmt.Println(cyan + bold + "  ║       🌐  World Clock CLI  🌐         ║" + reset)
	fmt.Println(cyan + bold + "  ╚══════════════════════════════════════╝" + reset)
	fmt.Println(gray + "  Your global timezone companion" + reset)
	fmt.Println()
}

// PrintMenu prints the main menu options.
func PrintMenu() {
	fmt.Println(bold + "  ─────────────────────────────────────" + reset)
	fmt.Println(bold + "  MENU" + reset)
	fmt.Println(bold + "  ─────────────────────────────────────" + reset)
	fmt.Println(cyan + "  [1]" + reset + " Look up time in a timezone")
	fmt.Println(cyan + "  [2]" + reset + " Compare multiple timezones")
	fmt.Println(cyan + "  [3]" + reset + " Add timezone to favorites")
	fmt.Println(cyan + "  [4]" + reset + " View favorites")
	fmt.Println(cyan + "  [5]" + reset + " Remove from favorites")
	fmt.Println(cyan + "  [6]" + reset + " World clock (major cities)")
	fmt.Println(cyan + "  [7]" + reset + " Search timezones")
	fmt.Println(red + "  [0]" + reset + " Exit")
	fmt.Println(bold + "  ─────────────────────────────────────" + reset)
}

// PrintTimeCard displays a styled card for a single timezone result.
func PrintTimeCard(zone string, t time.Time) {
	date := t.Format("Monday, 02 January 2006")
	clock := t.Format("15:04:05")
	offset := t.Format("MST (UTC-07:00)")

	fmt.Println(cyan + bold + "  ┌─────────────────────────────────────┐" + reset)
	fmt.Printf(cyan+bold+"  │ %-37s │\n"+reset, "  📍 "+zone)
	fmt.Println(cyan + bold + "  ├─────────────────────────────────────┤" + reset)
	fmt.Printf(cyan+"  │"+reset+bold+" 🕐 %-34s "+cyan+"│\n"+reset, clock)
	fmt.Printf(cyan+"  │"+reset+" 📅 %-34s "+cyan+"│\n"+reset, date)
	fmt.Printf(cyan+"  │"+reset+gray+" %-36s "+cyan+"│\n"+reset, offset)
	fmt.Println(cyan + bold + "  └─────────────────────────────────────┘" + reset)
}

// PrintComparisonTable renders a comparison table for multiple timezone results.
func PrintComparisonTable(results []timezone.TimeResult) {
	if len(results) == 0 {
		PrintWarning("No valid timezones to display.")
		return
	}

	// Find the longest timezone name for alignment
	maxLen := 0
	for _, r := range results {
		if len(r.Zone) > maxLen {
			maxLen = len(r.Zone)
		}
	}
	if maxLen < 20 {
		maxLen = 20
	}

	lineWidth := maxLen + 40
	separator := "  " + strings.Repeat("─", lineWidth)

	fmt.Println(separator)
	fmt.Printf("  %-*s  %-12s  %-10s  %s\n", maxLen, bold+"TIMEZONE"+reset, bold+"TIME"+reset, bold+"DATE"+reset, bold+"OFFSET"+reset)
	fmt.Println(separator)

	for _, r := range results {
		if r.Err != nil {
			fmt.Printf("  %-*s  %s\n", maxLen, r.Zone, red+"(error)"+reset)
			continue
		}

		timeStr := r.Time.Format("15:04:05")
		dateStr := r.Time.Format("02 Jan 06")
		offset := r.Time.Format("MST")
		dayIndicator := dayLabel(r.Time)

		fmt.Printf("  "+cyan+"%-*s"+reset+"  "+bold+white+"%-12s"+reset+"  "+gray+"%-10s"+reset+"  "+green+"%-8s"+reset+"  %s\n",
			maxLen, r.Zone, timeStr, dateStr, offset, dayIndicator)
	}

	fmt.Println(separator)
}

// dayLabel returns an emoji label based on the hour of the day.
func dayLabel(t time.Time) string {
	h := t.Hour()
	switch {
	case h >= 6 && h < 12:
		return "🌅 Morning"
	case h >= 12 && h < 17:
		return "☀️  Afternoon"
	case h >= 17 && h < 21:
		return "🌆 Evening"
	default:
		return "🌙 Night"
	}
}

// PrintError prints a red error message.
func PrintError(msg string) {
	fmt.Println(red + "  ✗ " + msg + reset)
}

// PrintSuccess prints a green success message.
func PrintSuccess(msg string) {
	fmt.Println(green + "  ✓ " + msg + reset)
}

// PrintWarning prints a yellow warning message.
func PrintWarning(msg string) {
	fmt.Println(yellow + "  ⚠  " + msg + reset)
}
