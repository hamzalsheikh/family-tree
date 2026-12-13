# Decision Log

Chronological log of technical and product decisions made during implementation (captures *why* choices were made and what alternatives were rejected). Pre-implementation architecture choices live in [DESIGN.md](DESIGN.md).

---

### 2026-12-12 — Normalized `YYYY-MM-DD` text dates + `*_precision`
- **Decision:** Store `birth_date`, `death_date`, and `taken_at` as normalized `YYYY-MM-DD` text strings alongside `*_precision` (`day | month | year`).
- **Why:** Supports mixed date precision (e.g., year-only scanned photos alongside exact dates), sorts lexicographically in SQLite, and avoids JavaScript timezone off-by-one bugs from UTC timestamps.
- **Rejected:** PocketBase `date` fields (always store full UTC timestamps).

### 2026-12-12 — Local-disk storage fallback when `S3_ENDPOINT` is unset
- **Decision:** Configure Garage S3 from environment variables in `cmd/server/main.go` on `OnBootstrap`, falling back to PocketBase's local disk storage when `S3_ENDPOINT` is empty.
- **Why:** Keeps credentials out of migrations/source code and lets local dev and Go tests run without requiring Docker/Garage to be up.

### 2026-12-12 — Atomic profile creation via `OnRecordCreateExecute`
- **Decision:** Auto-create a user's personal `profile` inside `OnRecordCreateExecute("users")` rather than `OnRecordAfterCreateSuccess`.
- **Why:** Runs inside the same SQLite transaction as user creation, guaranteeing no user can exist without a profile.

### 2026-12-12 — Preserve placeholder birth info on claim
- **Decision:** When claiming an unclaimed placeholder via `POST /api/family/invites/{code}/join`, copy non-empty `birth_date`/`birth_precision` into empty fields on the user's `profile`.
- **Why:** Claimed nodes read details from `profile`; without copying, family-entered placeholder dates would disappear upon claim.

### 2026-12-12 — Dependency pins (`pocketbase v0.40.6`, `typescript ^6.0.0`, `garage v2.6.0`)
- **Decision:** Pin PocketBase to `v0.40.6` on `github.com/pocketbase/pocketbase`, Garage to `v2.6.0`, and TypeScript to `^6.0.0`.
- **Why:** `v0.40.6` is the latest GitHub-hosted PocketBase release (later releases moved to `ganigeorgiev.com/pocketbase/pocketbase`); `svelte-check@4.7.9` peer dependencies accept `typescript ^5 || ^6` and reject `7.x`.

### 2026-12-12 — Backend layout by PocketBase concept (`internal/hooks`, `internal/routes`)
- **Decision:** Organize backend code into `internal/hooks` (`hooks.go`) and `internal/routes` (`routes.go`, `trees.go`, `invites.go`), with `Register` accepting the `core.App` interface.
- **Why:** Lean structure for a small MVP with minimal boilerplate; accepting `core.App` lets production `*pocketbase.PocketBase` and test `*tests.TestApp` share the exact same wiring.
- **Rejected:** Feature-sliced packages or separate handler/service layers (can refactor easily if a domain grows).

### 2026-12-12 — Custom generation-row genealogy layout (`src/lib/layout/genealogy.ts`)
- **Decision:** Implement a small, zero-dependency generation-row layout adapter with union junction nodes fed into `@xyflow/svelte` (`^2.1.0`), with `nodesDraggable={false}`.
- **Why:** Standard DAG engines (`dagre`, plain `elkjs`) don't reliably place spouses side-by-side, and `relatives-tree` assumes a single focus root. A custom BFS generation + couple-unit barycenter layout handles arbitrary collaborative graphs (in-laws, remarriages, single parents) cleanly and deterministically.
