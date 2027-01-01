package auth

import (
	"testing"

	"github.com/MoeForge/moego/json"
	coreauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
)

func TestDecodeOAuthFileMetadataAllowedModels(t *testing.T) {
	for _, tc := range []struct {
		name    string
		raw     string
		strict  bool
		wantErr bool
	}{
		{"valid strict", `{"type":"codex","allowed_models":["gpt-*"]}`, true, false},
		{"mixed strict rejected", `{"type":"codex","allowed_models":["gpt-*",1]}`, true, true},
		{"wrong type strict rejected", `{"type":"codex","allowed_models":{"a":1}}`, true, true},
		{"mixed lenient kept", `{"type":"codex","allowed_models":["gpt-*",1]}`, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			metadata, _, err := DecodeOAuthFileMetadata([]byte(tc.raw), tc.strict)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, want error %v", err, tc.wantErr)
			}
			if metadata == nil {
				t.Fatal("metadata is nil")
			}
		})
	}
}

func TestCredentialFieldPatchAllowedModels(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fields  string
		wantErr bool
		want    string
	}{
		{"set", `{"allowed_models":[" Gpt-* ","gpt-*","o3"]}`, false, "gpt-*,o3"},
		{"empty clears", `{"allowed_models":[]}`, false, ""},
		{"null clears", `{"allowed_models":null}`, false, ""},
		{"string rejected", `{"allowed_models":"gpt-*"}`, true, ""},
		{"non-string rejected", `{"allowed_models":["gpt-*",1]}`, true, ""},
		{"nested rejected", `{"allowed_models.0":"gpt-*"}`, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal([]byte(tc.fields), &fields); err != nil {
				t.Fatal(err)
			}
			patch, err := ParseCredentialFieldPatch(fields)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, want error %v", err, tc.wantErr)
			}
			if err != nil {
				return
			}
			a := &coreauth.Auth{Attributes: map[string]string{"allowed_models": "keep-*", "excluded_models": "stale-*"}}
			patch.Apply(a)
			got, exists := a.Attributes["allowed_models"]
			if got != tc.want || (tc.want == "" && exists) {
				t.Fatalf("allowed_models = %q (present %v), want %q", got, exists, tc.want)
			}
			if a.Attributes["excluded_models"] != "stale-*" {
				t.Fatalf("excluded_models changed: %q", a.Attributes["excluded_models"])
			}
		})
	}
}
