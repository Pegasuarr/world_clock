package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const favoritesFile = ".worldclock_favorites.json"

// Store manages a persistent list of favorite timezones.
type Store struct {
	favorites []string
	filePath  string
}

// New creates a Store and loads existing favorites from disk (if any).
func New() *Store {
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, favoritesFile)

	s := &Store{filePath: path}
	s.load()
	return s
}

// Add inserts a timezone into favorites. Returns false if already present.
func (s *Store) Add(zone string) bool {
	for _, f := range s.favorites {
		if f == zone {
			return false
		}
	}
	s.favorites = append(s.favorites, zone)
	s.save()
	return true
}

// Remove deletes a timezone from favorites. Returns false if not found.
func (s *Store) Remove(zone string) bool {
	for i, f := range s.favorites {
		if f == zone {
			s.favorites = append(s.favorites[:i], s.favorites[i+1:]...)
			s.save()
			return true
		}
	}
	return false
}

// List returns a copy of all saved favorites.
func (s *Store) List() []string {
	result := make([]string, len(s.favorites))
	copy(result, s.favorites)
	return result
}

// Count returns the number of saved favorites.
func (s *Store) Count() int {
	return len(s.favorites)
}

// load reads favorites from the JSON file on disk.
func (s *Store) load() {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return // File doesn't exist yet; start fresh
	}

	var saved []string
	if err := json.Unmarshal(data, &saved); err == nil {
		s.favorites = saved
	}
}

// save writes the current favorites list to disk as JSON.
func (s *Store) save() {
	data, err := json.MarshalIndent(s.favorites, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(s.filePath, data, 0644)
}
