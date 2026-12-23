package joker

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	libdnsjoker "github.com/kad/libdns-joker"
)

func TestUnmarshalCaddyfile(t *testing.T) {
	for i, tc := range []struct {
		input   string
		wantErr bool
	}{
		{input: "joker {\n username u\n password p\n }"},
		{input: "joker u p"},
		{input: "joker", wantErr: true},
		{input: "joker u", wantErr: true},
		{input: "joker u p extra", wantErr: true},
		{input: "joker {\n username u\n }", wantErr: true},
		{input: "joker {\n token t\n }", wantErr: true},
		{input: "joker {\n username u extra\n password p\n }", wantErr: true},
		{input: "joker u p {\n username x\n }", wantErr: true},
		{input: "joker {\n username u\n username x\n password p\n }", wantErr: true},
		{input: "joker {\n username u\n password p\n password x\n }", wantErr: true},
	} {
		p := &Provider{new(libdnsjoker.Provider)}
		err := p.UnmarshalCaddyfile(caddyfile.NewTestDispenser(tc.input))
		if tc.wantErr != (err != nil) {
			t.Errorf("Test %d: wantErr=%v, got %v", i, tc.wantErr, err)
		}
		if !tc.wantErr && (p.Username != "u" || p.Password != "p") {
			t.Errorf("Test %d: got %q/%q", i, p.Username, p.Password)
		}
	}
}

func TestProvisionReplacesPlaceholders(t *testing.T) {
	t.Setenv("JOKER_TEST_USER", "u")
	t.Setenv("JOKER_TEST_PASS", "p")
	p := &Provider{&libdnsjoker.Provider{Username: "{env.JOKER_TEST_USER}", Password: "{env.JOKER_TEST_PASS}"}}
	if err := p.Provision(caddy.Context{}); err != nil || p.Username != "u" || p.Password != "p" {
		t.Errorf("got %q/%q, %v", p.Username, p.Password, err)
	}
	empty := &Provider{&libdnsjoker.Provider{Username: "{env.JOKER_TEST_UNSET}", Password: "p"}}
	if err := empty.Provision(caddy.Context{}); err == nil {
		t.Error("expected error for empty username")
	}
}

func TestProvisionReadsFiles(t *testing.T) {
	dir := t.TempDir()
	// secret files usually end with a newline, which must not be sent
	for name, content := range map[string]string{"user": "u\n", "pass": "p\r\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	file := func(name string) string { return "{file." + filepath.ToSlash(filepath.Join(dir, name)) + "}" }

	p := &Provider{&libdnsjoker.Provider{Username: file("user"), Password: file("pass")}}
	if err := p.Provision(caddy.Context{}); err != nil || p.Username != "u" || p.Password != "p" {
		t.Errorf("got %q/%q, %v", p.Username, p.Password, err)
	}
	missing := &Provider{&libdnsjoker.Provider{Username: file("user"), Password: file("nope")}}
	if err := missing.Provision(caddy.Context{}); err == nil {
		t.Error("expected error for a missing file")
	}
}
