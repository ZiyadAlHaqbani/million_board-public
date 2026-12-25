# Million Board

A giant multiplayer tic-tac-toe: 729x729 cells, 6 nested levels, two teams. Winning a 3x3
game gives your team one cell of the level above, all the way up to the entire board.

It is also a tech demo of a server that coordinates any number of players without locks.

## How it works

- **Lockless moves.** Each 3x3 game is packed into one `uint32`. Checking the turn, taking
  the cell and claiming the win are a single compare-and-swap
  ([board.go](million-board-be/game/board.go)).
- **One resolver.** Finished games are queued to a single goroutine, the only writer of the
  levels above ([resolverRoutine.go](million-board-be/game/resolverRoutine.go)).
- **No connection state.** Clients poll the area they see over plain HTTP. Cells are packed
  in 2 bits and compressed.
- **Rendering in shaders.** The grid and the cells are drawn by the GPU, at any zoom level.

## Running it

Needs Go 1.25+, Node.js 20+ and MongoDB on `127.0.0.1:27017`.

```sh
cd million-board-be && go run .                       # server on port 7777
cd million-board-fe && npm install && npm run dev-nolog   # client on http://localhost:8080
```

| Variable | Default | |
|---|---|---|
| `MONGO_URI` | `mongodb://127.0.0.1:27017` | |
| `JWT_SECRET` | random | set it, or players are logged out on every restart |
| `PORT` | `7777` | |

Behind nginx, add `proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;` so that the
login limits apply to each player.

## Tests

```sh
cd million-board-be && go test -race ./...
```
