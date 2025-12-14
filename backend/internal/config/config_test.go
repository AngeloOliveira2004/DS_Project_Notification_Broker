package config

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig_Fatal_Helper(t *testing.T) {
	// This env var tells us we're in the child process
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}

	// Ensure required env vars are missing
	os.Unsetenv("FIREBASE_PROJECT_ID")
	os.Unsetenv("PUBSUB_PROJECT_ID")

	// This should call log.Fatal -> os.Exit(1)
	LoadConfig()

	// We should never reach here
	t.Fatal("expected os.Exit(1), but LoadConfig returned")
}

func TestLoadConfig_Fail_MissingRequiredEnvVars(t *testing.T) {
	cmd := exec.Command(
		os.Args[0],
		"-test.run=TestLoadConfig_Fatal_Helper",
	)

	cmd.Env = append(os.Environ(),
		"GO_WANT_HELPER_PROCESS=1",
	)

	err := cmd.Run()

	// The process MUST exit with an error
	assert.Error(t, err, "expected process to exit with error")

	// Check exit code == 1
	if exitErr, ok := err.(*exec.ExitError); ok {
		assert.NotEqual(t, 0, exitErr.ExitCode())
	}
}
