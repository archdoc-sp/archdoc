<picture>
  <source media="(prefers-color-scheme: dark)" srcset="web/brand/lockup-dark.svg">
  <img alt="archdoc" src="web/brand/lockup-light.svg" height="64">
</picture>

# ArchDoc

**Generates architecture documentation from a repository's own configuration and code — every
fact traceable to the file and line that proves it.**

---

## The problem

AI now writes most of the code while a person directs it. That works, and it is fast — but the
understanding that normally forms while typing never forms. Reviewing confirms the result
works; it does not build a mental model. Weeks later the person who directed every decision is
as lost as a stranger would be, with nobody to ask, because nobody ever knew.

Documentation debt assumes someone knew and failed to write it down. **This is knowledge that
never existed.**

## The approach

Point it at a repository. It reads the configuration — Compose files, `.env`, gateway configs —
and the code of each application it finds, with a real parser: files and imports, routes, table
classes, what calls what. From those it builds a validated model, and renders C4 diagrams, arc42
documentation and a web app where **every element links back to the line that proves it
exists**. Run it again after new commits and it reports what changed architecturally.

Two rules govern the design:

1. **The diagram is never the source of truth — a validated model is.**
2. **The LLM is never responsible for facts.** It supplies labels and prose on top of facts
   extraction already established. Remove it entirely and the tool still produces a complete,
   correct, traceable diagram — just with duller labels.

## Status

**R1.a is built, the surface was redesigned on 4–5 October 2026, and since 5 October archdoc reads
code as well as configuration** — TypeScript, JavaScript, Svelte, Python, Java and C#, and Dart
for its files and imports — with NestJS, Express, FastAPI, SvelteKit, Next.js, React Router,
TanStack Router, Spring and ASP.NET Core understood by their conventions, and tables read from
TypeORM-style classes, SQLModel, SQLAlchemy, Prisma schemas, JPA entities and EF Core contexts.
Since 9 October a Java module is found by its `pom.xml` or `build.gradle`, a .NET project by its
`.csproj`, and both are read with their `application.yml` or `appsettings.json`. Since 19 November it
reads Go, with Go's own parser: each program a module builds is a container, its packages are its
parts, and its routes (net/http, chi, gin, echo, fiber, gorilla/mux), commands (cobra, urfave/cli, its
own table) and River jobs are read from the code, each with its flow through the program's calls to
the tables and jobs it reaches. What it does not read yet it says so, in the coverage report. Where the work stands is in [`PROGRESS.md`](PROGRESS.md);
the reasoning is in [`docs/vision.md`](docs/vision.md). Delivery is 11 December 2026.

What it does now:

