package cliInterface

import (
	"flag"
	"os"
	"testing"
)

func TestGetInputFlags_Valid(t *testing.T) {
	// Save original state
	origArgs := os.Args
	origCommandLine := flag.CommandLine
	defer func() {
		os.Args = origArgs
		flag.CommandLine = origCommandLine
	}()

	// Reset global flag set
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	os.Args = []string{
		"cmd",
		"-port=9090",
		"-origin=http://localhost:9000",
	}

	port, origin := GetInputFlags()

	if port != 9090 {
		t.Fatalf("expected port 9090, got %d", port)
	}

	if origin != "http://localhost:9000" {
		t.Fatalf("unexpected origin: %s", origin)
	}
}
func TestGetInputFlags_DefaultPort(t *testing.T) {
	origArgs := os.Args
	origCommandLine := flag.CommandLine
	defer func() {
		os.Args = origArgs
		flag.CommandLine = origCommandLine
	}()

	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	os.Args = []string{
		"cmd",
		"-origin=http://example.com",
	}

	port, origin := GetInputFlags()

	if port != 8080 {
		t.Fatalf("expected default port 8080, got %d", port)
	}

	if origin != "http://example.com" {
		t.Fatalf("unexpected origin: %s", origin)
	}
}
func TestGetInputFlags_MissingOrigin(t *testing.T) {
	origArgs := os.Args
	origCommandLine := flag.CommandLine
	defer func() {
		os.Args = origArgs
		flag.CommandLine = origCommandLine
	}()

	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	os.Args = []string{
		"cmd",
		"-port=8080",
	}

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic when origin is missing")
		}
	}()

	GetInputFlags()
}
