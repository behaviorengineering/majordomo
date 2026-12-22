package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// PolypusEmitSummary describes a generated CI Polypus config (no secret values).
type PolypusEmitSummary struct {
	BackendIDs []string
	AllowIDs   []string
	Secrets    []string
}

// ParseGatewayModel splits a gateway-qualified model id into Polypus backend id and allow-list id.
func ParseGatewayModel(model string) (backendID, allowID string, err error) {
	model = strings.TrimSpace(model)
	if model == "" {
		return "", "", fmt.Errorf("model id is empty")
	}
	if strings.HasPrefix(model, "@cf/") {
		return "cf_local", model, nil
	}
	i := strings.Index(model, "/")
	if i <= 0 || i >= len(model)-1 {
		return "", "", fmt.Errorf("model %q is not gateway-qualified (expected backend/id)", model)
	}
	prefix := model[:i]
	allowID = model[i+1:]
	backendID, ok := gatewayPrefixToBackendID(prefix)
	if !ok {
		return "", "", fmt.Errorf("unknown gateway prefix %q in model %q", prefix, model)
	}
	return backendID, allowID, nil
}

// Backend IDs the gateway prefix and the Polypus backend templates share.
const backendDeepInfra = "deepinfra"

func gatewayPrefixToBackendID(prefix string) (string, bool) {
	switch strings.ToLower(prefix) {
	case backendDeepInfra:
		return backendDeepInfra, true
	case "openrouter":
		return "openrouter", true
	case "gemini":
		return "gemini_paid", true
	default:
		return "", false
	}
}

type polypusBackendTemplate struct {
	Secrets      []string
	Remote       bool
	Extension    string
	BaseURL      string
	BearerEnv    string
	Capabilities []string
}

var polypusBackendTemplates = map[string]polypusBackendTemplate{
	backendDeepInfra: {
		Secrets:      []string{"DEEPINFRA_API_KEY"},
		Remote:       true,
		BaseURL:      "https://api.deepinfra.com/v1/openai",
		BearerEnv:    "DEEPINFRA_API_KEY",
		Capabilities: []string{"chat"},
	},
	"openrouter": {
		Secrets:      []string{"OPENROUTER_API_KEY"},
		Remote:       true,
		BaseURL:      "https://openrouter.ai/api/v1",
		BearerEnv:    "OPENROUTER_API_KEY",
		Capabilities: []string{"chat"},
	},
	"cf_local": {
		Secrets:      []string{"CF_AI_API_KEY", "CF_ACCOUNT_ID"},
		Remote:       true,
		Extension:    "cloudflare",
		BaseURL:      "https://api.cloudflare.com/client/v4/accounts/${CF_ACCOUNT_ID}/ai/v1",
		BearerEnv:    "CF_AI_API_KEY",
		Capabilities: []string{"chat"},
	},
	"gemini_paid": {
		Secrets:      []string{"GEMINI_API_KEY"},
		Remote:       true,
		Extension:    "gemini",
		BearerEnv:    "GEMINI_API_KEY",
		Capabilities: []string{"chat"},
	},
}

