# Progress

Tracked against the capability catalog (`docs/product-definition.md` §4) and the acceptance
criteria (§12). These are the project's own work breakdown — no parallel TODO list.

**Status key:** `·` not started · `~` in progress · `✓` done · `⊘` superseded, see note

Last updated: 2026-11-24 (the documentation as a PDF, the team's chapters in it; before that, `archdoc` opens the app, `archdoc .` documents a folder, and the app does what the removed commands did; Projects; before that, the local version in one command; the surface's revision 8, after round 7; before that, revision 7 and the facts since 29 Oct — see "Where this stands" below)

---

## Where this stands — 22 Oct 2026: the freeze lifted, the platform built on it

The engine was **frozen for new features from 19 to 22 Oct** and stands as described in the 9 Oct
section below. It is one part of a larger product — archdoc runs locally, in CI and hosted, "verifiable,
wherever it runs" (`docs/vision.md` §2.2, `docs/product-definition.md` §7, both amended 21 Oct) —
and the hosted platform now runs it end to end through the public API. The freeze lifted on 22 Oct
with step 3 here — the licence and first tag — still open. **The shared app's redesign** has begun
(`docs/platform-surface.md` §4): stage 1, the shell, is built — every screen at its path, the
six-entry menu, the top bar, the Map's zoom and lenses, the right rail and the marks introduced.
Stage 2, the screens rebuilt around questions, is under way: the **Overview** (a structure sentence
written by a template, one picture, the trust sentence), **What changed** (one version told, grouped by
meaning; the old comparison under Advanced), **What it does** (each feature a sentence from its routes;
the old list is Reference › Every entry point) and **Impact** in the rail are built, all deterministic
and cited, and the Overview opens with the repository's own description where a manifest has one.
Stage 3, the hosted place, is built: the app
renders a hosted repository itself, so what a repository says is escaped and sanitised before it is
shown, the app runs under a Content-Security-Policy, and published sites carry their documents'
diagrams. The website's own pages are the app's too — Start and Generating, through a Source that
reads repositories on request. The §4.8 states that apply today are built: a notice band — archdoc
unreachable or offline, with each failed page asked again on reconnecting; a newer version, never
swapped in; the website's unchanged run — errors that say what still works, loading that says what
for, links to a page, version or part that is gone, the Overview's picture as a list, reduced motion.
Stage 4 has begun with the system level: `archdoc serve` on a folder of repositories shows the
System map — code links read from every manifest, Go's included, cited at both ends, with drift.
Home is built too — since 18 Nov the **library**, `archdoc library` — listing every place this
machine remembers, with what changed in each since it was last opened here; and the system's What changed, each repository's latest version told,
with who in the system requires it. Stage 4 is built but for what waits on other features —
generating from Home, and systems and Home on the website, which need accounts. Ask and "Did it
build what I asked?" are built in the local app, on the person's own key: facts chosen without a
model, the cost said before anything is sent, answers remembered so asking again is free.
One update runs at a time: `generate` holds the repository while it writes, a second run waits and
says for whom, and the app says an update is running in the terminal, with what it is doing. A Map
link to a part a version lacks says where it went. Locally, the app updates the documentation itself
(`../archdoc-platform/docs/decisions.md`, 23 Oct): the top bar says Out of date when another commit
is checked out, and so does the library; Update is free and offline, and Enrich with AI first shows what label
and explain would send and cost — a dry run of the same pipeline — and never sends more than was
agreed to. On the platform it stays off until the security analysis.
**The local version in one command** (18 Nov, `docs/decisions.md`): a bare `archdoc` documents the
repository it is run in — from any subfolder, or each one in a folder of them — writing only
`.archdoc/` until the documents are asked for, and opens it in this machine's one archdoc; a second
`archdoc` joins the running one, and `archdoc restart` takes it over. Not built yet: `archdoc update`
and `archdoc uninstall`, which need something published to download from.
**Since 23 Nov** (`docs/decisions.md`) the bare `archdoc` only opens the app on the projects list, and
`archdoc .` / `archdoc <path>` documents a folder and opens it, in a terminal panel (`o` open, `q`
quit); the reading commands (`library`, `show`, `history`, `runs`, …) are gone into the app, and the
help is short — the CI commands are `archdoc help ci`. In the app, Enrich with AI also explains the whole system
(so `interpret` is gone too), a project's card has Remove from the list, and a page left open says
when archdoc stopped. The list is **Projects** now, drawn after the platform's: Add a project with archdoc's
own folder picker, and on each card Update, Show in folder and Share with your team. `archdoc mcp` is
registered once for every project (`claude mcp add --scope user archdoc -- archdoc mcp`).
**The documentation as a PDF** (24 Nov, `docs/decisions.md`; surface-spec §5.10's download): Documentation ›
Download › PDF, made by the browser from one print-ready page, the team's chapters read for it on this
machine only.
A coding agent can ask archdoc too: `archdoc mcp` answers Claude Code, Cursor or any MCP client —
what the system is, one thing with its proof, every route or table, what a change to a part or a
class touches, what changed, whether the documentation is current — locally, read-only, cited. A
skill (`skills/archdoc/`) tells the agent when to ask.
In CI, the archdoc Action (`action.yml`): what a pull request changes in the architecture, on the
run's summary and as one comment; a check that the committed documentation is current; the site.
Since 29 Oct, the facts, from reading Immich closely (`docs/decisions.md`, 30 Oct and 1 Nov):

- **`aa0712e`:** a common table expression is no longer taken for a table, and a registry that lists
  every service no longer counts as using them.
- **`b47360b`:** a command is followed from its run method, and a page calls the routes its generated
  API client names.
- **`b1ecca4`:** what a job leads to is followed. Immich's processing pipeline is now in the facts:
  upload, metadata, thumbnails, faces, OCR, smart search and duplicates.

**The plan across
the three repositories is tracked in `../archdoc-platform/PROGRESS.md`** — this file tracks the
engine alone.

- **Three repositories**, always siblings in one folder: this engine (public), `archdoc-platform`
  and `archdoc-website` (private). Each keeps the same records; the map is
  `../archdoc-platform/WORKSPACE.md`.
- **The surface** — one app for every place — is designed and done enough to build from
  (`docs/platform-surface.md` §13, after round 5). The app ships every page (§15). **Revision 7**
  (2 Nov, §16) adds the views that explain: Features, Scenarios, How it's used, the Review, and the
  Map at C4's standard. Its design round, round 7, is drawn; the design after it is **revision 8**
  (17 Nov, §17): nine sections in four groups, C4 kept apart from archdoc's own views, a playhead and
  a highlight reused by every view. Neither revision is built.

**Step 1 is done (21 Oct):** the engine's public API at the module root, the CLI its only client.
The CLI's output on Immich and Supabase at their pinned commits is identical to before but for the
build stamp — every command, every file written. **Step 2 is done (21 Oct):** the app is
`@archdoc/app`, reading through a Source each place gives it, with the build the binary embeds as
its host; every screen renders as before, live and published. Since, for the platform: `Fingerprint`
in the public API, the app's stylesheets exported alone, and CI building the web app. **Next, in
this repository:** step 3, the licence and the first tag — deferred by choice. `main` still holds
the initial commit only; a pull request from `develop` publishes the engine.

**19 Nov: Go is read** (`docs/decisions.md`, 19 Nov). Each program a module builds is a container,
its packages its parts; routes, commands and River jobs come from the code, each with its flow to
the tables and jobs it reaches; `testdata/` is never the system. archdoc documents itself as a CLI with its commands and its local server.

## Where this stands — 9 Oct 2026, to resume from

Everything is on `develop`, pushed, 193 commits ahead of `main`. `main` holds the initial commit
only; no pull request has been opened, by choice. `go test ./internal/... ./cmd/...` passes; the
web app builds (`cd web && npm run build`), and `go build -o archdoc ./cmd/archdoc` embeds it.

**What the product does now**

| | State |
|---|---|
| A system (Immich) | Context, containers, components, data, features, flows, dependencies and cited explanations, all working. The explorer reads as a C4 picture at all three levels — by inspection, not by a measured score |
| Something small | A folder of scripts, a single page, or a small app is documented on one page and told as a story. Since 9 Oct; before that a project with no manifest was refused |
| "What the AI did" | Not built. `archdoc diff` compares two commits and classifies every change; nothing yet turns that into a summary a person reads, and nothing reads a plan file |

**Acceptance criteria:** seven of nine met — AC-1, 2, 4, 5, 6, 7, 8. AC-3 waits for the hand-drawn
Immich reference (the team). AC-9 can be measured now that Supabase is on disk again (9 Oct): moved to the evidence sprint.

**Against the vision** (`docs/vision.md`; the check itself is in `docs/decisions.md`, 9 Oct): on
path for a system; back on path for small projects; not started on the change view per session and
on plan against code. The order agreed: (1) small projects accepted ✓, (2) the small app right ✓,
(3) a change summary a person reads, built on `archdoc diff`, (4) plan against code. **3 is next.**

**Test subjects on this machine** — in `../subjects/`, outside the repository:

| Subject | State |
|---|---|
| `immich` | Pinned `cbf5d83a693d0328282ddb0f5d398c351d92558e`, one commit deep. Generated, labelled, explained: 15 elements, 17 relationships, 179 components, 68 tables, 442 ways in, 165 explanations, version 30. **Its output was moved out on 9 Oct for the demo** — to `../demo-backup-2026-10-09/immich`, with its paid labels and explanations; move `.archdoc/` back to keep them |
| `supabase` | Cloned 9 Oct at `2d5768d3c114b6746c730a91881483f91e99ec6f`, one commit deep. Output moved out with Immich's |
| `spring-petclinic` | Cloned 9 Oct at `500158f732419217507c7656904b8e6aa1bcc0d6` — Spring Boot, Spring MVC pages, JPA |
| `spring-petclinic-microservices` | Cloned 9 Oct at `1d76b00d683e86b62867a6bf59530f8ab301244f` — eight Spring modules, a gateway, Eureka, Compose |
| `eShopOnWeb` | Cloned 9 Oct at `4da8212117e87d808d4bbc7da6286fd2147ce606` — ASP.NET Core MVC, Razor Pages, minimal APIs, Blazor, EF Core in class libraries |
| `small-script`, `small-page`, `small-app` | Written for the purpose on 9 Oct, generated, never labelled or explained |
| Mastodon, the FastAPI template | Not on this machine: deleted, not cloned again |

**Money spent on Immich so far:** $3.29 across eleven runs, logged in its `.archdoc/history.db`
(`archdoc runs ../subjects/immich`), plus $0.02 on a throwaway copy. The first two runs, on Claude
Opus 5 before the prompt and the model were changed, are $2.24 of it. A full `archdoc explain` of
Immich on `claude-sonnet-5-5` is about $0.45 and an `archdoc label` about $0.02 — both now say so and
ask before sending (`--dry-run` shows the requests). **Paid runs are asked for first.**

**To see it**

```
cd archdoc && go build -o archdoc ./cmd/archdoc
./archdoc serve ../subjects/immich          # http://localhost:7474
./archdoc serve ../subjects/small-page      # the small-project story
./archdoc diff ../subjects/immich HEAD      # what changed since a commit
./archdoc status ../subjects/immich         # does the documentation still match the code?
./archdoc show ../subjects/immich "POST /api/assets"   # a route and its flow, cited
./archdoc help                              # every command; 'archdoc help <command>' its flags
```

**Designed and not built:** 34 pieces of the surface spec and the Claude Design files — the §11 controls, a flows index,
deployment, the correction composer, commits and session summaries in the app, ask the map, intent
vs actual — are dashed *planned* placeholders in the local app, listed on its "Not built yet" page
from `web/src/planned.ts`. That file is the list; this paragraph only points at it.

**Where to read what happened:** the tables under "Code as evidence" below list every piece of work
of 8–9 Oct with what it measured and its commit; `docs/decisions.md` has the reason for each, dated;
"Not done" at the end of that section is the full list of what is open.

---

## Acceptance criteria — the definition of done

Four of these need no human judgement and no external subjects. They are the ones to run
constantly, not just at a review.

| | Criterion | Threshold | Self-checking | Status |
|---|---|---|---|---|
| AC-1 | Nodes and edges carry extraction or catalog provenance | ≥ 95% | no | ✓ **100% on Immich with its code read — 1,333 of 1,333 elements and relationships, 9 Oct**, and on every fixture but the one where a rule adds an element (4 of 5, as it should be). Counted on every run now: the first row of the coverage report. The validator already refuses an element nothing vouches for (VAL-05), so what this number can show is the share a rule or a model supplied; `--label` and `--explain` add values and sentences, never elements, and leave it at 100% |
| AC-2 | Container diagram produced with the LLM disabled | renders + validates, both subjects | **yes** | ✓ **met, 11 Sep.** Renders and validates on all three subjects with no model involved. The live on/off comparison held on Supabase across four versions: identical elements, kinds and relationships — only words changed |
| AC-3 | Structural accuracy vs hand-drawn reference | ≥ 0.85 on Immich | no — needs the reference | · **reference due 5–16 Oct (the team)**, scored in the evidence sprint 20–24 Oct. Also the answer key for the Code Wiki / DeepWiki comparison |
| AC-4 | Validator rejects malformed models | 100% of fault-injection suite | **yes** | ✓ **13 of 13 rejected, 8 Sep.** Every fault in the suite is a way the draw.io experiment failed, or a way the model could lie without a reader noticing. Grow the suite as new failure modes appear |
| AC-5 | Rule persistence | 10 rules survive regeneration | **yes** | ✓ **10 of 10, 8 Sep.** Measured by running the whole pipeline from disk twice, not by re-applying a cached model — surviving *regeneration* is the criterion |
| AC-6 | Drift detection | 100% of synthetic drift set | **yes** | ✓ **16 of 16 detected and classified, 9 Oct.** `archdoc diff <path> <commit> [<commit>]` (F-37) reads the repository at each revision; the drift set (F-39, `cmd/archdoc/drift_test.go` over `testdata/drift/base`) changes it one way per case — services, dependencies, protocols, routes, columns, renames, a boundary crossing, and a change that is none — and each must be reported under its class with nothing else beside it |
| AC-7 | Determinism | 5 runs, byte-identical FactSets | **yes** | ✓ **holds end to end** — 5 identical runs on all three subjects, measured on the full generated document rather than the FactSet alone. Covered by tests in four packages |
| AC-8 | Egress | `structure-only` transmits zero file contents | **yes** | ✓ **met, 12 Sep, for `--label`**; measured on the wire: the real SDK against a local fake of the API, the recorder holding exactly the bytes the server received, with no path, line, provenance or key among them. **`--explain` is a second mode, named as one since 9 Oct** — `structure-and-summaries`: it also sends paths and each route's own one-line summary, which is text from a file, by decision (8 Oct). Tested on the wire the same way: the summaries arrive, and no line number, column type, description or key does. Until 9 Oct its runs were logged as `structure-only` and announced as "names only", which was not true |
| AC-9 | Performance | NFR-1 and NFR-2 met on Supabase | no | · scheduled — 5–8 Oct, free to run; re-measured on a code-heavy repo after Build 1 |

> **AC-3 is predicted to miss its threshold.** Immich declares none of its three service
> connections in configuration — all live in TypeScript source. Reporting that as a measured
> limitation of declaration-based extraction is the intended outcome, not a defect to fix.
> See `../archdoc-platform/docs/academic/delivery-schedule.md` §7.

---

## Capabilities

| Group | What it covers | Count | Done | Gate |
|---|---|---|---|---|
| `DSC` | Discovery — which files are the architecture | 4 | ~3 | — |
| `EXT` | Extraction — parsers, provenance, the FactSet | 15 | ~7 | AC-7 |
| `MDL` | Model construction — nodes, edges, boundaries, identity | 17 | ~11 | — |
| `VAL` | Validation | 8 | ~8 | AC-4 |
| `RUL` | Rules — `rules.yaml` | 6 | ~6 | AC-5 |
| `SEM` | Semantic layer — the LLM | 10 | ~5 | — |
| `PRV` | Provenance | 6 | ~3 | AC-1 |
| `MEM` | Memory and diff | 8 | ~7 | AC-6 ✓ — versions compare in the app; `archdoc diff` between two commits; changes classified, renames and boundary crossings among them (9 Oct). MEM-08, the optional prose, is not built |
| `VIE` | Views and rendering | 10 | ~7 | AC-2 |
| `SUR` | Surfaces — CLI and web app | 22 | ~19 | AC-8 — web views redesigned and SUR-16–22 added and done 5 Oct (see below); `diff` built 9 Oct; `init` and `export` formats other than `--site` remain |
| `OUT` | Output and deliverables | 12 | ~11 | — coverage report and the MkDocs site done 2 Oct; OUT-11 published site and OUT-12 coverage as data 5 Oct; OUT-09 from size and mtime (no conformance % yet); OUT-10 approximated by mtime, not by commit |
| `ANS` | Answer surface | 7 | 0 | — *(R1.c, stretch)* |
| | **Total** | **125** | **~84** | |

109 are R1.a; the 7 `ANS` capabilities are R1.c. The counts were last tallied on 5 Oct; only the `MEM` and `SUR` rows have been corrected since, and most of 8–9 Oct's work is in the feature tables below, which are keyed on the inventory's F-numbers, not on this catalog.

### Surface redesign — 5 Oct, pulled forward from Build 3

Decided 4–5 Oct (`docs/decisions.md`, S-1 to S-7, C-1 to C-5); specified in `docs/surface-spec.md`;
designed in Claude Design. Built on `develop`, every screen driven in a browser.

| Feature | What shipped |
|---|---|
| F-25 web app at scale | ✓ explorer drawn with React Flow from the stored scene; find, focus, legend, minimap, zoom; checked at 300 elements, 60 fps. Upstream/downstream reach and path probe remain |
| F-55 clickable relationships | ✓ arrows selectable, with their own passport |
| F-22 publishable site | ✓ `archdoc export --site` — the same app, published mode, citations on the repository host |
| F-24 coverage report | ✓ also as `.archdoc/coverage.json` and a screen |
| S-6, S-7 | ✓ arrangements in `layout.yaml` applied to app and SVG; saved views in `views.yaml`; dragging everywhere, with undo, redo and a lock — saving only from `archdoc serve` (23 Oct); a boundary reshaped by its edge, its boxes laid out again (19 Nov) |
| §5.12 change lens | ✓ comparison screen and overlay on the diagram |
| §5.17 search | ✓ ⌘K over elements, relationships, files, documents, views |
| §11.5 action gate | ✓ Origin + session token on every action |
| §11 run, publish, git, settings controls; correction composer (C-2) | · not started |

### Loose ends closed — 5 Oct

| | |
|---|---|
| F-50 | ✓ a version is a change of architecture; the fingerprint is recomputed, so upgrades mint nothing |
| F-51 | ✓ a same-architecture run refreshes the version's citations, layouts and commit |
| F-52 | ✓ generated files archdoc no longer writes are removed |
| F-53 | ✓ the interpolation dotenv file is reported, and a sample is called one |
| `rules.yaml` | ✓ moved to `.archdoc/`; the root one is still read, with a note |
| Completeness | ✓ "unknown" where archdoc has no record of the stub; a published site judged by size |
| Export in CI | ✓ builds from the committed `model.json` when there is no history |

### Code as evidence — the working plan, from 5 Oct

The vision's build order (`vision.md` §2.2, D-2 to D-8 as recommended there), as vertical slices:
each runs from parser to screen and ends with something visible in the app. Measured on Immich and
the FastAPI template. Worked through in order, without dates, until the 9 Oct demo is called.

| # | Slice | Features | Status |
|---|---|---|---|
| 0 | Setup; parsing inside the binary — gotreesitter vs. typescript-go, measured on Immich | F-01 | ✓ 5 Oct — gotreesitter, five grammar packages |
| 1 | Applications from manifests; Compose as deployment evidence | F-02 | ✓ 5 Oct — Immich: server and ML tied by build line, web, mobile, CLI on their own |
| 2 | Module and import graph → components by convention; identity by what a thing is | F-03, F-10, F-31 | ✓ 5 Oct — Immich: 43 components in 5 containers, 145 uses, no import unresolved; explorer Components level, committed SVGs, coverage of the code |
| 3 | NestJS pack: routes, services, injection; outbound calls; unresolved as a state | F-04, F-08, F-13, F-32 | ✓ 5 Oct — Immich: 301 routes (274 described by the code), server → ML from `config.dto.ts:624`, 11 calls unresolved; Features screen and `features.generated.md` |
| 4 | Data model from table classes and migrations | F-07, F-11 | ✓ 5 Oct — from table classes (TypeORM-style decorators, SQLModel, SQLAlchemy); Immich: 68 tables, 65 foreign keys, in PostgreSQL; explorer Data level, `data-*.svg`, Mermaid erDiagram. SQL migrations read since 8 Oct, where the code declares no table |
| 5 | Flows from an entry point, as sequence diagrams | F-12 | ✓ 5 Oct — 298 of Immich's 301 routes followed to tables and outbound calls; sequence diagram per route on Features; arc42 §6 drawn from the code (eight widest flows, by rule) |
| 6 | SvelteKit and React pages; FastAPI and Python | F-05, F-06 | ✓ 6 Oct — FastAPI routes with full prefixes (settings resolved by name, conditional includes marked) and Python flows; SvelteKit pages by file, TanStack by `createFileRoute`. Template: 23 routes, 8 pages, 18 flows; Immich: 304 routes, 55 pages |
| 7 | Component pages and cited claims, remembered — paid runs, asked first | F-19, F-30, F-36 | ✓ 8 Oct — `components.generated.md`, inspector, `--explain`, VAL-09, `.archdoc/interpretations.json`. Live on Immich: 42 of 43 components explained, 152 cited sentences, $1.52 (after a first run lost $0.72 of answers to one empty reply — fixed) |

**After the plan, 8 Oct** — built the same day the plan closed:

| What | Features |
|---|---|
| Changes and versions see routes, pages and columns; a run that changes nothing records nothing again (a network-less service had been minting a version every run) | F-37 in part |
| Rules for components, tables and routes (`in:`, `id:`, `route:`); excluding a container takes its parts with it | F-33 |
| Shared components said, not drawn — the component picture is readable | F-10 |
| Flows follow plain function calls that lead somewhere; jobs have flows | F-12 |
| Unresolved calls on the canvas, as a count on the box | F-32 |
| A page per component in the app; explanations outlive their facts, marked stale; the memory only grows | F-19, F-30 |
| Dependencies: manifest line, imports, components | F-14 |
| Express, Next.js, React Router; commands and jobs; Prisma and SQLAlchemy; Dart files and imports | F-04–F-07, F-13 |
| **Components are features, not folders**, where file names carry roles; folders as a second view; shared and wiring parts said, not drawn | F-10 |
| **A fuller context**: external systems from configured URLs and from known client libraries, never from links | F-08 |

**The evening of 8 Oct** — cost, then the three known gaps. Every row is on `develop`; the reasons
are in `docs/decisions.md` under the same date.

| What | Measured | Commit |
|---|---|---|
| `--explain` asks `claude-sonnet-5-5` at low effort; `--label` asks it too, at medium, and `--label-model` asks another | Per component $0.0145 on Opus 5 → about $0.005; `--label` on a copy of Immich: one request, 27 operations, $0.018 | `b096a87`, `ec4b283`, `2af9d48` |
| A component of one file with no route, page or table is not asked about | Immich: 25 of 122 skipped | `b096a87` |
| An answer in the agreed shape with no sentence in it is asked again, and named if it stays empty | Seen live: 3 of 83, silently unexplained before | `aaf486c` |
| Full `--explain` on Immich | 97 components explained, every sentence cited; $0.41 + $0.06 of tests + $0.02 for the three empty ones | runs 4–7 |
| `model.json` laid out compactly; an empty provenance is not written | Immich: 3.3 MB → 2.6 MB, same content | `6ae1b73` |
| `archdoc serve` gzips text | `/api/model`: 3.4 MB → 226 KB | `6ae1b73` |
| Flows follow an emitted event into its `@OnEvent` listeners, and a queued job to a lifeline that opens the job's own flow | Immich: 37 flows reach a listener, 68 a queued job | `bb29ba9` |
| Flows follow a Python class's methods where the code states the object's class | Immich: `/predict` reaches `InferenceModel.load` | `bb29ba9` |
| SQL migrations are the schema where the code declares no table, for a container in any language; coverage names the schema files | A Go service with only migrations gets a data view; Immich unchanged, byte for byte | `012c70b` |
| Fixed: a service whose manifest names no known framework failed validation and nothing was written | Any plain Go module | `012c70b` |

**9 Oct** — the acceptance criteria that could be scored without outside subjects:

| What | Measured | Commit |
|---|---|---|
| `archdoc diff` between two commits, or a commit and the working tree; needs git, the only command that does | Immich, one commit against its files: no change, 3 s | `7ddd3c9` |
| Renames and boundary crossings are one change (MEM-05, MEM-06): matched on a directory, relationships, columns or files, only when the match is unique; a container's parts and routes follow it | A renamed container with code: 1 change, not dozens | `7ddd3c9` |
| The drift set | AC-6: 16 of 16 | `7ddd3c9` |
| The Changes screen lists renames and crossings | — | `7ddd3c9` |
| AC-1 counted in the coverage report | Immich 1,333 of 1,333 | `05c0040` |
| `--explain` runs logged and announced as `structure-and-summaries`, with a wire test of what that mode sends | — | `05c0040` |

**9 Oct, later** — the explorer as a C4 picture of Immich, after looking at it level by level:

| What | Measured on Immich | Commit |
|---|---|---|
| Clients call the API they are clients of: an OpenAPI document, tied to a container by its routes, and the packages and generated directories that are clients of it | web, mobile and CLI → server, each cited; 274 of 274 operations matched | `9905416` |
| A person reaches web, mobile and command-line applications | 3 new arrows; context unchanged | `9905416` |
| A package that running code depends on is a library | `@immich/plugin-sdk` no longer a container: 15 elements, 17 relationships | `9905416` |
| A container with more than 24 components opens on its 16 main ones; all of them and by-folder one click away | server: 16 of 75; mobile, with 18, shows all | `187b7d1`, then `f988124` |
| Labels remembered in `.archdoc/labels.json` and applied on every run | `--label` on the clone: 26 operations, $0.018; a plain run after it keeps all 15 descriptions and records no version | `980e42f` |
| Element order made total (it depended on what else was in the model) | 9 explanations no longer stale for no reason | `980e42f` |
| Small diagrams keep technology and description when fitted; description text sized as the engine sizes boxes | container view readable at 82% | `980e42f` |
| The system box has a description; component boxes show the first sentence of their explanation; a rank too wide is folded; labels and notes wrap as the engine sizes them | Immich: context, containers and the server's 16 main components all read with descriptions at fit zoom; `--label` again, $0.018 | `54e6b6d` |
| A front end's components are features found across its layers, where no suffix convention applies; the marker on a wrapped arrow label sits with its text | web: 15 folders → 41 components, 26 of them features; mobile 18 → 54; server unchanged | `2e40636` |
| A main view draws each component's two strongest uses; `--explain` for the new web and mobile components | mobile: 32 arrows where there were none, of 155 uses; 87 components asked, $0.44, 165 explained in all | `5e1e6e3` |

**9 Oct, against the vision** — checked on three small projects written for it (`docs/decisions.md`): a script and a page were refused, a six-file app was thin and partly wrong.

| What | Measured | Commit |
|---|---|---|
| A project with no manifest is read from its files: scripts, or a page and its scripts | A one-file Python script and a one-page site: both documented | `a0c3bda` |
| A tiny project gets one page, no chapters, nothing to fill in (D-13) | 21 files written → 8; the page says what it is, does, reaches and is made of | `a0c3bda` |
| Hosted backends in the catalog; a named URL that is called; Next's page rule only for Next; the root application named | The small app: Supabase drawn, 2 pages for 2 (was 4), the script's API drawn (was "computed at run time") | `a0c3bda` |
| A small project told as a story, on its page and in the app's Overview; the app without a containers level for it; a page's inline scripts read | `subjects/small-script`, `small-page`, `small-app`: each a cited story of four to six sentences | `493ef72` |

**9 Oct, data flow** — F-16, brought back at the team's request after looking at Archify's data-flow diagrams (`docs/decisions.md`). Option (a) of two: the whole system at container level; (b), one table's lineage, is next on the same machinery.

| What | Measured | Commit |
|---|---|---|
| Every query in each container's code gathered into `Model.Access` — component, table, operation, count, cited — not only what a flow reaches | Immich: 260 accesses, 250 to a declared table, all in the server | `a65d5fd` |
| A data-flow view: the containers in five stages — People, Clients, Services, Stores, Outside — set by a rule from kind and callers; drawn left to right, a column per stage, in the SVG, Mermaid, the documents and the explorer's Data flow tab | Immich: 15 boxes, 17 arrows; byte-identical across runs | `a65d5fd` |
| The arrow into the store a container's tables live in names what its code writes and reads there, citing a query of each table | Immich: "writes asset, user, asset_face and 49 more tables" | `a65d5fd` |
| Fixed: a layout's unseen arrows — the ones that fold a wide row, and now the ones that keep stages in order — were drawn as stray arrows. Layout version 12 | — | `a65d5fd` |

**9 Oct, the CLI** — reworked at the team's request after trying every command (`docs/decisions.md`).

| What | Measured | Commit |
|---|---|---|
| One table of commands: usage grouped by what a command may do (write, read, ask Claude); `help <command>` and `<command> --help` for each; exit codes 0 done, 1 failed, 2 used wrongly; the nearest command or flag suggested | `generate --help` printed an error before | `b1b5125` |
| A command that writes needs its path; one that reads writes nothing — not even the history database, which opening the store used to create | A bare `archdoc generate` documented archdoc itself on 9 Oct (cleaned up) | `b1b5125` |
| `label` and `explain` are commands of their own, so `generate` never costs money. Each says what it sends and what it should cost, asks at a terminal, refuses with no one to ask unless `--yes`, and `--dry-run` prints the requests — built by the same code as the real ones, tested equal | Immich: label estimated $0.02 (its last run cost $0.018); the old flags point to the new commands | `b1b5125` |
| `status`: the committed model against the code read again, by structure; stale explanations, gaps, what `explain` would ask and cost, what the network has cost | Immich: as documented, 165 of 179 explained, 10 gaps, $3.29 in 11 runs; 1.4 s | `b1b5125` |
| `show <path> <thing>`: an element, a route with its flow as numbered cited steps, a table with who queries it, a file with its component; ambiguity listed, `--json` | `POST /api/assets`: 40 steps | `b1b5125` |
| `scan` previews what generate would find (it still spoke of Compose only); `init` creates a commented `rules.yaml`; `diff` says changes as the app does ("cache renamed to store"), `--detail` for the classes; `runs` totals; `serve --open`; `--json` on every command that reads; `--gaps`, `--considered`, `--facts` for the old overlapping "explain" flags | — | `b1b5125` |

**9 Oct, the overview and Java and C#** — the reasons are in `docs/decisions.md`, 9 Oct.

| What | Measured | Commit |
|---|---|---|
| A URL in a list of records is data; code served as it is (`public/`, `static/`, `*.min.js`) is not read; reserved example domains are placeholders | Supabase: 389 external systems → 28 | `f829927` |
| Examples are not containers; a front-end package another depends on is a library | Supabase: 59 containers → 17 | `f829927` |
| The context and container views draw the 12 external systems the most containers reach, the rest counted and in the tables; `context:all`, `container:all` in the app | Supabase: 12 drawn of 28; Immich unchanged | `f829927` |
| A stored layout is reused only if it places every element of the view; layout version 13 | Arrows to boxes that were not there, seen once on Supabase | `f829927` |
| Java: `pom.xml` and `build.gradle(.kts)` modules; Spring routes, MVC pages, JPA tables, Spring Data queries, starters, `application.yml`/`.properties` hosts; a module tied to the service running its image | petclinic: 6 routes, 11 pages, 6 tables, 9 flows. Microservices: 8 modules tied to their services, gateway→customers/visits and genai→vets from the code, genai→OpenAI from its pom | `f829927` |
| C#: `.csproj` projects by SDK; types resolved by name; ASP.NET controllers, minimal APIs, Razor Pages; EF Core tables from referenced libraries; `appsettings*.json` hosts and connection strings | eShopOnWeb: 3 containers, 19 routes, 25 pages, 14 tables with their keys, both services → `sqlserver` (Azure SQL Edge) | `f829927` |

**Not done** — known, and left:

| What | Why it is open |
|---|---|
| Stale explanations on small components | Eleven of Immich's one-file components still show an earlier model's answer, marked stale, with advice to run `--explain` — which no longer asks about them. Hide them, or stop marking them: undecided |
| AC-3 and AC-9 | AC-3 waits for the hand-drawn Immich reference (the team). AC-9 waits for its slot in the evidence sprint; Supabase is on disk again. A first informal timing: `generate` on Supabase, code read, 10.3 s |
| `archdoc diff` on real history | The Immich clone holds one commit, so two real commits of a real repository have not been compared; the two-commit test uses the fixture |
| Earlier `--explain` runs keep their old label | Runs 1–7 in Immich's log still read `structure-only`; the log is a record and was not rewritten |
| A person choosing a container's main components | The main view picks by count of routes, pages, commands and jobs handled. A rule in `rules.yaml` naming them would be better and is not built |
| "What the AI did" | The vision's change view: a summary of a commit or a session a person reads (F-38), and plan against code (F-40, F-41). `archdoc diff` is the base; nothing is built on it |
| A story for a system | A small project opens on a cited story; Immich still opens on counts. The vision's guided story for a large system — where to start, what matters — is not built |
| A project an AI actually built | The three small subjects were written to test with. Nothing vibe-coded has been through archdoc |
| The batch API for `--explain` | Half price, results later; needs the run reworked. Left out on purpose at $0.005 a component |
| Queues in Python | Celery, RQ: not followed. Only decorator-marked TypeScript jobs and events are |
| Migrations in a tool's own DSL | Alembic, Knex, Rails' `schema.rb`: not read. Only SQL is |
| Coverage lists only the migration files that create a table | One that only alters is read and applied, and not named |
| Readers verified on fixtures only | Express, Next.js, React Router, Prisma, SQLAlchemy, Typer and Click; SQL migrations; Python class methods beyond Immich's ML service. No real repository has been through them |
| No side-by-side of `--label` on Sonnet 5.5 against Opus 5.5 | Sonnet's output read correctly; the comparison was never made |
| The other test subjects | Mastodon and the FastAPI template were deleted and not cloned again |
| Go, what is not read | Calls through a value whose type the code does not state (a map's, a function passed in); periodic jobs scheduled through a helper of the program's own; routes mounted from another function (chi's `Mount`, a ServeMux under `StripPrefix`); queues other than River; tables from GORM or ent models (SQL migrations only). A schema several programs share is drawn once, in their database (`docs/decisions.md`, 19 Nov) |
| Java and C#, what is not read | Kotlin; JPA column names under Spring's snake_case naming (the field's name is shown); EF Core fluent configuration (`ToTable`, keys); a call that leaves for another container as a flow step; Razor markup; Maven and NuGet dependencies matched to imports (they list with no import count); Spring Cloud Gateway routes held in a config server's repository |
| **The Flows screen — planned, next to build** | The design's Flow screen (spec §5.6): every flow, main ones first by a stated rule; a page per flow with step-through and a step list; lanes by kind, styled arrows, bands, Simple / Every step; then the flow on the canvas. The plan, and what is not drawn on purpose, is in `docs/decisions.md`, 9 Oct, "The Flows screen". Not started |
| Data flow, beyond the store | Only the arrow into a relational store says what moves. A client's arrow to the server, a queue's jobs, a call to the ML service still carry the container view's verb. Sensitivity (PII) labels, the main path emphasised, and one table's lineage (option b) are not built. Not what was asked for (see the Flows screen); whether the view stays is open |
| A component's tables on its page | `Model.Access` now holds them, from all the code; the page does not show them yet (`planned.ts`, data-touched) |
| `develop` → `main` | `main` holds the initial commit only; no pull request yet, by choice |
| The published site, and a demo walk-through | Deferred to demo preparation, by choice |
| Which of Archify's diagrams archdoc should also draw | Raised 8 Oct, not settled |

### Facts for the overview — from 26 Nov

The overview is a view to come: one compact picture of where things run, what talks to what and over
which protocol and port, laid out in zones. Drawn by hand first, it showed what the engine does not
read; each gap is fixed here first, because the C4 views share it.

| # | Fact | Status |
|---|---|---|
| F-58 | The port a relationship reaches its target on, from the address that proves it: `postgres :5432` on every diagram, Structurizr and PlantUML; carried through merges and bridges; a moved port is a protocol change, a port first read is none; not in the fingerprint | ✓ |
| F-59 | What a service built from a Dockerfile runs: the last stage's ENTRYPOINT or CMD, either form, a shell no answer; a program catalog says what it is (tinyproxy is a proxy), cited at that line — unless the service is built from an application's code, which wins. SeaweedFS, tinyproxy, Squid, Mailpit and MailHog in the catalog; a tag's leading v is part of no version (`v1.29.0` is 1.29.0). | ✓ |
| F-60 | Outside services named by a Go client library, by module path at any major version (Anthropic, OpenAI, Gemini, Stripe, Sentry, Twilio, SendGrid, Resend, Slack, Firebase, Cloud Storage, OpenTelemetry — object storage and sign-in libraries left out, as they talk to the repository's own store as often as a stranger); and by the key a Compose service is given, by name, never its value (`ANTHROPIC_API_KEY` → Anthropic API, and OpenAI, Gemini, DeepSeek, xAI, Mistral, Groq, Stripe, SendGrid, Resend, Postmark, Mailgun, Twilio, Slack, Algolia). One node per service whichever named it. The engine's own CLI reaches the Anthropic API by its import | ✓ |
| F-61 | Calls that leave through a proxy: a service given `HTTPS_PROXY` (or `ALL_PROXY`, `HTTP_PROXY`, either case) naming a service the repository runs sends what it — or any of its parts — calls outside through it, which the relationship records (`via`); `NO_PROXY`'s hosts by name, suffix or `*`, and what the repository runs, go past it. The arrow to the proxy says so. The C4 views keep the caller's arrow; the deployment view draws the proxy and the route through it. | ✓ |
| F-62 | Where an application runs in development: a `devcontainer.json` (JSON with comments) attached to a Compose service gives every program run inside it that service's environment, the files merged in order. An application no Compose service runs reaches an address there when its code names the variable — in Go a literal handed to a call or kept as a constant; in TypeScript and JavaScript `process.env.X`, `import.meta.env.X`, `process.env['X']` or such a literal; in Python `os.environ['X']`, `os.getenv('X')` or such a literal — and the arrow cites both lines. Addresses written host:port in an `…_ADDR`, `…_ADDRESS` or `…_SMTP` variable are read (`MAIL_SMTP=mailpit:1025` is smtp :1025), and where a program is told to listen (`API_ADDR=:8080`). | ✓ |
| F-63 | A web app's development server, from its Vite configuration (a configuration file, read on its own for its server and nothing else): each path it forwards to a literal target reaches a service the repository runs, by name, or — on this machine — the application told to listen on that port in development (F-62), when exactly one is; the arrow cites the forward, the listen address and the code that reads it. The port the server listens on is kept as a fact, not put on the person's arrow: a shipped app is served elsewhere (the engine's by `archdoc serve`). Not read yet: webpack's and Next.js's equivalents | ✓ |

### The overview — from 26 Nov

| Step | What | Status |
|---|---|---|
| 1 | The engine draws it: `docs/architecture/overview.svg`. Zones are where things run — the Compose project, a network with no way out inside it (a proxy on it and another drawn across its border), this machine for what nothing else places; an application run in the Dev Container is on its service's networks, and a web app whose dev server forwards to this machine runs beside what it reaches. Placed by archdoc, callers left of what they call; Graphviz routes the arrows at right angles. Outside services one box per provider, one per family of several (Git, AI models, Email). Boxes: logos (Simple Icons, embedded), name, technology, host and port; arrows: a chip with the protocol and port; a call through a proxy drawn through it. Tools kept under docs/, examples/, tests/ and parts with no arrow left out | ✓ |
| 2 | In the app: **Overview**, first under How it's built (platform-surface §17.3) — not C4, so apart from Architecture. The app draws the engine's layout from `/api/overview` (with the logos it uses), on the paper-white canvas, with its title, key and one sentence; Fit and 100%; Download as SVG and PNG; a box that is a part opens One part. Exported with the published site, so the hosted place has it too | ✓ |
| 2b | The app's overview chooses and finds: selecting a box lights it and its arrows, dims the rest and says what it reaches and what reaches it, each with its chip — with Open in Architecture for a part, and Copy link where an address can be shared; Find a part dims what does not match; both in the address (`?part=`, `?q=`). Checked in a real browser on Immich (`web/app/test/browser.mjs`, section 16) | ✓ |
| 3b | What calls in from outside: an edge rule names any part by its id (`ext:…`, `app:…`) and may say how it travels (`technology: https`), so a person can state a customer's CI publishing into an API. An outside service a person renamed keeps its own box; one that only calls in is drawn | ✓ |
| 3c | A system's overview: a folder of repositories served as one system draws them in one picture at `/api/system/overview` — each repository its own zones, named after it, side by side; the outside services shared, a provider one reaches alone joining its family's box another draws; on the System map, below the links | ✓ |
| 3 | What only a person can say: `set: { tag: temporary }` in `rules.yaml` — a part marked optional or temporary, shown as a tag on its box, cited at its rule; never the model's to set. A service a rule makes external stands in the outside column under its new name, at its own host and port. Also: the outside column keeps the twelve the most arrows reach and says how many more; an object store's HTTP is its S3 API on the chip; the index links the overview first | ✓ |

### Superseded — do not implement as written

Two catalog entries are contradicted by later decisions. Recorded here so they are not
mistaken for pending work.

| ID | Catalog text | Superseded by |
|---|---|---|
| `EXT-05` | Parse Kubernetes manifests — Deployments, Services, Ingresses… | Orchestrator manifests are **out of R1 scope**. `docs/product-definition.md` §13, Settled |
| `VIE-03` | Compute layout (`dagre` / `elkjs`) | Layout is `goccy/go-graphviz`, computed in the engine and persisted. `docs/stack-decision.md` §3 |

---

## Sprint gates

From `../archdoc-platform/docs/academic/delivery-schedule.md` §4. A sprint is done when its gate passes, not when its
items are ticked.

| | Ends | Gate | Status |
|---|---|---|---|
| Week 0 | 28 Aug | O-8 answered; `go test ./...` green in CI | ✓ **met, verified.** O-8 and O-7 closed on evidence. CI green on `a96fc1d` — both jobs, including the import check that enforces the network boundary |
| Sprint 1 | 11 Sep | `archdoc generate` produces a container **and** a context diagram for all three subjects, every element traceable to a file and line | ✓ **met, 6 Sep.** All three generated; AC-7 verified on each. (The gate here previously read *AC-7, AC-4, AC-5* — those are sprint 2's, per `../archdoc-platform/docs/academic/delivery-schedule.md` §4.3) |
| Sprint 2 | 25 Sep | AC-2, AC-4, AC-5 — **the thesis, demonstrated** (per O-9; this line read AC-2, AC-6, AC-8 until 12 Sep) | ✓ **all three met by 12 Sep**, as is AC-8. Every coding row done, web app included. Left: report draft, self-check (18 Sep), review prep (24 Sep) |
| Sprint 3 | 9 Oct | All nine evaluated and written up | ⊘ **superseded 2 Oct** — 9 Oct became a progress review; this gate moves to the extension phase below |
| **Extension** | **11 Dec** | Code as evidence: component, data and flow views on all subjects, every element cited and what cannot be resolved shown; all nine criteria scored and written up | · plan in `../archdoc-platform/docs/academic/delivery-schedule.md` §7; work chosen in `docs/feature-inventory.md` |

---

## Open questions

| | Question | Blocks | Status |
|---|---|---|---|
| O-7 | Test subject #3 | — | ✓ **closed 26 Aug — Mastodon**, pinned `47ac677`. Chosen to cover `MDL-09`/`MDL-11`/`MDL-16`/`EXT-09`, which the other two leave untested |
| O-8 | Does `file:line` provenance survive the Compose merge? | — | ✓ **closed 26 Aug — no.** Extraction is two passes; a `Fact` carries one position. See `docs/decisions.md` |
| O-6 | R1.b sequencing — analysis before clustering? | R1.b only | deferred by design, decide with a working spine |
| O-10 | Does R1.a resolve service-to-gateway calls by matching route paths? | fuller `MDL-03` | **open for gateways; closed 9 Oct for generated API clients** (an OpenAPI document matched to a container's routes). Routes are read, but a caller's URL names one endpoint and the bridge cannot tell which. Only actors bridge today, so a service calling a gateway loses that edge. Matching `lds` route prefixes against caller URLs would close it — decide before code freeze |
| O-11 | Where does archdoc go beyond configuration? | The roadmap after R1.a | **direction closed 2 Oct, features provisional.** Positioning: the local, verifiable alternative (`vision.md` §2.2) — amended 21 Oct to "verifiable, wherever it runs". Audience: technical readers losing control. Evidence before building. Features scored in `docs/feature-inventory.md`, confirmed 13–17 Oct. Original note: Proposal in `docs/vision.md`: code as evidence, one model with many lenses, reference docs plus explanations. Seventeen decisions (D-1–D-17) to take or amend; the first step is a cheap comprehension pilot (D-14). Schedule unchanged until agreed |
| O-9 | Which acceptance criteria gate sprint 2? | Sprint 2 gate | ✓ **closed 6 Sep — §4.3 wins: AC-2, AC-4, AC-5.** The disagreement was a symptom, not a judgement call: the calendar had no rows for the validator or for rules, so nothing in it could have passed AC-4 or AC-5, and the gate had been quietly reconciled to the rows. Six missing rows added instead |

---

## Manual work — does not compress

Verification-bound items that AI assistance does not accelerate.

| | Needed for | Status |
|---|---|---|
| Hand-drawn Immich reference architecture | AC-3 — it is the answer key | · not on the calendar, by decision. Owned by one teammate, no date |
