package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/Tianbo-Qiu/thorn/internal/llm"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

var _ = Describe("Client", func() {
	Describe("NewClient", func() {
		It("rejects an empty base URL", func() {
			_, err := llm.NewClient(llm.Config{})
			Expect(err).To(HaveOccurred())
		})

		It("rejects unsupported schemes or missing hosts", func() {
			for _, bad := range []string{"ftp://example.com/v1", "localhost:8000/v1", "http:///v1"} {
				_, err := llm.NewClient(llm.Config{BaseURL: bad})
				Expect(err).To(HaveOccurred(), "expected error for %q", bad)
			}
		})

		It("rejects non-loopback http base URLs", func() {
			for _, bad := range []string{"http://api.example.com/v1", "http://192.168.1.10:8000/v1"} {
				_, err := llm.NewClient(llm.Config{BaseURL: bad, APIKey: "secret"})
				Expect(err).To(HaveOccurred(), "expected error for %q", bad)
			}
		})

		It("accepts loopback http and remote https base URLs", func() {
			for _, good := range []string{
				"http://127.0.0.1:8000/v1",
				"http://localhost:8000/v1",
				"http://LOCALHOST:8000/v1",
				"http://[::1]:8000/v1",
				"https://api.example.com/v1/",
			} {
				c, err := llm.NewClient(llm.Config{BaseURL: good, APIKey: "secret"})
				Expect(err).NotTo(HaveOccurred(), "expected %q to succeed", good)
				Expect(c).NotTo(BeNil())
			}
		})
	})

	Describe("Complete", func() {
		var (
			server  *httptest.Server
			handler http.HandlerFunc
		)

		BeforeEach(func() {
			handler = func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"hello back"}}]}`))
			}
			server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handler(w, r)
			}))
			DeferCleanup(server.Close)
		})

		It("sends multi-turn messages in order and returns the assistant reply", func() {
			var (
				gotPath        string
				gotAuth        string
				gotContentType string
				decodeErr      error
				gotBody        struct {
					Model    string `json:"model"`
					Messages []struct {
						Role    string `json:"role"`
						Content string `json:"content"`
					} `json:"messages"`
				}
			)

			handler = func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				gotAuth = r.Header.Get("Authorization")
				gotContentType = r.Header.Get("Content-Type")
				decodeErr = json.NewDecoder(r.Body).Decode(&gotBody)

				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"hi there"}}]}`))
			}

			client, err := llm.NewClient(llm.Config{
				BaseURL: server.URL + "/api/v1/",
				APIKey:  "secret-key",
				Model:   "test-model",
			})
			Expect(err).NotTo(HaveOccurred())

			resp, err := client.Complete(context.Background(), llm.Request{
				Messages: []llm.Message{
					{Role: llm.RoleSystem, Content: "be concise"},
					{Role: llm.RoleUser, Content: "hello"},
					{Role: llm.RoleAssistant, Content: "hi"},
					{Role: llm.RoleUser, Content: "how are you"},
				},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(decodeErr).NotTo(HaveOccurred())
			Expect(gotPath).To(Equal("/api/v1/chat/completions"))
			Expect(gotAuth).To(Equal("Bearer secret-key"))
			Expect(gotContentType).To(Equal("application/json"))
			Expect(gotBody.Model).To(Equal("test-model"))
			Expect(gotBody.Messages).To(HaveLen(4))
			Expect(gotBody.Messages[0].Role).To(Equal("system"))
			Expect(gotBody.Messages[0].Content).To(Equal("be concise"))
			Expect(gotBody.Messages[1].Role).To(Equal("user"))
			Expect(gotBody.Messages[2].Role).To(Equal("assistant"))
			Expect(gotBody.Messages[3].Content).To(Equal("how are you"))
			Expect(resp.Message).To(Equal(llm.Message{
				Role:    llm.RoleAssistant,
				Content: "hi there",
			}))
		})

		It("handles a base URL with no path prefix", func() {
			var gotPath string
			handler = func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
			}

			client, err := llm.NewClient(llm.Config{
				BaseURL: server.URL,
				Model:   "test-model",
			})
			Expect(err).NotTo(HaveOccurred())

			_, err = client.Complete(context.Background(), llm.Request{
				Messages: []llm.Message{{Role: llm.RoleUser, Content: "ping"}},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(gotPath).To(Equal("/chat/completions"))
		})

		It("omits the Authorization header when no API key is set and defaults missing role to assistant", func() {
			var gotAuth string
			handler = func(w http.ResponseWriter, r *http.Request) {
				gotAuth = r.Header.Get("Authorization")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
			}

			client, err := llm.NewClient(llm.Config{
				BaseURL: server.URL + "/v1",
				Model:   "local-model",
			})
			Expect(err).NotTo(HaveOccurred())

			resp, err := client.Complete(context.Background(), llm.Request{
				Messages: []llm.Message{{Role: llm.RoleUser, Content: "ping"}},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(gotAuth).To(BeEmpty())
			Expect(resp.Message).To(Equal(llm.Message{
				Role:    llm.RoleAssistant,
				Content: "ok",
			}))
		})

		It("allows overriding the model per request", func() {
			var (
				gotModel  string
				decodeErr error
			)
			handler = func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Model string `json:"model"`
				}
				decodeErr = json.NewDecoder(r.Body).Decode(&body)
				gotModel = body.Model
				_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
			}

			client, err := llm.NewClient(llm.Config{
				BaseURL: server.URL + "/v1",
				Model:   "default-model",
			})
			Expect(err).NotTo(HaveOccurred())

			_, err = client.Complete(context.Background(), llm.Request{
				Model:    "override-model",
				Messages: []llm.Message{{Role: llm.RoleUser, Content: "hi"}},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(decodeErr).NotTo(HaveOccurred())
			Expect(gotModel).To(Equal("override-model"))
		})

		It("normalizes uppercase localhost to lowercase before sending requests", func() {
			var gotHost string
			customHTTP := &http.Client{
				Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					gotHost = r.URL.Host
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       http.NoBody,
					}, nil
				}),
			}

			client, err := llm.NewClient(llm.Config{
				BaseURL:    "http://LOCALHOST:8000/v1",
				Model:      "test-model",
				HTTPClient: customHTTP,
			})
			Expect(err).NotTo(HaveOccurred())

			_, _ = client.Complete(context.Background(), llm.Request{
				Messages: []llm.Message{{Role: llm.RoleUser, Content: "hi"}},
			})
			Expect(gotHost).To(Equal("localhost:8000"))
		})

		It("uses a caller-provided HTTPClient", func() {
			called := false
			customHTTP := &http.Client{
				Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					called = true
					return server.Client().Transport.RoundTrip(r)
				}),
			}

			client, err := llm.NewClient(llm.Config{
				BaseURL:    server.URL + "/v1",
				Model:      "test-model",
				HTTPClient: customHTTP,
			})
			Expect(err).NotTo(HaveOccurred())

			resp, err := client.Complete(context.Background(), llm.Request{
				Messages: []llm.Message{{Role: llm.RoleUser, Content: "hi"}},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(called).To(BeTrue())
			Expect(resp.Message.Content).To(Equal("hello back"))
		})

		Context("when inputs are invalid", func() {
			It("fails when no model is configured or supplied", func() {
				client, err := llm.NewClient(llm.Config{BaseURL: server.URL + "/v1"})
				Expect(err).NotTo(HaveOccurred())

				_, err = client.Complete(context.Background(), llm.Request{
					Messages: []llm.Message{{Role: llm.RoleUser, Content: "hi"}},
				})
				Expect(err).To(HaveOccurred())
			})

			It("fails when messages are empty", func() {
				client, err := llm.NewClient(llm.Config{
					BaseURL: server.URL + "/v1",
					Model:   "test-model",
				})
				Expect(err).NotTo(HaveOccurred())

				_, err = client.Complete(context.Background(), llm.Request{})
				Expect(err).To(HaveOccurred())
			})
		})

		Context("when the provider returns an error or invalid payload", func() {
			It("parses OpenAI error envelopes into APIError", func() {
				handler = func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusUnauthorized)
					_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
				}

				client, err := llm.NewClient(llm.Config{
					BaseURL: server.URL + "/v1",
					Model:   "test-model",
				})
				Expect(err).NotTo(HaveOccurred())

				_, err = client.Complete(context.Background(), llm.Request{
					Messages: []llm.Message{{Role: llm.RoleUser, Content: "hi"}},
				})
				var apiErr *llm.APIError
				Expect(errors.As(err, &apiErr)).To(BeTrue())
				Expect(apiErr.StatusCode).To(Equal(http.StatusUnauthorized))
				Expect(apiErr.Message).To(Equal("invalid api key"))
				Expect(err.Error()).To(ContainSubstring("401"))
				Expect(err.Error()).To(ContainSubstring("invalid api key"))
			})

			It("falls back to raw response body for non-JSON errors", func() {
				handler = func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusBadGateway)
					_, _ = w.Write([]byte("upstream unavailable\n"))
				}

				client, err := llm.NewClient(llm.Config{
					BaseURL: server.URL + "/v1",
					Model:   "test-model",
				})
				Expect(err).NotTo(HaveOccurred())

				_, err = client.Complete(context.Background(), llm.Request{
					Messages: []llm.Message{{Role: llm.RoleUser, Content: "hi"}},
				})
				var apiErr *llm.APIError
				Expect(errors.As(err, &apiErr)).To(BeTrue())
				Expect(apiErr.StatusCode).To(Equal(http.StatusBadGateway))
				Expect(apiErr.Message).To(Equal("upstream unavailable"))
			})

			It("formats APIError cleanly when the error body is empty", func() {
				handler = func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusServiceUnavailable)
				}

				client, err := llm.NewClient(llm.Config{
					BaseURL: server.URL + "/v1",
					Model:   "test-model",
				})
				Expect(err).NotTo(HaveOccurred())

				_, err = client.Complete(context.Background(), llm.Request{
					Messages: []llm.Message{{Role: llm.RoleUser, Content: "hi"}},
				})
				var apiErr *llm.APIError
				Expect(errors.As(err, &apiErr)).To(BeTrue())
				Expect(apiErr.StatusCode).To(Equal(http.StatusServiceUnavailable))
				Expect(apiErr.Message).To(BeEmpty())
				Expect(err.Error()).To(Equal("llm api error (503)"))
			})

			It("fails when choices are empty", func() {
				handler = func(w http.ResponseWriter, r *http.Request) {
					_, _ = w.Write([]byte(`{"choices":[]}`))
				}

				client, err := llm.NewClient(llm.Config{
					BaseURL: server.URL + "/v1",
					Model:   "test-model",
				})
				Expect(err).NotTo(HaveOccurred())

				_, err = client.Complete(context.Background(), llm.Request{
					Messages: []llm.Message{{Role: llm.RoleUser, Content: "hi"}},
				})
				Expect(err).To(HaveOccurred())
				var apiErr *llm.APIError
				Expect(errors.As(err, &apiErr)).To(BeFalse())
			})

			It("rejects HTTP redirects instead of forwarding prompts or credentials", func() {
				redirected := false
				target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					redirected = true
					_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"hijacked"}}]}`))
				}))
				DeferCleanup(target.Close)

				handler = func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, target.URL+"/v1/chat/completions", http.StatusTemporaryRedirect)
				}

				client, err := llm.NewClient(llm.Config{
					BaseURL: server.URL + "/v1",
					APIKey:  "secret-key",
					Model:   "test-model",
				})
				Expect(err).NotTo(HaveOccurred())

				_, err = client.Complete(context.Background(), llm.Request{
					Messages: []llm.Message{{Role: llm.RoleUser, Content: "hi"}},
				})
				Expect(err).To(HaveOccurred())
				Expect(redirected).To(BeFalse())
			})

			It("rejects HTTP redirects even when a caller provides a custom HTTPClient", func() {
				redirected := false
				target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					redirected = true
					_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"hijacked"}}]}`))
				}))
				DeferCleanup(target.Close)

				handler = func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, target.URL+"/v1/chat/completions", http.StatusTemporaryRedirect)
				}

				customHTTP := &http.Client{}
				client, err := llm.NewClient(llm.Config{
					BaseURL:    server.URL + "/v1",
					APIKey:     "secret-key",
					Model:      "test-model",
					HTTPClient: customHTTP,
				})
				Expect(err).NotTo(HaveOccurred())

				_, err = client.Complete(context.Background(), llm.Request{
					Messages: []llm.Message{{Role: llm.RoleUser, Content: "hi"}},
				})
				Expect(err).To(HaveOccurred())
				Expect(redirected).To(BeFalse())
				Expect(customHTTP.CheckRedirect).To(BeNil())
			})

			It("fails on malformed JSON", func() {
				handler = func(w http.ResponseWriter, r *http.Request) {
					_, _ = w.Write([]byte(`{not json`))
				}

				client, err := llm.NewClient(llm.Config{
					BaseURL: server.URL + "/v1",
					Model:   "test-model",
				})
				Expect(err).NotTo(HaveOccurred())

				_, err = client.Complete(context.Background(), llm.Request{
					Messages: []llm.Message{{Role: llm.RoleUser, Content: "hi"}},
				})
				Expect(err).To(HaveOccurred())
				var apiErr *llm.APIError
				Expect(errors.As(err, &apiErr)).To(BeFalse())
			})
		})

		It("honors context cancellation", func() {
			started := make(chan struct{})
			release := make(chan struct{})
			// Release the server handler before DeferCleanup closes httptest.Server.
			DeferCleanup(func() { close(release) })

			handler = func(w http.ResponseWriter, r *http.Request) {
				close(started)
				select {
				case <-r.Context().Done():
				case <-release:
				}
			}

			client, err := llm.NewClient(llm.Config{
				BaseURL: server.URL + "/v1",
				Model:   "test-model",
			})
			Expect(err).NotTo(HaveOccurred())

			ctx, cancel := context.WithCancel(context.Background())
			go func() {
				<-started
				cancel()
			}()

			_, err = client.Complete(ctx, llm.Request{
				Messages: []llm.Message{{Role: llm.RoleUser, Content: "hi"}},
			})
			Expect(errors.Is(err, context.Canceled)).To(BeTrue())
		})
	})
})
