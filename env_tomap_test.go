//go:build !windows

package env

import "testing"

func TestUnix(t *testing.T) {
	envVars := []string{":=/test/unix", "PATH=:/test_val1:/test_val2", "VAR=REGULARVAR", "FOO=", "BAR", "TOKEN=a=b", "VAR=last"}
	result := ToMap(envVars)
	isEqual(t, map[string]string{
		":":     "/test/unix",
		"PATH":  ":/test_val1:/test_val2",
		"VAR":   "last",
		"TOKEN": "a=b",
		"FOO":   "",
	}, result)
}

func BenchmarkParseEnvironment(b *testing.B) {
	type config struct {
		Host string `env:"APP_HOST"`
		Port int    `env:"APP_PORT"`
	}
	b.Setenv("APP_HOST", "localhost")
	b.Setenv("APP_PORT", "8080")
	b.ReportAllocs()
	for b.Loop() {
		var cfg config
		if err := Parse(&cfg); err != nil {
			b.Fatal(err)
		}
	}
}
