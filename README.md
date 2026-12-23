Joker.com module for Caddy
==========================

This package contains a DNS provider module for [Caddy](https://github.com/caddyserver/caddy).
It can be used to solve the ACME DNS-01 challenge, including for wildcard
certificates, for domains that use Joker.com nameservers. It wraps
[`libdns-joker`](https://github.com/kad/libdns-joker), which uses Joker's "SVC" API.

Requires Caddy 2.10.0 or later. Caddy 2.10.0 itself panics at startup when built
with Go 1.27, so build that version with Go 1.26 or use a newer Caddy.

## Caddy module name

```
dns.providers.joker
```

## Credentials

In Joker.com: **My Domains > DNS**, enable **Dynamic DNS**, and note the
"Dynamic DNS Authentication" username and password. They are per domain and are
not your account login.

## Config examples

To use this module for the ACME DNS challenge,
[configure the ACME issuer in your Caddy JSON](https://caddyserver.com/docs/json/apps/tls/automation/policies/issuer/acme/)
like so:

```json
{
	"module": "acme",
	"challenges": {
		"dns": {
			"provider": {
				"name": "joker",
				"username": "{env.JOKER_USERNAME}",
				"password": "{env.JOKER_PASSWORD}"
			},
			"resolvers": ["1.1.1.1", "8.8.8.8"],
			"propagation_timeout": "10m"
		}
	}
}
```

or with the Caddyfile:

```
# globally
{
	acme_dns joker {env.JOKER_USERNAME} {env.JOKER_PASSWORD}
}
```

```
# one site
example.com, *.example.com {
	tls {
		dns joker {
			username {env.JOKER_USERNAME}
			password {env.JOKER_PASSWORD}
		}
		resolvers 1.1.1.1 8.8.8.8
		propagation_timeout 10m
	}
}
```

- `resolvers` must be recursive resolvers that are all reachable from Caddy.
- `propagation_timeout` is raised because a resolver may cache "not found" for
  300 seconds, longer than Caddy's default wait.
- The global `acme_dns` form takes neither setting. Use the per-site form if
  you need them.
- Domains with different credentials need one `tls` block each.

Full files: [Caddyfile](examples/Caddyfile), [JSON](examples/caddy.json).

## Keeping credentials out of the config

The `{env.…}` placeholders are read from environment variables when Caddy loads
the config. You can put the values directly in the config instead, but that is
less secure.

Caddy can also read each value from a file, such as a Docker secret. A trailing
newline is ignored.

```
dns joker {
	username {file./run/secrets/joker_username}
	password {file./run/secrets/joker_password}
}
```

With compose, create the two files and add
[compose.secrets.yaml](examples/compose.secrets.yaml):

```sh
cd examples
cp .env.example .env   # fill in the domain, leave the credentials empty
mkdir -m 700 secrets
# write the Dynamic DNS username and password into these two files
"${EDITOR:-vi}" secrets/joker_username secrets/joker_password
chmod 600 secrets/*
docker compose -f compose.yaml -f compose.secrets.yaml up -d --build
```

## Building

```sh
xcaddy build --with github.com/kad/caddy-dns-joker
```

From a checkout of this repository:

```sh
make docker   # image "caddy-joker"
make xcaddy   # local ./caddy binary
```

Or run the example with compose:

```sh
cd examples
cp .env.example .env   # fill in domain and credentials
docker compose up -d --build
docker compose logs -f caddy
```

The example uses the Let's Encrypt **staging** CA. Once a staging certificate is
issued, remove the `acme_ca` line from `Caddyfile` and run
`docker compose restart`.

## Limitations

See the [libdns provider](https://github.com/kad/libdns-joker#limitations).

## Development

`make` runs tidy, lint, tests and build. Pushing a `v*` tag makes a release.