| | |
|---|---|
| `archdoc .` — or `archdoc <path>` | Documents that folder and opens it in the browser, free and offline: a repository — from anywhere inside it — or each one in a folder of them, read together as one system. Writes only `.archdoc/`; the first time, it creates `.archdoc/rules.yaml` for corrections and says once what `.archdoc/` is. It runs in that terminal, like Expo: a panel with the address, `o` opens the browser, `q` or Ctrl-C quits. A second terminal joins the archdoc already running |
| `archdoc` | Opens **Projects**: every project this machine has documented, and what changed in each since you last opened it. *+ Add a project* chooses a folder with archdoc's own picker; each card has Update, Show in folder, Share with your team and Remove from the list |
| `archdoc restart` | Runs this machine's archdoc from the terminal you are in — after setting an API key, say. It asks first if something is running in the app |
| The app | The diagrams drawn interactively from context down to components and data, features and their flows, every value's citation, what changed between versions, the documents, what archdoc could not see. Its status menu updates the documentation — free. **Enhance with AI**, the one button for AI, last in the top bar, writes descriptions, what each part does, and the whole system explained (its features, key scenarios and a review), each saying what it would send and cost first — online with Claude, or with a model on this machine |
| `archdoc mcp` | The same answers for a coding agent, over MCP: Claude Code, Cursor or any client asks what the system is, one thing with its proof, what a change to a part or a class touches, what changed, whether the documentation is current. Read-only and offline. Registered once for every project: `claude mcp add --scope user archdoc -- archdoc mcp` |
| `archdoc generate <path>` | In CI. C4 context and container diagrams; inside each container whose code it reads, its components and its tables; every route, page, command and background job; what each route or job sets off; the packages each container depends on and where it uses them; twelve arc42 sections and a coverage report — every element cited at its line. A folder of scripts or a single page is documented from its files; a project of one application and a few files gets one page instead of twelve chapters |
| `archdoc status <path>` | In CI, the docs check: whether the documentation still matches the code — read again and compared by structure — and what is open: gaps, what the network has cost |
| `archdoc diff <path> <commit> [<commit>]` | In CI, the pull request comment: what changed in the architecture between two commits, or since one, said as a reader would — "cache renamed to store"; `--detail` lists every change under its class. Needs git |
| `archdoc export --site` | The same app as a static site a team opens without archdoc — GitHub Pages, any static host |
| `archdoc export --record` | The record: the model, the coverage report and the documents in one file (`.archdoc/record.json`), with none of the code, so the site can be built where the repository is not |

`archdoc help` lists the five commands a person uses; `archdoc help ci` the four CI runs. Every
command exits 0 when done, 1 when something failed, 2 when used wrongly. **Nothing in the terminal
uses the network or costs money**: a model is asked only from the app's Enhance with AI, on your key,
after it says what it sends and what that should cost.

**With a coding agent.** `archdoc mcp` gives Claude Code, Cursor or any MCP client the same answers,
registered once for every project — `claude mcp add --scope user archdoc -- archdoc mcp`; the agent
starts it in the folder it works in, and archdoc finds the repository around it. The skill in
`skills/archdoc/` tells an agent when to ask: before changing a part, what it touches; after, what the
change did to the architecture. Copy the folder into a repository's `.claude/skills/`, or
`~/.claude/skills/` for all.

On Immich, at the revision the survey pins:

```console
$ archdoc generate ./immich
…
16 elements, 11 relationships, from docker/docker-compose.yml
122 components in 6 containers, 964 uses between them, from the code
68 tables in 1 container, 65 foreign keys between them, from the code
304 routes, 55 pages, 18 commands, 66 jobs, and 11 calls whose target is computed at run time
7 section(s) created for you to write — see docs/architecture/index.generated.md
11 gap(s) — 'archdoc generate ./immich --gaps' lists them
```

Twelve arc42 sections: five filled from facts and overwritten every run, seven created once with
questions derived from *this* model and then never written again — read only to put them in a PDF
of the documentation, when you download one. The building block
view carries the container diagram and the evidence for it:

| Element | Type | Technology | Declared at |
|---|---|---|---|
| User | Person | — | `docker/docker-compose.yml:26` |
| immich-web | Container | SvelteKit · TypeScript <sup>`web/package.json:80`</sup> | `web/package.json:2` |
| immich-machine-learning | Container | FastAPI · Python <sup>`machine-learning/pyproject.toml:10`</sup> | `docker/docker-compose.yml:34` |
| immich-server | Container | NestJS · TypeScript <sup>`server/package.json:44`</sup> | `docker/docker-compose.yml:13` |
| database | Container (data store) | PostgreSQL 14 <sup>`catalog: postgres`</sup> | `docker/docker-compose.yml:57` |
| redis | Container (data store) | Valkey 9 <sup>`catalog: valkey`</sup> | `docker/docker-compose.yml:50` |

| From | To | Relationship | Declared at |
|---|---|---|---|
| immich-server | immich-machine-learning | calls, http | `server/src/dtos/config.dto.ts:624` |
| immich-server | database | connects to | `docker/docker-compose.yml:29`, `server/src/repositories/config.repository.ts:237` |

