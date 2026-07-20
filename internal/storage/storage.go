package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

type State struct {
	SeenASINs    map[string]bool `json:"seen_asins"`    // Key: "asin:domain"
	Availability map[string]bool `json:"availability"`  // Key: "asin:domain"
}

type Store struct {
	filePath string
	mu       sync.Mutex
	state    *State
}

func NewStore(filePath string) *Store {
	return &Store{
		filePath: filePath,
		state: &State{
			SeenASINs:    make(map[string]bool),
			Availability: make(map[string]bool),
		},
	}
}

// Load loads the state from the JSON file. If the file doesn't exist, it creates it with an empty state.
func (s *Store) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.Open(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return s.saveLocked()
		}
		return fmt.Errorf("failed to open state file: %w", err)
	}
	defer file.Close()

	var state State
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&state); err != nil {
		// If decoding failed (e.g. empty file), initialize empty state
		s.state = &State{
			SeenASINs:    make(map[string]bool),
			Availability: make(map[string]bool),
		}
		return nil
	}

	if state.SeenASINs == nil {
		state.SeenASINs = make(map[string]bool)
	}
	if state.Availability == nil {
		state.Availability = make(map[string]bool)
	}

	s.state = &state
	return nil
}

// Save saves the current state to the JSON file.
func (s *Store) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked()
}

func (s *Store) saveLocked() error {
	file, err := os.Create(s.filePath)
	if err != nil {
		return fmt.Errorf("failed to create state file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(s.state); err != nil {
		return fmt.Errorf("failed to encode state file: %w", err)
	}
	return nil
}

// IsSeen checks if a product ASIN has been seen before on a domain.
func (s *Store) IsSeen(asin, domain string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := fmt.Sprintf("%s:%s", asin, domain)
	return s.state.SeenASINs[key]
}

// MarkSeen marks an ASIN as seen.
func (s *Store) MarkSeen(asin, domain string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := fmt.Sprintf("%s:%s", asin, domain)
	s.state.SeenASINs[key] = true
}

// GetAvailability returns the last known availability. Returns ok=false if not tracked yet.
func (s *Store) GetAvailability(asin, domain string) (bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := fmt.Sprintf("%s:%s", asin, domain)
	val, ok := s.state.Availability[key]
	return val, ok
}

// SetAvailability sets the availability status of a product.
func (s *Store) SetAvailability(asin, domain string, available bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := fmt.Sprintf("%s:%s", asin, domain)
	s.state.Availability[key] = available
}

// MarkSeenAndSave marks an ASIN as seen and immediately saves the state atomically.
func (s *Store) MarkSeenAndSave(asin, domain string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := fmt.Sprintf("%s:%s", asin, domain)
	s.state.SeenASINs[key] = true
	return s.saveLocked()
}

// SetAvailabilityAndSave sets the availability status of a product and immediately saves the state atomically.
func (s *Store) SetAvailabilityAndSave(asin, domain string, available bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := fmt.Sprintf("%s:%s", asin, domain)
	s.state.Availability[key] = available
	return s.saveLocked()
}
