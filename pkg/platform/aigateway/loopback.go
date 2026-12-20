package aigateway

import (
	"fmt"
	"strings"

	stropdspy "github.com/behaviorengineering/strop/pkg/dspy"
)

// Loopback hands strop an OpenAI-schema provider aimed at the embedded gateway.
// The binary that owns the gateway registers it with judge.UseGateway, so Judge
// never starts the gateway itself.
type Loopback struct{}

// Configured reports whether the gateway can start (at least one real key).
func (Loopback) Configured() bool {
	_, err := NewAccountFromEnv()
	return err == nil
}

// Provider starts the gateway if needed and returns a provider for model.
// An empty model means the account's logical model.
func (Loopback) Provider(model string) (stropdspy.ProviderConfig, error) {
	gw, err := Ensure()
	if err != nil {
		return stropdspy.ProviderConfig{}, err
	}
	account, err := NewAccountFromEnv()
	if err != nil {
		return stropdspy.ProviderConfig{}, fmt.Errorf("resolve gateway account: %w", err)
	}
	model = strings.TrimSpace(model)
	if model == "" {
		model = LogicalModel(account)
	}
	return stropdspy.ProviderConfig{
		APIKey:    DummyAPIKey,
		Model:     model,
		BaseURL:   gw.BaseURL(),
		APISchema: "openai",
		Timeout:   "120s",
	}, nil
}
