package assistants

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

// Sentinel errors returned by the assistants package.
var (
	// ErrNilRunner indicates that a nil *agents.Runner was passed.
	ErrNilRunner = errors.New("assistants: runner is nil")

	// ErrNilScheduler indicates that a nil *scheduler.Scheduler was passed.
	ErrNilScheduler = errors.New("assistants: scheduler is nil")

	// ErrNilBus indicates that a nil *events.Bus was passed.
	ErrNilBus = errors.New("assistants: event bus is nil")

	// ErrNilProvider indicates that a required ai.Provider is nil.
	ErrNilProvider = errors.New("assistants: provider is nil")

	// ErrInvalidConfig indicates that a routine, trigger, team, or router configuration is invalid.
	ErrInvalidConfig = errors.New("assistants: invalid configuration")

	// ErrDuplicateRoutine indicates that a scheduled routine ID is already registered for the tenant.
	ErrDuplicateRoutine = errors.New("assistants: duplicate routine")

	// ErrRoutineNotFound indicates that a scheduled routine ID was not found for the tenant.
	ErrRoutineNotFound = errors.New("assistants: routine not found")

	// ErrDuplicateTrigger indicates that an event trigger ID is already registered for the tenant.
	ErrDuplicateTrigger = errors.New("assistants: duplicate trigger")

	// ErrTriggerNotFound indicates that an event trigger ID was not found for the tenant.
	ErrTriggerNotFound = errors.New("assistants: trigger not found")

	// ErrNoSpecialists indicates that Supervisor execution has no matching specialists available.
	ErrNoSpecialists = errors.New("assistants: no specialists available")

	// ErrQualityThresholdNotMet indicates that Maker-Checker exhausted MaxRevisions below MinScore.
	ErrQualityThresholdNotMet = errors.New("assistants: maker-checker quality threshold not met")
)

// ContentHashSHA256 computes a normalized SHA-256 hex digest of content after
// trimming leading and trailing whitespace.
func ContentHashSHA256(content string) string {
	normalized := strings.TrimSpace(content)
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}
