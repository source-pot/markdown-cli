package main

import (
	"fmt"
	"io"
	"os"
)

// readSource returns markdown content from a file path, or from stdin when
// path is empty or "-".
func readSource(path string) ([]byte, error) {
	if path == "" || path == "-" {
		return io.ReadAll(os.Stdin)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return data, nil
}
