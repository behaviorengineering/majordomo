package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestParseGatewayModel(t *testing.T) {
	b, a, err := ParseGatewayModel("deepinfra/deepseek-ai/DeepSeek-V4-Flash-0731")
	if err != nil || b != "deepinfra" || a != "deepseek-ai/DeepSeek-V4-Flash-0731" {
		t.Fatalf("deepinfra: b=%q a=%q err=%v", b, a, err)
	}
	b, a, err = ParseGatewayModel("@cf/google/gemma-4-26b-a4b-it")
	if err != nil || b != "cf_local" || a != "@cf/google/gemma-4-26b-a4b-it" {
		t.Fatalf("cf: b=%q a=%q err=%v", b, a, err)
	}
	if _, _, err := ParseGatewayModel("bare-model"); err == nil {
		t.Fatal("expected error for bare model")
	}
	if _, _, err := ParseGatewayModel("notabackend/foo"); err == nil {
		t.Fatal("expected error for unknown prefix")
	}
}

func TestEmitPolypusConfigDeepInfraDefaults(t *testing.T) {
	dir := t.TempDir()
	writeTowerDefaultsDeepInfra(t, dir)

	data, summary, err := EmitPolypusConfig(dir, []string{JobPRReview, JobContextDigest})
	if err != nil {
		t.Fatal(err)
	}
	if len(summary.BackendIDs) != 1 || summary.BackendIDs[0] != "deepinfra" {
		t.Fatalf("backends: %v", summary.BackendIDs)
	}
	if len(summary.Secrets) != 1 || summary.Secrets[0] != "DEEPINFRA_API_KEY" {
		t.Fatalf("secrets: %v", summary.Secrets)
	}
	wantAllows := []string{
		"deepseek-ai/DeepSeek-V4-Flash-0731",
		"google/gemma-4-26B-A4B-it",
	}
	if len(summary.AllowIDs) != len(wantAllows) {
		t.Fatalf("allow ids: %v", summary.AllowIDs)
	}
	for _, w := range wantAllows {
		if !contains(summary.AllowIDs, w) {
			t.Fatalf("missing allow %q in %v", w, summary.AllowIDs)
		}
	}

	var doc map[string]any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	backends, _ := doc["backends"].(map[string]any)
	di, _ := backends["deepinfra"].(map[string]any)
	models, _ := di["models"].(map[string]any)
	allow, _ := models["allow"].([]any)
	if len(allow) != 2 {
		t.Fatalf("yaml allow len=%d", len(allow))
	}
	if !strings.Contains(string(data), "chat: 15m") {
		t.Fatalf("expected 15m chat timeout in:\n%s", string(data))
	}
}

func TestEmitPolypusConfigEnabledRepoOverride(t *testing.T) {
	dir := t.TempDir()
	writeTowerDefaultsDeepInfra(t, dir)
	_ = os.WriteFile(filepath.Join(dir, "demo.yaml"), []byte(`
scm: github
repository:
  owner: acme
  name: demo
ai_providers:
  polypus_gemma:
    api_schema: openai
    api_key: local
    model: deepinfra/google/gemma-4-31B-it
    base_url: "${POLYPUS_BASE_URL:-http://127.0.0.1:1320}/v1"
    timeout: "120s"
`), 0o644)

	_, summary, err := EmitPolypusConfig(dir, []string{JobPRReview})
	if err != nil {
		t.Fatal(err)
	}
	if !contains(summary.AllowIDs, "google/gemma-4-31B-it") {
		t.Fatalf("override model missing: %v", summary.AllowIDs)
	}
}

func TestEmitPolypusConfigDisabledRepoIgnored(t *testing.T) {
	dir := t.TempDir()
	writeTowerDefaultsDeepInfra(t, dir)
	_ = os.WriteFile(filepath.Join(dir, "parked.yaml"), []byte(`
enabled: false
scm: github
repository:
  owner: acme
  name: parked
ai_providers:
  polypus_gemma:
    model: deepinfra/google/only-in-parked
job_configs:
  pr-review:
    modules:
      summary:
        provider: polypus_gemma
`), 0o644)

	_, summary, err := EmitPolypusConfig(dir, []string{JobPRReview})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range summary.AllowIDs {
		if strings.Contains(a, "only-in-parked") {
			t.Fatalf("disabled repo model leaked: %v", summary.AllowIDs)
		}
	}
}

