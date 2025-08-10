// Package env provides functions for retrieving environment information.
package env

import "os"

// Hostname returns the host name reported by the kernel.
// It wraps the os.Hostname function, returning any error encountered.
func Hostname() (string, error) {
	return os.Hostname()
}

// Environment returns a copy of strings representing the environment,
// in the form "key=value".
func Environment() []string {
	return os.Environ()
}
