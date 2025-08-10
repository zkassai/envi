# Go Env

This project provides a simple Go package for retrieving environment information.

## Package `env`

The `env` package provides functions to get the hostname and the environment variables.

### Functions

- `Hostname() (string, error)`: Returns the host name reported by the kernel.
- `Environment() []string`: Returns a copy of strings representing the environment, in the form "key=value".

## Usage

```go
package main

import (
	"fmt"
	"log"

	"env/env"
)

func main() {
	// Get the hostname.
	hostname, err := env.Hostname()
	if err != nil {
		log.Fatalf("could not get hostname: %v", err)
	}
	fmt.Printf("Hostname: %s\n", hostname)

	// Get the environment variables.
	for _, envVar := range env.Environment() {
		fmt.Println(envVar)
	}
}
```
