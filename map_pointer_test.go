package env

import (
	"reflect"
	"testing"
)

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

func TestParseMapPointerValuesWithCustomParser(t *testing.T) {
	var cfg struct {
		Values map[string]*string `env:"VALUES"`
	}
	err := ParseWithOptions(&cfg, Options{
		Environment: map[string]string{"VALUES": "one:alpha,two:beta"},
		FuncMap: map[reflect.Type]ParserFunc{
			reflect.TypeOf((*string)(nil)): func(s string) (interface{}, error) {
				v := "parsed-" + s
				return &v, nil
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	for key, want := range map[string]string{"one": "parsed-alpha", "two": "parsed-beta"} {
		got := cfg.Values[key]
		if got == nil {
			t.Fatalf("missing value for %s", key)
		}
		if *got != want {
			t.Errorf("%s: got %q, want %q", key, *got, want)
		}
	}
}
