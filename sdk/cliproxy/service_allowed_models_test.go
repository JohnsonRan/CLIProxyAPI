package cliproxy

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/modelconfig"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	sdkAuth "github.com/router-for-me/CLIProxyAPI/v8/sdk/auth"
	coreauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/config"
)

func TestRegisterModelsForAuth_CredentialAllowedModels(t *testing.T) {
	service := &Service{cfg: &config.Config{}}
	auth := &coreauth.Auth{
		ID:       "auth-gemini-allowed",
		Provider: "gemini",
		Prefix:   "team",
		Status:   coreauth.StatusActive,
		Attributes: map[string]string{
			"auth_kind":       "oauth",
			"allowed_models":  "gemini-2.5-*",
			"excluded_models": "gemini-2.5-flash",
		},
	}
	registry := GlobalModelRegistry()
	registry.UnregisterClient(auth.ID)
	t.Cleanup(func() { registry.UnregisterClient(auth.ID) })

	service.registerModelsForAuth(context.Background(), auth)

	var ids []string
	for _, model := range registry.GetModelsForClient(auth.ID) {
		ids = append(ids, model.ID)
	}
	if len(ids) == 0 {
		t.Fatal("expected allowed models to be registered")
	}
	for _, id := range ids {
		base := strings.TrimPrefix(id, "team/")
		if !modelconfig.MatchExcludedModelPattern("gemini-2.5-*", base) {
			t.Errorf("model %q registered outside the allow-list", id)
		}
		if base == "gemini-2.5-flash" {
			t.Errorf("excluded model %q registered", id)
		}
	}
	// The allow-list matches upstream IDs, so the prefixed route stays available.
	if !slices.Contains(ids, "team/gemini-2.5-pro") {
		t.Errorf("expected prefixed allowed model, got %v", ids)
	}
}

// A file-backed Codex API key skips config entries and lists the default
// Codex models; its allow-list still applies to that list.
func TestRegisterModelsForAuth_CredentialAllowedModelsFileAPIKey(t *testing.T) {
	var allowedID string
	defaults := 0
	for _, model := range registry.GetCodexProModels() {
		if model == nil {
			continue
		}
		defaults++
		if allowedID == "" {
			allowedID = model.ID
		}
	}
	if defaults < 2 {
		t.Skipf("need at least two default Codex models, got %d", defaults)
	}
	service := &Service{cfg: &config.Config{}}
	auth := &coreauth.Auth{
		ID:       "auth-codex-file-apikey-allowed",
		Provider: "codex",
		Status:   coreauth.StatusActive,
		Attributes: map[string]string{
			coreauth.AttributeAuthKind:      coreauth.AuthKindAPIKey,
			coreauth.AttributeAPIKey:        "sk-test",
			coreauth.AttributeSourceBackend: coreauth.AuthSourceFile,
			"allowed_models":                strings.ToUpper(allowedID),
		},
	}
	reg := GlobalModelRegistry()
	reg.UnregisterClient(auth.ID)
	t.Cleanup(func() { reg.UnregisterClient(auth.ID) })

	service.registerModelsForAuth(context.Background(), auth)

	var ids []string
	for _, model := range reg.GetModelsForClient(auth.ID) {
		ids = append(ids, model.ID)
	}
	if !slices.Equal(ids, []string{allowedID}) {
		t.Fatalf("registered models = %v, want [%s]", ids, allowedID)
	}
}

func TestApplyAllowedModels(t *testing.T) {
	models := []*ModelInfo{{ID: "a-1"}, {ID: "A-2"}, {ID: "b-1"}, nil}
	ids := func(in []*ModelInfo) []string {
		var out []string
		for _, m := range in {
			out = append(out, m.ID)
		}
		return out
	}
	if got := ids(applyAllowedModels(models, []string{"a-*"})); !slices.Equal(got, []string{"a-1", "A-2"}) {
		t.Fatalf("wildcard allow-list = %v", got)
	}
	if got := applyAllowedModels(models, []string{" ", ""}); len(got) != len(models) {
		t.Fatalf("blank allow-list must not restrict, got %d models", len(got))
	}
	if got := applyAllowedModels(models, []string{"none"}); len(got) != 0 {
		t.Fatalf("non-matching allow-list = %v", ids(got))
	}
}

