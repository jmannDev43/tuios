package config_test

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/pelletier/go-toml/v2"
)

// TestDefaultTilingSchemeIsUnset pins that a fresh config names no scheme:
// unset means the app's own default and leaves a restored session's scheme
// alone, whereas a named scheme overrides it.
func TestDefaultTilingSchemeIsUnset(t *testing.T) {
	if got := config.DefaultConfig().Startup.TilingScheme; got != "" {
		t.Fatalf("default startup.tiling_scheme = %q, want unset", got)
	}
}

// TestTilingSchemeParsesValidValues checks that each valid scheme round-trips
// from TOML without a warning.
func TestTilingSchemeParsesValidValues(t *testing.T) {
	for _, scheme := range config.TilingSchemes {
		var cfg config.UserConfig
		src := "[startup]\ntiling_scheme = \"" + scheme + "\"\n"
		if err := toml.Unmarshal([]byte(src), &cfg); err != nil {
			t.Fatalf("unmarshal %q: %v", scheme, err)
		}
		if cfg.Startup.TilingScheme != scheme {
			t.Fatalf("parsed tiling_scheme = %q, want %q", cfg.Startup.TilingScheme, scheme)
		}
		res := config.ValidateConfig(&cfg)
		if res.HasErrors() {
			t.Fatalf("valid scheme %q produced errors: %+v", scheme, res.Errors)
		}
		for _, w := range res.Warnings {
			if w.Field == "startup" && w.Key == "tiling_scheme" {
				t.Fatalf("valid scheme %q warned: %s", scheme, w.Message)
			}
		}
	}
}

// TestTilingSchemeValidationWarnsOnUnknownValue: a typo is a warning, not a
// hard error, and an empty value is not reported at all.
func TestTilingSchemeValidationWarnsOnUnknownValue(t *testing.T) {
	var cfg config.UserConfig
	if err := toml.Unmarshal([]byte("[startup]\ntiling_scheme = \"colums\"\n"), &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	res := config.ValidateConfig(&cfg)
	if res.HasErrors() {
		t.Fatalf("unknown scheme should warn, not error: %+v", res.Errors)
	}
	var found bool
	for _, w := range res.Warnings {
		if w.Field == "startup" && w.Key == "tiling_scheme" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected a warning for an unknown startup.tiling_scheme value")
	}

	var empty config.UserConfig
	for _, w := range config.ValidateConfig(&empty).Warnings {
		if w.Field == "startup" && w.Key == "tiling_scheme" {
			t.Fatal("an unset tiling_scheme should not warn")
		}
	}
}
