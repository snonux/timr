package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"git.buetow.org/timr/internal/timer"
)

// stateFileEnv makes the test binary act as timr on the given state file,
// because the exit code can only be observed from outside the process.
const stateFileEnv = "TIMR_TEST_STATE_FILE"

func TestMain(m *testing.M) {
	if path := os.Getenv(stateFileEnv); path != "" {
		timer.SetStateFilePathOverride(path)
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// TestStartAndContinue requires a visible failure when the timer cannot be
// saved. The succeeding cases make sure that an unwritable state is only an
// error when there is something to save.
func TestStartAndContinue(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can save despite read-only permissions")
	}
	const (
		atZero    = `{}`
		paused    = `{"ElapsedTime": 300000000000}` // 5 minutes
		saveError = "Error: error saving state: "
	)
	tests := []struct {
		name, command, state string
		writable             bool
		wantCode             int
		wantOutput           string
	}{
		{"start unwritable", "start", atZero, false, 1, saveError},
		{"cont unwritable", "cont", paused, false, 1, saveError},
		{"continue unwritable", "continue", paused, false, 1, saveError},
		{"continue unwritable at zero", "continue", atZero, false, 0, "Timer is at 0, cannot continue."},
		{"start writable", "start", atZero, true, 0, "Timer started."},
		{"continue writable", "continue", paused, true, 0, "Timer continued."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // each case has its own process and state file
			cmd := exec.Command(os.Args[0], tt.command)
			cmd.Env = append(os.Environ(), stateFileEnv+"="+writeState(t, tt.state, tt.writable))
			// The error is redundant: the exit code is -1 if timr did not run.
			output, _ := cmd.CombinedOutput()
			code := cmd.ProcessState.ExitCode()
			if code != tt.wantCode || !strings.Contains(string(output), tt.wantOutput) {
				t.Errorf("timr %s: exit %d, output %q; want exit %d, output containing %q",
					tt.command, code, output, tt.wantCode, tt.wantOutput)
			}
		})
	}
}

// writeState creates a state file and returns its path. Unless writable, the
// file and its directory are read-only, so it can be neither changed nor replaced.
func writeState(t *testing.T, state string, writable bool) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "state")
	if err := os.WriteFile(path, []byte(state), 0o644); err != nil {
		t.Fatal(err)
	}
	if !writable {
		// TempDir can only remove the file from a writable directory.
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		if err := errors.Join(os.Chmod(path, 0o444), os.Chmod(dir, 0o555)); err != nil {
			t.Fatal(err)
		}
	}
	return path
}
