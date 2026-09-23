package cli

import (
	"errors"
	"testing"
)

// Run/Fatal/exitError are the seam cmd/storygrapher/main.go's run() calls
// through (mirroring specscore-cli's cmd/specscore + internal/cli
// pattern). Execute (exercised extensively elsewhere in this package with
// injected writers) remains the one place output content is asserted on;
// these tests only need to prove the args[0]-stripping and exit-code
// mapping.

func TestRunSuccessReturnsNilError(t *testing.T) {
	if err := Run([]string{"storygrapher", "--project", samplePath, "stats"}); err != nil {
		t.Fatalf("expected nil error for a successful command, got %v", err)
	}
}

// A bare invocation (no subcommand) is an error, exit 2 — matching
// storygrapher/cli.py's required=True subparser (review finding minor #7).
// len(args) <= 1 means no subcommand args to strip past argv[0], so Run
// still exercises its own args[0]-stripping branch either way.
func TestRunNoArgsReturnsExitTwo(t *testing.T) {
	assertExitTwo := func(t *testing.T, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("expected an error for a bare invocation")
		}
		ec, ok := err.(*exitError)
		if !ok {
			t.Fatalf("expected *exitError, got %T (%v)", err, err)
		}
		if ec.ExitCode() != 2 {
			t.Fatalf("expected exit code 2, got %d", ec.ExitCode())
		}
	}
	assertExitTwo(t, Run([]string{"storygrapher"}))
	assertExitTwo(t, Run(nil))
}

func TestRunFailureReturnsExitError(t *testing.T) {
	err := Run([]string{"storygrapher", "--project", t.TempDir(), "stats"})
	if err == nil {
		t.Fatalf("expected an error for a project with no root-collections.yaml")
	}
	if err.Error() != "" {
		t.Fatalf("expected exitError's message to be empty (Execute already printed it), got %q", err.Error())
	}
	var ec interface{ ExitCode() int }
	if !errors.As(err, &ec) {
		t.Fatalf("expected an ExitCode()-carrying error, got %T", err)
	}
	if ec.ExitCode() != 2 {
		t.Fatalf("expected exit code 2, got %d", ec.ExitCode())
	}
}

func TestFatalNilIsNoOp(t *testing.T) {
	called := false
	orig := osExit
	osExit = func(int) { called = true }
	defer func() { osExit = orig }()

	Fatal(nil)
	if called {
		t.Fatalf("expected osExit not to be called for a nil error")
	}
}

func TestFatalExitCoderUsesItsCode(t *testing.T) {
	var gotCode int
	orig := osExit
	osExit = func(code int) { gotCode = code }
	defer func() { osExit = orig }()

	Fatal(&exitError{code: 2})
	if gotCode != 2 {
		t.Fatalf("expected osExit(2), got osExit(%d)", gotCode)
	}
}

func TestFatalPlainErrorDefaultsToExitOne(t *testing.T) {
	var gotCode int
	orig := osExit
	osExit = func(code int) { gotCode = code }
	defer func() { osExit = orig }()

	Fatal(errors.New("boom"))
	if gotCode != 1 {
		t.Fatalf("expected osExit(1) for a plain error, got osExit(%d)", gotCode)
	}
}
