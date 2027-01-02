package env

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
)

type scalarSliceRecord struct {
	Value string `env:"VALUE"`
}

type scalarSliceText struct {
	Value string `env:"VALUE"`
	Calls int    `env:"-"`
}

func (s *scalarSliceText) UnmarshalText(text []byte) error {
	s.Value = string(text)
	s.Calls++
	return nil
}

func TestScalarBoundStructSlices(t *testing.T) {
	type explicitURLs struct {
		URLs []url.URL `env:"URLS" envPrefix:"ITEM_"`
	}
	type inferredURLs struct {
		URLs []url.URL
	}
	type defaultURLs struct {
		URLs []url.URL `env:"URLS" envPrefix:"ITEM_" envDefault:"https://one.example/a,https://two.example/b"`
	}
	type records struct {
		Values []scalarSliceRecord `env:"VALUES" envPrefix:"ITEM_"`
	}
	type textRecords struct {
		Values []scalarSliceText `env:"VALUES" envPrefix:"ITEM_"`
	}
	type defaultRecords struct {
		Values []scalarSliceRecord `env:"VALUES" envPrefix:"ITEM_" envDefault:"default"`
	}
	wantURLs := []url.URL{
		{Scheme: "https", Host: "one.example", Path: "/a"},
		{Scheme: "https", Host: "two.example", Path: "/b"},
	}
	tests := []struct {
		name          string
		config        any
		want          any
		inference     bool
		required      bool
		zeroOnly      bool
		customCalls   int
		withoutScalar bool
	}{
		{"explicit", &explicitURLs{}, &explicitURLs{URLs: wantURLs}, false, false, false, 0, false},
		{"explicit-required", &explicitURLs{}, &explicitURLs{URLs: wantURLs}, false, true, false, 0, false},
		{"explicit-inferred", &explicitURLs{}, &explicitURLs{URLs: wantURLs}, true, false, false, 0, false},
		{"explicit-inferred-required", &explicitURLs{}, &explicitURLs{URLs: wantURLs}, true, true, false, 0, false},
		{"inferred", &inferredURLs{}, &inferredURLs{URLs: wantURLs}, true, false, false, 0, false},
		{"inferred-required", &inferredURLs{}, &inferredURLs{URLs: wantURLs}, true, true, false, 0, false},
		{"default", &defaultURLs{}, &defaultURLs{URLs: wantURLs}, true, true, false, 0, true},
		{
			"custom-parser",
			&records{},
			&records{Values: []scalarSliceRecord{{"one"}, {"two"}}},
			true,
			true,
			false,
			2,
			false,
		},
		{
			"text-unmarshaler",
			&textRecords{},
			&textRecords{Values: []scalarSliceText{{"one", 1}, {"two", 1}}},
			true,
			true,
			false,
			0,
			false,
		},
		{
			"skipped-nonzero-default",
			&defaultRecords{Values: []scalarSliceRecord{{"initial"}}},
			&defaultRecords{Values: []scalarSliceRecord{{"wrong"}, {"also-wrong"}}},
			true,
			true,
			true,
			0,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			environment := map[string]string{
				"UR_LS":       "https://one.example/a,https://two.example/b",
				"URLS":        "https://one.example/a,https://two.example/b",
				"VALUES":      "one,two",
				"ITEM_0_HOST": "wrong.example", "ITEM_0_PATH": "/wrong",
				"ITEM_0_VALUE": "wrong", "ITEM_1_VALUE": "also-wrong", "ITEM_1_HOST": "also-wrong.example",
				"0_HOST": "wrong.example", "0_PATH": "/wrong",
			}
			if tt.withoutScalar {
				delete(environment, "URLS")
				delete(environment, "UR_LS")
				delete(environment, "VALUES")
			}
			err := ParseWithOptions(tt.config, Options{
				Environment: environment, UseFieldNameByDefault: tt.inference,
				RequiredIfNoDef: tt.required, SetDefaultsForZeroValuesOnly: tt.zeroOnly,
				FuncMap: map[reflect.Type]ParserFunc{
					reflect.TypeOf(scalarSliceRecord{}): func(value string) (interface{}, error) {
						calls++
						return scalarSliceRecord{Value: value}, nil
					},
				},
			})
			if err != nil {
				t.Fatalf("parse scalar-bound slice: %v", err)
			}
			if !reflect.DeepEqual(tt.config, tt.want) {
				t.Errorf("got %#v, want %#v", tt.config, tt.want)
			}
			if calls != tt.customCalls {
				t.Errorf("custom parser called %d times, want %d", calls, tt.customCalls)
			}
		})
	}
}

