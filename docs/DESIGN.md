# FamilyTree — Architecture & MVP Design Blueprint

> Status: **Design Locked (Pre-Implementation)**  
> Last Updated: 2026-12-12

---

## 1. Project Overview & Vision

**FamilyTree** is a living, time-travel family tree web application built to run locally on personal hardware first while remaining cleanly structured for future self-hosting or cloud deployment.

### Core Concept
- Relatives sign in, join one or more family trees, and build a connected family graph that stays complete even before everyone joins (via **placeholder nodes** for unjoined relatives, young children, or ancestors).
- Family members upload **timestamped portraits** (supporting historical backfill with flexible date precision).
- A **Whole-Tree Time-Travel Scrubber** lets anyone drag across years (or press Play) to watch every circular portrait on the tree crossfade through time.
- Clicking any person node expands into a **Portrait Slideshow** with their **chronological timeline strip** directly underneath, turning the tree into a collaborative, growing family archive.

---

## 2. Decision Log (Locked-In Choices)

| Area | Decision | Rationale |
|---|---|---|
| **Platform (MVP)** | **Web app only** | Fastest path for relatives via links; native iOS Home Screen widgets / iOS Shortcuts / album exports are deferred to post-MVP. |
| **Tenancy** | **Multi-tree capable** | Users can create and belong to multiple trees (e.g., maternal, paternal, partner's family). |
| **Backend** | **Go** (`net/http` stdlib, Go 1.22+) | Familiar stack, single binary friendly (optional `//go:embed` for static frontend assets in production), strong concurrency for image pipelines. |
| **Database** | **SQLite** (`modernc.org/sqlite`, WAL mode, `PRAGMA foreign_keys = ON`) + **`sqlc`** + SQL migrations | Pure Go (no CGO/GCC dependency), zero external DB server on local hardware, simple backups, type-safe Go queries generated from SQL. |
| **Object Storage** | **Garage** (self-hosted S3-compatible Rust store) via `aws-sdk-go-v2` (`UsePathStyle: true`) | Lightweight, self-hosted S3 API; wrapped behind a Go `Storage` interface for clean unit testing (in-memory/temp-dir stub) and portability. |
| **Image Processing & Privacy** | **Server-side WebP thumbnails + authenticated Go image proxy** | Go normalizes EXIF orientation and generates square-cropped WebP thumbnails on upload, storing both original and thumbnail in Garage. Browsers fetch via `GET /api/trees/{treeId}/portraits/{portraitId}/image?size=thumb|original` with `ETag`/`Cache-Control`. Garage stays private on localhost/LAN with zero CORS or presigned-URL hostname issues. |
| **Frontend** | **Svelte 5 + TypeScript + Vite + `@xyflow/svelte` (Svelte Flow v2) + Tailwind CSS** | Fine-grained rune reactivity without VDOM overhead during 60fps timeline scrubbing, built-in `fade`/`crossfade` transitions, first-party `@xyflow/svelte` v2 graph canvas, and minimal boilerplate. |
| **Authentication** | **Local self-contained auth** (Argon2id password hashing + HTTP-only session cookies in SQLite) | Works 100% locally / on LAN without external OAuth providers or SMTP servers; OIDC/Google can be added cleanly later. |
| **Collaboration Model** | **Collaborative family wiki** | Any signed-in member of a tree can add relatives/placeholders, edit relationships, and upload portraits to unclaimed placeholders. Claimed node owners manage their own node; tree owners have admin/moderation capabilities. |
| **Invite & Claim Flow** | **Tree-level invite link** (`/join/{invite_code}`) | New joiners open the invite link, sign up or sign in, and either claim an existing unclaimed placeholder (*"That's me"*) or add themselves as a new node linked to someone on the tree. |
| **Tree Layout** | **Automatic genealogy layout** | Spouses placed side-by-side with aligned generational rows, recalculated automatically on graph edits and fed into Svelte Flow—prevents collaborative canvas scrambling. |
| **Node & Detail UX** | **Circular cropped thumbnails -> click-to-expand Slideshow + Timeline Strip** | Tree nodes show uniform circular cropped portraits (solid ring = claimed member, soft dashed ring = placeholder) with quick-add `+` actions. Clicking a node expands into a full portrait slideshow (uncropped originals, play/pause, captions, "+ Add Photo") with a chronological thumbnail strip below it and a compact toggle/tab for editing details & relationships. |

---

## 3. MVP User Stories

1. **Local Sign Up & Tree Hub**
   - A user registers or logs in locally and lands on **My Trees**, where they can create a new family tree or enter an invite code/link to join an existing one.
   - Creating a tree generates an invite code and automatically creates the creator's own claimed person node.
2. **Invite & Claim a Placeholder**
   - Opening `/join/{invite_code}` lets an authenticated (or newly registered) user view unclaimed placeholders in that tree and click **"That's me"** to claim their node, or choose **"I'm not on the tree yet"** to create a new node connected to an existing member.
3. **Collaborative Tree Building**
   - From any person node, signed-in tree members can click quick-add actions to attach a **Parent**, **Partner/Spouse**, or **Child** as an unclaimed placeholder node.
   - The tree automatically re-lays out cleanly so couples stay paired and generations stay aligned.
4. **Timestamped Portraits & Expanded Node Slideshow**
   - Clicking any person node opens their **Node Slideshow** modal/overlay showing full uncropped portraits, date, caption, play/pause controls, and a **chronological timeline strip** directly beneath the main image.
   - Users can upload new portraits tagged with flexible precision (`day`, `month`, or `year`—e.g., `1998` for scanned photos) and an optional caption, or switch to a compact **Details & Relationships** view to edit the person's metadata.
5. **Time-Travel Tree & Family Slideshow**
   - A sticky **Time Scrubber** along the bottom of the canvas spans from the tree's earliest recorded birth/portrait year to the present, with a **Play / Pause** button.
   - Scrubbing updates every node's circular portrait to the latest photo with `taken_at <= scrubbed_date` and gently dims nodes whose birth date is after the scrubbed date.
   - From the tree toolbar, users can launch a **Whole-Family Slideshow** (all portraits chronologically or filtered to a selected year).

---

## 4. System Architecture

```mermaid
flowchart LR
    Browser["Browser (Svelte 5 + @xyflow/svelte + Tailwind)"]
    GoAPI["Go HTTP Server (net/http, Auth, Graph API, Imaging/Proxy)"]
    SQLite["SQLite (WAL mode, sqlc)"]
    Garage["Garage Object Store (S3 API, Path-Style)"]

    Browser <-->|"REST JSON + HTTP-only Cookie"| GoAPI
    Browser -->|"GET .../image?size=thumb|original (ETag)"| GoAPI
    GoAPI <-->|"modernc.org/sqlite"| SQLite
    GoAPI <-->|"aws-sdk-go-v2 (Put/Get/Delete)"| Garage
```

---

## 5. SQLite Data Model (8 Tables)

SQLite runs with `PRAGMA journal_mode = WAL;` and `PRAGMA foreign_keys = ON;`.

```sql
CREATE TABLE users (
    id            TEXT PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    display_name  TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    created_at    TEXT NOT NULL
);

CREATE TABLE sessions (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash  TEXT NOT NULL UNIQUE,
    expires_at  TEXT NOT NULL,
    created_at  TEXT NOT NULL
);

CREATE TABLE trees (
    id           TEXT PRIMARY KEY,
    name         TEXT NOT NULL,
    invite_code  TEXT NOT NULL UNIQUE,
    created_by   TEXT NOT NULL REFERENCES users(id),
    created_at   TEXT NOT NULL
);

CREATE TABLE tree_memberships (
    tree_id    TEXT NOT NULL REFERENCES trees(id) ON DELETE CASCADE,
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role       TEXT NOT NULL CHECK (role IN ('owner', 'member')),
    joined_at  TEXT NOT NULL,
    PRIMARY KEY (tree_id, user_id)
);

CREATE TABLE people (
    id                  TEXT PRIMARY KEY,
    tree_id             TEXT NOT NULL REFERENCES trees(id) ON DELETE CASCADE,
    display_name        TEXT NOT NULL,
    birth_date          TEXT, -- ISO date normalized (e.g., YYYY-MM-DD)
    birth_precision     TEXT CHECK (birth_precision IN ('day', 'month', 'year')),
    claimed_by_user_id  TEXT REFERENCES users(id) ON DELETE SET NULL, -- NULL = placeholder
    created_by          TEXT NOT NULL REFERENCES users(id),
    created_at          TEXT NOT NULL
);

-- A user can claim at most one person node per tree.
CREATE UNIQUE INDEX idx_people_tree_claimed_user
    ON people(tree_id, claimed_by_user_id)
    WHERE claimed_by_user_id IS NOT NULL;

CREATE TABLE unions (
    id           TEXT PRIMARY KEY,
    tree_id      TEXT NOT NULL REFERENCES trees(id) ON DELETE CASCADE,
    partner1_id  TEXT NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    partner2_id  TEXT REFERENCES people(id) ON DELETE CASCADE, -- NULL supports single-parent nodes
    created_at   TEXT NOT NULL
);

CREATE TABLE union_children (
    union_id  TEXT NOT NULL REFERENCES unions(id) ON DELETE CASCADE,
    child_id  TEXT NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    PRIMARY KEY (union_id, child_id)
);

CREATE TABLE portraits (
    id              TEXT PRIMARY KEY,
    tree_id         TEXT NOT NULL REFERENCES trees(id) ON DELETE CASCADE,
    person_id       TEXT NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    uploaded_by     TEXT NOT NULL REFERENCES users(id),
    original_key    TEXT NOT NULL,
    thumb_key       TEXT NOT NULL,
    taken_at        TEXT NOT NULL, -- Normalized ISO date (e.g., YYYY-01-01 for year precision)
    date_precision  TEXT NOT NULL CHECK (date_precision IN ('day', 'month', 'year')),
    caption         TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL
);

CREATE INDEX idx_portraits_person_taken
    ON portraits(person_id, taken_at DESC);
```

### Data Model Notes
- **Placeholders**: Represented directly by `people.claimed_by_user_id IS NULL`.
- **Single-parent & blended families**: `unions.partner2_id` is nullable, and a person may participate in multiple `unions` (remarriages, half-siblings) cleanly.
- **Timeline Query Rule**: For any scrubber date `D`, each person displays the portrait with the greatest `taken_at <= D` (with `created_at` as tie-breaker). Partial dates are normalized at boundaries for ordering while `date_precision` controls UI formatting (e.g., `"1998"` vs. `"June 2012"` vs. `"Jun 14, 2012"`).

---

## 6. API Surface (MVP Draft)

All API endpoints live under `/api` and return JSON (except image streaming). Protected routes require a valid HTTP-only session cookie, and tree-scoped routes verify `tree_memberships`.

| Domain | Method & Path | Purpose |
|---|---|---|
| **Auth** | `POST /api/auth/register` | Create local user account + start session |
| | `POST /api/auth/login` | Authenticate with email/password + set HTTP-only cookie |
| | `POST /api/auth/logout` | Invalidate session + clear cookie |
| | `GET /api/auth/me` | Return current authenticated user |
| **Trees & Invites** | `GET /api/trees` | List trees the current user belongs to |
| | `POST /api/trees` | Create tree, membership (`owner`), invite code, and creator's claimed node |
| | `GET /api/invites/{code}` | Preview tree name & unclaimed placeholders for invite page |
| | `POST /api/invites/{code}/join` | Join tree and claim a placeholder node or create a linked node |
| **Graph** | `GET /api/trees/{treeId}/graph` | Fetch full `people`, `unions`, `union_children`, and `portraits` metadata for client layout & scrubbing |
| | `POST /api/trees/{treeId}/people` | Create a person node (optional immediate link as parent/partner/child) |
| | `PATCH /api/trees/{treeId}/people/{personId}` | Update person's name or birth date |
| | `DELETE /api/trees/{treeId}/people/{personId}` | Remove node (permission-checked) |
| | `POST /api/trees/{treeId}/unions` | Create a union between two people (or single-parent union) |
| | `POST /api/trees/{treeId}/unions/{unionId}/children` | Attach a child person to a union |
| **Portraits** | `POST /api/trees/{treeId}/people/{personId}/portraits` | Multipart upload: validate image, EXIF-orient, generate square WebP thumb, store original + thumb in Garage, insert DB row |
| | `PATCH /api/trees/{treeId}/portraits/{portraitId}` | Edit `taken_at`, `date_precision`, or `caption` |
| | `DELETE /api/trees/{treeId}/portraits/{portraitId}` | Delete DB row and remove objects from Garage |
| | `GET /api/trees/{treeId}/portraits/{portraitId}/image?size=thumb\|original` | Authenticated image proxy streaming from Garage with `ETag` / `Cache-Control` |

---

## 7. Proposed Repository & File Structure

```text
familytree/
├── docs/
│   └── DESIGN.md                  # This blueprint & decision record
├── deploy/
│   ├── docker-compose.yml         # Local Garage object store (and optional app service)
│   ├── garage.toml                # Garage single-node local config
│   └── garage-init.sh             # One-time layout/bucket/key bootstrap script
├── backend/
│   ├── go.mod
│   ├── sqlc.yaml                  # Generates type-safe Go queries from SQLite SQL
│   ├── cmd/
│   │   └── server/
│   │       └── main.go            # Entrypoint, wiring, graceful shutdown
│   └── internal/
│       ├── config/                # Env config (port, DB path, Garage endpoint/keys)
│       ├── db/
│       │   ├── sqlite.go          # modernc.org/sqlite setup (WAL, FKs, migrations runner)
│       │   ├── migrations/        # Numbered .sql schema migrations
│       │   ├── queries/           # Raw .sql queries consumed by sqlc
│       │   └── sqlc/              # Generated Go data-access layer
│       ├── auth/                  # Argon2id hashing, session cookie management, middleware
│       ├── storage/
│       │   ├── storage.go         # Storage interface (Put, Get, Delete)
│       │   ├── garage.go          # aws-sdk-go-v2 S3 client (UsePathStyle: true)
│       │   └── memory.go          # In-memory / temp-dir implementation for tests
│       ├── imaging/               # Decode, EXIF auto-orient, square-crop WebP thumbnailing
│       └── httpapi/
│           ├── router.go          # Route registration + middleware chain
│           ├── auth_handlers.go
│           ├── tree_handlers.go   # Trees, memberships, invites, claiming
│           ├── graph_handlers.go  # People, unions, children, full tree graph fetch
│           └── portrait_handlers.go # Upload, metadata edit/delete, authenticated image proxy
├── frontend/
│   ├── package.json
│   ├── vite.config.ts             # Dev proxy /api -> Go backend
│   ├── tsconfig.json
│   ├── index.html
│   └── src/
│       ├── main.ts
│       ├── App.svelte             # Lightweight client router (Login, Hub, Join, Tree)
│       ├── app.css                # Tailwind v4 entrypoint + theme tokens
│       └── lib/
│           ├── api/               # Typed fetch client & DTO types
│           ├── state/             # Svelte 5 rune stores (auth, activeTree, scrubberDate)
│           ├── layout/            # Genealogy auto-layout adapter -> Svelte Flow nodes/edges
│           ├── components/
│           │   ├── tree/
│           │   │   ├── TreeCanvas.svelte       # @xyflow/svelte canvas wrapper
│           │   │   ├── PersonNode.svelte       # Circular portrait node + quick-add controls
│           │   │   ├── TimeScrubber.svelte     # Bottom whole-tree year scrubber + play/pause
│           │   │   └── AddRelativeModal.svelte # Add Parent / Partner / Child flow
│           │   └── slideshow/
│           │       ├── NodeSlideshowModal.svelte   # Expanded portrait slideshow + details toggle
│           │       ├── TimelineStrip.svelte        # Chronological thumbnail strip below slideshow
│           │       ├── PortraitUploadModal.svelte  # Upload + date precision + caption
│           │       └── FamilySlideshowModal.svelte # Whole-tree / by-year slideshow
│           └── pages/
│               ├── AuthPage.svelte
│               ├── TreesHubPage.svelte
│               ├── JoinTreePage.svelte
│               └── TreeWorkspacePage.svelte
├── .env.example
├── .gitignore
└── README.md
```

---

## 8. Phased Implementation Roadmap

1. **Phase 1 — Local Foundation & Auth**
   - Scaffold `deploy/` (Garage local Docker Compose + bootstrap script), `backend/` Go module, SQLite migrations + `sqlc`, Argon2id local auth + session cookies, and tree creation / invite preview / join & claim APIs.
   - Scaffold `frontend/` (Svelte 5 + Vite + Tailwind) with Login/Register, My Trees hub, and `/join/{code}` pages.
2. **Phase 2 — Interactive Auto-Layout Tree Canvas**
   - Build graph CRUD endpoints (`people`, `unions`, `union_children`, full graph fetch).
   - Integrate `@xyflow/svelte` v2 with automatic genealogy layout, circular portrait nodes (claimed vs. placeholder rings), quick-add Parent/Partner/Child actions, and node search/focus.
3. **Phase 3 — Garage Photo Pipeline & Node Slideshow**
   - Implement Go image pipeline (EXIF orientation fix, square-crop WebP thumbnailing), Garage `Storage` adapter, and authenticated image proxy endpoint.
   - Build click-a-node expanded **NodeSlideshowModal** with **TimelineStrip** below it, portrait upload modal (`day | month | year`), caption/date editing, and person details/relationships tab.
4. **Phase 4 — Whole-Tree Time-Travel & Family Album**
   - Add bottom **TimeScrubber** (year range + Play/Pause) that smoothly crossfades circular node portraits across dates and dims people not yet born.
   - Add fullscreen **FamilySlideshowModal** supporting chronological all-time playback or filtering to a chosen year/era.

---

## 9. Post-MVP / Future Ideas (Explicitly Deferred)

- **Periodic Portrait Prompts**: Gentle yearly/monthly reminders, birthday "Portrait Day" prompts, or BeReal-style recap unlocks.
- **iPhone Home Screen Tiles / Widgets**: Read-only album feed endpoint for iOS Shortcuts, Apple Photos Shared Album export, or a future native iOS WidgetKit companion app.
- **Exports & Auth Expansion**: Downloadable ZIP archives or rendered slideshow videos, per-person invite links, OIDC/Google sign-in, and an optional PostgreSQL migration path if scaling beyond single-node hardware.
