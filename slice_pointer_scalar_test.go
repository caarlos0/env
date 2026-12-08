package env

import (
	"net/url"
	"reflect"
	"testing"
)

type pointerScalarRecord struct {
	Value string `env:"VALUE"`
}

func (r *pointerScalarRecord) UnmarshalText(text []byte) error {
	r.Value = string(text)
	return nil
}

func TestPointerToSliceScalar(t *testing.T) {
	type stringsCfg struct {
		Values *[]string `env:"VALUES"`
	}
	type intsCfg struct {
		Values *[]int `env:"VALUES"`
	}
	type urlsCfg struct {
		URLs *[]url.URL `env:"URLS" envPrefix:"ITEM_"`
	}
	type recordsCfg struct {
		Values *[]pointerScalarRecord `env:"VALUES" envPrefix:"ITEM_"`
	}
	type textCfg struct {
		Values *[]pointerScalarRecord `env:"VALUES" envPrefix:"ITEM_"`
	}
	type mapCfg struct {
		Values *map[string]string `env:"VALUES"`
	}
	wantURLs := &[]url.URL{
		{Scheme: "https", Host: "one.example", Path: "/a"},
		{Scheme: "https", Host: "two.example", Path: "/b"},
	}
	tests := []struct {
		name        string
		config      any
		want        any
		environment map[string]string
	}{
		{
			"strings",
			&stringsCfg{},
			&stringsCfg{Values: &[]string{"a", "b", "c"}},
			map[string]string{"VALUES": "a,b,c"},
		},
		{
			"ints",
			&intsCfg{},
			&intsCfg{Values: &[]int{1, 2, 3}},
			map[string]string{"VALUES": "1,2,3"},
		},
		{
			"urls",
			&urlsCfg{},
			&urlsCfg{URLs: wantURLs},
			map[string]string{"URLS": "https://one.example/a,https://two.example/b"},
		},
		{
			"text-unmarshaler-elements",
			&textCfg{},
			&textCfg{Values: &[]pointerScalarRecord{{Value: "one"}, {Value: "two"}}},
			map[string]string{"VALUES": "one,two"},
		},
		{
			"map",
			&mapCfg{},
			&mapCfg{Values: &map[string]string{"a": "1", "b": "2"}},
			map[string]string{"VALUES": "a:1,b:2"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ParseWithOptions(tt.config, Options{Environment: tt.environment})
			if err != nil {
				t.Fatalf("parse pointer-to-slice/map scalar: %v", err)
			}
			if !reflect.DeepEqual(tt.config, tt.want) {
				t.Errorf("got %#v, want %#v", tt.config, tt.want)
			}
		})
	}

	t.Run("custom-parser-elements", func(t *testing.T) {
		cfg := &recordsCfg{}
		err := ParseWithOptions(cfg, Options{
			Environment: map[string]string{"VALUES": "one,two"},
			FuncMap: map[reflect.Type]ParserFunc{
				reflect.TypeOf(pointerScalarRecord{}): func(value string) (interface{}, error) {
					return pointerScalarRecord{Value: value}, nil
				},
			},
		})
		if err != nil {
			t.Fatalf("parse pointer-to-slice scalar with custom parser: %v", err)
		}
		want := &recordsCfg{Values: &[]pointerScalarRecord{{Value: "one"}, {Value: "two"}}}
		if !reflect.DeepEqual(cfg, want) {
			t.Errorf("got %#v, want %#v", cfg, want)
		}
	})

	t.Run("nil-when-absent", func(t *testing.T) {
		cfg := &stringsCfg{}
		if err := ParseWithOptions(cfg, Options{Environment: map[string]string{}}); err != nil {
			t.Fatalf("parse with absent value: %v", err)
		}
		if cfg.Values != nil {
			t.Errorf("got %#v, want nil pointer", cfg.Values)
		}
	})

	t.Run("scalar-replaces-initial", func(t *testing.T) {
		cfg := &stringsCfg{Values: &[]string{"initial"}}
		if err := ParseWithOptions(cfg, Options{Environment: map[string]string{"VALUES": "a,b"}}); err != nil {
			t.Fatalf("parse with initial value: %v", err)
		}
		want := &stringsCfg{Values: &[]string{"a", "b"}}
		if !reflect.DeepEqual(cfg, want) {
			t.Errorf("got %#v, want %#v", cfg, want)
		}
	})

	t.Run("indexed-still-wins-without-scalar", func(t *testing.T) {
		cfg := &urlsCfg{}
		err := ParseWithOptions(cfg, Options{Environment: map[string]string{
			"ITEM_0_SCHEME": "https", "ITEM_0_HOST": "example.test", "ITEM_0_PATH": "/api",
		}, UseFieldNameByDefault: true})
		if err != nil {
			t.Fatalf("parse indexed pointer-to-slice: %v", err)
		}
		want := &urlsCfg{URLs: &[]url.URL{{Scheme: "https", Host: "example.test", Path: "/api"}}}
		if !reflect.DeepEqual(cfg, want) {
			t.Errorf("got %#v, want %#v", cfg, want)
		}
	})
}
