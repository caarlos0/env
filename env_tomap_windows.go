//go:build windows

package env

import "strings"

func toMap(env []string) map[string]string {
	r := map[string]string{}
	for _, e := range env {
		// A leading '=' belongs to a Windows key such as '=C:'.
		start := 0
		if strings.HasPrefix(e, "=") {
			start = 1
		}
		if i := strings.IndexByte(e[start:], '='); i >= 0 {
			i += start
			r[e[:i]] = e[i+1:]
		}
	}
	return r
}
