// Package joker registers the Joker.com DNS provider as a Caddy module.
package joker

import (
	"errors"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	libdnsjoker "github.com/kad/libdns-joker"
)

// Provider wraps the libdns provider as a Caddy module.
type Provider struct{ *libdnsjoker.Provider }

func init() {
	caddy.RegisterModule(Provider{})
}

// CaddyModule returns the Caddy module information.
func (Provider) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.joker",
		New: func() caddy.Module { return &Provider{new(libdnsjoker.Provider)} },
	}
}

// Provision resolves placeholders in the credentials.
func (p *Provider) Provision(caddy.Context) error {
	repl := caddy.NewReplacer()
	p.Username = repl.ReplaceAll(p.Username, "")
	p.Password = repl.ReplaceAll(p.Password, "")
	if p.Username == "" || p.Password == "" {
		return errors.New("joker: username and password are required")
	}
	return nil
}

// UnmarshalCaddyfile sets up the provider from Caddyfile tokens. Syntax:
//
//	joker <username> <password>
//
//	joker {
//	    username <username>
//	    password <password>
//	}
//
// The values are the "Dynamic DNS Authentication" credentials of the domain.
func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	d.Next() // consume directive name

	if d.NextArg() {
		p.Username = d.Val()
		if !d.NextArg() {
			return d.ArgErr()
		}
		p.Password = d.Val()
		if d.NextArg() {
			return d.ArgErr()
		}
	}
	for nesting := d.Nesting(); d.NextBlock(nesting); {
		var field *string
		switch d.Val() {
		case "username":
			field = &p.Username
		case "password":
			field = &p.Password
		default:
			return d.Errf("unrecognized subdirective: %s", d.Val())
		}
		if *field != "" {
			return d.Errf("%s already set", d.Val())
		}
		if !d.NextArg() {
			return d.ArgErr()
		}
		*field = d.Val()
		if d.NextArg() {
			return d.ArgErr()
		}
	}
	if p.Username == "" || p.Password == "" {
		return d.Err("missing username or password")
	}
	return nil
}

// Interface guards
var (
	_ caddyfile.Unmarshaler = (*Provider)(nil)
	_ caddy.Provisioner     = (*Provider)(nil)
)
