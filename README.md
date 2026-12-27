# Cubular

Cubular is a 3D tutor that teaches people to solve twisty Puzzles, for now the 3×3, 2×2 and 4×4 Cubes, by walking them through each one's Method, one Stage at a time: a beginner's layer-by-layer Method on the 3×3 and the 2×2, and Reduction on the 4×4, which builds its Center blocks, pairs its edges into Edge pairs, and then solves it as a 3×3, fixing either Parity on the way. Vocabulary is defined in [`GLOSSARY.md`](GLOSSARY.md), and decisions are recorded in [`docs/adr/`](docs/adr/).

A Go server serves the API and the React frontend, which is built with Vite and embedded in the Go binary.

## Prerequisites

- Go (the version in `go.mod`)
- Node.js 24 or later (`.nvmrc` pins the version CI uses)
- `make`

## Run it locally

```sh
make run
```

This installs the npm dependencies if needed, builds the frontend, builds `bin/cubular` with the frontend embedded, and starts it on <http://localhost:8080>. Set `PORT` to use another port: `PORT=3000 make run`.

## Gate

Each gate step has its own command, and CI runs the same ones on every pull request:

| Step | Command | What it runs |
|---|---|---|
| Go tests | `make test-go` | `gofmt` check, `go vet ./...`, `go test ./...` |
| Vulnerabilities | `make govulncheck` | `govulncheck ./...`, which fails on any known vulnerability the Go code can reach |
| Type-check | `make typecheck` | `tsc -b` in `web/` |
| Vitest | `make test-web` | `vitest run` in `web/` |
| Manifests | `make check-manifests` | builds the kustomize overlay in `deploy/` and validates it against the Kubernetes schemas |
| Playwright | `make e2e` | builds the binary, then runs the browser journeys in `web/e2e/` against it |
| **Whole gate** | `make gate` | all of the above, in that order |

`make help` lists every target.

