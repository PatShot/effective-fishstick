// Package env for creating pseudo-env variables.
package env

import "os"

func GetString(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}

	return fallback
}
