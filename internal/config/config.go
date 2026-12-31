package config

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

const ConfigFileName = "config.json"

type SessionRecord struct {
	Timestamp   string  `json:"timestamp"` // e.g. "15.10 21:45"
	Mode        string  `json:"mode"`      // "Speed Test" or "Trainer"
	Language    string  `json:"language"`  // "EN" or "RU"
	SubMode     string  `json:"submode"`   // "30s", "25 words", "Trainer"
	WPM         float64 `json:"wpm"`
	RawWPM      float64 `json:"raw_wpm"`
	Accuracy    float64 `json:"accuracy"`
	DurationSec float64 `json:"duration_sec"`
	Errors      int     `json:"errors"`
	TotalChars  int     `json:"total_chars"`
}

type LetterStatRecord struct {
	Letter      string  `json:"letter"`
	AvgWPM      float64 `json:"avg_wpm"`
	BestWPM     float64 `json:"best_wpm"`
	Accuracy    float64 `json:"accuracy"`
	TotalHits   int     `json:"total_hits"`
	CorrectHits int     `json:"correct_hits"`
}

type UserStats struct {
	TotalSessions   int                         `json:"total_sessions"`
	TotalCharacters int                         `json:"total_characters"`
	TotalTimeSec    float64                     `json:"total_time_sec"`
	BestWPM         float64                     `json:"best_wpm"`
	AvgWPM          float64                     `json:"avg_wpm"`
	AvgAccuracy     float64                     `json:"avg_accuracy"`
	RecentSessions  []SessionRecord             `json:"recent_sessions"`
	LetterStatsEN   map[string]LetterStatRecord `json:"letter_stats_en"`
	LetterStatsRU   map[string]LetterStatRecord `json:"letter_stats_ru"`
}

type Config struct {
	Language    string             `json:"language"`     // "en" or "ru"
	Mode        string             `json:"mode"`         // "test" or "trainer"
	TestSubMode string             `json:"test_submode"` // "time" or "words"
	TimeLimit   int                `json:"time_limit"`   // 15, 30, 60
	WordLimit   int                `json:"word_limit"`   // 10, 25, 50, 100
	TargetWPM   float64            `json:"target_wpm"`   // e.g. 35.0
	Punctuation bool               `json:"punctuation"`  // whether punctuation is enabled in speed test
	UnlockedEN  []string           `json:"unlocked_en"`  // selected letters for EN trainer (legacy JSON key)
	UnlockedRU  []string           `json:"unlocked_ru"`  // selected letters for RU trainer (legacy JSON key)
	HighScores  map[string]float64 `json:"high_scores"`  // mode key -> best WPM
	Stats       UserStats          `json:"stats"`        // persistent learning progress & stats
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
		Punctuation: false,
		UnlockedEN:  []string{"e", "n", "i", "t", "r", "l"},
		UnlockedRU:  []string{"о", "а", "е", "и", "н", "т"},
		HighScores:  make(map[string]float64),
		Stats: UserStats{
			RecentSessions: make([]SessionRecord, 0),
			LetterStatsEN:  make(map[string]LetterStatRecord),
			LetterStatsRU:  make(map[string]LetterStatRecord),
		},
	}
}

// GetConfigFilePath returns the location of the writable settings file.
func GetConfigFilePath() string {
	path, _ := configFilePaths()
	return path
}

func configFilePaths() (path, legacyPath string) {
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		p := filepath.Join(exeDir, ConfigFileName)
		contents := filepath.Dir(exeDir)
		if runtime.GOOS == "darwin" && filepath.Base(exeDir) == "MacOS" &&
			filepath.Base(contents) == "Contents" &&
			strings.EqualFold(filepath.Ext(filepath.Dir(contents)), ".app") {
			return userConfigFilePath(), p
		}
		if f, err := os.CreateTemp(exeDir, ".config-test-*"); err == nil {
			_ = f.Close()
			_ = os.Remove(f.Name())
			return p, ""
		}
	}
	return userConfigFilePath(), ""
}

func userConfigFilePath() string {
	if dir, err := os.UserConfigDir(); err == nil {
		appDir := filepath.Join(dir, "blindtyper")
		_ = os.MkdirAll(appDir, 0755)
		return filepath.Join(appDir, ConfigFileName)
	}
	return ConfigFileName
}

