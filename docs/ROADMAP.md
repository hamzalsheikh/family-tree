# FamilyTree — Development Roadmap & Scope

Tracks the implementation phases, MVP scope boundaries, and deferred post-MVP ideas. For system architecture, schema, and API design, see [DESIGN.md](DESIGN.md); for implementation-time trade-offs, see [DECISIONS.md](DECISIONS.md).

---

## 1. MVP Implementation Phases

- [x] **Phase 1 — Local Foundation, Garage & Auth**
  - Scaffold `deploy/` (Garage local Docker Compose, `garage.toml`, `garage-init.sh`), `backend/go.mod`, and `cmd/server/main.go` embedding PocketBase with env-driven Garage S3 config and `migratecmd.MustRegister`.
  - Create Go `migrations/` for the 9 collections and indexes, plus `internal/hooks/hooks.go` (auto-create user `profile`) and `internal/routes/` (`routes.go`, `trees.go`, `invites.go`).
  - Scaffold `frontend/` (Svelte 5 + Vite + Tailwind + `pocketbase` SDK) with Auth, My Trees hub, and `/join/{code}` pages.
- [x] **Phase 2 — Interactive Auto-Layout Tree Canvas**
  - Build `GET /api/family/trees/{treeId}/graph` and client-side genealogy auto-layout adapter (`src/lib/layout/genealogy.ts`).
  - Integrate `@xyflow/svelte` v2 with circular portrait nodes (claimed solid ring vs. placeholder dashed ring), Add Relative modal (`Parent`, `Partner`, `Child`), and node search/focus.
- [x] **Phase 3 — Garage Portrait Pipeline, Personal Album & Node Slideshow**
  - Wire `portraits.image` uploads (`Protected: true`, `256x256t` thumbnails) backed by Garage (or local-disk fallback) + auto-refreshing file token helper in `pb.ts`.
  - Build **AlbumPage** (personal portrait album + per-tree share toggles), **PortraitUploadModal** (`day | month | year`, pre-checked tree shares), and click-a-node expanded **NodeSlideshowModal** (merged timeline, full uncropped originals, captions/dates, play/pause, details/relationships editor) with **TimelineStrip** below it.
- [x] **Phase 4 — Whole-Tree Time-Travel & Family Album**
  - Add bottom **TimeScrubber** (earliest year to today + Play/Pause) that crossfades circular node portraits to that point in time, dims nodes before birth, and marks memorial state after death.
  - Add **FamilySlideshowModal** supporting chronological all-time playback or filtering to a chosen year.

---

## 2. MVP Scope & Known Trade-Offs

### Included in MVP (Cheap & High-Impact)
- **Back-relation API rules** (`tree.tree_memberships_via_tree.user ?= @request.auth.id`) + same-tree validation hooks so private family photos and links never leak across trees.
- **Top-biased thumbnails** (`?thumb=256x256t`) so circular avatars frame faces cleanly.
- **Env-driven Garage S3 config** applied at startup in `main.go` with local-disk fallback when `S3_ENDPOINT` is unset.
- **Connected-tree join rule**: joiners who don't claim a placeholder must pick someone on the tree to link to, keeping the auto-layout single-component.
- **Schema-ready `profiles`**: includes `owner_user` (nullable) and `managers[]` so **Managed Nodes** need zero schema migration later.

### Explicitly Deferred Until Real Use Requires It
- **Managed Profile UI**: Creating/sharing/handing over managed profiles for kids or elders across multiple trees (MVP uses **Placeholder** nodes for non-users).
- **HEIC / EXIF sideways rotation handling**: iOS Safari typically converts HEIC to JPEG on file-picker upload; test real phone uploads first and add client Canvas normalization only if needed.
- **Atomic relative CRUD, cascade-safe deletion & cycle detection**: Use standard PocketBase SDK calls for adding relatives in MVP, and block deleting a person who still has active union/child relationships.
- **Duplicate union guards, invite link rotation & partial-date edge cases**: Polish once the core tree + timeline flow is live.

---

## 3. Post-MVP / Future Ideas

- **Managed Nodes UI**: Multi-manager profiles (e.g., both parents managing a child's single album shared into both grandparents' trees, with handoff to Claimed when the child gets an account).
- **Periodic Portrait Prompts**: Gentle yearly/monthly reminders, birthday "Portrait Day" prompts, or BeReal-style recap unlocks.
- **iPhone Home Screen Tiles / Widgets**: Read-only album feed endpoint for iOS Shortcuts, Apple Photos Shared Album export, or a future native iOS WidgetKit companion app.
- **Exports & Auth Expansion**: Downloadable ZIP archives or rendered slideshow videos, per-person invite links, invite link rotation, and OAuth2/OIDC providers via PocketBase.
