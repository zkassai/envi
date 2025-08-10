package env

import (
	"os"
	"strings"
	"testing"
)

func TestHostname(t *testing.T) {
	// Get the hostname from our function.
	hostname, err := Hostname()
	if err != nil {
		t.Fatalf("Hostname() returned an error: %v", err)
	}

	// Get the hostname from the os package.
	osHostname, err := os.Hostname()
	if err != nil {
		// This is unlikely to happen if the previous call succeeded, but check anyway.
		t.Fatalf("os.Hostname() returned an error: %v", err)
	}

	// Compare the two.
	if hostname != osHostname {
		t.Errorf("Hostname() = %q, want %q", hostname, osHostname)
	}
}

func TestEnvironment(t *testing.T) {
	// Get the environment from our function.
	env := Environment()

	// Check that the returned slice is not empty.
	if len(env) == 0 {
		t.Fatal("Environment() returned an empty slice")
	}

	// Check that each string is in the "key=value" format.
	for _, v := range env {
		if !strings.Contains(v, "=") {
			t.Errorf("Environment() returned a string without '=': %q", v)
		}
	}

	// Check for a known environment variable.
	// We'll check for PATH, which should always be present.
	foundPath := false
	for _, v := range env {
		if strings.HasPrefix(v, "PATH=") {
			foundPath = true
			break
		}
	}
	if !foundPath {
		t.Error("Environment() did not return the PATH environment variable")
	}
}
