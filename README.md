# Drawl

A multiplayer drawing telephone game. Players take turns drawing prompts and guessing what others drew, forming chains that inevitably go off the rails.

## How It Works

1. **Lobby** — Host creates a game, shares the 5-letter code. Up to 8 players (human or AI bots) can join. Human players appear as one of eight painters (people); AI players appear as one of eight robot characters (Bristle, Pixel, Clunk, …) whose personalities flavour how they draw and guess (`backend/internal/game/characters.go`).
2. **Rounds** — Each player gets their own chain starting with a random word. Rounds alternate between drawing and guessing. Each round, players rotate to a different chain, so everyone contributes to every chain.
3. **Reveal & Voting** — After all rounds complete, the full chains are revealed. Players vote thumbs-up on chains that survived the telephone game (awarding a point to the chain owner) and pick a favourite drawing (bonus point to the artist).
4. **Play Again** — Host can restart from the lobby with scores preserved.

## Project Structure

```
backend/                  Go server (HTTP + WebSocket)
  cmd/server/             Entry point
  internal/
    ai/                   OpenAI integration (vision + image generation for AI bots)
    api/                  REST handlers, router, middleware
    game/                 Core game logic (state, rounds, chains, scoring)
    hub/                  Game room registry
    ws/                   WebSocket client management
frontend/                 React + TypeScript (Vite)
  src/
    components/           UI components
    hooks/                useGameState (reducer), useWebSocket
    lib/                  Protocol constants & types, canvas utils
    styles/               CSS
```

## Development

### Prerequisites

- Go 1.27+
- Node.js 22.12+ (26 LTS recommended)

### Running locally

```sh
# Backend (port 8080)
cd backend
go run ./cmd/server

# Frontend (port 5173, proxies API/WS to backend)
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`.

### Environment

| Variable | Description |
|---|---|
| `PORT` | Backend port (default `8080`) |
| `OPENAI_API_KEY` | Enables AI bot players. Without it, bots submit placeholders. |
| `AI_DAILY_LIMIT` | OpenAI calls (drawings + guesses) allowed across all games per 24h (default `1000`, `0` = unlimited). Once reached, bots fall back to placeholders until the period ends. A full game of 1 human + 7 bots makes about 56 calls. |
| `ALLOWED_COUNTRIES` | Comma-separated country codes (e.g. `GB`) that may create games, checked against Cloudflare's `CF-IPCountry` (which also locates iCloud Private Relay / WARP users correctly). Requests with no country (not via Cloudflare, or Cloudflare reports `XX`) are refused, except from loopback/private addresses so local runs work. Needs `CLOUDFLARE_IP_FILES`. Unset = anywhere. The Docker image sets `GB`. |
| `DAILY_GAME_LIMIT` | Games each IP may create per rolling 24h (default `5`, `0` = unlimited). |
| `GLOBAL_DAILY_GAME_LIMIT` | Games all IPs together may create per rolling 24h (default `0` = unlimited). |
| `WS_ALLOWED_ORIGINS` | Comma-separated extra origins (host patterns, e.g. `app.example.com`) allowed to open WebSockets. Same-origin connections are always allowed (including via the Vite dev proxy, which keeps the browser's Host); any other origin is rejected. Only needed if the frontend is served from a different origin. |
| `CLOUDFLARE_IP_FILES` | Comma-separated Cloudflare CIDR list files. Requests from these ranges have their client IP read from `CF-Connecting-IP`. The Docker image sets this from cloudflare.com/ips. |
| `CLOUDFLARE_ORIGIN_SECRET` | Shared secret (at least 32 characters) that our Cloudflare zone adds to every request in an `X-Origin-Auth` header. When set, any request that isn't from a Cloudflare address with this header gets a 403, so the app can't be reached directly at `drawl2.fly.dev`. Needs `CLOUDFLARE_IP_FILES`. Unset = direct requests allowed. See [Cloudflare setup](#cloudflare-setup). |
| `REQUIRE_CLOUDFLARE` | `true` makes the server refuse to start without `CLOUDFLARE_ORIGIN_SECRET`, so production can't run open by mistake. Set in `fly.toml`; leave unset for local development. |

The connecting IP is taken from Fly.io's `Fly-Client-IP` header (or the connection address). If that is a Cloudflare proxy, the real client IP comes from `CF-Connecting-IP`; the header is ignored from any other source, so it can't be spoofed by calling the Fly app directly. Rate limits group IPv6 addresses by their /64, since one connection usually owns a whole /64. Limits are held in memory, so they reset when the machine restarts.

### Cloudflare setup

Production traffic must come through Cloudflare. The Cloudflare IP ranges alone don't prove that, since anyone can point their own Cloudflare zone at the Fly hostname, so our zone also adds a secret header:

1. Make sure the game's domain is proxied through Cloudflare (orange cloud), with SSL/TLS mode **Full (strict)**, and that the game works through it.
2. Generate a secret: `openssl rand -hex 32`.
3. In the Cloudflare dashboard, go to **Rules → Transform Rules → Modify Request Header** and create a rule for **All incoming requests** that **sets** the static header `X-Origin-Auth` to the secret.
4. Then set it on Fly, which redeploys the app: `fly secrets set CLOUDFLARE_ORIGIN_SECRET=<secret>`.

`fly.toml` sets `REQUIRE_CLOUDFLARE=true`, so a deploy without the secret fails to start rather than running reachable around Cloudflare. Do step 3 before step 4, or players are locked out until the rule exists. To rotate the secret, repeat steps 2–4; requests are refused between the two changes, so do them back to back.

Games nobody is connected to are removed after 10 minutes, and at most 2,000 games are held at once.

Copy `.env.example` or create `.env` in the project root.

### Building

```sh
cd backend && go build -o server ./cmd/server
cd frontend && npm run build   # outputs to frontend/dist/
```

## Protocol

Communication is over a single WebSocket per player. Messages are JSON `{ type, data }`.

Each connection may send 10 messages a second on average (bursts of 30); one that sends more is closed with the reason `too many messages`. Outgoing messages are queued per player and written by the connection's own goroutine, so a player who stops reading can't hold up their game; one that falls 256 messages or 8 MB behind is disconnected and may reconnect.

**Client -> Server:** `start_game`, `submit_drawing`, `submit_guess`, `add_ai`, `kick_player`, `submit_votes`, `play_again`

**Server -> Client:** `game_state`, `player_joined`, `player_left`, `game_started`, `turn_start`, `turn_tick`, `waiting`, `round_complete`, `game_over`, `score_update`, `return_to_lobby`, `error`, `ai_error`
