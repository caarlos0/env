package env

import (
	"fmt"
	"testing"
)

func TestInitialSliceEntriesWithoutEnvironment(t *testing.T) {
	type server struct {
		Name string `env:"NAME,required"`
		Port int    `env:"PORT" envDefault:"8080"`
	}
	cfg := struct {
		Servers []server `envPrefix:"SERVERS_"`
	}{Servers: []server{{Name: "initial", Port: 9000}}}
	opts := Options{Environment: map[string]string{}}

	err := ParseWithOptions(&cfg, opts)
	isErrorWithMessage(t, err, `env: required environment variable "SERVERS_0_NAME" is not set`)
	isEqual(t, server{Name: "initial", Port: 8080}, cfg.Servers[0])

	opts.Environment["SERVERS_0_NAME"] = "api"
	isNoErr(t, ParseWithOptions(&cfg, opts))
	isEqual(t, server{Name: "api", Port: 8080}, cfg.Servers[0])
}

func TestDefaultsInInitialSliceWithoutEnvironment(t *testing.T) {
	type server struct {
		Port int `env:"PORT" envDefault:"8080"`
	}
	for _, test := range []struct {
		name         string
		zeroOnly     bool
		existingPort int
	}{
		{name: "default replaces initialized value", existingPort: 8080},
		{name: "zero-only default preserves initialized value", zeroOnly: true, existingPort: 9000},
	} {
		t.Run(test.name, func(t *testing.T) {
			servers := []server{{}, {Port: 9000}}
			cfg := struct {
				Servers *[]server `envPrefix:"SERVERS_"`
			}{Servers: &servers}
			opts := Options{
				Environment:                  map[string]string{},
				SetDefaultsForZeroValuesOnly: test.zeroOnly,
			}

			isNoErr(t, ParseWithOptions(&cfg, opts))
			isEqual(t, []server{{Port: 8080}, {Port: test.existingPort}}, *cfg.Servers)
		})
	}
}

func TestSlicePointerPreservesInitialValues(t *testing.T) {
	type item struct {
		Name string `env:"NAME"`
		Port int    `env:"PORT"`
	}
	items := []item{{Name: "first", Port: 8080}, {Name: "second", Port: 9090}}
	cfg := struct {
		Items *[]item `envPrefix:"ITEMS_"`
	}{Items: &items}
	err := ParseWithOptions(&cfg, Options{Environment: map[string]string{"ITEMS_0_NAME": "updated"}})
	isNoErr(t, err)
	isEqual(t, []item{{Name: "updated", Port: 8080}, {Name: "second", Port: 9090}}, *cfg.Items)
}

func TestInitialSliceIdentityWithoutEnvironment(test *testing.T) {
	type item struct {
		Name string `env:"NAME"`
	}
	for _, metadata := range []bool{false, true} {
		items := []item{{Name: "initial"}}
		cfg := struct {
			Items []item `envPrefix:"ITEMS_"`
		}{Items: items}
		opts := Options{Environment: map[string]string{}}
		if metadata {
			params, err := GetFieldParamsWithOptions(&cfg, opts)
			isNoErr(test, err)
			isEqual(test, "ITEMS_0_NAME", params[0].Key)
		} else {
			isNoErr(test, ParseWithOptions(&cfg, opts))
		}
		if &cfg.Items[0] != &items[0] {
			test.Errorf("metadata=%t: initialized slice backing array changed", metadata)
		}
		items[0].Name = "updated"
		if cfg.Items[0].Name != "updated" {
			test.Errorf("metadata=%t: slice alias update was lost", metadata)
		}
	}
}

func TestInitialSlicePointerIdentityWithoutEnvironment(test *testing.T) {
	type item struct {
		Name string `env:"NAME"`
	}
	for _, metadata := range []bool{false, true} {
		items := []item{{Name: "initial"}}
		cfg := struct {
			Items *[]item `envPrefix:"ITEMS_"`
		}{Items: &items}
		opts := Options{Environment: map[string]string{}}
		if metadata {
			params, err := GetFieldParamsWithOptions(&cfg, opts)
			isNoErr(test, err)
			isEqual(test, "ITEMS_0_NAME", params[0].Key)
		} else {
			isNoErr(test, ParseWithOptions(&cfg, opts))
		}
		if cfg.Items != &items {
			test.Errorf("metadata=%t: initialized slice pointer changed", metadata)
		}
		items[0].Name = "updated"
		if (*cfg.Items)[0].Name != "updated" {
			test.Errorf("metadata=%t: slice pointer alias update was lost", metadata)
		}
	}
}

func TestSharedSliceBackingArraysWithEnvironment(t *testing.T) {
	type item struct {
		Name string `env:"NAME"`
	}
	for _, index := range []int{0, 1} {
		for _, pointer := range []bool{false, true} {
			t.Run(fmt.Sprintf("index=%d/pointer=%t", index, pointer), func(t *testing.T) {
				items := []item{{Name: "first"}, {Name: "second"}}
				environment := map[string]string{
					fmt.Sprintf("A_%d_NAME", index): "a",
					fmt.Sprintf("B_%d_NAME", index): "b",
				}
				var a, b []item
				if pointer {
					cfg := struct {
						A *[]item `envPrefix:"A_"`
						B *[]item `envPrefix:"B_"`
					}{A: &items, B: &items}
					isNoErr(t, ParseWithOptions(&cfg, Options{Environment: environment}))
					a, b = *cfg.A, *cfg.B
				} else {
					cfg := struct {
						A []item `envPrefix:"A_"`
						B []item `envPrefix:"B_"`
					}{A: items, B: items}
					isNoErr(t, ParseWithOptions(&cfg, Options{Environment: environment}))
					a, b = cfg.A, cfg.B
				}
				isEqual(t, "a", a[index].Name)
				isEqual(t, "b", b[index].Name)
				isEqual(t, []item{{Name: "first"}, {Name: "second"}}, items)
			})
		}
	}
}

func TestSharedSlicesWithNonIndexedPrefixMatches(t *testing.T) {
	type item struct {
		Seed string `env:"SEED" envDefault:"seed"`
		Name string `env:"NAME,expand" envDefault:"${B_0_SEED}"`
	}
	for _, pointer := range []bool{false, true} {
		t.Run(fmt.Sprintf("pointer=%t", pointer), func(t *testing.T) {
			items := []item{{}}
			opts := Options{Environment: map[string]string{"A_OTHER": "1", "B_OTHER": "1"}}
			var a, b []item
			if pointer {
				cfg := struct {
					A *[]item `envPrefix:"A_"`
					B *[]item `envPrefix:"B_"`
				}{A: &items, B: &items}
				isNoErr(t, ParseWithOptions(&cfg, opts))
				a, b = *cfg.A, *cfg.B
			} else {
				cfg := struct {
					A []item `envPrefix:"A_"`
					B []item `envPrefix:"B_"`
				}{A: items, B: items}
				isNoErr(t, ParseWithOptions(&cfg, opts))
				a, b = cfg.A, cfg.B
			}
			isEqual(t, item{Seed: "seed"}, a[0])
			isEqual(t, item{Seed: "seed", Name: "seed"}, b[0])
			isEqual(t, item{}, items[0])
		})
	}
}
