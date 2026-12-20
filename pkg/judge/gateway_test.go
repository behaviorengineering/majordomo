package judge_test

import (
	"context"
	"errors"
	"testing"

	stropdspy "github.com/behaviorengineering/strop/pkg/dspy"

	"github.com/behaviorengineering/majordomo/pkg/judge"
	"github.com/behaviorengineering/majordomo/pkg/platform/aigateway"
	"github.com/behaviorengineering/majordomo/pkg/platform/config"
)

// useLoopback resets Judge and registers the embedded gateway, as cmd/majordomo does.
func useLoopback(t *testing.T) {
	t.Helper()
	judge.ResetRegistryForTests()
	judge.UseGateway(aigateway.Loopback{})
	t.Cleanup(func() {
		judge.ResetRegistryForTests()
		aigateway.ResetForTests()
	})
}

type fakeGateway struct {
	configured bool
	asked      []string
}

func (f *fakeGateway) Configured() bool { return f.configured }

func (f *fakeGateway) Provider(model string) (stropdspy.ProviderConfig, error) {
	f.asked = append(f.asked, model)
	if model == "" {
		model = "fake-default"
	}
	return stropdspy.ProviderConfig{Model: model, APISchema: "openai"}, nil
}

func TestResolveProviderWithoutGateway(t *testing.T) {
	judge.ResetRegistryForTests()
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	if judge.LLMConfigured() {
		t.Fatal("expected LLMConfigured false with no gateway registered")
	}
	if _, err := judge.ResolveProvider(); err == nil {
		t.Fatal("expected error with no gateway registered")
	}
}

func TestNewRuntimeWithoutGatewaySkipsReviewTasks(t *testing.T) {
	judge.ResetRegistryForTests()
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	_, err := judge.NewRuntime(context.Background(), config.RepoConfig{}, judge.RuntimeOptions{})
	if err == nil {
		t.Fatal("expected no tasks registered with no gateway")
	}
	if err := judge.EnsureStropReady(); !errors.Is(err, judge.ErrNotReady) {
		t.Fatalf("EnsureStropReady err=%v", err)
	}
}

func TestResolveGatewayProviderFallsBackToMajordomoModel(t *testing.T) {
	judge.ResetRegistryForTests()
	t.Cleanup(judge.ResetRegistryForTests)
	fake := &fakeGateway{configured: true}
	judge.UseGateway(fake)
	t.Setenv("MAJORDOMO_MODEL", "env-model")

	p, err := judge.ResolveGatewayProvider("")
	if err != nil {
		t.Fatal(err)
	}
	if p.Model != "env-model" {
		t.Fatalf("model=%q", p.Model)
	}

	t.Setenv("MAJORDOMO_MODEL", "")
	p, err = judge.ResolveGatewayProvider(" task-model ")
	if err != nil {
		t.Fatal(err)
	}
	if p.Model != "task-model" {
		t.Fatalf("model=%q", p.Model)
	}
	if len(fake.asked) != 2 || fake.asked[0] != "env-model" || fake.asked[1] != "task-model" {
		t.Fatalf("gateway asked for %q", fake.asked)
	}
}
