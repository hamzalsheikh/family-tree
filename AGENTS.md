# AGENTS.md

Concise operating rules for AI coding agents working in this repository. Architecture and product scope live in `docs/DESIGN.md`; human-facing setup lives in `README.md`.

## Workflow
- **Commit-sized changes:** Keep every implementation step small, focused, and reviewable. Pause for user review between commits, explain what user-facing feature was added and how to test it manually, suggest a concise commit message, and do not run `git commit` unless explicitly asked.
- **Test every change:** Add unit and integration tests alongside new backend and frontend behavior, and run them before presenting changes for review.
- **Keep `README.md` in sync:** Update `README.md` concisely whenever adding user-facing setup steps, commands, or routes. Keep it written for humans.
- **Log meaningful decisions:** Append lasting architectural or trade-off decisions (and why) to `docs/DECISIONS.md`.
- **Keep MVP scope lean:** Don't over-engineer or add deferred post-MVP features without asking.
- **Always check latest releases:** Verify current stable versions before adding or pinning Go/npm dependencies or Docker images.

## Commands
- **Backend tests & vet:** `cd backend && go vet ./... && go test -v ./...`
- **Backend dev server:** `cd backend && go run ./cmd/server serve`
- **Frontend type check & tests:** `cd frontend && npm run check && npm test`
- **Frontend dev server:** `cd frontend && npm run dev` (proxies `/api` to `127.0.0.1:8090`)
- **Local Garage S3:** `docker compose -f deploy/docker-compose.yml up -d && ./deploy/garage-init.sh`

## Code Conventions & Guardrails
- **Go (`backend/`):** Follow idiomatic Go—accept interfaces (`core.App`) over concrete types, wrap errors with `fmt.Errorf("...: %w", err)`, use package-named primary files (`hooks.go`, `routes.go`), avoid Python-style `is*` boolean names, and write table-driven tests using PocketBase `tests.NewTestApp`.
- **Frontend (`frontend/`):** Svelte 5 runes (`$state`, `$derived`, `$effect`, `$props`), strict TypeScript, Tailwind CSS v4.
- **Dates:** Store `birth_date`, `death_date`, and `taken_at` as normalized `YYYY-MM-DD` text strings paired with `*_precision` (`day | month | year`) to support mixed precision without timezone bugs.
- **Secrets & runtime data:** Never hardcode Garage S3 credentials in `migrations/` or source files (load from env in `cmd/server/main.go`). Never commit `.env` or `backend/pb_data/`.
- **Migrations:** Do not edit already-applied migration files once shared; add new timestamped migrations in `backend/migrations/`.
