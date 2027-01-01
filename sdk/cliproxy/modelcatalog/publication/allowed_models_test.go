package publication

import (
	"slices"
	"testing"

	sdkauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/auth"
)

func TestApplyAllowedModels(t *testing.T) {
	models := []*ModelInfo{
		{ID: "copilot/alpha", SourceModelID: "copilot/alpha"},
		{ID: "copilot/alpha(high)", SourceModelID: "copilot/alpha"},
		{ID: "gemini-2.5-pro"},
		nil,
	}
	ids := func(in []*ModelInfo) []string {
		out := make([]string, 0, len(in))
		for _, m := range in {
			if m != nil {
				out = append(out, m.ID)
			}
		}
		return out
	}
	if got := ApplyAllowedModels(models, []string{" ", ""}); len(got) != len(models) {
		t.Fatalf("blank allow-list must not restrict, got %d models", len(got))
	}
	if got := ids(ApplyAllowedModels(models, []string{"COPILOT/ALPHA"})); !slices.Equal(got, []string{"copilot/alpha"}) {
		t.Fatalf("exact allow-list = %v, want [copilot/alpha]", got)
	}
	if got := ids(ApplyAllowedModels(models, []string{"copilot/*"})); !slices.Equal(got, []string{"copilot/alpha", "copilot/alpha(high)"}) {
		t.Fatalf("wildcard allow-list = %v", got)
	}
}

func TestBuildAntigravityCatalogAllowedAfterBareGeminiFamilySynthesis(t *testing.T) {
	hints := sdkauth.AntigravityModelCapabilityHints{
		ModelIDs: map[string]struct{}{
			"gemini-4-neon-low":  {},
			"gemini-4-neon-high": {},
		},
		CatalogModels: map[string]sdkauth.AntigravityCatalogModel{
			"gemini-4-neon-low":  {DisplayName: "Gemini 4 Neon (Low)", InputTokenLimit: 1048576, OutputTokenLimit: 65536},
			"gemini-4-neon-high": {DisplayName: "Gemini 4 Neon (High)", InputTokenLimit: 1048576, OutputTokenLimit: 65536},
		},
	}
	models, candidates := BuildAntigravityCatalog(nil, hints, AntigravityOptions{
		Allowed: []string{"gemini-4-neon-high"},
	})
	if len(models) != 1 || models[0].ID != "gemini-4-neon-high" {
		t.Fatalf("allowed variant published %v, want [gemini-4-neon-high]", models)
	}
	if len(candidates) < 2 {
		t.Fatalf("candidates should remain unfiltered by allow-list, got %d", len(candidates))
	}

	bareModels, _ := BuildAntigravityCatalog(nil, hints, AntigravityOptions{
		Allowed: []string{"gemini-4-neon"},
	})
	if len(bareModels) != 1 || bareModels[0].ID != "gemini-4-neon" {
		t.Fatalf("allowed bare family published %v, want [gemini-4-neon]", bareModels)
	}
}