// LoadConfig reads config from local file or returns defaults.
func LoadConfig() *Config {
	return loadConfig(configFilePaths())
}

func loadConfig(path, legacyPath string) *Config {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	migrate := os.IsNotExist(err) && legacyPath != ""
	if migrate {
		data, err = os.ReadFile(legacyPath)
	}
	if err != nil {
		// If file doesn't exist, create it with defaults
		if os.IsNotExist(err) {
			_ = cfg.save(path)
		}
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
	if cfg.Stats.RecentSessions == nil {
		cfg.Stats.RecentSessions = make([]SessionRecord, 0)
	}
	if cfg.Stats.LetterStatsEN == nil {
		cfg.Stats.LetterStatsEN = make(map[string]LetterStatRecord)
	}
	if cfg.Stats.LetterStatsRU == nil {
		cfg.Stats.LetterStatsRU = make(map[string]LetterStatRecord)
	}

	if migrate {
		_ = cfg.save(path)
	}
	return cfg
}

// Save writes the config to disk in a thread-safe manner.
func (c *Config) Save() error {
	return c.save(GetConfigFilePath())
}

func (c *Config) save(path string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	tmpFile := path + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmpFile, filepath.Clean(path))
}

// RecordSession adds a completed test/trainer session and updates aggregate metrics.
func (c *Config) RecordSession(rec SessionRecord) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Stats.TotalSessions++
	c.Stats.TotalCharacters += rec.TotalChars
	c.Stats.TotalTimeSec += rec.DurationSec

	if rec.WPM > c.Stats.BestWPM {
		c.Stats.BestWPM = math.Round(rec.WPM*10) / 10
	}

	// Update running averages
	if c.Stats.TotalSessions == 1 {
		c.Stats.AvgWPM = math.Round(rec.WPM*10) / 10
		c.Stats.AvgAccuracy = math.Round(rec.Accuracy*10) / 10
	} else {
		n := float64(c.Stats.TotalSessions)
		c.Stats.AvgWPM = math.Round((((c.Stats.AvgWPM*(n-1))+rec.WPM)/n)*10) / 10
		c.Stats.AvgAccuracy = math.Round((((c.Stats.AvgAccuracy*(n-1))+rec.Accuracy)/n)*10) / 10
	}

	// Prepend to recent sessions, keep last 30
	c.Stats.RecentSessions = append([]SessionRecord{rec}, c.Stats.RecentSessions...)
	if len(c.Stats.RecentSessions) > 30 {
		c.Stats.RecentSessions = c.Stats.RecentSessions[:30]
	}
}

// UpdateLetterStat records metrics for a specific letter.
func (c *Config) UpdateLetterStat(lang string, letter string, wpm, acc float64, hits, correctHits int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var targetMap map[string]LetterStatRecord
	if lang == "ru" {
		if c.Stats.LetterStatsRU == nil {
			c.Stats.LetterStatsRU = make(map[string]LetterStatRecord)
		}
		targetMap = c.Stats.LetterStatsRU
	} else {
		if c.Stats.LetterStatsEN == nil {
			c.Stats.LetterStatsEN = make(map[string]LetterStatRecord)
		}
		targetMap = c.Stats.LetterStatsEN
	}

	existing, exists := targetMap[letter]
	if !exists {
		existing = LetterStatRecord{Letter: letter}
	}
	existing.TotalHits += hits
	existing.CorrectHits += correctHits
	if existing.TotalHits > 0 {
		existing.Accuracy = math.Round((float64(existing.CorrectHits)/float64(existing.TotalHits))*1000) / 10
	} else {
		existing.Accuracy = acc
	}
	if wpm > existing.BestWPM {
		existing.BestWPM = math.Round(wpm*10) / 10
	}
	if existing.AvgWPM <= 0 {
		existing.AvgWPM = math.Round(wpm*10) / 10
	} else if wpm > 0 {
		existing.AvgWPM = math.Round((existing.AvgWPM*0.7+wpm*0.3)*10) / 10
	}

	targetMap[letter] = existing
}
