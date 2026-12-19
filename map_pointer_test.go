package env

import "testing"

func TestParseMapPointerValues(t *testing.T) {
	type config struct {
		Values map[string]*string `env:"VALUES"`
	}

	var cfg config
	err := ParseWithOptions(&cfg, Options{
		Environment: map[string]string{"VALUES": "one:alpha,two:beta"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Values["one"] == nil || *cfg.Values["one"] != "alpha" {
		t.Fatalf("unexpected value for one: %#v", cfg.Values["one"])
	}
	if cfg.Values["two"] == nil || *cfg.Values["two"] != "beta" {
		t.Fatalf("unexpected value for two: %#v", cfg.Values["two"])
	}
}
