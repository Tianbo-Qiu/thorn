package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Tianbo-Qiu/thorn/internal/config"
	"github.com/Tianbo-Qiu/thorn/internal/llm"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "thorn: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("thorn", flag.ContinueOnError)
	fs.SetOutput(stderr)

	configPath := fs.String("config", "", "path to config file (env: THORN_CONFIG)")
	provider := fs.String("provider", "", "named provider from config file (env: THORN_PROVIDER)")
	baseURL := fs.String("base-url", "", "OpenAI-compatible API base URL (env: THORN_BASE_URL)")
	apiKey := fs.String("api-key", "", "API key (env: THORN_API_KEY)")
	model := fs.String("model", "", "model name (env: THORN_MODEL)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	prompt := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if prompt == "" {
		return errors.New("prompt is required (usage: thorn [flags] <prompt>)")
	}

	cfg, err := config.Load(config.Overrides{
		ConfigPath: *configPath,
		Provider:   *provider,
		BaseURL:    *baseURL,
		APIKey:     *apiKey,
		Model:      *model,
	})
	if err != nil {
		return err
	}

	client, err := llm.NewClient(llm.Config{
		BaseURL: cfg.BaseURL,
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
	})
	if err != nil {
		return err
	}

	resp, err := client.Complete(ctx, llm.Request{
		Messages: []llm.Message{
			{Role: llm.RoleUser, Content: prompt},
		},
	})
	if err != nil {
		return err
	}

	content := resp.Message.Content
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	_, err = io.WriteString(stdout, content)
	return err
}