func TestScalarSliceIndexedContainers(t *testing.T) {
	type prefixRecords struct {
		Values []scalarSliceRecord `envPrefix:"ITEM_"`
	}
	type prefixText struct {
		Values []scalarSliceText `envPrefix:"ITEM_"`
	}
	type inferredRecords struct {
		Values []scalarSliceRecord
	}
	type pointerRecords struct {
		Values *[]scalarSliceRecord `envPrefix:"ITEM_"`
	}
	type pointerElements struct {
		Values []*scalarSliceRecord `envPrefix:"ITEM_"`
	}
	wantPointer := []scalarSliceRecord{{"indexed"}, {"tail"}}
	initialPointer := []scalarSliceRecord{{"initial"}, {"tail"}}
	tests := []struct {
		name        string
		config      any
		want        any
		inference   bool
		environment map[string]string
		customCalls int
	}{
		{
			"prefix-custom",
			&prefixRecords{},
			&prefixRecords{Values: []scalarSliceRecord{{"indexed"}}},
			false,
			map[string]string{"ITEM_0_VALUE": "indexed"},
			0,
		},
		{
			"prefix-custom-inferred",
			&prefixRecords{},
			&prefixRecords{Values: []scalarSliceRecord{{"indexed"}}},
			true,
			map[string]string{"ITEM_0_VALUE": "indexed"},
			0,
		},
		{
			"prefix-inferred-value-still-container",
			&prefixRecords{},
			&prefixRecords{Values: []scalarSliceRecord{{"indexed"}}},
			true,
			map[string]string{"VALUES": "scalar", "ITEM_0_VALUE": "indexed"},
			1,
		},
		{
			"prefix-text",
			&prefixText{},
			&prefixText{Values: []scalarSliceText{{"indexed", 0}}},
			true,
			map[string]string{"ITEM_0_VALUE": "indexed"},
			0,
		},
		{
			"missing-inferred",
			&inferredRecords{},
			&inferredRecords{Values: []scalarSliceRecord{{"indexed"}}},
			true,
			map[string]string{"0_VALUE": "indexed"},
			0,
		},
		{
			"empty-inferred",
			&inferredRecords{},
			&inferredRecords{Values: []scalarSliceRecord{{"indexed"}}},
			true,
			map[string]string{"VALUES": "", "0_VALUE": "indexed"},
			0,
		},
		{
			"pointer-container",
			&pointerRecords{Values: &initialPointer},
			&pointerRecords{Values: &wantPointer},
			false,
			map[string]string{"ITEM_0_VALUE": "indexed"},
			0,
		},
		{
			"unsupported-pointer-elements-unchanged",
			&pointerElements{},
			&pointerElements{},
			false,
			map[string]string{"ITEM_0_VALUE": "indexed"},
			0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			err := ParseWithOptions(tt.config, Options{
				Environment: tt.environment, UseFieldNameByDefault: tt.inference,
				FuncMap: map[reflect.Type]ParserFunc{
					reflect.TypeOf(scalarSliceRecord{}): func(value string) (interface{}, error) {
						calls++
						return scalarSliceRecord{Value: value}, nil
					},
				},
			})
			if err != nil {
				t.Fatalf("parse indexed container: %v", err)
			}
			if !reflect.DeepEqual(tt.config, tt.want) {
				t.Errorf("got %#v, want %#v", tt.config, tt.want)
			}
			if calls != tt.customCalls {
				t.Errorf("custom parser called %d times, want %d", calls, tt.customCalls)
			}
		})
	}
}

