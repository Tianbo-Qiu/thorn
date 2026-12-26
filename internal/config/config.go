// Package config resolves Thorn settings from an optional TOML config file,
// environment variables, and CLI flag overrides.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

const localConfigName = "config.local.toml"

// Config holds the resolved provider settings for a CLI invocation.
type Config struct {
	BaseURL string
	APIKey  string
	Model   string
}

// Overrides carries explicit values supplied via CLI flags.
// Empty fields fall through to environment variables and the config file.
type Overrides struct {
	ConfigPath string
	Provider   string
	BaseURL    string
	APIKey     string
	Model      string
}

type fileConfig struct {
	Default   string              `toml:"default"`
	Providers map[string]provider `toml:"providers"`
}

type provider struct {
	BaseURL   string `toml:"base_url"`
	APIKeyEnv string `toml:"api_key_env"`
	Model     string `toml:"model"`
}

// Load resolves effective settings in increasing precedence: optional config
// file (./config.local.toml or ~/.config/thorn/config.toml), THORN_* env vars,
// and CLI overrides.
func Load(overrides Overrides) (Config, error) {
	fc, err := loadFile(overrides.ConfigPath)
	if err != nil {
		return Config{}, err
	}

	baseURLOverride := firstNonEmpty(overrides.BaseURL, os.Getenv("THORN_BASE_URL"))
	providerName := firstNonEmpty(overrides.Provider, os.Getenv("THORN_PROVIDER"))
	// Only fall back to the default provider when no base URL override was
	// given, avoiding leaking the default provider's key to another host.
	if providerName == "" && baseURLOverride == "" {
		providerName = strings.TrimSpace(fc.Default)
	}

	var p provider
	if providerName != "" {
		var ok bool
		p, ok = fc.Providers[providerName]
		if !ok {
			return Config{}, unknownProviderError(providerName, fc.Providers)
		}
	}

	// Resolve explicit key overrides before api_key_env so a missing env var
	// only fails when no override key was supplied.
	apiKey := firstNonEmpty(overrides.APIKey, os.Getenv("THORN_API_KEY"))
	if apiKey == "" {
		if envName := strings.TrimSpace(p.APIKeyEnv); envName != "" {
			apiKey = strings.TrimSpace(os.Getenv(envName))
			if apiKey == "" {
				return Config{}, fmt.Errorf("config: provider %q: environment variable %s is not set", providerName, envName)
			}
		}
	}

	return Config{
		BaseURL: firstNonEmpty(baseURLOverride, p.BaseURL),
		APIKey:  apiKey,
		Model:   firstNonEmpty(overrides.Model, os.Getenv("THORN_MODEL"), p.Model),
	}, nil
}

func loadFile(overridePath string) (fileConfig, error) {
	if explicit := firstNonEmpty(overridePath, os.Getenv("THORN_CONFIG")); explicit != "" {
		return decodeFile(explicit)
	}

	for _, path := range defaultPaths() {
		fc, err := decodeFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		return fc, err
	}

	return fileConfig{}, nil
}

func defaultPaths() []string {
	paths := []string{localConfigName}
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return append(paths, filepath.Join(xdg, "thorn", "config.toml"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "thorn", "config.toml"))
	}
	return paths
}

func decodeFile(path string) (fileConfig, error) {
	var fc fileConfig
	meta, err := toml.DecodeFile(path, &fc)
	if err != nil {
		return fileConfig{}, fmt.Errorf("config: load %s: %w", path, err)
	}

	if undecoded := meta.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, len(undecoded))
		for i, k := range undecoded {
			keys[i] = k.String()
		}
		return fileConfig{}, fmt.Errorf("config: unknown keys in %s: %s", path, strings.Join(keys, ", "))
	}

	return fc, nil
}

func unknownProviderError(name string, providers map[string]provider) error {
	if len(providers) == 0 {
		return fmt.Errorf("config: unknown provider %q (no providers configured)", name)
	}
	names := make([]string, 0, len(providers))
	for k := range providers {
		names = append(names, k)
	}
	slices.Sort(names)
	return fmt.Errorf("config: unknown provider %q (available: %s)", name, strings.Join(names, ", "))
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}
