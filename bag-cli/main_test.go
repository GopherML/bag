package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const exampleTrainingSet = "../examples/yes-no-training.yaml"

func TestMain(m *testing.M) {
	// Run the CLI with real process arguments, streams, and exit status while
	// letting go test collect coverage from the child process.
	if os.Getenv("BAG_CLI_TEST_PROCESS") == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func cliCommand(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0], args...)
	cmd.Env = append(cmd.Environ(), "BAG_CLI_TEST_PROCESS=1")
	return cmd
}

func TestCLIClassifiesFirstLine(t *testing.T) {
	cmd := cliCommand(t, "-training", exampleTrainingSet)
	cmd.Stdin = strings.NewReader("Oh yes.\nOh no.\n")
	got, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "yes" {
		t.Errorf("stdout = %q, want %q", got, "yes")
	}
}

func TestCLIInteractive(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sending an interrupt to a child process is unsupported on Windows")
	}

	cmd := cliCommand(t, "-training", exampleTrainingSet, "-interactive")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	if _, err := io.WriteString(stdin, "Oh yes.\nOh no.\n"); err != nil {
		t.Fatal(err)
	}

	want := "Training set loaded\nModel generated\n" +
		"Interactive mode is active. Type your input and press Enter:\n> yes\n> no\n"
	got := make([]byte, len(want))
	if n, err := io.ReadFull(stdout, got); err != nil {
		t.Fatalf("reading interactive output %q: %v", got[:n], err)
	}
	if string(got) != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	remaining, err := io.ReadAll(stdout)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("CLI did not exit cleanly on interrupt: %v", err)
	}
	if len(remaining) != 0 {
		t.Errorf("unexpected output after interrupt: %q", remaining)
	}
}

func TestCLITrainingErrors(t *testing.T) {
	tests := []struct {
		name, contents, wantError string
	}{
		{
			name:      "missing file",
			wantError: "error opening training set",
		},
		{
			name:      "invalid YAML",
			contents:  "config: [",
			wantError: "error loading training set",
		},
		{
			name:      "unsupported n-gram type",
			contents:  "config:\n  ngram-type: invalid\n",
			wantError: "error initializing from training set: invalid ngram-type, <invalid> is not supported",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "training.yaml")
			if tt.contents != "" {
				if err := os.WriteFile(path, []byte(tt.contents), 0600); err != nil {
					t.Fatal(err)
				}
			}

			got, err := cliCommand(t, "-training", path).Output()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
				t.Fatalf("process error = %v, want exit status 1", err)
			}
			if !strings.Contains(string(exitErr.Stderr), tt.wantError) {
				t.Errorf("stderr = %q, want it to contain %q", exitErr.Stderr, tt.wantError)
			}
			if len(got) != 0 {
				t.Errorf("unexpected stdout: %q", got)
			}
		})
	}
}