CI (`.github/workflows/ci.yml`) runs each step as its own job on every pull request and every push to `master`. In parallel with them, it builds the container image and smoke-tests it on linux/amd64 and on linux/arm64. On `master` it publishes the image only once every one of those jobs has passed (see [Deploying](#deploying)). `govulncheck` also runs against `master` every Monday (`.github/workflows/govulncheck.yml`), so a newly published vulnerability fails a run without waiting for a push.

Dependabot opens one grouped pull request a week for each of the actions, the Go modules, the npm packages and the distroless base image. It leaves the Go and Node versions alone. Bump Go in `go.mod` and in the Dockerfile's `golang` image together, and Node in `.nvmrc` and in the Dockerfile's `node` image together, so CI always tests with the versions the image is built with.

The Playwright suite starts the binary itself with `PORT=0`, so the OS picks a free port, and reads the address from the server's `listening` log line. Several suites can run at the same time, in different worktrees, without colliding. These environment variables change what it tests:

- `CUBULAR_BIN`: the binary to start (default `bin/cubular`)
- `CUBULAR_BASE_URL`: test a server that's already running instead of starting one
- `CUBULAR_E2E_LOGS=1`: print the server's logs

The first `make e2e` downloads Chromium for Playwright.

## Configuration

The server reads its configuration from environment variables:

| Variable | Default | Meaning |
|---|---|---|
| `PORT` | `8080` | TCP port to listen on; `0` picks a free one |
| `DATABASE_URL` | `sqlite:cubular.db` | Where Snapshots are stored. `sqlite:<path>` is a SQLite file, created if missing; the path is relative to the working directory unless it starts with `/`, as in `sqlite:///var/lib/cubular/cubular.db`. A `postgres://` or `postgresql://` URL is a Postgres database, as in `postgres://cubular:<password>@db.example:5432/cubular?sslmode=require`; production uses Postgres so that replicas can share it. Migrations run at startup, one process at a time, and `GET /readyz` answers 503 while the database can't be reached, after waiting at most a second for it |
| `PUBLIC_BASE_URL` | the request's own address | Where share links point, such as `https://cubular.example`. Set it in production. Without it the server logs a warning at startup and builds each link from the address the request was sent to: for a request from a trusted proxy, the scheme and host in the proxy's `X-Forwarded-Proto` and `X-Forwarded-Host`, and otherwise the request's own, which is fine for local development |
| `TRUSTED_PROXIES` | none | Comma-separated CIDR ranges or addresses whose forwarding headers are believed: `X-Forwarded-For` when rate limiting, and `X-Forwarded-Proto` and `X-Forwarded-Host` for share links when `PUBLIC_BASE_URL` is unset. Requests from anywhere else count as coming from their connection's address, to the address they were sent to |
| `SHARE_LIMIT_PER_HOUR` | `30` | How many Snapshots one client may share an hour, per replica. A client is an IPv4 address, or an IPv6 /64: one IPv6 client is usually given a whole /64, so counting single IPv6 addresses would let it share from a fresh address every time |
| `SHARE_LIMIT_BURST` | `10` | How many Snapshots one client may share at once |

Logs are structured JSON on stdout, one line per request, plus a few at startup.

## HTTP caching

| Response | `Cache-Control` | Why |
|---|---|---|
| The entry page (`/`, `/app`, `/app/<id>` for each registered Puzzle, `/s/{id}`) | `no-store` | It names the current hashed assets |
| `/assets/*` | `public, max-age=31536000, immutable` | Vite puts a content hash in every name |
| `GET /api/snapshots/{id}`, found | `public, max-age=31536000, immutable` | A Snapshot never changes ([ADR 0003](docs/adr/0003-server-stored-snapshots.md)), so browsers and shared caches may keep it for a year. The spec only sets caching for assets and the entry page; this follows from Snapshots being immutable |
| `GET /api/snapshots/{id}`, not found or failed | `no-store` | That ID may be shared later |
| `POST /api/snapshots`, and API answers for unknown paths or methods | `no-store` | |

API errors are JSON with a machine-readable `code` and a readable `message`, including 404 for an unknown `/api/` path and 405, with `Allow`, for a method a route doesn't take. Unknown page paths get a plain 404.

## Tutor keys

The keys follow spec #3's control table and its "Other keys", plus W, A, S and D, which the spec doesn't list, and the 4×4's Alt keys from spec #67:

| Keys | What they do |
|---|---|
| ← → ↑ ↓ | Turn the Layers through the selected Sticker, the way the arrow points |
| Shift + ← → ↑ ↓ | Rotate the Cube: `y`, `y'`, `x`, `x'` |
| W A S D | Move the selection up, left, down or right across the front, top and right faces; with nothing selected, select the Sticker nearest the middle of the front face: its center on the 3×3, its top-left Sticker on the 2×2, which has no center, and the top-left Sticker of its Center block on the 4×4. Added so that every action, selecting a Sticker included, can be done from the keyboard (story 69) |
| Alt + W A S D | On the 4×4: grow the selection by a row or column that way, up to three of each (⌥ Option on a Mac). The arrows then turn every slab it covers at once, as one Move, such as `Rw`. The keys are matched by where they are (`KeyboardEvent.code`), because Option + W types "∑" on a Mac. Alt + an arrow isn't used, because Alt + ← is Back on Windows and Linux. Alt does nothing on the 3×3 or the 2×2 |
| Alt + click | On the 4×4: grow the selection to the clicked Sticker, on the same face, up to three rows and columns |
| Esc | Clear the selection. On the 4×4, shrink a grown selection back to one Sticker, the one selected first, or clear it |
| Ctrl/⌘+Z, Shift+Ctrl/⌘+Z | Undo and redo; Step back and Step forward while a Solution is loaded |
| Space | Play or pause, while a Solution is loaded |

A held key makes one Move: the browser's key repeat is ignored, so holding an arrow doesn't keep turning a Layer. The spec doesn't say either way. The tutor leaves keys alone while a text field or a modal dialog (such as the cheat sheet) has them, and a focused slider keeps its own arrow keys. `commandForKey` in `web/src/session/controls.ts` maps keys to commands, `Tutor.commandFor` in `web/src/session/tutor.ts` ignores the Alt keys on a Puzzle that doesn't grow selections, and `web/src/tutor/useTutor.ts` listens for them. Every Puzzle's notation cheat sheet (`web/src/puzzles/<id>/Notation.tsx`, shown by `web/src/tutor/NotationSheet.tsx`) ends with the same keys section for learners, `Keys` in `NotationSheet.tsx`. Each sheet tells it which Sticker the first W, A, S or D press selects, and the 4×4's passes `grows`, which adds the Alt keys and has Esc shrink a grown selection. The keys section says what this table says, so change them together.

## Snapshots and the store suite

A share link points to a Snapshot stored on the server under an ID made from a hash of its contents ([ADR 0003](docs/adr/0003-server-stored-snapshots.md)). Snapshots are never changed or deleted, so the database must never be dropped or wiped.

Every Snapshot store runs the same contract suite, `internal/snapshot/storetest` ([ADR 0004](docs/adr/0004-sqlite-locally-postgres-in-production.md)). `make test-go` always runs it against SQLite, and against Postgres too when `CUBULAR_TEST_POSTGRES_URL` names a Postgres database; CI sets it, using a Postgres service container. Its ID-collision case uses two Snapshots found by `go run ./internal/snapshot/storetest/findcollision.go`, which only needs rerunning if the Snapshot body format gets a new version.

## Running against Postgres locally

Production stores Snapshots in Postgres. To reproduce a production-only problem, start a throwaway Postgres in Docker and point `DATABASE_URL` at it:

```sh
docker run --rm -d --name cubular-postgres -e POSTGRES_PASSWORD=cubular -p 127.0.0.1:5432:5432 postgres:18-alpine
DATABASE_URL='postgres://postgres:cubular@localhost:5432/postgres?sslmode=disable' make run
```

Cubular creates its tables on startup. `docker stop cubular-postgres` throws the database away. Use another host port, such as `-p 127.0.0.1:55432:5432` and `localhost:55432` in the URL, if 5432 is taken.

To run the Postgres tests against the same database:

```sh
CUBULAR_TEST_POSTGRES_URL='postgres://postgres:cubular@localhost:5432/postgres?sslmode=disable' make test-go
```

They need a user who may create schemas: each test works in a new schema, which it drops when it ends, so they leave nothing behind. Several runs can share one database at once. Without `CUBULAR_TEST_POSTGRES_URL` they're skipped, except in CI (where `CI` is set), where they fail.

## Deploying

Cubular ships as one container image, published to GHCR from every push to `master` that passes the gate and tagged with the commit SHA, and deploys to Kubernetes with the kustomize manifests in `deploy/`. [`deploy/README.md`](deploy/README.md) explains the image, the Secret and overlay values to provide, and how to apply them.

## Layout

| Path | Contents |
|---|---|
| `cmd/cubular/` | The server's entry point: configuration, listening, graceful shutdown |
| `internal/server/` | The HTTP router and its tests, which drive it in-process, including the solver's property tests through `POST /api/solve`, share rate limiting, and working out client addresses behind trusted proxies |
| `internal/snapshot/` | Snapshots: validation, the canonical body and its IDs, and the `Store` interface, with its contract suite in `storetest/` |
| `internal/store/` | The SQL Snapshot store: SQLite or Postgres, chosen by `DATABASE_URL`, with migrations in `migrations/<database>/` embedded in the binary. `pgtest/` gives tests the Postgres database in `CUBULAR_TEST_POSTGRES_URL` |
| `internal/engine/` | The shared Puzzle engine ([ADR 0005](docs/adr/0005-puzzles-as-modules-over-a-shared-engine.md)): it checks a Puzzle's definition, works out how each Move reorders the Stickers, and applies, inverts, relabels, parses and prints Moves. `enginetest/` is the suite every Puzzle's module runs |
| `internal/stage/` | The Stage library every Puzzle's Method is configured from ([ADR 0001](docs/adr/0001-own-method-based-solver-in-go.md), [ADR 0006](docs/adr/0006-methods-are-configuration-over-stage-components.md)): a Method runs its Stages as a pipeline, each with its goal, Moves, notes, Algorithms and Pieces. Its Stage components, the layer-by-layer Stages from the white cross to the yellow edges and Reduction's Center block, Edge pair and Parity Stages, are made from a `Cube`, which a Cube's module configures with where each side's color comes from (`ByCenters` or `ByAnchorCorner`) and what it calls the Pieces a place holds. They find Pieces through `Pieces`, read from the definition: its Slots, and its places, the Slots grouped by the faces they touch |
| `internal/cube/` | The geometry every Cube shares, whatever its size, which names no Puzzle ([ADR 0006](docs/adr/0006-methods-are-configuration-over-stage-components.md)): the colors, faces, Puzzle rotations and Turn amounts, where each Sticker and Piece of a Cube of size N sits, and which Pieces a Layer of given depths holds |
| `internal/puzzles/` | The Puzzle registry by id, `3x3`, `2x2` and `4x4` ([ADR 0005](docs/adr/0005-puzzles-as-modules-over-a-shared-engine.md)): each Puzzle's definition, Method and Scramble rule. `POST /api/solve`, Snapshot validation and the `/app/<id>` routes reach every Puzzle through it. `imports_test.go` fails if a Puzzle's module imports another's ([ADR 0006](docs/adr/0006-methods-are-configuration-over-stage-components.md)) |
| `internal/puzzles/<name>/` | One Puzzle's module, `cube3x3`, `cube2x2` or `cube4x4`: its definition on the engine and `internal/cube`, its Method as configuration over the Stage library in `internal/stage`, and the Moves its Scrambles may hold. `cube4x4`'s Moves are named as [ADR 0007](docs/adr/0007-4x4-move-names.md) says, and its Method is Reduction, in 14 Stages: the white, yellow and side Center blocks, the Edge pairs and the last two, then the 3×3's Stages, its Middle layer named Middle edges, with Edge-flip parity before Yellow cross and Edge-swap parity before Yellow edges. A Parity Stage has no Moves when the 4×4 doesn't need it. Edge-flip parity's Algorithm, `Rw U2 x Rw U2 Rw U2 Rw' U2 Lw U2 Rw' U2 Rw U2 Rw' U2 Rw'`, flips the front top Edge pair, and also swaps two top corners and two top Edge pairs, which the Stages after it put right; Edge-swap parity's, `2R2 U2 2R2 Uw2 2R2 2U2`, swaps the front and back top Edge pairs and nothing else. `cube4x4/cube4x4test/` is what the 4×4's tests, its own and `internal/server`'s, know of its Method: each Stage's goal, setup Moves and Algorithms. `gendefs/` writes each registered Puzzle's definition as JSON for its web module. `pyraminx/` is definition-only, with no view or Method, and isn't registered: it keeps the engine from taking a cube's shape |
| `testdata/puzzles/<id>/` | One Puzzle's shared test cases. The Go engine runs every Puzzle's, and the TypeScript engine those of every Puzzle with a web module |
| `testdata/puzzles/3x3/module/` | The 3×3's shared cases that only its modules run, not the engines: its Slots and Piece names |
| `web/` | The React frontend (Vite, TypeScript) |
| `web/embed.go` | Embeds the built frontend (`web/dist/site/`) into the binary |
| `web/src/engine/` | The shared Puzzle engine in TypeScript, the twin of `internal/engine`: it makes a Puzzle from its definition JSON, checks it, and applies, inverts, relabels, parses and prints its Moves. `vec.ts` holds the vector arithmetic the controls, the scene and the Looks share |
| `web/src/puzzles/` | The Puzzle registry by id, such as `3x3`, the twin of `internal/puzzles` ([ADR 0005](docs/adr/0005-puzzles-as-modules-over-a-shared-engine.md)). `registry.ts` holds what the session needs of each Puzzle (its name, its Puzzle on the engine, its Scramble rules and control overrides) and `views.ts` what the page needs (its Look, notation sheet and Sticker names), kept apart so the session loads no three.js or React. The tutor, the controls, the routes, saved Sessions, the splash picker and the Puzzle switch reach every Puzzle through them |
| `web/src/puzzles/<id>/` | One Puzzle's web module, `3x3`, `2x2` or `4x4`, which makes the Puzzle on the engine from its definition, and supplies its Look (the shapes the scene draws its Pieces and Stickers with, in 3D and in the still picture), its notation cheat sheet, how it names its Stickers, its Scramble rules and its control overrides. The 4×4's controls turn the thinnest Layer through the selection, a face Turn on an outer row or column and an Inner slab on an inner one, and grow the selection with Alt, to turn every slab it covers as one Move (see [Tutor keys](#tutor-keys)). `sharedCases.test.ts` runs each module's definition against its shared test cases, and `imports.test.ts` fails if a module imports from another's folder |
| `web/src/puzzles/<id>/definition.json` | A Puzzle's definition, generated from its Go module: don't edit it, run `go generate ./internal/puzzles/gendefs`. `make test-go` fails when one is out of date |
| `web/src/session/` | The Session model, with no rendering code, on the engine's States and Moves of the Session's Puzzle: the Session with undo and redo, playing Scrambles, saving the Session in browser storage, the turning, rotating and selection controls, snapping a drag to Puzzle rotations, the queue of Moves to animate, Solutions from the solver and Playback through them, what Playback teaches at each position (the Stage, the Algorithm being performed, and each Move's note), sharing and opening Snapshots, and `Tutor`, which the tutor page reads |
| `web/src/scene/` | The shared scene, which knows no Puzzle: the Puzzle in 3D (react-three-fiber), drawn from its module's Look, which animates a queue of Moves about each Layer's axis from the definition, picks Stickers, and can highlight some Pieces and dim the rest, shared by the tutor and the splash page; and a still SVG picture of the Puzzle from the same angle, which needs no WebGL, for the splash page under reduced motion |
| `web/src/cube/` | What every Cube's web module is built on, which names no Puzzle ([ADR 0006](docs/adr/0006-methods-are-configuration-over-stage-components.md)). Its visuals are the Piece body, the Sticker and the selection marker round it, their sizes and how far they sit from their Piece's center, and the still picture's shading, and each Cube's Look keeps only where its Pieces go, its scale and its still picture. `scramble.ts` makes a Cube's Scramble rules from the Layers it turns and how many Turns, and `faces.ts` names its faces for people |
| `web/src/tutor/` | The tutor page's controls and panels |
| `web/src/controls/` | What the controls do for any Puzzle, worked out by default from its definition and the camera: the Turn an arrow makes, where the selection keys step, the Puzzle rotation each rotation control makes, and where a drag snaps to. A Puzzle's module overrides them only where they feel wrong, as `web/src/puzzles/3x3/controls.ts`, `web/src/puzzles/2x2/controls.ts` and `web/src/puzzles/4x4/controls.ts` do. A Puzzle whose selection can cover several Stickers, as the 4×4's can, adds `growSelection` and `extendSelection` |
| `web/src/splash/` | The splash page's prerecorded Scramble and Solution, and the loop that plays it |
| `web/src/routing/` | Client-side routing between the splash page and the tutor: `/app` and `/app/<id>` for each registered Puzzle, and share links at `/s/<id>` |
| `web/e2e/` | Playwright journeys |
| `Dockerfile` | The container image: the frontend, then the Go binary with it embedded, on a distroless base |
| `deploy/` | The kustomize base and the self-hosted cluster's overlay |

## Shared test cases

The Puzzle engine exists twice, in Go and in TypeScript ([ADR 0002](docs/adr/0002-cube-model-in-go-and-typescript.md), narrowed by [ADR 0005](docs/adr/0005-puzzles-as-modules-over-a-shared-engine.md)). Each JSON file of shared cases holds one kind of case and describes its own fields. `make test-go` and `make test-web` each load every file, so CI fails if either language disagrees with any case. A file of an unknown kind, or a case with a missing or unknown field, fails both suites instead of being skipped.

Each Puzzle's cases for the shared engine are in `testdata/puzzles/<id>/`: notation, moves, inverse, equivalences and relabel files. The Go engine runs them on the Puzzle's Go definition (`internal/puzzles/<name>`, through `internal/engine/enginetest`), and the TypeScript engine on the definition JSON its web module imports (`web/src/puzzles/sharedCases.test.ts`), so the two engines can't drift apart. The TypeScript suite fails if a web module has no cases. The 2×2's states are the corners of the 3×3's, which outer Turns and Puzzle rotations move as they move a 2×2's. The Pyraminx has no web module, so only the Go engine runs its cases (`internal/puzzles/pyraminx`), whose states come from a port of the sticker tables in TNoodle, the WCA's scramble program. The 4×4's states come from a reference model ported from TNoodle's `CubePuzzle`, whose slab one in from R turns as `2R` does. The model reproduces the 3×3's states in `testdata/puzzles/3x3`, and the published 4×4 patterns the checkerboard and Jaap Scherphuis's four chess boards and swapped corners. As with the Pyraminx's, the model isn't in the repo, and each case file's description says where its states came from. The 4×4 has a web module, so both engines run its cases.

The 3×3's Slots and Piece names, which only its modules have, are in `testdata/puzzles/3x3/module/pieces.json`. `internal/puzzles/cube3x3` checks them through the Slots and Pieces its Method finds Pieces with (`internal/stage`), and `web/src/puzzles/3x3/pieces.test.ts` on the definition JSON the web module imports.

A change to Moves or notation updates both engines' Puzzles and the case files in the same change. Take a new case's expected values from a source other than the code under test, such as a published pattern or a hand derivation.

## Frontend development

`cd web && npm run dev` starts Vite's dev server with hot reload for the frontend alone. It doesn't proxy to the Go server.