func TestApplyAllowedModelsKeepsExactRoutesAndSourceExclusions(t *testing.T) {
	const source = "copilot/alpha"
	const derived = "copilot/alpha(high)"
	models := []*ModelInfo{{ID: source, SourceModelID: source}, {ID: derived, SourceModelID: source}}
	if got := applyAllowedModels(models, []string{source}); len(got) != 1 || got[0].ID != source {
		t.Fatalf("allowing %q should admit only that route, got %v", source, got)
	}
	if got := applyAllowedModels(models, []string{derived}); len(got) != 1 || got[0].ID != derived {
		t.Fatalf("allowing %q should admit only that route, got %v", derived, got)
	}
	if got := applyExcludedModels(models, []string{source}); len(got) != 0 {
		t.Fatalf("excluding %q should also block its derived route, got %v", source, got)
	}
}

func TestRegisterModelsForAuth_CredentialAllowedModelsFiltersStaticPluginModels(t *testing.T) {
	const provider = "kimi"
	service := &Service{cfg: &config.Config{}, pluginHost: newPluginStaticModelHost(t, provider)}
	auth := &coreauth.Auth{
		ID: t.Name(), Provider: provider, Status: coreauth.StatusActive,
		Attributes: map[string]string{"auth_kind": "oauth", "allowed_models": pluginStaticCredentialModel},
	}
	registry := GlobalModelRegistry()
	t.Cleanup(func() { registry.UnregisterClient(auth.ID) })

	service.registerModelsForAuth(t.Context(), auth)

	var ids []string
	for _, model := range registry.GetModelsForClient(auth.ID) {
		ids = append(ids, model.ID)
	}
	if !slices.Equal(ids, []string{pluginStaticCredentialModel}) {
		t.Fatalf("registered models = %v, want only %q", ids, pluginStaticCredentialModel)
	}
}

func TestApplyAllowedModelsAfterAntigravityBareGeminiFamilies(t *testing.T) {
	hints := antigravityModelCapabilityHints{
		ModelIDs: map[string]struct{}{
			"gemini-4-neon-low":  {},
			"gemini-4-neon-high": {},
		},
		catalogModels: map[string]sdkAuth.AntigravityCatalogModel{
			"gemini-4-neon-low":  {DisplayName: "Gemini 4 Neon (Low)", InputTokenLimit: 1048576, OutputTokenLimit: 65536},
			"gemini-4-neon-high": {DisplayName: "Gemini 4 Neon (High)", InputTokenLimit: 1048576, OutputTokenLimit: 65536},
		},
	}
	tests := []struct {
		name    string
		allowed string
		want    []string
	}{
		// The bare ID resolves to either variant at runtime, so allowing one
		// variant must not publish it.
		{name: "variant", allowed: "gemini-4-neon-high", want: []string{"gemini-4-neon-high"}},
		{name: "bare family", allowed: "gemini-4-neon", want: []string{"gemini-4-neon"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &coreauth.Auth{
				ID:         "ag-allowed-bare-family",
				Provider:   "antigravity",
				Attributes: map[string]string{"allowed_models": tt.allowed},
			}
			models, _ := (&Service{}).antigravityModelsAndCandidatesForHintsWithConfig(auth, hints, &config.Config{})
			ids := make([]string, 0, len(models))
			for _, m := range models {
				ids = append(ids, m.ID)
			}
			slices.Sort(ids)
			if !slices.Equal(ids, tt.want) {
				t.Fatalf("published models = %v, want %v", ids, tt.want)
			}
		})
	}
}