func TestScalarSliceWithoutUsableValueKeepsIndexedContainer(t *testing.T) {
	type urls struct {
		URLs []url.URL `env:"URLS" envPrefix:"ITEM_"`
	}
	type records struct {
		Values []scalarSliceRecord `env:"VALUES" envPrefix:"ITEM_"`
	}
	type emptyDefault struct {
		Values []scalarSliceRecord `env:"VALUES" envPrefix:"ITEM_" envDefault:""`
	}
	type expanded struct {
		Values []scalarSliceRecord `env:"VALUES,expand" envPrefix:"ITEM_"`
	}
	type text struct {
		Values []scalarSliceText `env:"VALUES" envPrefix:"ITEM_"`
	}
	tests := []struct {
		name   string
		config any
		want   any
		scalar map[string]string
	}{
		{
			"absent-urls", &urls{},
			&urls{URLs: []url.URL{{Scheme: "https", Host: "example.test", Path: "/api"}}}, nil,
		},
		{
			"empty-urls", &urls{},
			&urls{URLs: []url.URL{{Scheme: "https", Host: "example.test", Path: "/api"}}},
			map[string]string{"URLS": ""},
		},
		{"absent-custom", &records{}, &records{Values: []scalarSliceRecord{{"indexed"}}}, nil},
		{"empty-custom", &records{}, &records{Values: []scalarSliceRecord{{"indexed"}}}, map[string]string{"VALUES": ""}},
		{"empty-default", &emptyDefault{}, &emptyDefault{Values: []scalarSliceRecord{{"indexed"}}}, nil},
		{
			"expanded-empty", &expanded{},
			&expanded{Values: []scalarSliceRecord{{"indexed"}}},
			map[string]string{"VALUES": "${MISSING}"},
		},
		{"absent-text", &text{}, &text{Values: []scalarSliceText{{"indexed", 0}}}, nil},
		{"empty-text", &text{}, &text{Values: []scalarSliceText{{"indexed", 0}}}, map[string]string{"VALUES": ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			environment := map[string]string{
				"ITEM_0_SCHEME": "https", "ITEM_0_HOST": "example.test",
				"ITEM_0_PATH": "/api", "ITEM_0_VALUE": "indexed",
			}
			for key, value := range tt.scalar {
				environment[key] = value
			}
			calls := 0
			err := ParseWithOptions(tt.config, Options{
				Environment: environment, UseFieldNameByDefault: true,
				FuncMap: map[reflect.Type]ParserFunc{
					reflect.TypeOf(scalarSliceRecord{}): func(value string) (interface{}, error) {
						calls++
						return scalarSliceRecord{Value: value}, nil
					},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(tt.config, tt.want) {
				t.Errorf("got %#v, want %#v", tt.config, tt.want)
			}
			if calls != 0 {
				t.Errorf("custom parser called %d times, want zero", calls)
			}
		})
	}
}

type scalarSliceDefaultRecord struct {
	Value string `env:"VALUE" envDefault:"fallback"`
}

type scalarSliceRequiredRecord struct {
	Value string `env:"VALUE,required"`
}

type scalarSliceTextList []scalarSliceDefaultRecord

func (s *scalarSliceTextList) UnmarshalText(text []byte) error {
	parts := strings.Split(string(text), ",")
	out := make(scalarSliceTextList, 0, len(parts))
	for _, part := range parts {
		out = append(out, scalarSliceDefaultRecord{Value: part})
	}
	*s = out
	return nil
}

type scalarSliceRequiredTextList []scalarSliceRequiredRecord

func (s *scalarSliceRequiredTextList) UnmarshalText(text []byte) error {
	parts := strings.Split(string(text), ",")
	out := make(scalarSliceRequiredTextList, 0, len(parts))
	for _, part := range parts {
		out = append(out, scalarSliceRequiredRecord{Value: part})
	}
	*s = out
	return nil
}

type scalarSliceCustomList []scalarSliceDefaultRecord

func TestScalarSliceTypeParsers(t *testing.T) {
	type textConfig struct {
		Values scalarSliceTextList `env:"VALUES" envPrefix:"ITEM_"`
	}
	type textPtrConfig struct {
		Values *scalarSliceTextList `env:"VALUES" envPrefix:"ITEM_"`
	}
	type textRequiredConfig struct {
		Values scalarSliceRequiredTextList `env:"VALUES"`
	}
	type textInferredConfig struct {
		Values scalarSliceTextList
	}
	type textDefaultConfig struct {
		Values scalarSliceTextList `env:"VALUES" envPrefix:"ITEM_" envDefault:"one,two"`
	}
	type customNamedConfig struct {
		Values scalarSliceCustomList `env:"VALUES" envPrefix:"ITEM_"`
	}
	type customNamedPtrConfig struct {
		Values *scalarSliceCustomList `env:"VALUES" envPrefix:"ITEM_"`
	}
	type customUnnamedConfig struct {
		Values []scalarSliceDefaultRecord `env:"VALUES" envPrefix:"ITEM_"`
	}
	type customUnnamedPtrConfig struct {
		Values *[]scalarSliceDefaultRecord `env:"VALUES" envPrefix:"ITEM_"`
	}

	wantText := scalarSliceTextList{{Value: "one"}, {Value: "two"}}
	wantRequired := scalarSliceRequiredTextList{{Value: "one"}, {Value: "two"}}
	wantCustom := scalarSliceCustomList{{Value: "one"}, {Value: "two"}}
	wantUnnamed := []scalarSliceDefaultRecord{{Value: "one"}, {Value: "two"}}

	tests := []struct {
		name          string
		config        any
		want          any
		inference     bool
		required      bool
		customCalls   int
		withoutScalar bool
	}{
		{"text-unmarshaler", &textConfig{}, &textConfig{Values: wantText}, true, true, 0, false},
		{"text-unmarshaler-pointer", &textPtrConfig{}, &textPtrConfig{Values: &wantText}, true, true, 0, false},
		{
			"text-unmarshaler-required-elem",
			&textRequiredConfig{},
			&textRequiredConfig{Values: wantRequired},
			false,
			false,
			0,
			false,
		},
		{
			"text-unmarshaler-inferred",
			&textInferredConfig{},
			&textInferredConfig{Values: wantText},
			true,
			true,
			0,
			false,
		},
		{"text-unmarshaler-default", &textDefaultConfig{}, &textDefaultConfig{Values: wantText}, true, true, 0, true},
		{"funcmap-named-slice", &customNamedConfig{}, &customNamedConfig{Values: wantCustom}, true, true, 1, false},
		{
			"funcmap-named-slice-pointer",
			&customNamedPtrConfig{},
			&customNamedPtrConfig{Values: &wantCustom},
			true,
			true,
			1,
			false,
		},
		{
			"funcmap-unnamed-slice",
			&customUnnamedConfig{},
			&customUnnamedConfig{Values: wantUnnamed},
			true,
			true,
			1,
			false,
		},
		{
			"funcmap-unnamed-slice-pointer",
			&customUnnamedPtrConfig{},
			&customUnnamedPtrConfig{Values: &wantUnnamed},
			true,
			true,
			1,
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			environment := map[string]string{
				"VALUES":       "one,two",
				"ITEM_0_VALUE": "wrong",
				"ITEM_1_VALUE": "also-wrong",
				"0_VALUE":      "wrong",
				"1_VALUE":      "also-wrong",
			}
			if tt.withoutScalar {
				delete(environment, "VALUES")
			}

			err := ParseWithOptions(tt.config, Options{
				Environment:           environment,
				UseFieldNameByDefault: tt.inference,
				RequiredIfNoDef:       tt.required,
				FuncMap: map[reflect.Type]ParserFunc{
					reflect.TypeOf(scalarSliceCustomList{}): func(value string) (interface{}, error) {
						calls++
						parts := strings.Split(value, ",")
						out := make(scalarSliceCustomList, 0, len(parts))
						for _, part := range parts {
							out = append(out, scalarSliceDefaultRecord{Value: part})
						}
						return out, nil
					},
					reflect.TypeOf([]scalarSliceDefaultRecord{}): func(value string) (interface{}, error) {
						calls++
						parts := strings.Split(value, ",")
						out := make([]scalarSliceDefaultRecord, 0, len(parts))
						for _, part := range parts {
							out = append(out, scalarSliceDefaultRecord{Value: part})
						}
						return out, nil
					},
				},
			})
			if err != nil {
				t.Fatalf("parse slice with slice-level parser: %v", err)
			}
			if !reflect.DeepEqual(tt.config, tt.want) {
				t.Errorf("got %#v, want %#v", tt.config, tt.want)
			}
			if calls != tt.customCalls {
				t.Errorf("custom parser called %d times, want %d", calls, tt.customCalls)
			}
		})
	}
}

func TestScalarSliceTypeParsersFallbackToIndexed(t *testing.T) {
	type textConfig struct {
		Values scalarSliceTextList `env:"VALUES" envPrefix:"ITEM_"`
	}
	type customConfig struct {
		Values scalarSliceCustomList `env:"VALUES" envPrefix:"ITEM_"`
	}

	tests := []struct {
		name   string
		config any
		want   any
		scalar map[string]string
	}{
		{"text-absent", &textConfig{}, &textConfig{Values: scalarSliceTextList{{Value: "indexed"}}}, nil},
		{
			"text-empty",
			&textConfig{},
			&textConfig{Values: scalarSliceTextList{{Value: "indexed"}}},
			map[string]string{"VALUES": ""},
		},
		{"custom-absent", &customConfig{}, &customConfig{Values: scalarSliceCustomList{{Value: "indexed"}}}, nil},
		{
			"custom-empty",
			&customConfig{},
			&customConfig{Values: scalarSliceCustomList{{Value: "indexed"}}},
			map[string]string{"VALUES": ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			environment := map[string]string{"ITEM_0_VALUE": "indexed"}
			for k, v := range tt.scalar {
				environment[k] = v
			}

			calls := 0
			err := ParseWithOptions(tt.config, Options{
				Environment: environment,
				FuncMap: map[reflect.Type]ParserFunc{
					reflect.TypeOf(scalarSliceCustomList{}): func(value string) (interface{}, error) {
						calls++
						return scalarSliceCustomList{{Value: value}}, nil
					},
				},
			})
			if err != nil {
				t.Fatalf("parse fallback indexed slice: %v", err)
			}
			if !reflect.DeepEqual(tt.config, tt.want) {
				t.Errorf("got %#v, want %#v", tt.config, tt.want)
			}
			if calls != 0 {
				t.Errorf("custom parser called %d times, want 0", calls)
			}
		})
	}
}

func TestScalarSliceTypeParserFieldParams(t *testing.T) {
	type textConfig struct {
		Values scalarSliceTextList `env:"VALUES" envPrefix:"ITEM_"`
	}
	type customConfig struct {
		Values scalarSliceCustomList `env:"VALUES" envPrefix:"ITEM_"`
	}

	funcMap := map[reflect.Type]ParserFunc{
		reflect.TypeOf(scalarSliceCustomList{}): func(value string) (interface{}, error) {
			return scalarSliceCustomList{{Value: value}}, nil
		},
	}

	t.Run("text-present-skips-elements", func(t *testing.T) {
		var cfg textConfig
		params, err := GetFieldParamsWithOptions(&cfg, Options{
			Environment: map[string]string{"VALUES": "one,two", "ITEM_0_VALUE": "wrong"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(params) != 1 || params[0].Key != "VALUES" {
			t.Errorf("params = %#v, want only VALUES", params)
		}
		if cfg.Values != nil {
			t.Errorf("metadata lookup mutated slice: %#v", cfg.Values)
		}
	})

	t.Run("custom-present-skips-elements", func(t *testing.T) {
		var cfg customConfig
		params, err := GetFieldParamsWithOptions(&cfg, Options{
			Environment: map[string]string{"VALUES": "one,two", "ITEM_0_VALUE": "wrong"},
			FuncMap:     funcMap,
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(params) != 1 || params[0].Key != "VALUES" {
			t.Errorf("params = %#v, want only VALUES", params)
		}
		if cfg.Values != nil {
			t.Errorf("metadata lookup mutated slice: %#v", cfg.Values)
		}
	})

	t.Run("absent-keeps-indexed-elements", func(t *testing.T) {
		var cfg textConfig
		params, err := GetFieldParamsWithOptions(&cfg, Options{
			Environment: map[string]string{"ITEM_0_VALUE": "indexed"},
		})
		if err != nil {
			t.Fatal(err)
		}
		var keys []string
		for _, p := range params {
			keys = append(keys, p.Key)
		}
		if !reflect.DeepEqual(keys, []string{"VALUES", "ITEM_0_VALUE"}) {
			t.Errorf("keys = %v, want [VALUES ITEM_0_VALUE]", keys)
		}
	})
}

func TestScalarSliceTypeParsersWithoutIndexedVars(t *testing.T) {
	t.Run("element-defaults-do-not-overwrite", func(t *testing.T) {
		type config struct {
			Values scalarSliceTextList `env:"VALUES"`
		}
		var cfg config
		err := ParseWithOptions(&cfg, Options{
			Environment: map[string]string{"VALUES": "one,two"},
		})
		if err != nil {
			t.Fatal(err)
		}
		want := scalarSliceTextList{{Value: "one"}, {Value: "two"}}
		if !reflect.DeepEqual(cfg.Values, want) {
			t.Errorf("got %#v, want %#v", cfg.Values, want)
		}
	})

	t.Run("element-required-does-not-fail", func(t *testing.T) {
		type config struct {
			Values scalarSliceRequiredTextList `env:"VALUES"`
		}
		var cfg config
		err := ParseWithOptions(&cfg, Options{
			Environment: map[string]string{"VALUES": "one,two"},
		})
		if err != nil {
			t.Fatal(err)
		}
		want := scalarSliceRequiredTextList{{Value: "one"}, {Value: "two"}}
		if !reflect.DeepEqual(cfg.Values, want) {
			t.Errorf("got %#v, want %#v", cfg.Values, want)
		}
	})
}
