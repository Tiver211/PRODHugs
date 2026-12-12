package config

import (
	"strings"
	"testing"
)

func TestAppMode(t *testing.T) {
	for _, mode := range []string{"all", "api", "worker", "migrate", "unknown"} {
		t.Run(mode, func(t *testing.T) {
			cfg := Config{Mode: mode}
			if valid := validateSecurityConfig(&cfg) == nil; valid != (mode == "migrate") {
				t.Fatal("only migrations can run without JWT configuration")
			}
			cfg.JWT.Secret = strings.Repeat("x", 32)
			if valid := validateSecurityConfig(&cfg) == nil; valid != (mode == "all" || mode == "migrate") {
				t.Fatal("split roles require Valkey")
			}
			cfg.Valkey.Addr = "valkey:6379"
			if valid := validateSecurityConfig(&cfg) == nil; valid != (mode != "unknown") {
				t.Fatal("unexpected mode validation")
			}
		})
	}
}
