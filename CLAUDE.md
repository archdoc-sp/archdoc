# archdoc

**The engine of archdoc, and the app every place shares.** Reads an existing codebase and produces
the architecture documentation it should have had — accurate, traceable to the code, and
regenerable as the system changes. Go engine, TypeScript web app, one static binary — and a public
library, package `archdoc`, which the CLI and the hosted platform both run. archdoc runs locally,
in CI and hosted ("verifiable, wherever it runs" — `docs/vision.md` §2.2); this repository is the
part that runs everywhere, and the only public one.

**Phase:** the freeze of 19 Oct lifted on 22 Oct; this repository's licence and first tag (step 3)
are still open. The shared app's redesign (`docs/platform-surface.md` §4) is built but for what waits
on accounts. Its revision 7 (§16) was drawn in round 7, and the design after it is revision 8 (§17)
— designed, not built. Next: the first slice of `../archdoc-platform/docs/platform-plan.md` §9.6. One of three
repositories, always siblings in one folder: this engine (public), `../archdoc-platform` and `../archdoc-website` (private). **The
platform repository is the source** — the plan, the direction, and the map of all three
(`../archdoc-platform/WORKSPACE.md`). What the engine does today: `PROGRESS.md`, "Where this stands".
**Target:** code freeze 4 Dec 2026, delivered 11 Dec 2026.

---

## New to this repository?

Read in this order. It is about forty minutes and it replaces asking anyone.

1. **`docs/product-definition.md` §0–§3** — the problem, the two governing principles, and
   what R1 actually covers. Everything else assumes this.
2. **`docs/survey-test-subjects.md` §3** — the synthesis. Why extraction is harder than it
   looks, and what two real repositories proved.
3. **`docs/stack-decision.md` §1–§2** — what it is built with, in plain words.
4. **`docs/how-it-works.md`** — the pipeline on one screen. Two minutes.
5. **`PROGRESS.md`** — where the work stands.
6. **`docs/decisions.md`** — skim it before proposing anything that feels obvious. Most
   obvious things were already considered and have a recorded reason.

Then read the rest of this file. Do **not** read the documents end to end — see the load
table below.

**Working on the test subjects?** Clone them yourself, pinned to the revisions in
`docs/survey-test-subjects.md` §Method — every claim in that survey is anchored to those
SHAs. Keep them outside this repository; they are other people's code, not fixtures.

---

## Read this before anything else

**Document precedence.** Where `docs/stack-decision.md` and `docs/product-definition.md`
disagree, **the definition wins**. The definition is what the product *is*; the stack
decision is what it is built with. `docs/survey-test-subjects.md` is evidence, never
instruction.

**This repository is public — nothing confidential is written here.** Business, pricing, the
platform's infrastructure, security and plan go to `../archdoc-platform` (its `WORKSPACE.md` §2),
even when the session is in this repository: a public commit cannot be taken back.

**Token discipline.** `docs/` totals ~8,600 lines. Never load a document whole. Load the named
section for the task at hand and nothing else.

| Load this | When |
|---|---|
| `docs/product-definition.md` §4 | Implementing a capability — find its ID first |
| `docs/product-definition.md` §10, §11 | Touching core types or the pipeline |
| `docs/product-definition.md` §8 | Anything that writes files to disk |
| `docs/product-definition.md` §12 | Working on an acceptance criterion |
| `docs/stack-decision.md` §2.3 | Using one of the five libraries |
| `docs/stack-decision.md` §3 | Questions about layout, packages, or the build |
| `docs/survey-test-subjects.md` §1–2 | Writing or fixing a parser — real dialects, real failures |
| `docs/how-it-works.md` | Orienting — the pipeline on one screen, and which stage lives in which package |
| `../archdoc-platform/docs/platform-plan.md` | Planning or scoping — what comes next. The old delivery schedule (`../archdoc-platform/docs/academic/`) no longer drives it |
| `docs/surface-spec.md` | Working on the web app or the published site — screens, design system, modes, what the app may do. Design: Claude Design project (memory). The whole app's information architecture and screens: `docs/platform-surface.md` — §4 (supersedes surface-spec §4.1), and §17, revision 8, the latest: where it disagrees with an earlier section, it wins |
| `docs/vision.md` | Discussing scope beyond configuration — code as evidence, lenses, explanations. **A proposal:** until a decision there is recorded in `decisions.md`, the definition wins |
| `PROGRESS.md` | Starting work — what is done, what gate is next |
| `docs/testing.md` | Running or writing tests — the commands, the gates, the test data |
| `.claude/NOTES.md` | Starting or ending a session — the inbox of unplanned items |
| `../archdoc-platform/docs/academic/origin/` | Asking *why* the project is shaped this way, or "did we consider X?" — the ideation record, including discarded alternatives |
| `docs/decisions.md` | Before revisiting anything that looks already-settled |
| `../archdoc-platform/docs/academic/brief.md` | Working on the report, the presentation, or branding — **that workstream's entry point, not this file** |

