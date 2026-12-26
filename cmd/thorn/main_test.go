package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("CLI run", func() {
	var (
		workDir string
		stdout  bytes.Buffer
		stderr  bytes.Buffer
	)

	BeforeEach(func() {
		workDir = GinkgoT().TempDir()
		stdout.Reset()
		stderr.Reset()

		origWD, err := os.Getwd()
		Expect(err).NotTo(HaveOccurred())
		Expect(os.Chdir(workDir)).To(Succeed())
		DeferCleanup(func() {
			Expect(os.Chdir(origWD)).To(Succeed())
		})

		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("THORN_CONFIG", "")
		GinkgoT().Setenv("THORN_PROVIDER", "")
		GinkgoT().Setenv("THORN_BASE_URL", "")
		GinkgoT().Setenv("THORN_API_KEY", "")
		GinkgoT().Setenv("THORN_MODEL", "")
	})

	It("prints the completion with a single trailing newline", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"world"}}]}`))
		}))
		DeferCleanup(server.Close)

		err := run(
			context.Background(),
			[]string{"-base-url", server.URL + "/v1", "-model", "test", "hello"},
			&stdout,
			&stderr,
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(stdout.String()).To(Equal("world\n"))
	})

	It("does not add a duplicate trailing newline", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"world\n"}}]}`))
		}))
		DeferCleanup(server.Close)

		err := run(
			context.Background(),
			[]string{"-base-url", server.URL + "/v1", "-model", "test", "hello"},
			&stdout,
			&stderr,
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(stdout.String()).To(Equal("world\n"))
	})

	It("resolves a named provider from an explicit config file and joins prompt arguments", func() {
		var (
			gotAuth   string
			gotPrompt string
			decodeErr error
		)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotAuth = r.Header.Get("Authorization")
			var req struct {
				Messages []struct {
					Content string `json:"content"`
				} `json:"messages"`
			}
			decodeErr = json.NewDecoder(r.Body).Decode(&req)
			if len(req.Messages) > 0 {
				gotPrompt = req.Messages[0].Content
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"from config"}}]}`))
		}))
		DeferCleanup(server.Close)

		GinkgoT().Setenv("CLI_TEST_KEY", "cfg-secret")
		cfgPath := filepath.Join(workDir, "custom.toml")
		cfgBody := "[providers.local]\nbase_url = \"" + server.URL + "/v1\"\napi_key_env = \"CLI_TEST_KEY\"\nmodel = \"m1\"\n"
		Expect(os.WriteFile(cfgPath, []byte(cfgBody), 0o644)).To(Succeed())

		err := run(
			context.Background(),
			[]string{"-config", cfgPath, "-provider", "local", "say", "hi"},
			&stdout,
			&stderr,
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(decodeErr).NotTo(HaveOccurred())
		Expect(gotAuth).To(Equal("Bearer cfg-secret"))
		Expect(gotPrompt).To(Equal("say hi"))
		Expect(stdout.String()).To(Equal("from config\n"))
	})

	It("returns nil on -h", func() {
		err := run(context.Background(), []string{"-h"}, &stdout, &stderr)
		Expect(err).NotTo(HaveOccurred())
		Expect(stderr.String()).To(ContainSubstring("-base-url"))
		Expect(stdout.String()).To(BeEmpty())
	})

	Context("when invocation fails", func() {
		It("returns an error on unknown flags without writing to stdout", func() {
			err := run(context.Background(), []string{"-unknown-flag", "hi"}, &stdout, &stderr)
			Expect(err).To(HaveOccurred())
			Expect(stdout.String()).To(BeEmpty())
		})

		It("returns an error when no prompt is given", func() {
			err := run(context.Background(), []string{"-base-url", "http://127.0.0.1:8000/v1", "-model", "m"}, &stdout, &stderr)
			Expect(err).To(HaveOccurred())
			Expect(stdout.String()).To(BeEmpty())
		})

		It("returns an error when required config is missing", func() {
			err := run(context.Background(), []string{"hello"}, &stdout, &stderr)
			Expect(err).To(HaveOccurred())
			Expect(stdout.String()).To(BeEmpty())
		})

		It("propagates provider HTTP errors without writing to stdout", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"message":"backend failure"}}`))
			}))
			DeferCleanup(server.Close)

			err := run(
				context.Background(),
				[]string{"-base-url", server.URL + "/v1", "-model", "m", "hello"},
				&stdout,
				&stderr,
			)
			Expect(err).To(MatchError(ContainSubstring("backend failure")))
			Expect(stdout.String()).To(BeEmpty())
		})
	})
})