func TestEmitPolypusConfigCloudflare(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "_defaults.yaml"), []byte(`
ai_providers:
  gem:
    api_schema: openai
    api_key: local
    model: "@cf/google/gemma-4-26b-a4b-it"
    base_url: "http://127.0.0.1:1320/v1"
job_configs:
  pr-review:
    modules:
      summary:
        provider: gem
`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "demo.yaml"), []byte(`
scm: github
repository:
  owner: acme
  name: demo
`), 0o644)

	_, summary, err := EmitPolypusConfig(dir, []string{JobPRReview})
	if err != nil {
		t.Fatal(err)
	}
	if !contains(summary.BackendIDs, "cf_local") {
		t.Fatalf("backends: %v", summary.BackendIDs)
	}
	for _, s := range summary.Secrets {
		if s != "CF_AI_API_KEY" && s != "CF_ACCOUNT_ID" {
			t.Fatalf("unexpected secret %q", s)
		}
	}
}

func TestEmitPolypusConfigJobsFilter(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "_defaults.yaml"), []byte(`
ai_providers:
  rev:
    api_schema: openai
    api_key: local
    model: deepinfra/org/review-only
    base_url: "http://127.0.0.1:1320/v1"
  dig:
    api_schema: openai
    api_key: local
    model: deepinfra/org/digest-only
    base_url: "http://127.0.0.1:1320/v1"
job_configs:
  pr-review:
    modules:
      filereview:
        provider: rev
  context-digest:
    modules:
      bootstrap_story:
        provider: dig
`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "demo.yaml"), []byte(`
scm: github
repository:
  owner: acme
  name: demo
`), 0o644)

	_, summary, err := EmitPolypusConfig(dir, []string{JobPRReview})
	if err != nil {
		t.Fatal(err)
	}
	if contains(summary.AllowIDs, "org/digest-only") {
		t.Fatalf("digest model should not appear: %v", summary.AllowIDs)
	}
	if !contains(summary.AllowIDs, "org/review-only") {
		t.Fatalf("review model missing: %v", summary.AllowIDs)
	}
}

func writeTowerDefaultsDeepInfra(t *testing.T, dir string) {
	t.Helper()
	const defaults = `
ai_providers:
  polypus_deepseek:
    api_schema: openai
    api_key: local
    model: deepinfra/deepseek-ai/DeepSeek-V4-Flash-0731
    base_url: "${POLYPUS_BASE_URL:-http://127.0.0.1:1320}/v1"
    timeout: "120s"
  polypus_deepseek_rlm:
    api_schema: openai
    api_key: local
    model: deepinfra/deepseek-ai/DeepSeek-V4-Flash-0731
    base_url: "${POLYPUS_BASE_URL:-http://127.0.0.1:1320}/v1"
    timeout: "15m"
  polypus_gemma:
    api_schema: openai
    api_key: local
    model: deepinfra/google/gemma-4-26B-A4B-it
    base_url: "${POLYPUS_BASE_URL:-http://127.0.0.1:1320}/v1"
    timeout: "120s"
  polypus_gemma_rlm:
    api_schema: openai
    api_key: local
    model: deepinfra/google/gemma-4-26B-A4B-it
    base_url: "${POLYPUS_BASE_URL:-http://127.0.0.1:1320}/v1"
    timeout: "15m"
job_configs:
  pr-review:
    modules:
      filereview:
        provider: polypus_deepseek
      summary:
        provider: polypus_gemma
  context-digest:
    modules:
      typology_package_inspector:
        provider: polypus_deepseek_rlm
      bootstrap_story:
        provider: polypus_gemma
`
	if err := os.WriteFile(filepath.Join(dir, "_defaults.yaml"), []byte(defaults), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "demo.yaml"), []byte(`
scm: github
repository:
  owner: acme
  name: demo
`), 0o644)
}

func contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}
