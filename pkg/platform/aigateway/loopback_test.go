package aigateway_test

import (
	"testing"

	"github.com/behaviorengineering/majordomo/pkg/platform/aigateway"
)

func TestLoopbackConfigured(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_API_KEY", "")
	t.Setenv("GOOGLE_GENERATIVE_AI_API_KEY", "")
	if (aigateway.Loopback{}).Configured() {
		t.Fatal("expected not configured without keys")
	}
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")
	if !(aigateway.Loopback{}).Configured() {
		t.Fatal("expected configured with a key")
	}
}

func TestLoopbackProvider(t *testing.T) {
	aigateway.ResetForTests()
	t.Cleanup(aigateway.ResetForTests)
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("GEMINI_API_KEY", "")

	p, err := aigateway.Loopback{}.Provider("")
	if err != nil {
		t.Fatal(err)
	}
	if p.APISchema != "openai" || p.APIKey != aigateway.DummyAPIKey || p.BaseURL == "" {
		t.Fatalf("provider=%+v", p)
	}
	if p.Model == "" {
		t.Fatal("expected the account's logical model for an empty model")
	}

	p, err = aigateway.Loopback{}.Provider("claude-picked")
	if err != nil {
		t.Fatal(err)
	}
	if p.Model != "claude-picked" {
		t.Fatalf("model=%q", p.Model)
	}
}
