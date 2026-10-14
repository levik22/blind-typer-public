package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

const ConfigFileName = "config.json"

type Config struct {
	Language    string             `json:"language"`     // "en" or "ru"
	Mode        string             `json:"mode"`         // "test" or "trainer"
	TestSubMode string             `json:"test_submode"` // "time" or "words"
	TimeLimit   int                `json:"time_limit"`   // 15, 30, 60
	WordLimit   int                `json:"word_limit"`   // 10, 25, 50, 100
	TargetWPM   float64            `json:"target_wpm"`   // e.g. 35.0
	UnlockedEN  []string           `json:"unlocked_en"`  // unlocked runes for EN trainer
	UnlockedRU  []string           `json:"unlocked_ru"`  // unlocked runes for RU trainer
	HighScores  map[string]float64 `json:"high_scores"`  // mode key -> best WPM
	mu          sync.Mutex         `json:"-"`
}

func DefaultConfig() *Config {
	return &Config{
		Language:    "en",
		Mode:        "trainer",
		TestSubMode: "time",
		TimeLimit:   30,
		WordLimit:   25,
		TargetWPM:   35.0,
		UnlockedEN:  []string{"e", "n", "i", "t", "r", "l"},
		UnlockedRU:  []string{"о", "а", "е", "и", "н", "т"},
		HighScores:  make(map[string]float64),
	}
}

// GetConfigFilePath returns absolute path to config file (either next to executable or in ~/.config/blindtyper).
func GetConfigFilePath() string {
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		p := filepath.Join(exeDir, ConfigFileName)
		testP := filepath.Join(exeDir, ".config_test")
		if err := os.WriteFile(testP, []byte(""), 0644); err == nil {
			_ = os.Remove(testP)
			return p
		}
	}
	if dir, err := os.UserConfigDir(); err == nil {
		appDir := filepath.Join(dir, "blindtyper")
		_ = os.MkdirAll(appDir, 0755)
		return filepath.Join(appDir, ConfigFileName)
	}
	return ConfigFileName
}

// LoadConfig reads config from local file or returns defaults.
func LoadConfig() *Config {
	cfg := DefaultConfig()
	path := GetConfigFilePath()

	data, err := os.ReadFile(path)
	if err != nil {
		// If file doesn't exist, create it with defaults
		_ = cfg.Save()
		return cfg
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return DefaultConfig()
	}

	// Guarantee defaults if arrays are empty
	if len(cfg.UnlockedEN) == 0 {
		cfg.UnlockedEN = []string{"e", "n", "i", "t", "r", "l"}
	}
	if len(cfg.UnlockedRU) == 0 {
		cfg.UnlockedRU = []string{"о", "а", "е", "и", "н", "т"}
	}
	if cfg.TargetWPM <= 0 {
		cfg.TargetWPM = 35.0
	}
	if cfg.HighScores == nil {
		cfg.HighScores = make(map[string]float64)
	}

	return cfg
}

// Save writes the config to disk in a thread-safe manner.
func (c *Config) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	path := GetConfigFilePath()
	tmpFile := path + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmpFile, filepath.Clean(path))
}
