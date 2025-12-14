package db

import (
	"testing"
	"time"
	"os"
	"os/exec"
	"github.com/stretchr/testify/assert"
)

func TestParseTimestamp_ValidRFC3339(t *testing.T) {
	ts := "2024-01-01T10:00:00Z"

	parsed := ParseTimestamp(ts)

	assert.False(t, parsed.IsZero())
	assert.Equal(t, time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC), parsed)
}

func TestParseTimestamp_InvalidString(t *testing.T) {
	parsed := ParseTimestamp("not-a-time")

	assert.True(t, parsed.IsZero())
}

func TestParseTimestamp_EmptyString(t *testing.T) {
	parsed := ParseTimestamp("")

	assert.True(t, parsed.IsZero())
}

func TestNewDB_Fatal_Helper(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}

	// Invalid project ID -> Firestore client creation will fail
	NewDB("invalid-project-id")

	t.Fatal("expected os.Exit(1)")
}

func TestNewDB_Fatal(t *testing.T) {
	cmd := exec.Command(
		os.Args[0],
		"-test.run=TestNewDB_Fatal_Helper",
	)

	cmd.Env = append(os.Environ(),
		"GO_WANT_HELPER_PROCESS=1",
	)

	err := cmd.Run()

	assert.Error(t, err, "expected process to exit with error")

	if exitErr, ok := err.(*exec.ExitError); ok {
		assert.NotEqual(t, 0, exitErr.ExitCode())
	}
}