// EmitPolypusConfig loads central config and writes a minimal Polypus router YAML for CI.
func EmitPolypusConfig(configDir string, jobs []string) ([]byte, PolypusEmitSummary, error) {
	if len(jobs) == 0 {
		jobs = []string{JobPRReview, JobContextDigest}
	}
	for _, j := range jobs {
		if j != JobPRReview && j != JobContextDigest {
			return nil, PolypusEmitSummary{}, fmt.Errorf("unknown job %q (want pr-review or context-digest)", j)
		}
	}

	cfgs, err := LoadAll(configDir)
	if err != nil {
		return nil, PolypusEmitSummary{}, err
	}
	if len(cfgs) == 0 {
		defaults, err := LoadDefaults(configDir)
		if err != nil {
			return nil, PolypusEmitSummary{}, err
		}
		cfgs = []RepoConfig{defaults}
	}

	modelTimeouts := map[string]time.Duration{}
	modelSet := map[string]struct{}{}
	backendAllow := map[string]map[string]struct{}{}
	backendChatMax := map[string]time.Duration{}

	for _, job := range jobs {
		foundJob := false
		for _, cfg := range cfgs {
			jc, ok := cfg.JobConfigs[job]
			if !ok || len(jc.Modules) == 0 {
				continue
			}
			foundJob = true
			for _, mod := range jc.Modules {
				name := strings.TrimSpace(mod.Provider)
				if name == "" {
					return nil, PolypusEmitSummary{}, fmt.Errorf("job %q has module with empty provider", job)
				}
				prov, ok := cfg.AIProviders[name]
				if !ok {
					return nil, PolypusEmitSummary{}, fmt.Errorf("ai provider %q not found (job %q)", name, job)
				}
				model := strings.TrimSpace(prov.Model)
				if model == "" {
					return nil, PolypusEmitSummary{}, fmt.Errorf("ai provider %q has empty model", name)
				}
				modelSet[model] = struct{}{}
				d, err := parseProviderTimeout(prov.Timeout)
				if err != nil {
					return nil, PolypusEmitSummary{}, fmt.Errorf("ai provider %q: %w", name, err)
				}
				if prev, ok := modelTimeouts[model]; !ok || d > prev {
					modelTimeouts[model] = d
				}
			}
		}
		if !foundJob {
			return nil, PolypusEmitSummary{}, fmt.Errorf("no job_configs for job %q in central config", job)
		}
	}

	if len(modelSet) == 0 {
		return nil, PolypusEmitSummary{}, fmt.Errorf("no models collected for jobs %v", jobs)
	}

	globalChatMax := time.Duration(0)
	for model := range modelSet {
		backendID, allowID, err := ParseGatewayModel(model)
		if err != nil {
			return nil, PolypusEmitSummary{}, err
		}
		if _, ok := polypusBackendTemplates[backendID]; !ok {
			return nil, PolypusEmitSummary{}, fmt.Errorf("no polypus template for backend %q", backendID)
		}
		if backendAllow[backendID] == nil {
			backendAllow[backendID] = map[string]struct{}{}
		}
		backendAllow[backendID][allowID] = struct{}{}
		d := modelTimeouts[model]
		if d > backendChatMax[backendID] {
			backendChatMax[backendID] = d
		}
		if d > globalChatMax {
			globalChatMax = d
		}
	}

	backendIDs := sortedKeys(backendAllow)
	if len(backendIDs) == 0 {
		return nil, PolypusEmitSummary{}, fmt.Errorf("no backends derived from models")
	}

	secretSet := map[string]struct{}{}
	backendsOut := map[string]polypusBackendYAML{}
	var allAllow []string
	for _, bid := range backendIDs {
		tpl := polypusBackendTemplates[bid]
		for _, s := range tpl.Secrets {
			secretSet[s] = struct{}{}
		}
		allows := sortedKeysSet(backendAllow[bid])
		allAllow = append(allAllow, allows...)
		b := polypusBackendYAML{
			Remote:       tpl.Remote,
			Capabilities: tpl.Capabilities,
			Models: polypusModelsYAML{
				Sync:  true,
				Allow: allows,
			},
		}
		if tpl.Extension != "" {
			b.Extension = tpl.Extension
		}
		if tpl.BaseURL != "" {
			b.BaseURL = tpl.BaseURL
		}
		if tpl.BearerEnv != "" {
			b.Auth = &polypusAuthYAML{BearerEnv: tpl.BearerEnv}
		}
		backendsOut[bid] = b
	}

	chatDefault := backendIDs[0]
	if len(backendIDs) > 1 {
		chatDefault = backendIDs[0]
	}

	maxTimeout := globalChatMax
	if maxTimeout < 900*time.Second {
		maxTimeout = 900 * time.Second
	}

	backendTimeouts := map[string]polypusBackendTimeoutYAML{}
	for _, bid := range backendIDs {
		d := backendChatMax[bid]
		if d == 0 {
			d = 120 * time.Second
		}
		backendTimeouts[bid] = polypusBackendTimeoutYAML{Chat: formatPolypusDuration(d)}
	}

	doc := polypusCIConfigYAML{
		Processes: polypusProcessesYAML{MLX: false},
		ChatBackend: polypusCapabilityYAML{
			Enabled: true,
			Default: chatDefault,
		},
		VisionBackend:    polypusCapabilityYAML{Enabled: false},
		EmbedBackend:     polypusCapabilityYAML{Enabled: false},
		TTSBackend:       polypusCapabilityYAML{Enabled: false},
		STTBackend:       polypusCapabilityYAML{Enabled: false},
		ProxyBackend:     polypusCapabilityYAML{Enabled: false},
		SystemOneBackend: polypusCapabilityYAML{Enabled: false},
		BatchBackend:     polypusCapabilityYAML{Enabled: false},
		Timeouts: polypusTimeoutsYAML{
			Min:      "5s",
			Max:      formatPolypusDuration(maxTimeout),
			Chat:     formatPolypusDuration(globalChatMax),
			Backends: backendTimeouts,
		},
		Secrets:  sortedKeysSet(secretSet),
		Policy:   polypusPolicyYAML{RejectNonLoopbackBackends: true},
		Backends: backendsOut,
	}

	if globalChatMax == 0 {
		doc.Timeouts.Chat = "120s"
	}

	out, err := yaml.Marshal(&doc)
	if err != nil {
		return nil, PolypusEmitSummary{}, err
	}

	summary := PolypusEmitSummary{
		BackendIDs: backendIDs,
		AllowIDs:   allAllow,
		Secrets:    doc.Secrets,
	}
	return out, summary, nil
}