Every value carries the citation for *that value*: a box is proven by the line declaring it, its
framework by the line of the manifest that names it, a data store's product by a lookup table that
says so. Open any of those lines and the fact is there. That is the whole claim.

A component here is not a folder. Immich's server files are named by what they are for and what
they do — `album.controller.ts`, `album.service.ts`, `album.repository.ts`, `album.table.ts` — so
`album` is a component: 13 files across five folders, 13 routes, six tables. The folders are still
there, as a second view of the same code.

The second table is why code matters. Immich's configuration never says the server talks to machine
learning — it reaches it over a URL whose default is written in TypeScript. Reading configuration
alone, archdoc drew that box unconnected and said so; reading the code, it draws the arrow and cites
the line. And where the code calls an address it computes at run time, the call is listed as
unresolved rather than given an arrow nothing supports.

**No language model is involved in any of the above.** Routes, tables, flows and their descriptions
come from the code itself — a route's description is the summary its own decorator states. A model
is asked only from the app's Enhance with AI, only for wording and explanation, and what it writes is
marked as interpretation wherever it appears.

### Why discovery is harder than a glob

The app's coverage page lists every file discovery looked at, and why it was or wasn't used:

```text
    .devcontainer/mobile/container-compose-overrides.yml  deployable — 2 services with an image or build
    .devcontainer/server/container-compose-overrides.yml  deployable — 2 services with an image or build
    docker/docker-compose.dev.yml                         deployable — 6 services with an image or build
    docker/docker-compose.prod.yml                        deployable — 6 services with an image or build
    docker/docker-compose.rootless.yml                    deployable — 4 services with an image or build
  → docker/docker-compose.yml                             selected — deployable — 4 services with an image or build
    docker/hwaccel.ml.yml                                 fragment — no service declares an image or a build
    docker/hwaccel.transcoding.yml                        fragment — no service declares an image or a build
    e2e/docker-compose.dev.yml                            fragment — no service declares an image or a build
    e2e/docker-compose.yml                                deployable — 4 services with an image or build
```

Immich contains **ten** Compose files describing four different systems. A filename glob misses
the two under `.devcontainer/` — the glob written for this project's own survey missed them.
Content-sniffing finds them but then admits `hwaccel.ml.yml`, whose "services" are named `cpu`,
`armnn` and `rknn` and are hardware snippets rather than anything deployable.

Recall comes from sniffing; precision comes from rejecting services that declare neither an
image nor a build. The list is there because *"trust me, I picked the right file"* is not good
enough for a tool whose entire premise is traceability.

## Built on evidence

