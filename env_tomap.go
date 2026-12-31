//go:build !windows

package env

import "strings"

func toMap(env []string) map[string]string {
	r := make(map[string]string, len(env))
	for _, e := range env {
		if key, value, ok := strings.Cut(e, "="); ok {
			r[key] = value
		}
	}
	return r
}
