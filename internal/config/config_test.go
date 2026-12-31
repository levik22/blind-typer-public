package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigMigratesBundleSettings(t *testing.T) {
	legacyPath := filepath.Join(t.TempDir(), ConfigFileName)
	path := filepath.Join(t.TempDir(), ConfigFileName)
	legacy := DefaultConfig()
	legacy.Language = "ru"
	legacy.Stats.TotalSessions = 12
	if err := legacy.save(legacyPath); err != nil {
		t.Fatal(err)
	}

	got := loadConfig(path, legacyPath)
	if got.Language != "ru" || got.Stats.TotalSessions != 12 {
		t.Fatalf("unexpected migrated settings: language %q, sessions %d", got.Language, got.Stats.TotalSessions)
	}

	legacy.Stats.TotalSessions = 3
	if err := legacy.save(legacyPath); err != nil {
		t.Fatal(err)
	}
	if got := loadConfig(path, legacyPath); got.Stats.TotalSessions != 12 {
		t.Fatalf("existing user settings were replaced: got %d sessions", got.Stats.TotalSessions)
	}
}

func TestRecordSession(t *testing.T) {
	cfg := DefaultConfig()

	rec1 := SessionRecord{
		Timestamp:   "2026-10-15 21:00",
		Mode:        "Speed Test",
		Language:    "en",
		WPM:         50.0,
		Accuracy:    96.0,
		DurationSec: 30,
		TotalChars:  120,
	}

	cfg.RecordSession(rec1)

	if cfg.Stats.TotalSessions != 1 {
		t.Fatalf("expected 1 session, got %d", cfg.Stats.TotalSessions)
	}
	if cfg.Stats.BestWPM != 50.0 {
		t.Fatalf("expected best WPM 50.0, got %f", cfg.Stats.BestWPM)
	}
	if cfg.Stats.AvgWPM != 50.0 {
		t.Fatalf("expected avg WPM 50.0, got %f", cfg.Stats.AvgWPM)
	}
	if cfg.Stats.AvgAccuracy != 96.0 {
		t.Fatalf("expected avg Accuracy 96.0, got %f", cfg.Stats.AvgAccuracy)
	}

	rec2 := SessionRecord{
		Timestamp:   "2026-10-15 21:05",
		Mode:        "Speed Test",
		Language:    "en",
		WPM:         70.0,
		Accuracy:    98.0,
		DurationSec: 30,
		TotalChars:  160,
	}

	cfg.RecordSession(rec2)

	if cfg.Stats.TotalSessions != 2 {
		t.Fatalf("expected 2 sessions, got %d", cfg.Stats.TotalSessions)
	}
	if cfg.Stats.BestWPM != 70.0 {
		t.Fatalf("expected best WPM 70.0, got %f", cfg.Stats.BestWPM)
	}
	if cfg.Stats.AvgWPM != 60.0 {
		t.Fatalf("expected avg WPM 60.0, got %f", cfg.Stats.AvgWPM)
	}
	if cfg.Stats.AvgAccuracy != 97.0 {
		t.Fatalf("expected avg Accuracy 97.0, got %f", cfg.Stats.AvgAccuracy)
	}
	if len(cfg.Stats.RecentSessions) != 2 {
		t.Fatalf("expected 2 recent sessions, got %d", len(cfg.Stats.RecentSessions))
	}
}

func TestUpdateLetterStat(t *testing.T) {
	cfg := DefaultConfig()

	cfg.UpdateLetterStat("en", "a", 45.0, 95.0, 10, 9)
	stat, ok := cfg.Stats.LetterStatsEN["a"]
	if !ok {
		t.Fatalf("letter 'a' not found in stats")
	}
	if stat.TotalHits != 10 || stat.CorrectHits != 9 {
		t.Fatalf("unexpected hits: %d/%d", stat.CorrectHits, stat.TotalHits)
	}
	if stat.Accuracy != 90.0 {
		t.Fatalf("expected 90%% accuracy, got %f", stat.Accuracy)
	}

	// Update with another hit
	cfg.UpdateLetterStat("en", "a", 55.0, 100.0, 10, 10)
	stat = cfg.Stats.LetterStatsEN["a"]
	if stat.TotalHits != 20 || stat.CorrectHits != 19 {
		t.Fatalf("unexpected updated hits: %d/%d", stat.CorrectHits, stat.TotalHits)
	}
	if stat.Accuracy != 95.0 {
		t.Fatalf("expected 95%% accuracy, got %f", stat.Accuracy)
	}
	if stat.BestWPM != 55.0 {
		t.Fatalf("expected best WPM 55.0, got %f", stat.BestWPM)
	}
}

func TestConfigSaveAndLoad(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "blindtyper_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	origCfg := DefaultConfig()
	origCfg.RecordSession(SessionRecord{
		Timestamp: "2026-10-15 21:00",
		Mode:      "Trainer",
		Language:  "ru",
		WPM:       42.5,
		Accuracy:  98.2,
	})

	testFile := filepath.Join(tmpDir, "config.json")
	data, err := json.MarshalIndent(origCfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(testFile, data, 0644); err != nil {
		t.Fatal(err)
	}

	readBytes, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatal(err)
	}
	loadedCfg := DefaultConfig()
	if err := json.Unmarshal(readBytes, loadedCfg); err != nil {
		t.Fatal(err)
	}

	if loadedCfg.Stats.TotalSessions != 1 {
		t.Fatalf("expected 1 session loaded, got %d", loadedCfg.Stats.TotalSessions)
	}
	if loadedCfg.Stats.BestWPM != 42.5 {
		t.Fatalf("expected best WPM 42.5, got %f", loadedCfg.Stats.BestWPM)
	}
}