Before any code was written, two production repositories were read and measured — self-hosted
[Immich](https://github.com/immich-app/immich) and
[Supabase](https://github.com/supabase/supabase), at pinned revisions. Findings that changed
the design:

- **Immich declares none of its three service connections in configuration.** All three live in
  TypeScript source. A configuration-driven extractor misses them — which is what led to reading
  the code: archdoc now finds all three there, each at its line.
- **Compose needs a specification-grade parser.** Seven parameter-expansion forms, nesting,
  concatenation, and the `!override` / `!reset` tags — where mishandling `!override` appends a
  list instead of replacing it and yields a *silently wrong* diagram.
- **`depends_on` is not an edge source.** It captures 1 of 7 gateway edges in Supabase.

The full survey is in [`docs/survey-test-subjects.md`](docs/survey-test-subjects.md).

## Building

Requires Go 1.27 and, to build the web app, Node 24. The app is compiled into the binary, so
*using* archdoc needs neither — only building it does.

```console
git clone https://github.com/cruzambrociogl/archdoc.git
cd archdoc
(cd web && npm ci && npm run build)   # the web app, embedded into the binary
go test ./...
go build -o ./archdoc ./cmd/archdoc
```

The built binary is git-ignored, so it can sit in the working copy. A binary built without the web
step still works on the command line; the app's page then says what to run. Working on the app itself,
`go build -tags dev` proxies to Vite (`cd web && npm run dev`) so a change shows on reload —
[`web/README.md`](web/README.md) has the rest.

## Running it on the test subjects

The three subjects are **not** in this repository — they are other people's code. Clone them
yourself, at the revisions pinned in
[`docs/survey-test-subjects.md`](docs/survey-test-subjects.md) §Method, and keep them beside
this directory rather than inside it:

```
projects/
├── archdoc/          this repository
└── subjects/
    ├── immich/
    ├── mastodon/
    └── supabase/
```

**Look before writing.** `--stdout` prints the whole document and touches nothing:

```console
./archdoc generate ../subjects/immich   --stdout
./archdoc generate ../subjects/mastodon --stdout
./archdoc generate ../subjects/supabase --stdout
```

**Then write it in,** which is what a real user would run:

```console
./archdoc generate ../subjects/supabase
```

```
docs/architecture/
├── index.generated.md                  every diagram, and links to everything below
├── 01-introduction-and-goals.md        yours — questions, not a blank template
├── 03-context-and-scope.generated.md   regenerated every run
├── 05-building-block-view.generated.md
├── 06-runtime-view.generated.md        flows drawn from the code, where code was read
├── 07-deployment-view.generated.md
├── 12-glossary.generated.md
├── components.generated.md             a page per component
├── features.generated.md               every route and page
├── coverage.generated.md               what archdoc read, and what it could not resolve
├── 02, 04, 08–11                       yours
├── context.svg · container.svg         the drawn C4 diagrams, as you arranged them
├── component-*.svg · data-*.svg        a container's components, and its tables
└── *.mmd                               the same diagrams, as editable text
.archdoc/
├── model.json                          committed — the durable record
├── coverage.json                       committed — the coverage report, as data
├── interpretations.json                committed — a model's answers, remembered by the facts they were given
├── rules.yaml                          committed — your corrections, if any
├── layout.yaml · views.yaml            committed — arrangements and views saved in the app
├── history.db                          local cache, git-ignored by archdoc
└── site/                               the published site, git-ignored — CI builds it
```

Generated files archdoc no longer writes are removed on the next run; nothing else ever is.

To see the diagrams, open `index.generated.md` in VS Code and press `⇧⌘V` — Mermaid renders
natively, with no build step and no site generator.

**Write a sentence into any file without `.generated.` in its name, then regenerate.** It will
still be there. That boundary is the difference between a tool people keep and one they
uninstall.

**Start with Supabase.** It is the only subject with an external system, the only one with an
excluded gateway, and the only one where the distinction between "declares a dependency" and
"declares that traffic flows" is visible.

### Using it, on Immich

Run from the Immich clone, pinned at `cbf5d83`; the output is real (23 November).

**Document it and open it.** In the repository — from any folder of it:

```console
$ archdoc .
Reading immich … 7 containers, 304 routes, 68 tables · version 2, new (2.1s)

  archdoc is running — http://localhost:7474/at/590d8efec7/
  1 project · AI: key for Claude in this terminal

  o  open in the browser
  q  quit (or Ctrl-C)
```

The first time in a project it also writes `.archdoc/rules.yaml`, where corrections go, and says once
that `.archdoc/` can be committed — to keep the documentation with the code and use the docs check —
or ignored. Everything else is in the app: a part, a route or a file with its proof; every version;
Enhance with AI; and *What was sent to AI*, every request sent to a model, byte for byte.

**Is it still true?** `status` — the docs check CI runs — reads the code again and compares it with
what was documented, by structure: a description a model reworded is not the code changing.

```console
$ archdoc status immich
immich — …/subjects/immich

documented     version 2, recorded 23 Nov 2026 21:17 at commit cbf5d83
the code now   at commit cbf5d83 — the architecture is as documented
descriptions   none written by a model — Enhance with AI, in the app, asks for them
explanations   0 of 179 components — Enhance with AI, in the app, would ask about 155, about $0.03
gaps           22 — 'archdoc generate immich --gaps' lists them
network        never used
```

**What changed.** `diff` — the pull request comment in CI — reads the repository at a commit, and at
another or as the files are now, and says what changed in the architecture. Immich's clone is one
commit deep, so here it has nothing to say; on two commits it reads like "cache renamed to store":

```console
$ archdoc diff immich HEAD
HEAD → the working tree

no change to the architecture
```

**Share it.** In the app, *Share with your team* sets the repository up on the platform, whose CI
publishes each version; or `export --site` builds the same app as a static site for any host.

Scripts and coding agents get `--json` from `status`, and exit codes they can test: 0 done, 1
failed, 2 used wrongly.

### Checking it rather than trusting it

```console
archdoc ../subjects/immich           # then Coverage: why that Compose file, and not the other nine
archdoc status ../subjects/immich    # still matches the code? what is open?
```

In the app, every value opens the line that proves it, and Changes lists every version and when the
architecture moved.

Pick any citation from an evidence table and open it. Supabase's
`docker/docker-compose.yml:166` reads `GOTRUE_SMTP_HOST: ${SMTP_HOST}` — the diagram shows
`supabase-mail`, resolved from `.env`, and the citation still lands on text a person can read.
That is the two-pass extractor working: one pass knows what is true, the other knows where it
was written.

**History** — a run that changes nothing records nothing, so the version count is the number of
times the architecture actually moved:

```console
archdoc generate ../subjects/supabase   # recorded version 1
archdoc generate ../subjects/supabase   # architecture unchanged since version 1
```

**Determinism** — five runs must be byte-identical (AC-7):

```console
for i in 1 2 3 4 5; do ./archdoc generate ../subjects/supabase --stdout | md5; done | sort -u
```

One line of output means five identical runs.

### Exploring it in the app

```console
archdoc ../subjects/supabase      # http://localhost:7474 — this machine only
```

Run on a folder that holds several repositories, archdoc reads each one and the app opens on the
**System map**: how they fit together — which repository requires which one's package, cited at both
ends, and how far a pinned commit is behind — and each repository's pages under it.

A bare `archdoc` opens **Projects**: every repository and system this machine has documented, and what
changed in each since you last opened it here. The list is a file in your user configuration folder —
never in the repository.

With an API key set where archdoc starts, the app also **asks**: a question typed
into the search box is answered from what archdoc read, each sentence cited, and **Did it build what
I asked?** reads the plan files you name against the code. Each says what it sends and what it
costs before sending; every request is in *What was sent to AI*.

**Claude, OpenAI or Gemini, on your own key.** archdoc reads a key from the terminal it starts in —
`ANTHROPIC_API_KEY`, `OPENAI_API_KEY` or `GEMINI_API_KEY` — and never from a file: not its own, and never
your project's `.env`. Set one, run `archdoc restart` in that terminal, and **Enhance with AI › Where AI
runs** shows each key found — only that it was found, never the key — and lets you choose. With nothing
chosen, the first key found answers, Claude first. Claude is measured and recommended; OpenAI's
`gpt-5.4-mini` and Gemini's `gemini-3.5-flash-lite`, each with a stronger model as a choice, are not yet
measured against it. Every request still says what it sends, where, and what it should cost before it
goes. On Gemini's free tier Google may use what it is sent to improve its products; with billing on, it
doesn't. For CI and scripts, `ARCHDOC_PROVIDER=openai` (or `anthropic`, `gemini`) decides instead.

**A local model instead.** Choose a model running on your machine and every AI request
goes there — Enhance with AI, Ask, and the plan check — at no cost, with nothing leaving the machine.
In the app, **Enhance with AI › Where AI runs** finds [Ollama](https://ollama.com) and LM Studio on
their usual ports, lists their models — the measured ones first — and remembers your choice for the
machine:

```console
ollama pull gpt-oss:20b        # then choose it in Enhance with AI › Where AI runs
```

For CI and scripts, or another OpenAI-compatible server (llama.cpp's, vLLM), the environment decides
instead, and the app says so:

```console
export ARCHDOC_MODEL_URL=http://localhost:11434/v1
export ARCHDOC_MODEL=gpt-oss:20b
archdoc restart
```

The answer is held to the same schema and passes the same checks — a local model can no more add a
box than Claude can, and a sentence citing a fact it was not given is refused — but expect plainer
writing, more claims the facts don't support, and a weak explanation of a large system. Measured on a
24 GB Mac: `gpt-oss:20b` (13 GB) is the better choice, `qwen3:14b` (9 GB) the smaller; explaining a
whole system takes 1–7 minutes. A 30B model was too large for that machine.

Ollama is asked through its own API, and archdoc gives it the context window each request needs — up
to what the model holds — so it needs no setting of its own. Another server keeps its own window: a
prompt it cut to fit is caught, and says how to give it a larger one. `ARCHDOC_MODEL_KEY` is sent as a bearer token, for a server
that wants one. Unset `ARCHDOC_MODEL_URL` to go back online.

| Page | What it answers |
|---|---|
| **Home** | What the system is — and, once explained, a tour: what it is for, what happens when, what an architect would point out |
| **Architecture** | The diagrams, from context down to components, drawn from the engine's stored layout. Click a box or an arrow: every value with the line that proves it. Drag boxes into a readable arrangement and save — it goes into `.archdoc/layout.yaml` and the committed SVG follows; *Save view…* names what you are looking at |
| **Data** | What the system stores, drawn: its databases, their tables and the keys between them |
| **Usage** | How it is used — the screens of an app, the API of a service, the command line of a tool — each entry with what handles it, what it uses and what it sets off |
| **Features** · **Scenarios** | What it does, each feature from its routes; and, once explained, a few key scenarios played on the parts they cross |
| **Changes** | Every version, and what changed in each — structural change kept apart from changed words |
| **Reference** | Every entry point, component and dependency, each with its proof |
| **Documentation** | The arc42 sections. Generated ones render here; yours are not shown — the app shows their state and, for one nobody has started, the questions this system raises. *Download › PDF* gives the whole documentation, yours included, to save or print |
| **What archdoc knows** | What it read and could not see: every file discovery looked at, every gap by rule, what nothing connects to, and what `rules.yaml` changed |
| **What was sent to AI** | Every request archdoc made to a model — online or on this machine — exactly as sent, and what it cost |

`⌘K` searches everything — type a file path to see what it proves. `?` lists the shortcuts.

### Correcting it

A correction is a rule in `.archdoc/rules.yaml`, applied on every run, so it survives
regeneration — and a person's correction always wins over the model's:

```yaml
rules:
  - match: { name: supavisor }
    set: { kind: proxy, description: Pools Postgres connections }
  - match: { image: "*/vector*" }
    exclude: true
```

Every value a rule sets cites the line that set it. (A `rules.yaml` at the repository root, where it
lived before 5 October, is still read; archdoc says to move it.)

### Publishing it

```console
./archdoc export --site ../subjects/supabase
python3 -m http.server 8080 -d ../subjects/supabase/.archdoc/site    # preview
```

The published site is the same app with no controls: one version, what changed since the previous
one (`--since <version>` to choose), citations opening on GitHub at the commit when the repository
has a GitHub, GitLab, Codeberg or Bitbucket origin. It needs a host — browsers will not load it from
a `file://` page. It builds from the committed `.archdoc/model.json` when there is no history, so CI
needs no key and regenerates nothing.

**In CI, the archdoc Action.** A GitHub Pages workflow, in the documented repository — the Action
builds archdoc, generates the documentation and builds the site:

```yaml
name: Architecture site
on: { push: { branches: [main] } }
permissions: { contents: read, pages: write, id-token: write }
jobs:
  site:
    runs-on: ubuntu-latest
    environment: { name: github-pages, url: "${{ steps.deploy.outputs.page_url }}" }
    steps:
      - uses: actions/checkout@v4
      - id: archdoc
        uses: cruzambrociogl/archdoc@develop
        with: { site: "true" }
      - uses: actions/upload-pages-artifact@v3
        with: { path: "${{ steps.archdoc.outputs.site }}" }
      - id: deploy
        uses: actions/deploy-pages@v4
```

On every pull request, what it changes in the architecture — on the run's summary, and as one
comment kept up to date — and a failure when the committed documentation no longer matches the code:

```yaml
name: Architecture
on: pull_request
permissions: { contents: read, pull-requests: write }
jobs:
  archdoc:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: cruzambrociogl/archdoc@develop
        with: { comment: "true", check: "true" }
```

The Action builds archdoc from its own source at the version named — `@develop` until the first
release — so a first run takes a few minutes. It never calls a model; `action.yml` lists its inputs.

**To archdoc's website, from your own CI.** A private repository's documentation can be published to
a project on archdoc's website without archdoc ever reading the code: one job runs the Action with
`mode: generate` — it reads the checkout, offline, and keeps `.archdoc/record.json` as an artifact —
and a second, which checks nothing out, runs it with `mode: publish`, sending that file with a token
GitHub makes for archdoc (`permissions: id-token: write`). A third job, beside generate, runs it
with `mode: started`: it checks nothing out and sends no file, only that the run started, so the
project's page shows the run at once; when generate fails, the publish job tells archdoc the run sent
no record. The project's setup page writes the workflow. GitLab (`ci/gitlab/archdoc.yml`) and Bitbucket Pipelines (`ci/bitbucket/`) do the same in
their own words; all three send with `ci/publish.sh`.

### What each subject shows

| | What to look for |
|---|---|
| **Immich** | `immich-machine-learning` has **no edges at all**. Every service reaches it over a URL built at runtime, so configuration never declares the link. Correct, and the finding the whole survey turns on |
| **Mastodon** | A clean five-container diagram, and an empty context diagram. Its external dependencies are real and live in `.env.production.sample`, which the compose file references and which is not in the repository |
| **Supabase** | `api-gw` excluded as infrastructure and named under *Not shown*; `supabase-mail` as a referenced external system; relationships labelled `connects to [postgres]` where a URL knew the protocol and `depends_on` did not |

One line covers all three: **the container view is as good as the compose file, and the context
view is as good as the environment — which is usually somewhere else.**

## Documentation

| | |
|---|---|
| [`docs/how-it-works.md`](docs/how-it-works.md) | **The pipeline on one screen** — start here |
| [`docs/product-definition.md`](docs/product-definition.md) | What the product is — the capabilities, the output contract, nine acceptance criteria. Technology-free by design |
| [`docs/surface-spec.md`](docs/surface-spec.md) | The web app and the published site — every screen, the design system, the two modes, what the app may do |
| [`web/README.md`](web/README.md) | Working on the web app |
| [`docs/vision.md`](docs/vision.md) | Where archdoc goes next: the code as evidence |
| [`docs/stack-decision.md`](docs/stack-decision.md) | What it is built with, and why, including the rejected alternatives |
| [`docs/survey-test-subjects.md`](docs/survey-test-subjects.md) | The evidence both rest on |
| [`docs/decisions.md`](docs/decisions.md) | Decision log — read before proposing anything that seems obvious |
| [`PROGRESS.md`](PROGRESS.md) | What is done, and which gate is next |

New to the repository? [`CLAUDE.md`](CLAUDE.md) opens with a reading order.