// WritePolypusConfig emits Polypus CI config and writes it to outPath (creates parent dirs).
func WritePolypusConfig(configDir, outPath string, jobs []string) (PolypusEmitSummary, error) {
	data, summary, err := EmitPolypusConfig(configDir, jobs)
	if err != nil {
		return PolypusEmitSummary{}, err
	}
	dir := filepath.Dir(outPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return PolypusEmitSummary{}, err
		}
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return PolypusEmitSummary{}, err
	}
	return summary, nil
}

func parseProviderTimeout(raw string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 120 * time.Second, nil
	}
	return time.ParseDuration(raw)
}

func formatPolypusDuration(d time.Duration) string {
	if d <= 0 {
		return "120s"
	}
	if d%time.Minute == 0 {
		m := d / time.Minute
		return fmt.Sprintf("%dm", m)
	}
	if d%time.Second == 0 {
		s := d / time.Second
		return fmt.Sprintf("%ds", s)
	}
	return d.String()
}

func sortedKeys(m map[string]map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedKeysSet(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

type polypusCIConfigYAML struct {
	Processes        polypusProcessesYAML          `yaml:"processes"`
	ChatBackend      polypusCapabilityYAML         `yaml:"chat_backend"`
	VisionBackend    polypusCapabilityYAML         `yaml:"vision_backend"`
	EmbedBackend     polypusCapabilityYAML         `yaml:"embed_backend"`
	TTSBackend       polypusCapabilityYAML         `yaml:"tts_backend"`
	STTBackend       polypusCapabilityYAML         `yaml:"stt_backend"`
	ProxyBackend     polypusCapabilityYAML         `yaml:"proxy_backend"`
	SystemOneBackend polypusCapabilityYAML         `yaml:"systemone_backend"`
	BatchBackend     polypusCapabilityYAML         `yaml:"batch_backend"`
	Timeouts         polypusTimeoutsYAML           `yaml:"timeouts"`
	Secrets          []string                      `yaml:"secrets"`
	Policy           polypusPolicyYAML             `yaml:"policy"`
	Backends         map[string]polypusBackendYAML `yaml:"backends"`
}

type polypusProcessesYAML struct {
	MLX bool `yaml:"mlx"`
}

type polypusCapabilityYAML struct {
	Enabled bool   `yaml:"enabled"`
	Default string `yaml:"default,omitempty"`
}

type polypusTimeoutsYAML struct {
	Min      string                               `yaml:"min"`
	Max      string                               `yaml:"max"`
	Chat     string                               `yaml:"chat"`
	Backends map[string]polypusBackendTimeoutYAML `yaml:"backends"`
}

type polypusBackendTimeoutYAML struct {
	Chat string `yaml:"chat"`
}

type polypusPolicyYAML struct {
	RejectNonLoopbackBackends bool `yaml:"reject_non_loopback_backends"`
}

type polypusBackendYAML struct {
	Remote       bool              `yaml:"remote,omitempty"`
	Extension    string            `yaml:"extension,omitempty"`
	BaseURL      string            `yaml:"base_url,omitempty"`
	Auth         *polypusAuthYAML  `yaml:"auth,omitempty"`
	Capabilities []string          `yaml:"capabilities"`
	Models       polypusModelsYAML `yaml:"models"`
}

type polypusAuthYAML struct {
	BearerEnv string `yaml:"bearer_env"`
}

type polypusModelsYAML struct {
	Sync  bool     `yaml:"sync"`
	Allow []string `yaml:"allow"`
}