---

## Hard rules

Invariants that are **not** derivable from the code. Violating any of these breaks a stated
acceptance criterion.

1. **Sort map keys before iterating** whenever the result reaches output. Go randomises map
   iteration; unsorted output silently breaks AC-7 (five runs, byte-identical). This is the
   single most likely defect in generated Go here.
2. **Never write to human-owned files. Never read them either, but for the three reads below.** The write set is closed and
   named in `generate.go` (package archdoc): `docs/architecture/*.generated.md`, the `.mmd`, `.svg`
   and (with `--site`) `mkdocs.yml` beside them, and `.archdoc/`. Each is overwritten wholesale. Human sections are *linked*, not
   parsed — `OUT-02` / `OUT-03`. A documentation generator that eats someone's writing gets
   uninstalled once. Three things of people's writing archdoc reads: the plan files a person names
   for "Did it build what I asked?" (`.archdoc/plans.json`, D-9) — because they named them;
   the team's seven arc42 chapters, only when someone downloads the PDF of the whole documentation
   (`/api/yours`, decisions 24 Nov) — never through a link, never into a record or a published site;
   and the evidence an explanation reads — the README, documents outside `docs/architecture`, tests'
   names — as short cited excerpts (`internal/extract/evidence.go`, decisions 25 Nov), never written.
   Remove archdoc's files (Projects) moves the write set to the Trash, and a person's files only when
   they tick them (decisions 27 Nov).
3. **Only `internal/semantic` may make outbound network calls.** This is what makes AC-8
   provable by an import test rather than a manual audit. No other package imports an HTTP
   client for egress.
4. **The LLM never produces facts.** It supplies labels, descriptions and groupings on top of
   facts extraction already established, and returns a structured operation diff — never a
   whole model (`SEM-10`).
5. **The validator never writes a partial model.** On retry-budget exhaustion, fail loudly
   with the offending operations (`VAL-08`).
6. **`testdata/` fixtures stand in for *other people's* repositories.** archdoc reads repos
   it does not own and writes `.archdoc/` and `docs/architecture/` into them. Nothing in this
   repo is the tool's own output.
7. **Compose parsing is in-process, never shelled out.** `docker compose config` is a
   development-time test oracle only — archdoc must run with no container runtime present.

---

## Package map

Packages follow architectural seams, not the capability catalog's chapters. See
`docs/stack-decision.md` §3.

