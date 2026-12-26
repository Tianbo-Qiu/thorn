package config_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/Tianbo-Qiu/thorn/internal/config"
)

var _ = Describe("Load", func() {
	var (
		workDir string
		xdgDir  string
	)

	BeforeEach(func() {
		workDir = GinkgoT().TempDir()
		xdgDir = GinkgoT().TempDir()

		origWD, err := os.Getwd()
		Expect(err).NotTo(HaveOccurred())
		Expect(os.Chdir(workDir)).To(Succeed())
		DeferCleanup(func() {
			Expect(os.Chdir(origWD)).To(Succeed())
		})

		GinkgoT().Setenv("XDG_CONFIG_HOME", xdgDir)
		GinkgoT().Setenv("THORN_CONFIG", "")
		GinkgoT().Setenv("THORN_PROVIDER", "")
		GinkgoT().Setenv("THORN_BASE_URL", "")
		GinkgoT().Setenv("THORN_API_KEY", "")
		GinkgoT().Setenv("THORN_MODEL", "")
	})

	writeFile := func(path, content string) {
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
	}

	Context("when no config file exists", func() {
		It("loads settings from THORN_* environment variables", func() {
			GinkgoT().Setenv("THORN_BASE_URL", "http://127.0.0.1:8000/v1")
			GinkgoT().Setenv("THORN_API_KEY", "env-key")
			GinkgoT().Setenv("THORN_MODEL", "env-model")

			cfg, err := config.Load(config.Overrides{})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg).To(Equal(config.Config{
				BaseURL: "http://127.0.0.1:8000/v1",
				APIKey:  "env-key",
				Model:   "env-model",
			}))
		})

		It("lets CLI overrides take precedence over environment variables", func() {
			GinkgoT().Setenv("THORN_BASE_URL", "http://env/v1")
			GinkgoT().Setenv("THORN_API_KEY", "env-key")
			GinkgoT().Setenv("THORN_MODEL", "env-model")

			cfg, err := config.Load(config.Overrides{
				BaseURL: "http://flag/v1",
				APIKey:  "flag-key",
				Model:   "flag-model",
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg).To(Equal(config.Config{
				BaseURL: "http://flag/v1",
				APIKey:  "flag-key",
				Model:   "flag-model",
			}))
		})

		It("fails when an explicit config path does not exist", func() {
			_, err := config.Load(config.Overrides{ConfigPath: filepath.Join(workDir, "missing.toml")})
			Expect(err).To(HaveOccurred())
		})

		It("fails when a named provider is requested", func() {
			_, err := config.Load(config.Overrides{Provider: "omlx"})
			Expect(err).To(MatchError(ContainSubstring("no providers configured")))
		})
	})

	Context("when config files exist", func() {
		const sampleConfig = `
default = "omlx"

[providers.omlx]
base_url = "http://127.0.0.1:8000/v1"
api_key_env = "TEST_OMLX_KEY"
model = "qwen-local"

[providers.remote]
base_url = "https://openrouter.ai/api/v1"
api_key_env = "TEST_REMOTE_KEY"
model = "remote-model"

[providers.open]
base_url = "http://127.0.0.1:11434/v1"
model = "ollama-local"
`

		BeforeEach(func() {
			GinkgoT().Setenv("TEST_OMLX_KEY", "omlx-secret")
			GinkgoT().Setenv("TEST_REMOTE_KEY", "remote-secret")
		})

		It("loads the default provider from ./config.local.toml", func() {
			writeFile(filepath.Join(workDir, "config.local.toml"), sampleConfig)

			cfg, err := config.Load(config.Overrides{})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg).To(Equal(config.Config{
				BaseURL: "http://127.0.0.1:8000/v1",
				APIKey:  "omlx-secret",
				Model:   "qwen-local",
			}))
		})

		It("loads a provider without api_key_env with an empty key", func() {
			writeFile(filepath.Join(workDir, "config.local.toml"), sampleConfig)

			cfg, err := config.Load(config.Overrides{Provider: "open"})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg).To(Equal(config.Config{
				BaseURL: "http://127.0.0.1:11434/v1",
				APIKey:  "",
				Model:   "ollama-local",
			}))
		})

		It("falls back to XDG user config when no local config exists", func() {
			writeFile(filepath.Join(xdgDir, "thorn", "config.toml"), sampleConfig)

			cfg, err := config.Load(config.Overrides{})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Model).To(Equal("qwen-local"))
		})

		It("falls back to ~/.config/thorn/config.toml when XDG_CONFIG_HOME is unset", func() {
			fakeHome := GinkgoT().TempDir()
			GinkgoT().Setenv("XDG_CONFIG_HOME", "")
			GinkgoT().Setenv("HOME", fakeHome)
			writeFile(filepath.Join(fakeHome, ".config", "thorn", "config.toml"), sampleConfig)

			cfg, err := config.Load(config.Overrides{})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Model).To(Equal("qwen-local"))
		})

		It("prefers ./config.local.toml over user config", func() {
			writeFile(filepath.Join(xdgDir, "thorn", "config.toml"), sampleConfig)
			writeFile(filepath.Join(workDir, "config.local.toml"), `
default = "omlx"

[providers.omlx]
base_url = "http://127.0.0.1:9000/v1"
model = "local-override"
`)

			cfg, err := config.Load(config.Overrides{})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.BaseURL).To(Equal("http://127.0.0.1:9000/v1"))
			Expect(cfg.Model).To(Equal("local-override"))
		})

		It("supports THORN_CONFIG and lets ConfigPath override it", func() {
			envCfgPath := filepath.Join(workDir, "env.toml")
			flagCfgPath := filepath.Join(workDir, "flag.toml")
			writeFile(envCfgPath, `
default = "p"
[providers.p]
base_url = "http://env-file/v1"
model = "env-file-model"
`)
			writeFile(flagCfgPath, `
default = "p"
[providers.p]
base_url = "http://flag-file/v1"
model = "flag-file-model"
`)

			GinkgoT().Setenv("THORN_CONFIG", envCfgPath)
			cfg, err := config.Load(config.Overrides{})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Model).To(Equal("env-file-model"))

			cfg, err = config.Load(config.Overrides{ConfigPath: flagCfgPath})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Model).To(Equal("flag-file-model"))
		})

		It("switches providers with the provider override or THORN_PROVIDER", func() {
			writeFile(filepath.Join(workDir, "config.local.toml"), sampleConfig)

			GinkgoT().Setenv("THORN_PROVIDER", "remote")
			cfg, err := config.Load(config.Overrides{})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.BaseURL).To(Equal("https://openrouter.ai/api/v1"))
			Expect(cfg.APIKey).To(Equal("remote-secret"))
			Expect(cfg.Model).To(Equal("remote-model"))

			cfg, err = config.Load(config.Overrides{Provider: "omlx"})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.BaseURL).To(Equal("http://127.0.0.1:8000/v1"))
		})

		It("fails fast on an unknown provider and lists available ones", func() {
			writeFile(filepath.Join(workDir, "config.local.toml"), sampleConfig)

			_, err := config.Load(config.Overrides{Provider: "typo"})
			Expect(err).To(MatchError(ContainSubstring("available: omlx, open, remote")))
		})

		It("fails on malformed local TOML instead of falling back to user config", func() {
			writeFile(filepath.Join(xdgDir, "thorn", "config.toml"), sampleConfig)
			writeFile(filepath.Join(workDir, "config.local.toml"), `default = [broken`)

			_, err := config.Load(config.Overrides{})
			Expect(err).To(HaveOccurred())
		})

		It("rejects unknown keys in the TOML file", func() {
			writeFile(filepath.Join(workDir, "config.local.toml"), `
default = "omlx"

[providers.omlx]
baseUrl = "http://127.0.0.1:8000/v1"
model = "qwen-local"
`)

			_, err := config.Load(config.Overrides{})
			Expect(err).To(MatchError(ContainSubstring("providers.omlx.baseUrl")))
		})

		It("fails when api_key_env is unset and no key override is provided", func() {
			writeFile(filepath.Join(workDir, "config.local.toml"), sampleConfig)
			GinkgoT().Setenv("TEST_OMLX_KEY", "")

			_, err := config.Load(config.Overrides{})
			Expect(err).To(MatchError(ContainSubstring("TEST_OMLX_KEY")))
		})

		It("allows an explicit key override even when api_key_env is unset", func() {
			writeFile(filepath.Join(workDir, "config.local.toml"), sampleConfig)
			GinkgoT().Setenv("TEST_OMLX_KEY", "")

			cfg, err := config.Load(config.Overrides{APIKey: "override-key"})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.APIKey).To(Equal("override-key"))
		})

		It("does not leak the default provider key when base-url is overridden via flag or env without a provider", func() {
			writeFile(filepath.Join(workDir, "config.local.toml"), sampleConfig)

			cfg, err := config.Load(config.Overrides{
				BaseURL: "http://localhost:11434/v1",
				Model:   "llama3",
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg).To(Equal(config.Config{
				BaseURL: "http://localhost:11434/v1",
				APIKey:  "",
				Model:   "llama3",
			}))

			GinkgoT().Setenv("THORN_BASE_URL", "http://localhost:11434/v1")
			GinkgoT().Setenv("THORN_MODEL", "llama3")
			cfg, err = config.Load(config.Overrides{})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg).To(Equal(config.Config{
				BaseURL: "http://localhost:11434/v1",
				APIKey:  "",
				Model:   "llama3",
			}))
		})

		It("applies a base-url override on top of an explicitly named provider", func() {
			writeFile(filepath.Join(workDir, "config.local.toml"), sampleConfig)

			cfg, err := config.Load(config.Overrides{
				Provider: "omlx",
				BaseURL:  "http://127.0.0.1:8001/v1",
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg).To(Equal(config.Config{
				BaseURL: "http://127.0.0.1:8001/v1",
				APIKey:  "omlx-secret",
				Model:   "qwen-local",
			}))
		})
	})
})
