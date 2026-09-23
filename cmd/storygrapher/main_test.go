package main

import (
	"errors"
	"os"
	"os/exec"
	"testing"
)

// ---------- in-process tests (provide coverage) ----------

func TestRun_Success(t *testing.T) {
	called := false
	runFn := func([]string) error { called = true; return nil }
	fatalFn := func(error) { t.Fatal("fatalFn should not be called on success") }

	run([]string{"storygrapher", "--help"}, runFn, fatalFn)
	if !called {
		t.Error("runFn was not called")
	}
}

func TestRun_Error(t *testing.T) {
	wantErr := errors.New("boom")
	var gotErr error
	runFn := func([]string) error { return wantErr }
	fatalFn := func(err error) { gotErr = err }

	run([]string{"storygrapher", "bad"}, runFn, fatalFn)
	if gotErr != wantErr {
		t.Errorf("fatalFn got %v, want %v", gotErr, wantErr)
	}
}

func TestMain_CallsRun(t *testing.T) {
	orig := os.Args
	defer func() { os.Args = orig }()
	os.Args = []string{"storygrapher", "--help"}
	main() // exercises the real main → run → cli.Run/cli.Fatal wiring
}

// ---------- subprocess tests (validate real binary behavior) ----------

func TestMain_HelpExitsZero(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin, "--help")
	if err := cmd.Run(); err != nil {
		t.Fatalf("storygrapher --help exited non-zero: %v", err)
	}
}

func TestMain_VersionExitsZero(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin, "--version")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("storygrapher --version exited non-zero: %v", err)
	}
	if len(out) == 0 {
		t.Error("--version produced no output")
	}
}

func TestMain_UnknownCommandExitsNonZero(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin, "nonexistent-command-xyz")
	err := cmd.Run()
	if err == nil {
		t.Error("expected non-zero exit for unknown command")
	}
}

// storygrapher/cli.py's argparse required a subcommand and exited 2 when
// none was given; the real binary must too (review finding minor #7).
func TestMain_NoSubcommandExitsTwo(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin)
	err := cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected an *exec.ExitError, got %v", err)
	}
	if exitErr.ExitCode() != 2 {
		t.Fatalf("expected exit code 2, got %d", exitErr.ExitCode())
	}
}

func buildBinary(t *testing.T) string {
	t.Helper()
	bin := t.TempDir() + "/storygrapher-test"
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = "."
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	return bin
}
