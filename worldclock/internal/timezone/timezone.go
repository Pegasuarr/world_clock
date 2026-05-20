package timezone

import (
	"fmt"
	"strings"
	"time"
)

// TimeResult holds a timezone name and its resolved current time.
type TimeResult struct {
	Zone string
	Time time.Time
	Err  error
}

// GetTime returns the current time in the given IANA timezone.
func GetTime(zone string) (time.Time, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return time.Time{}, fmt.Errorf("unknown timezone %q: %w", zone, err)
	}
	return time.Now().In(loc), nil
}

// GetMultipleTimes returns current times for all provided zones.
// Valid results and errors are returned separately.
func GetMultipleTimes(zones []string) ([]TimeResult, []error) {
	var results []TimeResult
	var errs []error

	for _, z := range zones {
		t, err := GetTime(z)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		results = append(results, TimeResult{Zone: z, Time: t})
	}

	return results, errs
}

// MajorCities returns a curated list of IANA timezone strings for major world cities.
func MajorCities() []string {
	return []string{
		"America/New_York",
		"America/Los_Angeles",
		"America/Chicago",
		"America/Sao_Paulo",
		"Europe/London",
		"Europe/Paris",
		"Europe/Berlin",
		"Europe/Moscow",
		"Africa/Cairo",
		"Asia/Dubai",
		"Asia/Kolkata",
		"Asia/Bangkok",
		"Asia/Shanghai",
		"Asia/Tokyo",
		"Asia/Seoul",
		"Australia/Sydney",
		"Pacific/Auckland",
	}
}

// allTimezones is a static list of all supported IANA timezone strings.
// In a real project this could be generated from time.LoadLocation scanning.
var allTimezones = append(MajorCities(), []string{
	"America/Toronto",
	"America/Vancouver",
	"America/Denver",
	"America/Phoenix",
	"America/Mexico_City",
	"America/Buenos_Aires",
	"America/Lima",
	"America/Bogota",
	"America/Santiago",
	"America/Halifax",
	"America/Anchorage",
	"America/Honolulu",
	"Europe/Madrid",
	"Europe/Rome",
	"Europe/Amsterdam",
	"Europe/Stockholm",
	"Europe/Oslo",
	"Europe/Helsinki",
	"Europe/Warsaw",
	"Europe/Prague",
	"Europe/Vienna",
	"Europe/Zurich",
	"Europe/Athens",
	"Europe/Istanbul",
	"Europe/Lisbon",
	"Europe/Dublin",
	"Europe/Brussels",
	"Europe/Bucharest",
	"Europe/Budapest",
	"Europe/Kiev",
	"Africa/Johannesburg",
	"Africa/Nairobi",
	"Africa/Lagos",
	"Africa/Accra",
	"Africa/Casablanca",
	"Africa/Tunis",
	"Asia/Riyadh",
	"Asia/Tehran",
	"Asia/Karachi",
	"Asia/Dhaka",
	"Asia/Colombo",
	"Asia/Kathmandu",
	"Asia/Rangoon",
	"Asia/Jakarta",
	"Asia/Singapore",
	"Asia/Hong_Kong",
	"Asia/Taipei",
	"Asia/Kuala_Lumpur",
	"Asia/Manila",
	"Asia/Kabul",
	"Asia/Tashkent",
	"Asia/Almaty",
	"Asia/Yekaterinburg",
	"Asia/Novosibirsk",
	"Asia/Vladivostok",
	"Pacific/Fiji",
	"Pacific/Guam",
	"Pacific/Honolulu",
	"Pacific/Port_Moresby",
	"Pacific/Tahiti",
	"UTC",
}...)

// Search returns all known timezone strings containing the keyword (case-insensitive).
func Search(keyword string) []string {
	kw := strings.ToLower(keyword)
	var matches []string
	seen := map[string]bool{}

	for _, tz := range allTimezones {
		if seen[tz] {
			continue
		}
		if strings.Contains(strings.ToLower(tz), kw) {
			matches = append(matches, tz)
			seen[tz] = true
		}
	}
	return matches
}
