# Training Log

<p align="center">
  <img src="docs/logo.png?v=2" alt="Training Log — gopher in a black-belt gi" width="280" />
</p>

Mobile-first PWA for tracking martial-arts practice, calisthenics, and gym work. Go backend (gRPC + grpc-gateway, SQLite) serves an embedded SvelteKit frontend, plus an MCP server so AI agents can read/write your log.

## Quick start

```bash
cp config.yaml.example config.yaml

# signing key (ES256); keep the output — you'll need it for JWT_PRIVATE_KEY
go run ./cmd/genkeys
export JWT_PRIVATE_KEY=<the single-line env form from genkeys>

# 1) generate proto code
make proto

# 2) bootstrap account (one-time)
#    either flip auth.registration_open: true in config.yaml and POST /v1/auth/register
#    or use the seeder:
make seed && ./bin/seed-user

# 3) build & run
make build
./bin/server
```

Open http://localhost:8080.

## MCP (AI agents)

The binary serves an MCP endpoint at `/mcp` (stateless streamable HTTP) with a
built-in OAuth 2.1 authorization server — no external services, no token
pasting. Point a conformant client at `https://your-host/mcp`; it discovers the
endpoints automatically (RFC 9728/8414), registers itself, and your browser
pops once to log you in. Tokens are short-lived ES256 JWTs bound to the MCP
resource (aud) with read/write scopes; refresh tokens rotate per use with
theft detection, and revoking an app in the PWA (**Reports → Connected apps**)
kills its access within one token TTL.

Public key for token validation: `GET /.well-known/jwks.json`.

## Layout

- `models/traininglog/v1/` — `.proto` sources and generated Go (messages + grpc-gateway)
- `config/` — yaml-loaded config struct
- `store/` — Store interface + SQLite implementation (`store.Users().Get(ctx, id)`)
- `core/` — transport-agnostic business logic (auth, progression, routine state machine)
- `controllers/` — gRPC service implementations (route handlers)
- `router/` — http.Handler with grpc-gateway mux + OAuth authorization server + middleware + static embed
- `mcp/` — MCP tool definitions (call controllers in-process)
- `cmd/server/` — main binary
- `cmd/genkeys/` — ES256 signing-key generator
- `cmd/seed-user/` — one-shot user creation
- `web/` — SvelteKit PWA

## Dev

```bash
go run ./cmd/server          # backend on :8080
cd web && npm run dev        # vite on :5173, /v1 proxied to :8080
```

See `/Users/aaron/.claude/plans/i-want-to-create-curried-forest.md` for the full design.