| Package | Seam |
|---|---|
| `internal/core` | Core types, and the view projections over them. Named `internal/archdoc` until 21 Oct; the public root package is `archdoc` |
| `internal/extract` | Discovery, and every file archdoc reads |
| `internal/code` | Source code: parsing (tree-sitter, seven grammars; Go with `go/parser`) and imports, called by extract; SQL migrations, Prisma schemas and Java/.NET settings files, read by line |
| `internal/model` | Facts → graph |
| `internal/validate` | The gate — every change to the model passes through it |
| `internal/rules` | `rules.yaml` — corrections that survive regeneration |
| `internal/store` | Version history — SQLite, cgo-free. A local cache; git is the archive. Also the one place git is run: a repository at another commit, for `archdoc diff`; commits since a pin, for a system's drift |
| `internal/system` | Several repositories read together: the links their manifests prove, cited at both ends (platform-surface §4.6) |
| `internal/recent` | This machine's list of documented places, for Projects — a file in the user's configuration folder |
| `internal/semantic` | The network boundary: Enhance with AI's labels, explanations and the system's interpretation (`interpret*.go`), Ask, the plan check, and what each remembers |
| `internal/render` | Layout, SVG, Mermaid; the list of views; the documents, sized to the project |
| `internal/arrange` | `layout.yaml`, `views.yaml` — presentation a person saves, applied over the layout |
| `internal/trash` | This computer's Trash — macOS and Linux — where Remove archdoc's files moves what it takes; never a deletion |
| `internal/serve` | Local HTTP, the action gate, the published-site export, embedded web assets; Projects' actions — the folder picker lists only from the home folder down |
| `archdoc` (the module root) | **The public API** — `Generate`, `Diff`/`Compare`, `Status`, `BuildSite`, `MakeRecord`/`ReadRecord`/`BuildSiteFromRecord` (a site built where the repository is not), `Interpret` (the system explained), `Read`, `Find`, `OpenHistory`, `Fingerprint`, `Init`, `Remember`/`Opened` (the Projects list), `Removable`/`Remove` (a repository's archdoc files, to the Trash); the pipeline's one door. Types are aliases of `internal/core`. Prints nothing itself: output goes to the caller's `Log` writer; paid runs ask the caller's `Consent` |
| `server` | Serves the app for one repository, a folder of them as a system, or Projects as this machine's one archdoc (found, and restarted, through `running.json`) — public, and apart from the root so the API never imports `net/http` |
| `cmd/archdoc` | CLI — flags and printing over package `archdoc`. Imports nothing from `internal/` (CI: Public API) |

`output` lives as files inside the packages that use it until coupling earns it a package.

**Build:** contributors need Node; users do not. `web/host/dist` is built before the binary and
embedded. The app is `web/app` (`@archdoc/app`), reading through a Source each place gives it — `web/README.md`. A `dev` build tag proxies to the frontend dev server instead.

**Module path:** `github.com/cruzambrociogl/archdoc`.

**Branch discipline — convention, not enforced.** There is no ruleset on `main`; nothing on
GitHub will stop a mistaken push. Honour it anyway:

- All work happens on `develop`. **Never commit or push to `main` directly.**
- `main` advances only by pull request from `develop` — which also leaves a titled, dated
  record of what landed, useful evidence of process for a graded project.
- **Never force-push either branch.** Rewriting published history is only acceptable on a
  branch that has not left this machine.

---

## Vocabulary

Plain phrases mapped to exact destinations. **Always announce the file before writing to it,
in the form `-> path — [what]`. Never save silently.**

| Say | Means |
|---|---|
| "add a note" / "take a note" / "remember this" / **"add a TODO"** / "we'll do this later" / "don't forget" | `.claude/NOTES.md` — the inbox. One line, no filing effort |
| "log this decision" | `docs/decisions.md`, dated entry, 3–6 lines — the engine's own; the product's, or one touching another repository, goes to `../archdoc-platform/docs/decisions.md` |
| "this is confidential" | `../archdoc-platform` — never this repository |
| "mark this done" / "X is done" | `PROGRESS.md` — capability ID or AC gate |
| "update the context" | this file — and remove something stale in the same edit |
| "update the docs" | the relevant `docs/` file |
| "that's a gotcha" | Hard rules above, if it is an invariant; otherwise `docs/` |
| "checkpoint" | `/checkpoint` — sweep the session, route everything, prune |

**There is no `TODO.md` in this repository, and none should be created.** "TODO" means
`.claude/NOTES.md`. Planned work already has a tracker — `PROGRESS.md`, keyed on capability IDs and
acceptance gates — and a third list would immediately drift from both.

The only distinction worth holding: **`.claude/NOTES.md` is for things that were not planned.** If it
already has a capability ID or is an acceptance gate, it belongs in `PROGRESS.md`.

---

## Maintenance

`/checkpoint` is the only mechanism that keeps this file honest. It both **routes** new
material and **prunes** what has gone stale — this file grows only when something is also
removed. An auto-loaded file that only accretes is the failure mode the token discipline
exists to prevent.

When a decision is reversed, edit the original entry in `docs/decisions.md` to point at
the reversal. Do not silently delete it — the reasoning is the record.
