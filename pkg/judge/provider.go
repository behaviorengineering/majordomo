package judge

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	stropdspy "github.com/behaviorengineering/strop/pkg/dspy"
)

// defaultModuleTimeout is the outer Process budget for reliability interceptors.
// It must cover defaultModuleRetryAttempts at the longest provider hop
// (polypus_gemma_rlm is 15m in central config).
const defaultModuleTimeout = 45 * time.Minute

// defaultModuleRetryAttempts is the MaxAttempts for dspy-go RetryModuleInterceptor
// (NewRuntime) and for WrapLLMWithRetry on bare LLM hops such as RLM CreateLLM.
const defaultModuleRetryAttempts = 3

// Gateway serves model calls for tasks that have no explicit provider.
// The binary that owns the gateway registers one with UseGateway; Judge never
// starts a gateway itself.
type Gateway interface {
	// Configured reports whether the gateway has at least one real provider key.
	Configured() bool
	// Provider returns an OpenAI-schema provider for model, starting the
	// gateway if needed. An empty model means the gateway's default.
	Provider(model string) (stropdspy.ProviderConfig, error)
}

var (
	gatewayMu sync.RWMutex
	gateway   Gateway
)

// UseGateway registers the process-wide gateway. Nil removes it, and tasks that
// need the gateway then report it unavailable.
func UseGateway(g Gateway) {
	gatewayMu.Lock()
	defer gatewayMu.Unlock()
	gateway = g
}

func registeredGateway() Gateway {
	gatewayMu.RLock()
	defer gatewayMu.RUnlock()
	return gateway
}

// ResolveProvider returns an OpenAI-schema ProviderConfig from the registered
// gateway for MAJORDOMO_MODEL. Real provider keys stay with the gateway.
// Prefer ResolveGatewayProvider or NewRuntime for task-specific models.
func ResolveProvider() (stropdspy.ProviderConfig, error) {
	return ResolveGatewayProvider(strings.TrimSpace(os.Getenv("MAJORDOMO_MODEL")))
}

// LLMConfigured reports whether a gateway is registered and can start (at least one real key).
func LLMConfigured() bool {
	g := registeredGateway()
	return g != nil && g.Configured()
}

// ResolveGatewayProvider returns an OpenAI-schema ProviderConfig from the registered gateway.
// An empty model falls back to MAJORDOMO_MODEL, then to the gateway's default.
func ResolveGatewayProvider(model string) (stropdspy.ProviderConfig, error) {
	g := registeredGateway()
	if g == nil {
		return stropdspy.ProviderConfig{}, fmt.Errorf("%w: no gateway registered (call judge.UseGateway)", errGatewayUnavailable)
	}
	model = strings.TrimSpace(model)
	if model == "" {
		model = strings.TrimSpace(os.Getenv("MAJORDOMO_MODEL"))
	}
	return g.Provider(model)
}
