package provider

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/byteford/terraform-provider-nomadpack/internal/nomadpack"
)

// failingFake is a nomad-pack stand-in with an empty registry cache where
// every other command prints out and exits non-zero.
func failingFake(t *testing.T, out string) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "nomad-pack")
	script := `#!/bin/sh
if [ "$1 $2" = "registry list" ]; then echo 'No registries present in the cache.'; exit 0; fi
cat <<'EOF'
` + out + `
EOF
exit 255
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestDeploymentReadWhenPackInStateCannotBeRead(t *testing.T) {
	null, str := types.StringNull(), types.StringValue
	tests := []struct {
		name        string
		out         string
		source, ref types.String
		wantKept    bool
		wantRemoved bool
		wantErr     bool
	}{
		{name: "pack directory gone",
			out:    "! Failed To Find Pack\n!   Error: stat /old/web@latest: no such file or directory",
			source: null, ref: null, wantKept: true},
		{name: "directory no longer holds a pack",
			out:    "! Failed To Process Pack\n!   Error: failed to load pack: metadata.hcl file not found",
			source: null, ref: null, wantKept: true},
		{name: "var file gone",
			out:    `! Failed To Process Pack\n!   Error: error loading variable file "/old/v.hcl": stat /old/v.hcl: no such file or directory`,
			source: null, ref: null, wantKept: true},
		{name: "pack no longer renders with the vars in state",
			out:    "! Failed To Process Pack\n!   Error: admin_email is required when admin_username is set, set it or set\nadmin_username to an empty string\n!   Context:\n!            Filename: vikunja/templates/vikunja.nomad.tpl\n!            Position: 3,69\n!       Registry Name: github.com-org-nomad-packs\n!           Pack Name: vikunja",
			source: null, ref: null, wantKept: true},
		{name: "state sets a variable the pack at ref does not declare",
			out:    "! Failed To Process Pack\n!   Error: There is no variable named \"app_vault_enabled\". An override file\ncan only override a variable that was already declared in a primary\nconfiguration file.\n!   Context:\n!           HCL Range: <value for var app_vault_enabled from arguments>:1,1-5\n!       Registry Name: github.com-org-nomad-packs\n!           Pack Name: hermes\n!            Pack Ref: main",
			source: null, ref: null, wantKept: true},
		{name: "template execution error without position",
			out:    "! Failed To Process Pack\n!   Error: executing \"web.nomad.tpl\" at <.bad>: can't evaluate field bad\n!   Context:\n!            Filename: web/templates/web.nomad.tpl",
			source: null, ref: null, wantKept: true},
		{name: "registry_source cannot be fetched",
			out:    "! Could Not Install Registry\n  remote: Repository not found.",
			source: str(rsSource), ref: str("v1.2.3"), wantKept: true},
		{name: "deployment really gone",
			out:    "no jobs found",
			source: null, ref: null, wantRemoved: true},
		{name: "unrelated failure",
			out:    "! Failed To Process Pack\n!   Error: connection refused",
			source: null, ref: null, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &DeploymentResource{client: &nomadpack.Client{BinaryPath: failingFake(t, tt.out)}}
			var sch resource.SchemaResponse
			d.Schema(context.Background(), resource.SchemaRequest{}, &sch)

			st := rsSetState(t, sch, rsModel(tt.source, null, tt.ref))
			resp := &resource.ReadResponse{State: st}
			d.Read(context.Background(), resource.ReadRequest{State: st}, resp)

			if resp.Diagnostics.HasError() != tt.wantErr {
				t.Fatalf("error = %v, want %v (%v)", resp.Diagnostics.HasError(), tt.wantErr, resp.Diagnostics)
			}
			if got := resp.State.Raw.IsNull(); got != tt.wantRemoved {
				t.Fatalf("removed = %v, want %v", got, tt.wantRemoved)
			}
			if tt.wantKept && !resp.State.Raw.Equal(st.Raw) {
				t.Fatalf("state changed: %v", resp.State.Raw)
			}
		})
	}
}
