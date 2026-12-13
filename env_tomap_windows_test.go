//go:build windows

package env

import "testing"

// On Windows, environment variables can start with '='.
// This test verifies this behavior without relying on a Windows environment.
// See env_windows.go in the Go source: https://github.com/golang/go/blob/master/src/syscall/env_windows.go#L58
func TestToMapWindows(t *testing.T) {
	envVars := []string{"=::=::\\", "=C:=C:\\test", "VAR=REGULARVAR", "FOO=", "BAR", "EXPR=x=y", "", "=", "=D:"}
	result := ToMap(envVars)
	isEqual(t, map[string]string{
		"=::":  "::\\",
		"=C:":  "C:\\test",
		"VAR":  "REGULARVAR",
		"FOO":  "",
		"EXPR": "x=y",
	}, result)
}

func BenchmarkToMapWindows(b *testing.B) {
	vars := []string{"=C:=C:\\work", "PATH=C:\\bin", "FOO=", "BAR=x=y", "NAME=value"}
	b.ReportAllocs()
	for b.Loop() {
		ToMap(vars)
	}
}
