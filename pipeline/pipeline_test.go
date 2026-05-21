package pipeline

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestProcess_FilterByLevel(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"2024-01-01 INFO server started",
		"2024-01-01 ERROR connection refused",
		"2024-01-01 WARN disk space low",
		"2024-01-01 ERROR timeout exceeded",
		"2024-01-01 INFO request received",
	}, "\n"))

	result := Process(context.Background(), input, "ERROR")

	assert.Equal(t, []string{
		"[ERROR] 2024-01-01 ERROR connection refused",
		"[ERROR] 2024-01-01 ERROR timeout exceeded",
	}, result)
}

func TestProcess_WarnLevel(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"INFO server started",
		"WARN disk space low",
		"ERROR connection refused",
	}, "\n"))

	result := Process(context.Background(), input, "WARN")

	assert.Equal(t, []string{"[WARN] WARN disk space low"}, result)
}

func TestProcess_NoMatches(t *testing.T) {
	input := strings.NewReader("2024-01-01 INFO server started")
	result := Process(context.Background(), input, "ERROR")
	assert.Empty(t, result)
}

func TestProcess_EmptyInput(t *testing.T) {
	result := Process(context.Background(), strings.NewReader(""), "ERROR")
	assert.Empty(t, result)
}

func TestProcess_AllMatch(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"ERROR first failure",
		"ERROR second failure",
		"ERROR third failure",
	}, "\n"))
	result := Process(context.Background(), input, "ERROR")
	assert.Len(t, result, 3)
}

func TestProcess_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	input := strings.NewReader(strings.Join([]string{
		"ERROR first failure",
		"ERROR second failure",
		"ERROR third failure",
	}, "\n"))

	result := Process(ctx, input, "ERROR")
	assert.Less(t, len(result), 3, "should return partial results on cancellation")
}
