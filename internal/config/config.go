package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

type Config struct {
	SearchIntervalMinutes  int      `json:"search_interval_minutes"`
	MonitorIntervalMinutes int      `json:"monitor_interval_minutes"`
	DiscordWebhookURL      string   `json:"discord_webhook_url"`
	DiscordUserMention     string   `json:"discord_user_mention"`
	EnableSearch           *bool    `json:"enable_search"`
	EnableMonitor          *bool    `json:"enable_monitor"`
	Domains                []string `json:"domains"`
	SearchQueries          []string `json:"search_queries"`
	MonitoredURLs          []string `json:"monitored_urls"`
}

type Manager struct {
	filePath   string
	mu         sync.RWMutex
	config     *Config
	lastMod    time.Time
}

func NewManager(filePath string) *Manager {
	return &Manager{
		filePath: filePath,
	}
}

// Load loads the config file. If it hasn't changed since the last load, it returns the cached config.
func (m *Manager) Load() (*Config, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	info, err := os.Stat(m.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat config file: %w", err)
	}

	modTime := info.ModTime()
	if m.config != nil && !modTime.After(m.lastMod) {
		// File hasn't changed, return cached
		return m.config, nil
	}

	// Reload config
	file, err := os.Open(m.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var cfg Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("failed to decode config file: %w", err)
	}

	// Set default values if empty or invalid
	if cfg.SearchIntervalMinutes <= 0 {
		cfg.SearchIntervalMinutes = 15
	}
	if cfg.MonitorIntervalMinutes <= 0 {
		cfg.MonitorIntervalMinutes = 5
	}
	if len(cfg.Domains) == 0 {
		cfg.Domains = []string{"pl"}
	}
	// Default enable_search and enable_monitor to true if not explicitly set
	trueVal := true
	if cfg.EnableSearch == nil {
		cfg.EnableSearch = &trueVal
	}
	if cfg.EnableMonitor == nil {
		cfg.EnableMonitor = &trueVal
	}

	m.config = &cfg
	m.lastMod = modTime

	return m.config, nil
}

// Get returns the currently loaded configuration thread-safely.
func (m *Manager) Get() *Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config
}
