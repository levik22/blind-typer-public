# Manual Letter Selection Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Select training letters by clicking the keyboard, without waiting for unlocks.
**Architecture:** Extend TrainerEngine with validated selection methods. Persist active letters through existing config fields; register keyboard click targets and invalidate its cache by selection content.
**Tech Stack:** Go, Ebitengine; no new dependencies.
**Spec:** docs/superpowers/specs/2026-11-03-letter-selection-design.md

## Global Constraints
- At least one selected letter, independently saved for EN/RU.
- Existing progress/config remains usable; no automatic additions.
- Speed Test remains unchanged.

## Review Focus
- Single-letter and consonant-only sets must generate valid exercises.
- ё must be available and remain in exercises when selected.
- Same-size replacement must refresh keyboard appearance.
- Statistics modal and Speed Test must not change selection.
- Returning to a language must restore its own selection.

### Task 1: Selection engine and state
**Files:** internal/trainer/progression.go, internal/trainer/progression_test.go, internal/state/state.go, internal/state/state_test.go
**Interfaces:** TrainerEngine.ToggleRune(r rune) bool; SelectAllRunes() bool; AppState.ToggleTrainerLetter(r rune); SelectAllTrainerLetters().
- [x] Add tests for subsets, validation, last-letter protection, ё, selection persistence and no automatic unlock.
- [x] Run tests and confirm failures, then implement selection and state integration.
- [x] Run trainer and state tests.

### Task 2: Keyboard UI and verification
**Files:** internal/ui/renderer.go, internal/ui/letter_selection_test.go, README.md, internal/config/config.go
- [x] Test real keyboard click registration, modal exclusion and cache refresh for equal-size selections.
- [x] Register letter click targets, add All letters and help text, invalidate cache by letter content.
- [x] Update README and config field comments.
- [x] Run go test ./..., go vet ./..., go build ./... and review diff.

## Verification

Trainer/state tests failed first on missing selection methods; UI click tests failed first on missing click targets. After implementation, go test ./..., go vet ./..., go build ./... and git diff --check passed. Independent read-only review reported no actionable correctness findings. Native preview screenshot verified layout; the computer-use click tool returned noWindowsAvailable, so real window clicks were not verified. Click dispatch is covered by renderer tests at 1x and 2x.
