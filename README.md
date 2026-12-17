# Drawl

A multiplayer drawing telephone game. Players take turns drawing prompts and guessing what others drew, forming chains that inevitably go off the rails.

## How It Works

1. **Lobby** — Host creates a game, shares the 5-letter code. Up to 8 players (human or AI bots) can join.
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
| `ALLOWED_COUNTRIES` | Comma-separated country codes (e.g. `GB`) checked against Cloudflare's `CF-IPCountry` on requests that come through Cloudflare. Preferred over the IP lists because it correctly locates iCloud Private Relay / WARP users. The Docker image sets `GB`. |
| `GEO_ALLOWLIST_FILES` | Comma-separated CIDR list files; only IPs in these ranges (plus loopback/private) may create games. Used when Cloudflare gives no country (direct requests, or `XX`). Unset = anywhere. The Docker image sets this to UK ranges from ipdeny.com. |
| `DAILY_GAME_LIMIT` | Games each IP may create per rolling 24h (default `5`, `0` = unlimited). |
| `GLOBAL_DAILY_GAME_LIMIT` | Games all IPs together may create per rolling 24h (default `0` = unlimited). |
| `WS_ALLOWED_ORIGINS` | Comma-separated extra origins (host patterns, e.g. `app.example.com`) allowed to open WebSockets. Same-origin connections are always allowed (including via the Vite dev proxy, which keeps the browser's Host); any other origin is rejected. Only needed if the frontend is served from a different origin. |
| `CLOUDFLARE_IP_FILES` | Comma-separated Cloudflare CIDR list files. Requests from these ranges have their client IP read from `CF-Connecting-IP`. The Docker image sets this from cloudflare.com/ips. |

The connecting IP is taken from Fly.io's `Fly-Client-IP` header (or the connection address). If that is a Cloudflare proxy, the real client IP comes from `CF-Connecting-IP`; the header is ignored from any other source, so it can't be spoofed by calling the Fly app directly. Rate limits group IPv6 addresses by their /64, since one connection usually owns a whole /64. Limits are held in memory, so they reset when the machine restarts.

Games nobody is connected to are removed after 10 minutes, and at most 2,000 games are held at once.

Copy `.env.example` or create `.env` in the project root.

### Building

```sh
cd backend && go build -o server ./cmd/server
cd frontend && npm run build   # outputs to frontend/dist/
```

## Protocol

Communication is over a single WebSocket per player. Messages are JSON `{ type, data }`.

**Client -> Server:** `start_game`, `submit_drawing`, `submit_guess`, `add_ai`, `kick_player`, `submit_votes`, `play_again`

**Server -> Client:** `game_state`, `player_joined`, `player_left`, `game_started`, `turn_start`, `turn_tick`, `waiting`, `round_complete`, `game_over`, `score_update`, `return_to_lobby`, `error`, `ai_error`
