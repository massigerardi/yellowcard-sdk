package main

import (
	"fmt"
	"os"
	"strings"
)

// loadEnvFile reads path and sets each KEY=VALUE pair with os.Setenv, unless
// the key is already present in the environment (even as an empty string).
// Blank lines and lines starting with # are skipped. A line splits at its
// first =, and the key and value are trimmed. Quotes, an export prefix and
// variable expansion are not handled. When a key appears twice, the first one
// wins. A missing file returns an error that wraps fs.ErrNotExist. Errors name
// the path and the 1-based line number, never the line's text.
//
// This file is byte-identical in every sandbox example, so an example can be
// copied out of the SDK module together with its main.go.
func loadEnvFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read env file: %w", err)
	}
	for index, rawLine := range strings.Split(string(content), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := parseEnvLine(line)
		if !ok {
			return fmt.Errorf("%s:%d: expected KEY=VALUE", path, index+1)
		}
		if _, present := os.LookupEnv(key); present {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("%s:%d: set variable: %w", path, index+1, err)
		}
	}
	return nil
}

// parseEnvLine splits line at its first = into a trimmed key and value. It
// reports false when there is no = or the key is empty.
func parseEnvLine(line string) (key, value string, ok bool) {
	key, value, found := strings.Cut(line, "=")
	key = strings.TrimSpace(key)
	if !found || key == "" {
		return "", "", false
	}
	return key, strings.TrimSpace(value), true
}
