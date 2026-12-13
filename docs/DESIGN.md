# FamilyTree — Architecture & MVP Design Blueprint

> Status: **Design Locked (Pre-Implementation)**  
> Last Updated: 2026-12-12

---

## 1. Project Overview & Vision

**FamilyTree** is a living, time-travel family tree web application built to run locally on personal hardware first while remaining cleanly structured for future self-hosting or cloud deployment.

### Core Concept
- Relatives sign in, join one or more family trees, and build a connected family graph that stays complete even before everyone joins (via **placeholder nodes** for unjoined relatives, young children, or ancestors).
- Users maintain a single **personal portrait album** (no duplicate uploads across multiple trees) and choose which trees can see each photo via per-tree shares.
- A **Whole-Tree Time-Travel Scrubber** lets anyone drag across years (or press Play) to watch every circular portrait on the tree crossfade through time.
- Clicking any person node expands into a **Portrait Slideshow** with their **chronological timeline strip** directly underneath, turning the tree into a collaborative, growing family archive.

---

## 2. Decision Log (Locked-In Choices)

| Area | Decision | Rationale |
|---|---|---|
| **Platform (MVP)** | **Web app only** | Fastest path for relatives via links; native iOS Home Screen widgets / iOS Shortcuts / album exports are deferred to post-MVP. |
| **Tenancy** | **Multi-tree capable** | Users can create and belong to multiple trees (e.g., maternal, paternal, partner's family). |
| **Backend & Database** | **PocketBase as a Go library** (`github.com/pocketbase/pocketbase`, embedded **SQLite** in WAL mode, auth, API rules, realtime SSE, Admin UI) | Eliminates auth/CRUD boilerplate while keeping custom routes, transactions, and business logic in type-safe **Go** (`app.OnServe()` + `se.Router`, `apis.RequireAuth()`, `migratecmd.MustRegister`). Compiles to a single static Go binary with zero external DB server. |
| **Object Storage** | **Garage** (self-hosted S3-compatible Rust store) wired into PocketBase's built-in S3 file storage (`forcePathStyle: true`) | Lightweight, self-hosted S3 API. S3 endpoint, bucket, region, and keys are loaded from **environment variables** in `cmd/server/main.go` on startup (never hardcoded in `migrations/`). |
| **Image Thumbnails & Privacy** | **PocketBase Protected file field + short-lived file tokens (`pb.files.getToken()`) + top-biased `?thumb=256x256t`** | Top-biased square thumbnails (`256x256t`) power circular tree nodes without chopping off foreheads, while full uncropped originals power the slideshow. PocketBase proxies objects internally from Garage, keeping Garage completely private on localhost/LAN with zero browser CORS or presigned-URL hostname issues. |
| **Frontend** | **Svelte 5 + TypeScript + Vite + `@xyflow/svelte` (Svelte Flow v2) + Tailwind CSS + `pocketbase` JS SDK** | Fine-grained rune reactivity without VDOM overhead during 60fps timeline scrubbing, built-in `fade`/`crossfade` transitions, first-party `@xyflow/svelte` v2 graph canvas, and minimal boilerplate. Vite proxies `/api` to `:8090` in dev; static builds can be embedded via `//go:embed` (`apis.Static`) or served from `pb_public/` so production runs as 1 custom Go binary + Garage. |
| **Authentication** | **Local self-contained auth** (PocketBase `users` auth collection with email/password) | Works 100% locally / on LAN without external OAuth providers or SMTP servers; PocketBase OAuth2 providers can be enabled later. |
| **Node & Photo Ownership Model** | **Personal Albums (`profiles`) + Per-Tree Shares (`portrait_shares`) + Tree-Owned Placeholders** | Claimed users own one personal portrait album (`portraits.profile`) and share photos to specific trees (`portrait_shares`, all user trees pre-checked on upload). Placeholder nodes (`people.profile` empty) are wiki-editable and hold tree-owned photos (`portraits.person`); when claimed, tree-owned photos stay owned by the tree and appear alongside shared album photos in one merged timeline. `profiles` is schema-ready for **Managed Nodes** (`managers[]`, nullable `owner_user`) while MVP UI stays focused on **Claimed** and **Placeholder** nodes. |
| **Collaboration Model** | **Collaborative family wiki** | Any signed-in member of a tree can add relatives/placeholders, edit relationships, and upload tree-owned portraits to unclaimed placeholders. Claimed node owners manage their own profile/album; tree owners have admin/moderation capabilities. |
| **Invite & Claim Flow** | **Tree-level invite link** (`/join/{invite_code}`) | New joiners open the invite link, sign up or sign in, and either claim an existing unclaimed placeholder (*"That's me"*) or add themselves **linked to someone already on the tree** (keeping the graph connected for auto-layout). |
| **Tree Layout** | **Automatic genealogy layout** | Spouses placed side-by-side with aligned generational rows, recalculated automatically on graph edits and fed into Svelte Flow—prevents collaborative canvas scrambling. |
| **Node & Detail UX** | **Circular cropped thumbnails -> click-to-expand Slideshow + Timeline Strip** | Tree nodes show uniform circular cropped portraits (solid ring = claimed member, soft dashed ring = placeholder) with quick-add `+` actions. Clicking a node expands into a full portrait slideshow (uncropped originals, play/pause, captions, "+ Add Photo") with a chronological thumbnail strip below it and a compact toggle/tab for editing details & relationships. |

---

## 3. MVP User Stories

1. **Local Sign Up, Personal Album & Tree Hub**
   - A user registers or logs in locally. Registration automatically creates their personal `profile` (and personal portrait album).
   - They land on **My Trees**, where they can create a new family tree, enter an invite code/link to join an existing one, or open **My Album** to manage their portraits and per-tree sharing.
   - Creating a tree generates an invite code and automatically creates the creator's claimed `people` node linked to their `profile`.
2. **Invite & Claim a Placeholder**
   - Opening `/join/{invite_code}` lets an authenticated (or newly registered) user view unclaimed placeholders in that tree and click **"That's me"** to link their `profile` to that node, or choose **"I'm not on the tree yet"** and pick an existing person on the tree to connect to (keeping the graph connected).
3. **Collaborative Tree Building**
   - From any person node, signed-in tree members can click quick-add actions to attach a **Parent**, **Partner/Spouse**, or **Child** as an unclaimed placeholder node.
   - The tree automatically re-lays out cleanly so couples stay paired and generations stay aligned (with optional live updates across connected clients via PocketBase realtime SSE).
4. **Timestamped Portraits & Expanded Node Slideshow**
   - Clicking any person node opens their **Node Slideshow** modal/overlay showing full uncropped portraits, date, caption, play/pause controls, and a **chronological timeline strip** directly beneath the main image.
   - Uploading to your own album lets you tag flexible precision (`day`, `month`, or `year`—e.g., `1998` for scanned photos), add a caption, and choose which trees to share it to (all trees you belong to are pre-checked by default).
   - Uploading to an unclaimed placeholder stores a tree-owned portrait on that `people` record. When a placeholder is claimed, its merged timeline displays both shared album photos and any legacy tree-owned placeholder photos.
   - A compact **Details & Relationships** toggle lets users edit name, birth date, death date, or connections.
5. **Time-Travel Tree & Family Slideshow**
   - A sticky **Time Scrubber** along the bottom of the canvas spans from the tree's earliest recorded birth/portrait year to the present, with a **Play / Pause** button.
   - Scrubbing updates every node's circular portrait to the latest visible photo with `taken_at <= scrubbed_date`, gently dims nodes born after the scrubbed date, and shows a subtle memorial indicator after a person's `death_date`.
   - From the tree toolbar, users can launch a **Whole-Family Slideshow** (all portraits chronologically or filtered to a selected year).

---

## 4. System Architecture

```mermaid
flowchart LR
    Browser["Browser (Svelte 5 + @xyflow/svelte + PocketBase SDK)"]
    PocketBase["Go Server (PocketBase lib: SQLite WAL, Auth, API Rules, Custom Go Routes, Protected File/Thumb Proxy)"]
    Garage["Garage Object Store (S3 API, forcePathStyle)"]

    Browser <-->|"REST JSON + Realtime SSE + Auth Token"| PocketBase
    Browser -->|"GET /api/files/...?token=...&thumb=256x256t"| PocketBase
    PocketBase <-->|"S3 Put/Get/Delete (Path-Style)"| Garage
```

---

## 5. PocketBase Collections Schema (9 Collections)

PocketBase manages an embedded **SQLite** database in WAL mode via version-controlled Go migrations in `backend/migrations/` (registered via `migratecmd.MustRegister`).

```text
users ──< tree_memberships >── trees
  │                              │
  ├── (owner/managers)           ├──< portrait_shares >──┐
  ▼                              │                       │
profiles ── (optional link) ──> people >─────────────────┤
  │                              │  ▲                    │
  │               partner1/2 ────┘  │ child              │
  │                  unions ──< union_children           │
  │                              │                       │
  └── (album) ───────> portraits <── (tree-owned) ───────┘
```

| Collection | Type | Key Fields | Indexes & Notes |
|---|---|---|---|
| `users` | Auth | `id`, `email`, `password`, `display_name` | Built-in PocketBase auth collection (`email` unique). Go hook auto-creates a personal `profiles` record on signup. |
| `profiles` | Base | `id`, `display_name`, `birth_date`, `birth_precision` (`day \| month \| year`), `death_date`, `death_precision` (`day \| month \| year`), `owner_user` (`-> users`, optional), `managers` (`-> users[]`, optional) | One per real human with a personal/managed album. Partial unique index on `owner_user WHERE owner_user != ''`. `managers` is schema-ready for post-MVP **Managed Nodes** (kids, elders, ancestors). |
| `trees` | Base | `id`, `name`, `invite_code`, `created_by` (`-> users`) | Unique index on `invite_code`. |
| `tree_memberships` | Base | `id`, `tree` (`-> trees`), `user` (`-> users`), `role` (`owner \| member`) | Unique index on `(tree, user)`. |
| `people` | Base | `id`, `tree` (`-> trees`), `profile` (`-> profiles`, optional), `display_name`, `birth_date`, `birth_precision`, `death_date`, `death_precision`, `created_by` (`-> users`) | `profile` empty = **Placeholder** node (uses node's own name/birth/death fields). `profile` set = **Claimed** (or future Managed) node (reads details from `profile`). Partial unique index on `(tree, profile) WHERE profile != ''`. |
| `unions` | Base | `id`, `tree` (`-> trees`), `partner1` (`-> people`), `partner2` (`-> people`, optional) | `partner2` optional supports single-parent nodes; a person may belong to multiple `unions` (remarriages, half-siblings). |
| `union_children` | Base | `id`, `tree` (`-> trees`), `union` (`-> unions`), `child` (`-> people`) | Unique index on `(union, child)`. |
| `portraits` | Base | `id`, `profile` (`-> profiles`, optional), `person` (`-> people`, optional), `uploaded_by` (`-> users`), `image` (File, **Protected=true**, `thumbs: ["256x256t"]`), `taken_at`, `date_precision` (`day \| month \| year`), `caption` | Exactly one of `profile` (personal album photo) or `person` (tree-owned placeholder photo) is set. Indexes on `(profile, taken_at)` and `(person, taken_at)`. |
| `portrait_shares` | Base | `id`, `portrait` (`-> portraits`), `tree` (`-> trees`), `shared_at` | Unique index on `(portrait, tree)`. Used only for `profile`-owned album photos to control per-tree visibility. |

### Access Rules Summary
- **Back-Relation Membership Gate**: Enforce tree membership via PocketBase **back-relations** (`tree.tree_memberships_via_tree.user ?= @request.auth.id`) rather than `@collection` joins across two fields, preventing cross-tree data leaks.
- **Locked Write Surfaces**: Direct client writes on `trees` and `tree_memberships` are disabled; tree creation and joining happen exclusively through custom Go routes.
- **Collaborative Family Wiki**: Any member of a tree can create/update unclaimed placeholder nodes (`profile = ""`), upload tree-owned portraits (`portraits.person`), and add relationships (`unions`, `union_children`).
- **Profile & Portrait Access**: Users manage their own `profile`, their album `portraits`, and their `portrait_shares`. Viewing/downloading a protected portrait file is permitted if the user owns `portrait.profile`, is a member of `portrait.person.tree` (placeholder photo), or is a member of a tree listed in `portrait_shares` for that portrait.
- **Timeline Query Rule**: For any scrubber date `D`, each person displays the latest visible portrait with `taken_at <= D` (with `created` as tie-breaker), merging shared album photos and any tree-owned placeholder photos on that node.

---

## 6. API Surface (Built-In SDK + Custom Go Routes)

### Out-of-the-Box PocketBase SDK
- **Auth**: `pb.collection('users').create(...)` (Go `OnRecordAfterCreateSuccess` hook creates the user's `profile`), `pb.collection('users').authWithPassword(...)`, `pb.authStore.clear()`, `pb.collection('users').authRefresh()`.
- **Album, Graph & Portraits CRUD**: Standard collection CRUD on `profiles`, `people`, `unions`, `union_children`, `portraits` (multipart upload to `portraits.image`), and `portrait_shares`.
- **Realtime**: `pb.collection('people').subscribe(...)` (and `unions` / `portraits` / `portrait_shares`) for live updates across family members.
- **Protected Media URLs**: `const token = await pb.files.getToken()` + `pb.files.getURL(record, record.image, { token, thumb: '256x256t' })` (or without `thumb` for full uncropped originals in the slideshow).

### Custom Go Routes (`app.OnServe()`)
Registered in Go using `app.OnServe()`, `se.Router`, `apis.RequireAuth()`, and `app.RunInTransaction(...)` for atomic multi-record flows and single-request graph loading:

| Method & Path | Purpose |
|---|---|
| `POST /api/family/trees` | Atomically creates a `trees` record (generating `invite_code`), adds the creator to `tree_memberships` (`owner`), and creates their claimed `people` node linked to their `profile`. |
| `GET /api/family/invites/{code}` | Returns the tree name and list of unclaimed placeholder nodes (plus existing people to link to) for `/join/{code}` without exposing full tree photos before joining. |
| `POST /api/family/invites/{code}/join` | Atomically creates `tree_memberships` (`member`) and either links the user's `profile` to the chosen placeholder node or creates a new claimed node linked to an existing person on the tree. |
| `GET /api/family/trees/{treeId}/graph` | Verifies membership and returns resolved `people` (merging `profile` details when linked), `unions`, `union_children`, and visible `portraits` (both tree-owned placeholder portraits and `portrait_shares` for this tree) in one payload. |

---

## 7. Proposed Repository & File Structure

```text
familytree/
├── docs/
│   └── DESIGN.md                     # This blueprint & decision record
├── deploy/
│   ├── docker-compose.yml            # Local Garage object store (and optional app service)
│   ├── garage.toml                   # Garage single-node local config
│   └── garage-init.sh                # One-time bucket/key bootstrap script
├── backend/                          # Custom Go binary embedding PocketBase
│   ├── go.mod
│   ├── cmd/
│   │   └── server/
│   │       └── main.go               # pocketbase.New(), env Garage S3 config, migratecmd, route & hook wiring
│   ├── migrations/                   # Version-controlled Go migrations (9 collections & indexes)
│   ├── internal/
│   │   ├── routes/
│   │   │   ├── register.go           # Registers custom routes on app.OnServe()
│   │   │   ├── trees.go              # POST /api/family/trees, GET /api/family/trees/{treeId}/graph
│   │   │   └── invites.go            # GET/POST /api/family/invites/{code}[/join]
│   │   └── hooks/
│   │       └── rules.go              # Auto-create user profile on signup + record validation hooks
│   ├── pb_public/                    # (gitignored) Built Svelte SPA (or embedded via //go:embed)
│   └── pb_data/                      # (gitignored) Local SQLite DB & PocketBase runtime data
├── frontend/
│   ├── package.json
│   ├── vite.config.ts                # Dev proxy /api -> PocketBase (:8090)
│   ├── tsconfig.json
│   ├── index.html
│   └── src/
│       ├── main.ts
│       ├── App.svelte                # Lightweight client router (Auth, Hub, Album, Join, Tree)
│       ├── app.css                   # Tailwind v4 entrypoint + theme tokens
│       └── lib/
│           ├── pb.ts                 # PocketBase client singleton + file token/URL helper
│           ├── types.ts              # Typed collection & graph DTO interfaces
│           ├── state/                # Svelte 5 rune stores (auth, activeTree, scrubberDate)
│           ├── layout/               # Genealogy auto-layout adapter -> Svelte Flow nodes/edges
│           ├── components/
│           │   ├── tree/
│           │   │   ├── TreeCanvas.svelte       # @xyflow/svelte canvas wrapper
│           │   │   ├── PersonNode.svelte       # Circular portrait node + quick-add controls
│           │   │   ├── TimeScrubber.svelte     # Bottom whole-tree year scrubber + play/pause
│           │   │   └── AddRelativeModal.svelte # Add Parent / Partner / Child flow
│           │   └── slideshow/
│           │       ├── NodeSlideshowModal.svelte   # Expanded portrait slideshow + details toggle
│           │       ├── TimelineStrip.svelte        # Chronological thumbnail strip below slideshow
│           │       ├── PortraitUploadModal.svelte  # Upload + date precision + caption + tree shares
│           │       └── FamilySlideshowModal.svelte # Whole-tree / by-year slideshow
│           └── pages/
│               ├── AuthPage.svelte
│               ├── TreesHubPage.svelte
│               ├── AlbumPage.svelte            # Personal portrait album & per-tree share toggles
│               ├── JoinTreePage.svelte
│               └── TreeWorkspacePage.svelte
├── .env.example
├── .gitignore
└── README.md
```

---

## 8. MVP Scope & Known Trade-Offs

To keep the MVP lean without painting ourselves into a corner:

### Included in MVP (Cheap & High-Impact)
- **Back-relation API rules** (`tree.tree_memberships_via_tree.user ?= @request.auth.id`) so private family photos never leak across trees.
- **Top-biased thumbnails** (`?thumb=256x256t`) so circular avatars frame faces cleanly.
- **Env-driven Garage S3 config** applied at startup in `main.go` (no credentials committed to `migrations/`).
- **Connected-tree join rule**: joiners who don't claim a placeholder must pick someone on the tree to link to, keeping the auto-layout single-component.
- **Schema-ready `profiles`**: includes `owner_user` (nullable) and `managers[]` so **Managed Nodes** need zero schema migration later.

### Explicitly Deferred Until Real Use Requires It
- **Managed Profile UI**: Creating/sharing/handing over managed profiles for kids or elders across multiple trees (MVP uses **Placeholder** nodes for non-users).
- **HEIC / EXIF sideways rotation handling**: iOS Safari typically converts HEIC to JPEG on file-picker upload; test real phone uploads first and add client Canvas normalization only if needed.
- **Proactive file token refresh**: Simply refetch `pb.files.getToken()` if a portrait image fails to load.
- **Atomic relative CRUD, cascade-safe deletion & cycle detection**: Use standard PocketBase SDK calls for adding relatives in MVP, and block deleting a person who still has active union/child relationships.
- **Duplicate union guards, invite link rotation & partial-date edge cases**: Polish once the core tree + timeline flow is live.

---

## 9. Phased Implementation Roadmap

1. **Phase 1 — Local Foundation, Garage & Auth**
   - Scaffold `deploy/` (Garage local Docker Compose, `garage.toml`, `garage-init.sh`), `backend/go.mod`, and `cmd/server/main.go` embedding PocketBase with env-driven Garage S3 config and `migratecmd.MustRegister`.
   - Create Go `migrations/` for the 9 collections and indexes, plus `internal/hooks/rules.go` (auto-create user `profile`) and `internal/routes/` (`trees.go`, `invites.go`).
   - Scaffold `frontend/` (Svelte 5 + Vite + Tailwind + `pocketbase` SDK) with Auth, My Trees hub, and `/join/{code}` pages.
2. **Phase 2 — Interactive Auto-Layout Tree Canvas**
   - Build `GET /api/family/trees/{treeId}/graph` and client-side genealogy auto-layout adapter.
   - Integrate `@xyflow/svelte` v2 with circular portrait nodes (claimed solid ring vs. placeholder dashed ring), quick-add Parent/Partner/Child modals, and node search/focus.
3. **Phase 3 — Garage Portrait Pipeline, Personal Album & Node Slideshow**
   - Wire `portraits.image` uploads (Protected=true, `256x256t` thumbnails) backed by Garage + file token helper in `pb.ts`.
   - Build **AlbumPage** (personal portrait album + per-tree share toggles), **PortraitUploadModal** (`day | month | year`, pre-checked tree shares), and click-a-node expanded **NodeSlideshowModal** (merged timeline, full uncropped originals, captions/dates, play/pause) with **TimelineStrip** below it.
4. **Phase 4 — Whole-Tree Time-Travel & Family Album**
   - Add bottom **TimeScrubber** (earliest year to today + Play/Pause) that crossfades circular node portraits to that point in time, dims nodes before birth, and marks memorial state after death.
   - Add fullscreen **FamilySlideshowModal** supporting chronological all-time playback or filtering to a chosen year/era.

---

## 10. Post-MVP / Future Ideas (Explicitly Deferred)

- **Managed Nodes UI**: Multi-manager profiles (e.g., both parents managing a child's single album shared into both grandparents' trees, with handoff to Claimed when the child gets an account).
- **Periodic Portrait Prompts**: Gentle yearly/monthly reminders, birthday "Portrait Day" prompts, or BeReal-style recap unlocks.
- **iPhone Home Screen Tiles / Widgets**: Read-only album feed endpoint for iOS Shortcuts, Apple Photos Shared Album export, or a future native iOS WidgetKit companion app.
- **Exports & Auth Expansion**: Downloadable ZIP archives or rendered slideshow videos, per-person invite links, invite link rotation, and OAuth2/OIDC providers via PocketBase.
