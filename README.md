# Multiplayer Gameroom Core

Step 1 is a reusable, headless multiplayer foundation for browser-based games written in Go. It gives you room management, session tracking, WebSocket transport, room chat, authoritative state snapshots, and a pluggable game engine API without committing to any specific game rules yet.

The included default engine is `noop`, which accepts generic actions and emits trivial events so you can prove the transport and room pipeline before plugging in a real game.

## What it does

- Serves HTTP on `0.0.0.0:8080` by default
- Exposes a browser-friendly WebSocket endpoint at `/ws`
- Lets clients create, join, leave, and resync rooms
- Separates `connectionId`, `sessionId`, and `playerId`
- Keeps room state, sessions, and chat history in memory
- Routes `game_action` messages through a pluggable engine
- Broadcasts authoritative `room_state`, `chat_message`, and `event` messages

## Project layout

```text
cmd/server/main.go
internal/app
internal/chat
internal/core
internal/game
internal/httpapi
internal/store/memory
internal/transport/websocket
pkg/protocol
tests
web/static
```

## Run

```bash
go mod tidy
go run ./cmd/server
```

Optional environment variables:

- `HOST` default `0.0.0.0`
- `PORT` default `8080`
- `DEFAULT_ROOM_CAPACITY` default `4`
- `CHAT_HISTORY_LIMIT` default `100`
- `WS_READ_LIMIT_BYTES` default `1048576`
- `WRITE_TIMEOUT_SECONDS` default `5`

## Endpoints

- `GET /` placeholder static landing page
- `GET /health` returns `{"status":"ok"}`
- `GET /ws` upgrades to WebSocket

## Protocol

Each message uses a shared envelope:

```json
{
  "type": "chat_send",
  "roomId": "ABCD12",
  "sessionId": "sess_ABC123",
  "playerId": "player_XYZ789",
  "requestId": "req_001",
  "timestamp": 1711731000,
  "payload": {
    "text": "hello"
  }
}
```

### Client to server

- `create_room`
- `join_room`
- `leave_room`
- `chat_send`
- `sync_request`
- `ping`
- `game_action`

### Server to client

- `room_joined`
- `room_left`
- `room_state`
- `chat_message`
- `error`
- `pong`
- `event`

### Example: create room

```json
{
  "type": "create_room",
  "requestId": "req_create_1",
  "timestamp": 1711731000,
  "payload": {
    "displayName": "Alice",
    "maxPlayers": 4,
    "game": "noop"
  }
}
```

### Example: join room

```json
{
  "type": "join_room",
  "requestId": "req_join_1",
  "timestamp": 1711731001,
  "payload": {
    "roomId": "ABCD12",
    "displayName": "Bob"
  }
}
```

### Example: chat

```json
{
  "type": "chat_send",
  "roomId": "ABCD12",
  "requestId": "req_chat_1",
  "timestamp": 1711731002,
  "payload": {
    "text": "hello room"
  }
}
```

### Example: game action

```json
{
  "type": "game_action",
  "roomId": "ABCD12",
  "requestId": "req_action_1",
  "timestamp": 1711731003,
  "payload": {
    "actionType": "roll_dice",
    "data": {
      "value": 6
    }
  }
}
```

## How to build a game on top

Implement the `internal/game.Engine` interface and register your engine during app startup.

1. Define a game-specific state object.
2. Initialize that state from the room players in `Init`.
3. Validate and apply player intents in `HandleAction`.
4. Return game events that should be broadcast to the room.
5. Return a client-safe snapshot from `Snapshot`.
6. Mark the game finished from `IsFinished` when appropriate.

The room core stays authoritative. Clients only send intents, and your engine decides whether those actions are legal and how state changes.

## Simple integration flow

To build a basic multiplayer game client on top of this core:

1. Open one WebSocket connection to `/ws`.
2. Wait for the initial `event` with `session_ready`.
3. Send `create_room` or `join_room`.
4. Listen for `room_state` and render the room snapshot.
5. Send `chat_send` for room chat and `game_action` for gameplay.
6. On refresh or reconnect, reconnect with the same `sessionId` as a query param and send `sync_request`.

## How Snake and Ladders would plug in later

Snake and Ladders would become a new engine, not a rewrite of the room system.

You would add an engine that keeps:

- player turn order
- board positions
- dice roll outcomes
- snake and ladder transitions
- win condition state

`HandleAction` would validate moves like `roll_dice` and `confirm_move`, update positions, emit events such as “player moved” or “player climbed ladder”, and expose a compact board snapshot through `Snapshot`. Chat, room membership, resync, reconnect-friendly sessions, and WebSocket delivery would already be handled by this Step 1 core.

## Step 2 extension points

Step 2 can stay focused on game rules because this foundation already separates the reusable concerns.

- Add a dedicated `snakes_and_ladders` engine under `internal/game/`
- Introduce game-specific action and event payload validation
- Add room policies such as exact player count before game start
- Improve reconnect restoration by rejoining a session directly into its prior room and player seat
- Replace the in-memory stores with persistent stores later without rewriting the room protocol

## Testing

```bash
go test ./...
```

The test suite covers room creation, join and leave behavior, max room size enforcement, chat history bounds, snapshot generation, session management, noop engine routing, and a WebSocket happy path.
