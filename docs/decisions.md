# Decision log

Dated, terse. Newest last. A reversed decision is **edited to point at its reversal**, never
deleted — the reasoning is the record.

Full rationale for the larger decisions lives in `docs/stack-decision.md`; this is the index
and the short form.

---

**2026-08-23 — Identity model: the registry (O-1)**
Canonical identities with alias history, resolved from stable IDs at extraction time, rules
able to pin an alias by hand. Renames are alias additions, not delete-plus-add.
The one open question that could not wait for the stack.


**2026-08-24 — Empirical survey before the stack conversation**
Read Immich and Supabase rather than choosing a stack from assumptions. Justified itself
immediately: Immich declares **none** of its three service edges in configuration, and a
naive discovery glob missed two real compose files. Both would have been found late.
→ `docs/survey-test-subjects.md`


**2026-08-24 — Orchestrator manifests out of R1 scope**
Kubernetes, Helm and Kustomize deferred, R2 the likely home. Neither test subject contains a
single k8s or application-level Terraform file, so the capability would be built with nothing
to validate it against — contradicting the evidence-first posture. `EXT-05` is superseded.
Consequence: extraction sources are Compose, `.env`, gateway/proxy config, interface
contracts.


**2026-08-24 — O-4 contract-file matching: the answer is rules**
Four attachment strategies tested against six specs across both subjects. Directory proximity
fails on both. Self-identification works once in six. The build-context chain breaks because
Immich's canonical compose file has no `build:` key. `rules.yaml` is therefore the **primary**
mechanism — which makes the rules layer load-bearing rather than merely refining, and
strengthens AC-5.


**2026-08-24 — Stack: Go for the engine, TypeScript for the web app (O-2)**
Decided on an asymmetry in failure modes: a mishandled Compose `!override` produces a
*silently wrong* model — the draw.io failure this project exists to prevent — while weak
layout produces an ugly diagram, which is visible and which §1 already subordinates to the
model. `compose-go` is the Compose specification's reference implementation, so the
highest-risk input becomes a solved problem rather than one re-derived. Rejected: TypeScript
(re-implementation on the fact path), Rust (same, without the one-language benefit), Python
(weakest distribution).
→ `docs/stack-decision.md` §5


**2026-08-24 — Storage: SQLite via `modernc.org/sqlite` (O-3)**
Pure Go, cgo-free, chosen over `mattn/go-sqlite3` to preserve cross-compilation and the
single-static-binary property that justified Go. Slower; irrelevant at dozens of nodes.
Stays behind §7's driver interface.


**2026-08-24 — Layout: `goccy/go-graphviz`, and the frontend never lays out**
Graphviz as WebAssembly — no cgo, no system install. Supersedes `VIE-03`'s `dagre`/`elkjs`
hint. Layout is computed once in the engine and persisted (`VIE-04`), so the web canvas
renders stored coordinates. That makes `VIE-10`'s fidelity guarantee structural rather than a
matter of keeping two layout engines in agreement.


**2026-08-24 — One repository, packages by seam not by catalog chapter**
Mapping §4's capability groups onto directories was rejected: it breaks on `PRV`, which is a
property every fact carries rather than a stage, and on `FactSet`, which four groups would
share. Six packages, each justified by an architectural seam. Making the network boundary
structural means AC-8 is provable by an import test rather than a hand audit.
→ `docs/stack-decision.md` §3


**2026-08-24 — Types are settled before directories**
Directory names refactor in minutes; `Fact`, `Provenance`, `FactSet`, `Node`, `Edge`, `Model`
and `Version` propagate into every signature and into `model.json`, which is a *committed
deliverable*. O-8's answer gates this — it decides whether a `Fact` carries one source
position or two.


**2026-08-24 — Delivery: R1.a complete, committed for 9 Oct**
Scope tiered by what each piece is *limited* by, not by volume. Implementation-bound work
(parsers, model, renderers, web app) compresses heavily under AI assistance;
verification-bound work (acceptance measurement, the hand-drawn reference) does not;
research-bound work (R1.b semantic clustering) does not compress at all and is **not
committed**. Web app is in scope. R1.c and R1.b static analysis are stretch.
→ `../archdoc-platform/docs/academic/delivery-schedule.md` §2 (moved 21 Oct)


**2026-08-25 — Context system: three layers, adapted rather than adopted**
A five-layer scheme from another workspace was considered. Its workspace spine, project table
and cross-project TODO tagging solve multi-repo problems this project does not have, and its
machine-local memory layer contradicts its own "repo over memory" principle. Kept: token
discipline, load-on-demand, the vocabulary table, announce-before-writing, and `/checkpoint`.
Added what it lacked — a **pruning rule**, since routing without deletion makes auto-loaded
context grow without bound, which is the failure the token discipline exists to prevent.


**2026-08-25 — No `TODO.md`. `PROGRESS.md` for planned work, `NOTES.md` for the rest**
The capability catalog is already the work breakdown, so a free-form todo list would drift
from it immediately. But planned work is not everything: unplanned ideas, reminders and
questions had no home, and a note that costs effort to file does not get written down.
`.claude/NOTES.md` is the low-friction inbox; `/checkpoint` drains it. "add a TODO" routes
there, so the habit does not need retraining.


**2026-08-25 — Meta files placed by audience, not by type**
`PROGRESS.md` at the root because it answers the question a supervisor asks and hidden folders
are not browsed. `.claude/NOTES.md` hidden because it is a private working inbox.
`docs/decisions.md` moved *out* of `.claude/` — an architecture decision record is a project
artifact, not tooling config. Rule: root is what a visitor should see, `.claude/` is what only
the tooling needs.


**2026-08-25 — Branch discipline by convention, not by GitHub ruleset**
`main` is left unprotected on GitHub. Rulesets are gated behind paid plans for private
repositories, and the alternative — making the repository public purely to unlock a setting —
is a poor reason to publish before there is anything to show. The discipline is written into
`CLAUDE.md` instead, where a session will actually read it: work on `develop`, `main` advances
only by pull request, never force-push a published branch. **Nothing enforces this**, which is
stated explicitly so no session assumes the platform is guarding it. Revisit if the repository
goes public. The PR trail is kept deliberately — it doubles as a dated record of what landed.


**2026-08-25 — Repository name: `archdoc`, lowercase**
Renamed from `ArchDoc`. Everywhere else the name is already lowercase — the binary, the CLI
verbs, `internal/archdoc`, and all running text in `docs/`. Go package names must be lowercase
regardless, so capitals in the repository name made it the outlier rather than the standard.
Concretely, an uppercase module path is escaped as `!arch!doc` in the module cache for the
life of the project. The display name stays **ArchDoc** in the README title and in prose.
Module path: `github.com/cruzambrociogl/archdoc`.


**2026-08-26 — O-7 closed: test subject #3 is Mastodon, not archdoc itself**
Chosen against a criterion rather than by preference. Measured what the existing two subjects
leave untested: **neither Immich nor Supabase declares a single top-level `networks:`**, and
neither references a genuine external managed dependency — Supabase's `SMTP_HOST=supabase-mail`
points at an internal service. So `MDL-09` (network boundaries), `MDL-11` (declared trust
boundaries), `MDL-15`/`MDL-16` (evidence kinds, external-system nodes) and `EXT-09` had
effectively **zero coverage**.

Mastodon fills exactly that gap. Its compose declares two networks with
`internal_network: {internal: true}`; `db` and `redis` sit only on the internal one while
`web`, `streaming` and `sidekiq` span both — a real trust boundary, declared. Its
`.env.production.sample` carries `S3_BUCKET=files.example.com`, `SMTP_SERVER` and `ES_HOST`,
which is **§3's worked example for referenced evidence, occurring naturally**. Five services
places it between Immich's four and Supabase's eleven.

Pinned at `47ac677a9b9392833d7cecab8fccbce34c738b83`. Candidates rejected on the same measure:
Outline, Paperless-ngx and Sentry self-hosted all declare zero networks.

*Replaces* the original intent of documenting archdoc itself, which §3's own vantage-point
argument predicted would be weak — a CLI tool with no declared services yields roughly one box.


**2026-08-26 — O-8 closed: provenance does NOT survive the Compose merge. Extraction is two passes.**
Tested against the two hardest files the survey found, at the pinned revisions:
`supabase/docker/docker-compose.kong.yml` (`!override` across a merge) and
`immich/.devcontainer/server/container-compose-overrides.yml` (`!reset`, plus two expansions
concatenated in one value).

*What works.* `compose-go` v2.14.0 gets the semantics right. `!override` replaced api-gw's
ports rather than appending them (8000, 8443 — exactly two), and swapped the image to Kong.
`!reset []` emptied `profiles`. The concatenated expansion
`${UPLOAD_LOCATION:-default}${UPLOAD_LOCATION:+/photos}` resolved correctly both ways —
`upload-devcontainer-volume` when unset, `/mnt/photos/photos` when set. The library earns its
place; this was the argument the stack decision rested on and it holds.

*What does not.* `types.ServiceConfig` has **100 fields and none carries a source position** —
no Line, Column, or File. `types.Project` exposes `ComposeFiles`, but that is which files
contributed to the project, not where any single fact came from. Nowhere near PRV-01.

*The fallback is proven, not assumed.* A raw `gopkg.in/yaml.v3` parse recovers positions and
they are addressable by key path — `services.api-gw.image` resolves to line 72 in the base
file and line 14 in the overlay. **The last file in which a key appears is the one that won
the merge**, which is exactly the provenance PRV-01 needs.

**Consequence:** extraction runs `compose-go` for semantics and `yaml.v3` for positions,
reconciled by key path. More work, no more risk, and the same would be required in any
language. It also settles the core type: a **`Fact` carries one source position** — the file
that won — not two.


**2026-08-27 — Discovery: sniff for recall, reject fragments for precision**
The walking skeleton forced the discovery rule to be settled. A filename glob is not enough —
Immich keeps two real Compose files at `.devcontainer/server/container-compose-overrides.yml`,
matching no conventional pattern, and the glob written for the survey missed both. But
content-sniffing alone admits `docker/hwaccel.ml.yml`, whose services are named `cpu`, `armnn`
and `rknn` and are hardware snippets rather than anything deployable.

**Rule: sniff every YAML for a top-level `services:` key, then reject any file where no service
declares an image or a build.** Recall from the sniff, precision from the fragment test. On
Immich that yields 10 candidates, 7 deployable, 3 fragments.

Selection between deployables prefers the declared answer over convention: `COMPOSE_FILE` in a
neighbouring `.env` or `.env.example` is a native Compose variable holding a colon-separated
list, base file first — Supabase's own `run.sh` maintains it, so reading it is standards-based
rather than a guess. Only when absent does convention decide: unsuffixed name beats suffixed,
shallower path beats deeper, and `.devcontainer`/`e2e`/`test` paths are penalised.

`--explain` prints every candidate and the reason for its verdict. A tool whose premise is
traceability cannot answer "which file did you use?" with "trust me".


**2026-09-06 — C4: transparent intermediaries stay in the model, leave the container view**
Compose describes *deployment*; a C4 container diagram must not show deployment concepts, and
Brown is explicit that gateways are *"typically wrong"* on one — most exist only in production.
The live cases are Supabase's `api-gw` (Envoy/Kong) and `supavisor`, a connection pooler.

Both are separately deployable applications, so the literal definition would admit them. They
are excluded anyway because they are **transparent**: applications talk *through* them without
depending on them semantically. Drawing them turns `auth → db` into `auth → supavisor → db`,
which hides the real coupling behind an intermediary — Brown's own complaint about modelling a
message bus as one box: *"everything looks like a hub and spoke architecture... we're missing
the couplings between the individual services."*

**Rule: a Compose service becomes a C4 container when it is an application or a data store.
Proxies, gateways, poolers and sidecars remain in the model with `kind` recorded, and the
container view omits them — annotating the edge they mediate, `auth → db (via supavisor)`.**
That annotation is Brown's suggested treatment for a queue between two services. Nothing is
lost: the intermediary is still in `model.json`, and `rules.yaml` can force it back in.

Consequence: Supabase renders 9–10 containers rather than 11, and its real service-to-service
edges become visible for the first time. `Docker` never appears as a technology on a container
diagram — the technology is what runs *inside*, which is what the catalog is for.


**2026-09-06 — Actors are derived from published ports, not invented**
C4's context level needs people and external callers. Nothing in a Compose file says a person
exists, and §3 forbids inferred nodes in R1 — so an actor guessed by the model would be
inadmissible.

**A published port is declared evidence that something outside reaches in.** `immich-server`
exposes `2283:2283` at `docker-compose.yml:26`; Supabase's `api-gw` exposes `8000`. That is a
fact at a line, not a guess. What it does not say is *who* — a person, a mobile client, another
service.

So the actor is built in three steps, each staying inside the evidence rule: extraction emits a
generic **External client** node carrying the port's provenance; the semantic layer **names** it
more usefully (*"Photographer"*, *"Mobile app"*) — labelling a node that already exists rather
than inventing one; `rules.yaml` corrects it when the guess is wrong.

Mastodon is the case that proves the rule is doing real work: `web` binds `127.0.0.1:3000:3000`,
localhost only. Honestly read, that declares *"expects a reverse proxy in front"* rather than
*"a person talks to this directly"* — a distinction only available by reading what the file
actually says.

**2026-09-06 — Adviser feedback: bring visible output forward, add a second workstream**
Five changes follow from a review conversation.

*Scope may grow, but not this week.* The adviser confirmed AI-assisted implementation means
scope can expand. Correct for the project; wrong for the next five days, where one finished
visible artifact beats three partial ones.

*Tangible output moves to the front.* A terminal table does not communicate what this project
is. The cheapest path to a picture is **Mermaid**: text output, no layout engine, and GitHub
renders it natively inside markdown. SVG, layout and stored coordinates stay where they were.
The Friday target is a generated markdown file — diagram plus provenance table — committed into
each test subject as a worked example.

*The report and the presentation are graded deliverables*, and had no time allocated anywhere.
They now have a workstream and an entry point, `brief.md`.

*Two people, two tracks.* The split follows the package seams and meets at the FactSet — which
§11 already defines as the contract between the deterministic and probabilistic halves. Using
it as the contract between two people costs nothing, and lets the drawing side build against a
fixture before real data exists.

*The LLM waits.* The adviser asked for it; it is still deferred past Friday. The stronger
demonstration is the diagram produced with **no model involved** — that is AC-2, the central
claim — followed by the labelling layer afterwards. A half-wired API call would weaken the
argument it was meant to strengthen.

**2026-09-06 — One entry point per workstream, not one per audience**
`brief.md` is to the design and report work what `CLAUDE.md` is to the code: a map, not a
library. One file rather than separate brand and report documents, because two files means two
things to keep current and two things to read.

It carries only **identity** (name, tone, audience, metaphors — which rarely change) and
**pointers** (where each fact already lives). No counts, dates or measured results, so there is
never a second copy to drift. Rot resistance comes from the structure, not from discipline.

The visual metaphors are drawn from the subject rather than from the category: **cartography**,
because C4's own framing is maps and zoom, and **citation**, because every element carries the
line that proves it. Both beat the generic architecture imagery of blueprints and gears.


**2026-09-06 — Derivation gets its own package**
`internal/extract` reads files; `internal/render` draws. Turning facts into a graph is neither,
and it is the seam the two workstreams meet at, so it became `internal/model` rather than
hiding inside one side of the boundary it defines.

The alternative was putting it in `internal/archdoc` beside the types. Rejected: that package
is the vocabulary both tracks import, and giving it behaviour would make every change to
derivation a change to the shared contract.

**2026-09-06 — The FactSet carries parsed endpoints, never the raw environment**
Compose environments hold passwords, JWT secrets and API keys — all four sit in plain sight in
two of the three subjects — and the FactSet is written to disk as `model.json`.

So extraction reads the environment and keeps only what parses as a network location. Nothing
downstream has to remember to redact, because there is nothing left to redact; `url.Hostname()`
drops the credential even when the URL that named the host carried one. A test asserts the
fixture's password reaches no output.

Two shapes are recognised: a value containing a URL, and a value in a variable whose name says
it holds a host. Nothing is guessed from a value alone — that is what keeps `MDL-04`
deterministic rather than a heuristic.

**2026-09-06 — Edges record whether traffic flows, and the bridge requires it**
*Refined the same day — see "Only reachability evidence may originate a bridge" below. Traffic
at both hops turned out to be necessary and not sufficient.*
Found by reading real output rather than by testing. Supabase's container diagram claimed
*"User reaches studio"* and *"functions connects to studio"*. Both were bridged through
`api-gw`, and both hops came from `depends_on`.

`depends_on` is start-up order, not routing. A gateway that waits for an admin console to be
healthy does not thereby route users to it. Edges now carry `Traffic`, set by endpoints and
published ports and not by `depends_on`, and a bridge across an excluded proxy requires it at
both hops. Two false arrows disappeared.

The same flag decides which label survives a merge: where `depends_on` and a configured URL
describe one pair, *"connects to postgres"* beats *"depends on"* — the stronger evidence names
the relationship.

Where a route is now missing, it is declared in the gateway's own configuration. That is
`MDL-03`, a source archdoc does not read yet, and the generated document says so.

**2026-09-06 — Mermaid flowchart, not Mermaid's C4 syntax**
Mermaid does provide `C4Context` and `C4Container`. They are still marked experimental, and
GitHub's renderer lags upstream — §8 already flagged the risk.

A diagram that does not draw is the one failure a reader cannot work around, so the C4
vocabulary lives in the labels, where it is visible and cannot break. `[Container: PostgreSQL
14]`, `[External System]`, `[Person]`. Revisit when the syntax stabilises; the model is
unaffected either way, which is the whole point of one model and many views.

**2026-09-06 — The image catalog matches exact names, never substrings**
`supabase/postgres-meta` is an application that manages a database, and `darthsim/imgproxy`
transforms images rather than proxying them. Any rule loose enough to catch `postgres` inside
the first also misfiles the second.

So: strip registry, namespace, tag and digest, then match the remaining name exactly. An image
not in the table is an **application with no technology** — empty says *"not known from
configuration"*, which is honest and is precisely the case `MDL-08` hands to the semantic layer.
Inventing a stack for an unknown image would put a guess on a diagram that claims not to guess.

**2026-09-06 — Fixtures are written by hand, not trimmed from the subjects**
Closes the open note asking what goes in `testdata/`. Trimmed copies of real compose files
looked cheaper and are worse: they carry irrelevant detail, they go stale against pinned
revisions, and a reader cannot tell which line the test is actually about.

`testdata/endpoints/` is instead written so every service exercises one rule, and every trap in
it was found in a subject first — a unix socket in `POSTGRES_HOST`, a `0.0.0.0` bind address, a
flag named `SELF_HOST`, a `localhost` URL naming the reader's own machine. The subjects stay
what they are: evidence, read at pinned revisions, never vendored.

**2026-09-06 — Friday shows a live preview, and the hand-drawn reference leaves the calendar**
The sprint 1 gate said *"rendering on GitHub"*. Rendering on GitHub was never the requirement —
the requirement is that the output reads with archdoc absent and with no build step, and a
markdown preview in the editor demonstrates that as well as GitHub does. It also sidesteps the
awkwardness that the worked examples live in clones of other people's repositories.

Separately, the hand-drawn Immich reference architecture comes off the schedule at the team's
request. It stays in `PROGRESS.md` under manual work, with an owner and no date, because it is
the answer key for AC-3 — dropping it from the plan entirely would quietly drop the criterion.

**2026-09-06 — Gateway routes are found by following bind mounts, not by guessing paths**
archdoc does not look for `nginx.conf` in the places nginx configs usually live. It reads the
compose file's `volumes:`, and whatever is mounted into a service is, by the repository's own
statement, that service's configuration. `docker-compose.yml:93` mounting `cds.yaml` into
`api-gw` is the citation for *why* that file was read at all.

Which services are gateways is then decided by what the mounted files contain rather than by
image name — the same sniff-for-recall, reject-precisely rule discovery already uses. A gateway
running an image no catalog knows is still a gateway, and a `.sql` seed file mounted beside the
routing table yields nothing.

Measured on Supabase: 7 routes, each citing a line in `cds.yaml`, which is the number the survey
predicted and the schedule row's gate.

**2026-09-06 — Hostnames resolve through container_name and network aliases**
One of Supabase's seven routes points at `realtime-dev.supabase-realtime`, which is not a
service key. It is the `realtime` service's `container_name`, declared in the compose file with
a comment explaining why.

Without resolution that route creates an external system, and a real container appears twice —
once as itself and once as a stranger the repository seems to depend on. Services therefore
carry their aliases, and every host lookup goes through them. This applies to environment
endpoints too, not only routes.

**2026-09-06 — Only reachability evidence may originate a bridge**
A refinement of the traffic rule, and again found by reading output rather than by a test.

With routes extracted, `functions` set `SUPABASE_URL=http://api-gw:8000` and the container view
drew it reaching all **seven** services behind the gateway. Both hops carried traffic, so the
earlier rule allowed it — but a gateway routes by *path*, and a bridge cannot see paths. One
call became a fan-out.

So the first hop must be evidence of **reachability**, not of a specific call. A published port
is reachability: "anything outside can reach whatever this gateway routes to" is what a public
entry point means, and it is true. An environment URL is a call to one endpoint, and which one
the configuration does not say. In practice this means only actors originate bridges.

Resolving the rest needs route paths matched against the caller's URL, which is further into
MDL-03 than R1.a goes. Supabase's user now reaches 8 services; `functions` keeps only the calls
it declares directly.

**2026-09-06 — Network membership is a fact worth drawing; sample env files are not**
Two extraction decisions taken together, because measuring them together is what separated
them.

*Networks are drawn.* Compose network membership is the one reachability claim a configuration
file states rather than implies — two services sharing no network cannot reach each other — and
`internal: true` says a network has no route out at all. Both are declared, so `MDL-11` records
a trust boundary without inferring anything. Membership often nests, so the boundary nests:
Mastodon shows `db` and `redis` inside `internal_network` and outside `external_network`.

Where two networks share members without one containing the other, **no boundary is drawn**.
Nested boxes cannot express that, and flattening would erase the distinction the file drew. A
wrong grouping claims more than no grouping.

*Sample env files are not read as fact.* `EXT-07` reads what `env_file` names, and only files
that exist. It deliberately ignores `.env.example` and `.env.production.sample`. Mastodon's
sample sets `REDIS_HOST=localhost` and `DB_HOST=/var/run/postgresql` — correct defaults for a
non-container deployment, wrong for the stack its compose file describes — and `S3_ALIAS_HOST`
is the placeholder `files.example.com`. Reading them would put fiction on the diagram.

Those files are still used for **interpolation defaults**. Filling `${VAR}` with the value a
repository suggests is a weaker claim than asserting the value is a fact about the system.

The measured result is that `EXT-07` is worth nothing on all three subjects: none ships a dotenv
file that exists. Recorded rather than hidden — the capability is right and the evidence is
absent, which is a finding about the subjects. Mastodon's real external dependencies are
declared as capability toggles (`S3_ENABLED=true`) rather than as hosts, which is `EXT-09`'s
shape, not `EXT-07`'s.

**2026-09-10 — The history database is a cache; git is the archive**
`.archdoc/history.db` records every model archdoc has produced for a repository, and archdoc
writes a `.gitignore` beside it so the file stays local.

The durable record is `model.json`, committed next to the documentation at every commit. The
model as of any revision is therefore already stored by the thing designed for storing
revisions, and losing the database costs speed and nothing else — regenerating rebuilds it. A
binary file in git conflicts on every parallel run and diffs as noise, which is a real cost for
no gain.

Two consequences worth stating. A diff between two commits does not need the database: check out
each revision and the committed `model.json` is right there. And `.archdoc/model.json` is
deliberately *not* ignored — it is the reviewable record, and a reviewer should see it change.

**2026-09-10 — A run that changes nothing records nothing**
AC-7 guarantees byte-identical output across runs, so recording a version per run would fill
history with entries differing only in their timestamp, and a diff between two of them would be
empty.

`Save` fingerprints the model and compares it to the latest version. Same fingerprint, no new
version. The count in `archdoc history` is therefore the number of times the architecture
actually moved, not the number of times somebody ran the tool — which is the number a reader
cares about.

The same model at a *different commit* is also not a change. A commit that touched no
architecture has no place in an architectural history.

**2026-09-10 — `internal/store` has no interface yet**
The package map says "storage interface + SQLite driver". There is one driver and the tests run
against SQLite in memory, so an interface would add a layer with nothing on the other side of
it. Recorded so the deviation is deliberate rather than forgotten: the moment a second backing
store is real, or a test needs a fake, the interface earns itself.

**2026-09-11 — The semantic layer is fenced by the type system, not by the prompt**
Three things keep the model from changing what exists, and none is an instruction it could
ignore: it is sent structure only (names, kinds, relationships — no paths, lines or file
contents); it answers in a strict JSON schema whose only verbs are labelling verbs; and every
operation passes through the same validator as a rules.yaml correction, where
`OpKind.AllowedFrom` rejects anything structural. Validation failures go back to the model
with the reasons, three times at most (VAL-07), then the run fails with nothing applied (VAL-08).

It is opt-in (`--label`). Without it no request is made and the diagram is complete — AC-2 by
construction. Rules are compiled against the model as extracted and applied *after* labelling,
so a person's correction always overrides a model suggestion, and a model renaming `api` to
"API" cannot break a rule that matches `name: api`.

Defaults: `claude-opus-5`, with server-side fallbacks in `"default"` mode so a safety-classifier
refusal is re-run on Anthropic's recommended fallback rather than returned empty. A model
value's provenance names the model but not the request id, so a relabelled run that changes
no architecture does not create a new version in history.

**2026-09-11 — First live runs: provenance for labels is separate, and labels may not assert protocol**
Three live runs on Supabase. Structure held on every one: versions 1–4 in history have the same
13 elements, kinds and 23 relationships — AC-2 on real output, not a fixture.

Two defects surfaced only because the model produced real text, and both are now fenced by code
rather than by prompt:

*A relabelled arrow looked like evidence for the arrow.* SetEdgeLabel appended the model's
citation to the edge's own provenance, and a citation with no file sorts first, so every
relationship read "Declared at: model: claude-opus-5". Edges now carry `LabelProv` and nodes
`NameProv`, beside `DescProv` and `TechProv`. `Prov` means one thing only: the evidence that the
element or relationship exists.

*A label asserted a fact.* Seven relationships were labelled "over HTTPS" when the configuration
publishes plain port 8000. The validator now rejects a model-written label naming a protocol the
edge's recorded technology does not state, which sends the reason back through VAL-07. Rules are
exempt. Descriptions are not checked — they are interpretation by definition, and marked as such.

~~Known and accepted: the seven user relationships, all bridged from one published port through
the gateway, get one generic label. Their evidence is identical, so a label distinguishing them
would be claiming more than the configuration says.~~ *Wrong — corrected 12 Sep, below.*

**2026-09-12 — A reconnected arrow takes the route's label, when one was written**
Corrects the "known and accepted" note in the entry above. The seven user arrows' evidence was
never identical: each crosses the gateway on its own route, with its own line in `cds.yaml`, and
the model had labelled each route specifically ("forwards signup, login and token requests to").
Those labels were hidden with the gateway, because bridging kept the first hop's label.

Bridging now takes the second hop's label when a person or the model wrote it — that hop is the
one that says what reaches the target — and keeps the first hop's extracted label otherwise, since
with no model "reaches" reads better on a user's arrow than "routes to". The label's citation
moves with it; the arrow's evidence is still both hops.

**2026-09-12 — archdoc draws its own C4 diagram from stored coordinates**
Graphviz (`goccy/go-graphviz`, WebAssembly — no cgo, no system install) places everything; archdoc
sizes every box for the exact text it will draw, then draws the SVG itself. Graphviz's own SVG was
rejected: the C4 conventions — name, type, technology, responsibility, dashed external systems,
italic model text — are archdoc's to apply, and a future web canvas must draw the identical picture
from the same stored coordinates (VIE-10). The markdown shows the SVG and keeps the Mermaid source
in a collapsed block, as §8 asks; if layout fails, the documents fall back to Mermaid alone.

Positions are stored with each version and reused when the architecture is unchanged, so an
identical run cannot reshuffle the picture. **Keeping boxes in place across a *changed*
architecture is out of scope:** Graphviz lays out from scratch, and position pinning is closer to
research than to a task. A stored layout carries the engine's version and is reused only by the
same engine — found the first day, when a fix to boundary labels did not appear on Immich or
Mastodon because their unchanged architectures reused layouts stored by the old code.

Cost: the binary grows from 24 MB to 31 MB. That is the price of layout without a system Graphviz.

**2026-09-12 — The run log records the wire, not the prompt**
SUR-14 says print exactly what left the machine; AC-8 says the run log accounts for every byte.
Both are met by recording the HTTP request bodies as they go onto the wire — a middleware on the
SDK client, inside `internal/semantic`, the one package allowed to make calls. A log built from
the prompt string would account for the prompt and miss whatever the client wrapped around it.

The test that gates AC-8 points the real SDK at a local fake of the Messages API and checks
that the recorder holds exactly the bytes the server received — and that no path, line number,
provenance or API key is among them.

Two rules. A run is logged **whether or not it succeeded**: a request that left the machine is
in the log, and a failed run is the one someone goes looking for. And cost is reported only for
a model whose price archdoc knows; an unknown model reports its tokens and no figure, because
NFR-6 asks for actual cost and a guessed one is worse than none. `archdoc runs --show N` prints
the payload unformatted — a prettier version would no longer be the thing that was sent.

**2026-09-12 — The web app is thin, local, and draws the committed SVG**
`archdoc serve` reads what `generate` stored and computes nothing of its own; the canvas is the
SVG from `render.SVG` over the stored layout, so the browser and the repository show one drawing
(VIE-10). React + Vite, built into `web/dist` and embedded; a `dev` build tag proxies to Vite.
It binds to 127.0.0.1 and refuses any Host header that is not this machine — a page elsewhere can
make a browser call localhost, and the Host check is what stops it reading the model through a
rebound DNS name. Human sections are refused by the API, not read: OUT-03 holds in the app too.

**2026-09-12 — Completeness from size and mtime, not content hashes**
OUT-09 needs to know whether a human section is still archdoc's stub; OUT-03 forbids reading it.
Hashing was the obvious answer and was rejected — hashing a file is reading it. `generate` records
each stub's size and modification time in `.archdoc/sections.json`; a later change to either means
someone wrote. "May be stale" compares the file's mtime with the latest version, an approximation
of OUT-10, which asks for the section's last *commit*. Cost: a `touch` reads as written.

**2026-09-12 — Version diff by element ID, wording kept apart from structure**
The timeline's diff identifies elements by ID, so a rename is one changed field, not a removal
plus an addition (MEM-06). Appeared/disappeared is reported apart from reworded: the first is
news about the system, the second about the documentation. This compares recorded versions; the
diff between two git commits (AC-6) remains Sprint 3 work.

**2026-09-14 — Scope reopened: architecture stays the product, the evidence widens to code**
R1.a's output showed its ceiling on Immich: five boxes from Compose, while the code holds 46
controllers, 64 tables, and the one edge the diagram lacks (`server/src/dtos/config.dto.ts:624`).
Decided: architecture documentation remains the product, in arc42's broad sense — runtime,
domain, data, not only boxes. Configuration-only extraction is the limit to remove, not the
identity to change. The four interfaces stay: CLI, Markdown, storage, web app. Horizon for the
next phase: end of 2026. Everything else — lenses, explanations, D-1 to D-17 — is a proposal in
`docs/vision.md`, not taken; the product definition wins until each is recorded here (O-11).

**2026-10-02 — Positioning: the alternative, not the rival**
Google Code Wiki (Gemini, hosted, free, any language) ships most of what `docs/vision.md` §2.3–2.8
proposes: code reading, sequence diagrams, module walkthroughs, chat over the result, refreshed per
commit. Decided not to compete on breadth and not to retreat either: offer the same usefulness on a
foundation they cannot — extraction that can be checked, determinism, local and offline operation,
documentation the user owns in their own repository, and `rules.yaml` corrections that survive
regeneration. Parity list, build order and non-goals in §2.2; canonical wording in `../archdoc-platform/docs/academic/brief.md`.
The line that holds: every feature we match must have a verifiable counterpart, or we have built a
worse Code Wiki.

**2026-10-02 — Delivery 11 Dec; 9 Oct is a progress review; evidence before building**
Four planning decisions. Review 2 was held on 25 Sep and went well. **9 Oct is a progress review,
not the delivery** — so the report and slides leave October, and the 2 Oct code freeze is void; the
freeze moves to 4 Dec and delivery to **11 Dec 2026**. The phase after the review is ordered
**evidence first**: the comprehension pilot and the comparison against Code Wiki and DeepWiki run
before any parser work, because their result can redirect it. The audience to optimise for is
**technical readers losing control of code an AI wrote** — which deprioritises the vibe-coder-facing
work (plain language, guided tours, ask-instead-of-read) and promotes components, data, flows, the
change lens and a publishable site. Candidate features are scored in `docs/feature-inventory.md`,
to be marked in or out in the planning week (13–17 Oct); the calendar is built from that list.

**2026-10-02 — Deployment view enriched, coverage published, output made proportionate, site emitted**
Four deliverable-level changes, all from facts already extracted and then discarded. §7 now carries
what Compose actually states — the image each container runs, published ports, networks, and what the
repository mounts in — because a compose file *is* a deployment descriptor and §5 is the awkward
projection of it. A new `coverage.generated.md` publishes what was read (including the candidate
files discovery passed over, and why), how much is known, every validator gap grouped by rule, and
the fixed limits of reading configuration. No competitor in this space publishes what it missed; a
reader who cannot see the edge of the map has no way to know they are standing at it. Output is now
proportionate: a one-service repository with no networks, ports or relationships gets six sections
instead of twelve, and the index names the omissions so they read as a decision. `--site` writes
`mkdocs.yml` into the documentation directory (not the repository root, which a project may own),
completing layer 3 of §8 — the answer to "share it with my team" that is not a hosted service.

**2026-10-04 — Run sizing measured, and the local-model shortlist**
Measured rather than guessed: a whole-repository labelling request for Mastodon is ~3,579 chars
(≈1,000 tokens), ~83 tokens per element, matching the one live Supabase run at ~5 KB. Full-run
estimates are cents for ordinary repositories and about a dollar for an Immich-scale one; thinking,
billed as output, dominates. **Time is the binding constraint, not money** — NFR-2's three minutes
breaks long before the budget does, which is the strongest argument for interpretation memory (D-1)
landing in the first build block. Numbers and levers in `docs/vision.md` §2.9.
For the eventual local path (NFR-4): cloud stays the default, local is opt-in. Shortlist for a 24 GB
machine — **Granite 4.2 8B** first, because it is tuned for tool calls and strict JSON, which is
exactly the shape archdoc asks for; **Qwen3 14B** as the quality baseline; a 30B mixture-of-experts
only if quality demands it. Dense 32B models are rejected: they run but make the machine unusable.
What makes a small model viable is schema-constrained decoding (Ollama can constrain generation to
the JSON schema we already send) plus the validator, which refuses anything off-policy regardless of
which model produced it. Verify the shortlist when implementing — the local field moves monthly.

**2026-10-04 — The surface: one app, two modes, diagrams drawn by the app, built early**
The web app is redesigned as archdoc's main surface, specified in `docs/surface-spec.md`. Four
decisions (S-1 to S-4). **The published app is the site:** `archdoc export --site` builds the same app
with one version's data baked in as JSON; `mkdocs.yml` stays as the plain fallback. The site reads the
**model**, not the Markdown — both are projections of one model, and the Markdown flattens citations,
truth states and diagrams. Human-owned sections are linked on the repository host, never copied in,
because copying is reading (hard rule 2). **The app draws its diagrams** from a scene the engine emits
— positions included, so layout stays deterministic and stored — and the committed SVG and Mermaid
become exports. This reverses the "same SVG, byte for byte" property of the current canvas: the
guarantee is the elements and their layout, not the bytes. **Citations open the line**: the editor
locally, a permalink at the commit when published. **The shell and today's screens are built before
Build 1**, moving F-25 and F-22 forward. Then S-5 to S-7, the same day: **React Flow** draws the graph
diagrams, our own component the sequences, layout stays in the engine. **People can drag a diagram into
shape and keep it** — `.archdoc/layout.yaml`, committed and re-applied every run like `rules.yaml` — and
**save named views** in `.archdoc/views.yaml`. Position is presentation, not fact, so neither can
falsify anything; they are the first files the app writes, so they carry ANS-04/05's write safety.
Interpretations are committed beside `model.json`, so a clone or CI shows everything without
regenerating and without a key (`surface-spec.md` §3.2).

**2026-10-04 — What the app may control (C-1 to C-5)**
The published site controls nothing; the live app is a second front end over the same engine, and
every action it offers is a CLI command with the same effect. It **runs `scan` and `generate`**,
with the model only after a confirmation showing egress, model and estimated cost (C-1). It **writes
`rules.yaml`**, append-only after a preview — archdoc's configuration, not a documentation section
(C-2). **Settings stay read-only** for now (C-3). It **never acts on git**: it shows archdoc's
uncommitted files and their diff, and the command to copy (C-4). Control from the published site is
**deferred**, not refused (C-5). Because the app now acts, every action is a `POST` requiring the
app's own Origin and a per-session token: the Host check stops cross-site reads, not cross-site form
posts. `docs/surface-spec.md` §11.

**2026-10-05 — React Flow confirmed at Immich scale (S-5)**
Measured, not assumed: a synthetic repository of 300 Compose services across 8 networks went
through the real pipeline (301 elements, 571 relationships, Graphviz layout in 12 s at generate
time), and the app drew the stored scene with React Flow in 177 ms, every route included. Panning,
wheel-zooming and panning zoomed in held 60 fps (95th-percentile frame 16.7 ms) in headless Chrome
without a GPU, with no errors. The renderer is not the limit at this size; legibility is — fitting
300 boxes needs 10% zoom — which is what D-11's capped overviews and focus views are for.

**2026-10-05 — The published site is served, not opened from disk**
surface-spec §3 said the published site could be "a folder opened from disk". It cannot, cheaply:
browsers refuse to load the app's ES-module scripts and its fonts from a file:// page, not only its
data, so supporting it would mean building the whole app — the live one included — as classic
scripts, and still losing the fonts. The site exists to be hosted (GitHub Pages, any static host,
built by CI), and previewing it locally is one command (`python3 -m http.server 8080 -d …`), which
export prints. The spec is corrected. A single self-contained HTML export (vision D-10, F-23) remains
the answer for a file to attach or open offline, if it is ever wanted.

**2026-10-05 — Parsing code: gotreesitter, pure Go (F-01, D-4)**
The binary must stay one static file with no cgo (NFR-10), and every Go tree-sitter binding but one
needs cgo. gotreesitter is a pure-Go tree-sitter runtime that loads the upstream grammars' parse
tables. Its `grammars` package embeds all 206 grammars and takes over ten minutes to compile, so
`internal/code` imports one package per grammar instead (`grammars/typescript`, `tsx`, `javascript`,
`python`, `svelte`): a plain `go build` in seconds, no build tags, and +11 MB on the binary (35 → 46
MB). Measured before choosing:
Immich's server, 543 TypeScript files (3.4 MB), parsed in 1.0 s, finding 47 controllers and 301
routes each at its line; 7 files carry one known grammar gap (a tagged template with a type argument,
Kysely's ``sql<T>`…` ``), recovered locally inside SQL bodies archdoc never reads. Python: Immich's
machine-learning service (31 files) and the FastAPI template's backend (40 files) parse with no errors,
every route found. The alternative — an importable fork of Microsoft's typescript-go — would add type
information but only for TypeScript, from an unofficial fork of internal packages; it stays the
candidate for D-4's later "resolved by type" upgrade. Syntax is the baseline, and provenance records
how a link was resolved. A second gap, found following flows: a call with type arguments after `await` —
`await this.predict<T>(a, b)` — is read as two comparisons; `internal/code` recognises that shape as
the call it is (`misreadGenericCall`), since a comparison is never followed by an argument list.

**2026-10-06 — What leaves the machine about code: names, not text (D-8, F-35)**
An explanation request (`--explain`) carries a component's facts as a numbered list, and the list is
names only: the component's, its files' paths, the components it uses and is used by with import
counts, its routes by method, path and handler, its tables and their column names. It carries no line
of code, no string the code holds — not the route summaries its decorators state, not docstrings,
though both would help the prose — and no provenance. Strings in code are where people write
things they did not mean to publish; names are what a reader of the repository's tree already sees.
`internal/semantic/explain_test.go` holds the line. Revisit only with the person who owns the data.
*Amended 8 Oct:* a route's summary — what a decorator's `summary` or a docstring's first line
says the route does — is now sent with the route. It is the code describing itself, and the prose is
much the poorer without it. Everything else above stands: no other string, no code, no provenance.
The fact wording changed, so remembered answers are asked for again on the next `--explain`.

**2026-10-08 — The model stays `claude-opus-5`**
Asked whether to move the default to a newer Opus: no. Labels and explanations were run and priced
on `claude-opus-5`; `internal/semantic` keeps it as the default and the only priced model.
*Superseded the same day — see "Two models, by what the job needs" below.*

**2026-10-08 — A component is a responsibility, not a folder (D-2, F-10)**
Looking at Immich in the explorer, the team saw that the component level showed how the code is filed —
`controllers`, `services`, `repositories` — not what C4 means by a component. It had been built on
directories for speed, against D-2's "conventions first". Now: where files are named by what they
are for and what they do (`album.controller`, `album.service`, `album.repository`, `album.table`),
a component is a name that spans those roles. Roles are found by counting suffixes, not from a
list; a longer name joins the feature it extends; a lone file that does something in a main role is
a component of its own; the rest stays with its folder. It applies only where the convention
carries the application (three features, three files in ten); otherwise folders remain the
components. The folders stay as a second view, "by folder" — a `module` kind, a `structure:` view —
because how the code is filed is also true, and is the compact picture. Everything is still by
name, so every membership can be read off a file name; nothing is grouped by a model. Immich's
server: 75 components where there were 14 folders.

**2026-10-08 — External systems: a configured URL, or a client library — never a link**
The context view of Immich was a user and a box. External systems now come from two kinds of
evidence in the code. A URL is one when the code calls it, or when a configuration key holds it
whole (`versionCheck: { url: '…' }`) outside a template file; a URL in a sentence, a link, an email
template, or one the code only starts (`` `https://github.com/…/${version}` ``) draws nothing.
And a well-known client library names the system it talks to — `nodemailer` an SMTP server,
`openid-client` an identity provider, `huggingface_hub` the Hub — by a lookup table, cited as a
lookup the way an image's technology is: the import is read, the meaning is looked up, and the two
are told apart. Immich: seven external systems, none of them a link.

**2026-10-08 — Two models, by what the job needs; trivial components are not asked about**
The first full `--explain` run cost $1.52 for 43 components, and Immich now has 122. Measured on
five components after the prompt was fixed (no retries): 1,220 tokens in and 337 out each, $0.0145
on Claude Opus 5 — two thirds of it output. Decided with the team: `--explain` moves to
`claude-sonnet-5-5` ($2 / $10 per million against $5 / $25) at low effort, since turning a fact list
into three cited sentences does not need the largest model and there is a request per component;
`--label`, one request for the whole system, moves to `claude-opus-5-5`, newer and a fifth cheaper
than Opus 5. Effort is stated on every request, because its default differs by model and reasoning
is billed as output. A component of one file with no route and no table is not asked about at
all — its name is what there is to say. Not done: the batch API (half price, results later), which
needs the run reworked.

**2026-10-08 — `--label` defaults to `claude-sonnet-5-5` too**
Tried on Immich the same evening: one request, 27 operations accepted on the first attempt, $0.018,
and the 16 descriptions and 11 edge labels read correctly. The team chose it as the default over
`claude-opus-5-5`, which the entry above had named. `--label-model` asks another model; no
side-by-side run against Opus 5.5 was made.

**2026-10-08 — `model.json` is laid out, not thinned; the server compresses**
Immich's model was 3.3 MB. A third of that was layout: a citation took five lines, and 2,128 values
carried an empty provenance meaning "same as the element". Both are gone — a value that fits in 140
characters is written on one line, an empty provenance is not written — and the file is 2.6 MB with
the same content, still a member per line where it matters for a diff. What remains is content
(364 flows are a third of it) and was kept: the file is the reviewable record, and dropping derived
parts would make the published site recompute them. The cost a person feels was the browser's
download, so `archdoc serve` now gzips text: `/api/model` goes from 3.4 MB to 226 KB.

**2026-10-08 — Flows follow what runs out of line, by name**
A flow stopped at `eventRepository.emit(…)` and `jobRepository.queue(…)`, where most of what a
route sets off begins. Now: a call that emits (`emit…`, `publish…`, `dispatch…`) with a literal
first argument — or a choice between two — continues in the methods `@OnEvent({ name })` marks,
each step noted "matched by name"; an object literal named after a job (`{ name: JobName.X }`,
resolved through the enum) is a step to that job, not followed — it runs later and has a flow of
its own, which the lifeline opens. The same word handed to any other method is not an event:
`serverSend('ConfigUpdate')` matched at first and drew a fan-out that does not happen here. In
Python a method is followed where the code states the object's class — `self`, a field `__init__`
assigns from a typed parameter or a constructor, a typed parameter, a local built from a class —
and nowhere else: no inference from use. On Immich: 68 flows now reach a queued job, 37 an event
listener, and `/predict` reaches `InferenceModel.load`. Not done: Celery, RQ and other Python queues.

**2026-10-08 — SQL migrations are the schema where the code declares none**
Until now tables came only from what the code declares — ORM classes, a Prisma schema — on the
reasoning that migrations say how a schema got here, not what it is. That left a container with no
ORM, or in a language archdoc does not read, with no data view at all. Now the `.sql` files under an
application's directory are folded in path order — `CREATE TABLE`, `ALTER TABLE` (add, drop, rename,
type, nullability, keys), `DROP TABLE` — into the schema they leave: each table cited at its
`CREATE TABLE`, each column at the statement that last defined it. The way back is not applied
(`.down.sql`, below `-- +goose Down`). Declarations still win: a container with one declared table
ignores its migrations, so nothing is counted twice and Immich is unchanged. Read for any
language — a Go service gets a data view from its migrations alone, and coverage says its code
was not read. Not read: migrations in a tool's own DSL (Alembic, Knex, Rails' `schema.rb`).

**2026-10-08 — A language with no framework cites its manifest**
Found while testing the above: a service whose manifest named no framework archdoc knows — any
plain Go module — had the technology "Go" with no provenance, failed VAL-05, and nothing was
written. The manifest is what says the language, so it is what the technology cites.

**2026-10-09 — Comparing two commits runs git; nothing else does**
`render.Commit` reads `.git/HEAD` by hand so that archdoc works where git is not installed. A diff
between commits (F-37) needs the files of another commit, which live packed and delta-compressed in
git's object store. Reading that is git's job: `archdoc diff` runs `git archive`, unpacks it into a
temporary directory named as the repository is, and reads it as `generate` would — rules applied, no
model asked, nothing written. A pure-Go git library was the alternative and a large dependency for
one command. `generate`, `serve` and `export` still need no git.

**2026-10-09 — A changed ID is matched on what stayed the same, or not at all**
Identity is the ID, and a service's ID is its Compose name — so renaming one read as a removal, an
addition and every arrow rewired, and for a container with code as hundreds of components, tables
and routes appearing and disappearing. `model.Compare` now pairs a removed element with an added one
when exactly one on each side shares what identifies it: a container's directory, or its kind,
technology and relationships; a table's columns; a component's files. A pair is reported once, as
renamed, and everything attached is compared under the new ID. The same name inside the system on
one side and outside it on the other is re-bounded: a service that left the repository and is still
called. An ambiguous match is not made — two honest changes beat one guessed rename.

**2026-10-09 — `--explain` is its own egress mode, not `structure-only`**
Since 8 Oct `--explain` sends each route's summary, a sentence from a decorator or a docstring. Its
runs were still logged as `structure-only` and announced as "names only": the label promised less
than was sent. The mode is now `structure-and-summaries`, defined beside `structure-only` in
`internal/semantic`, shown in the run log and the app, and held by a test on the wire. AC-8's
wording — `structure-only` transmits zero file contents — stays true of `--label`.

**2026-10-09 — Who calls an API is read from its description, not guessed from who exists**
Immich's container view drew its web app, mobile app and CLI with no arrow to anything: each calls
the server through a generated client, and no URL in their code names it. The repository does say
it, in three steps, each a line: an OpenAPI document; a client of that document — a package whose
code names most of its paths, or a directory an `openapi-generator` command writes into; and an
application that holds that client or depends on its package. The document is tied to a container
by counting its operations against the routes that container's code declares (Immich: 274 of 274),
so nothing is drawn from a document nobody here serves. A development dependency counts only where
the code imports it — a bundled CLI lists what it ships with there. Closes O-10 for generated
clients; hand-written calls to a computed address stay unresolved.

**2026-10-09 — A person reaches what a person runs**
The only actor evidence was a published port. A web front end, a mobile app and a command-line tool
are now reached by the person too, each arrow citing the manifest line that makes the application
what it is. This is the one arrow that rests on what kind of thing an element is rather than on a
statement about the arrow; its note says so.

**2026-10-09 — A package others run is a library, whatever command it ships**
`@immich/plugin-sdk` declares a `bin` and was drawn as a container. It also exports code, and a
package that runs depends on it: it is a library whose command is a build tool. A test suite
depending on a tool does not count, or the CLI would stop being one.

**2026-10-09 — A large container opens on its main components**
Immich's server has 75 components and 758 uses: accurate, cited, and unreadable as a picture; C4's
own advice is to split a component diagram long before that. A container with more than 24
components now has a main view — the 16 that handle the most routes, pages, commands and jobs, by
what the code declares, then by size — and the explorer opens on it, with every component and the
by-folder view one click away. Selecting something outside the main ones shows them all. The rule
is a count, not a judgement; `main-<container>.svg` is committed beside the full one.

**2026-10-09 — Labels are remembered, like explanations**
A description `--label` wrote lasted one run: the next plain `generate` dropped it and recorded a
new version without it. Labels are now kept in `.archdoc/labels.json`, each beside what it was
written about — an element's kind, name and technology as extracted; a relationship's ends and
protocol — and applied again on every run while that is unchanged, through the same validator as
when they were first accepted. Change the element and its label is left out until `--label` is run
again. A newer label replaces the older for the same value. This is F-30 for labels.

**2026-10-09 — The order of elements is by rank and ID, and nothing else**
`sortNodes` compared kinds before ranks, and applications, components, tables and modules share a
rank: two of different kinds were each "not before" the other, which is not an order. The result
was repeatable for one input — so five identical runs agreed (AC-7) — but adding or removing any
element reshuffled the rest. Found when removing one container from Immich's model made nine
unrelated explanations stale: a component's facts list its tables in model order, and the order
had moved. Fixed to rank, then ID. Every repository records one new version from this, once.

**2026-10-09 — A small diagram keeps its descriptions when fitted to the screen**
The app hid technology and description below 85% zoom, and a container view fitted to a window
sits below that — boxes with only names, which is not a C4 diagram. Views of twenty elements or
fewer keep them down to 50%. The app's description text is now set at the line height and width
the engine sizes boxes for, so what the layout made room for is not cut.

**2026-10-09 — The main view's rule stays a count, and starts later**
Looked at again on Immich. Ranking by routes, pages, commands and jobs handled keeps `search` and
`media` and leaves out `sync` and `shared-link`; ranking by handled, stored and size together
keeps those two and drops `search` and `media` for `stack` and `config`. Neither is what a
maintainer would pick, and no count will be: which components matter most is a judgement, and
archdoc states rules it can show. The simple rule stays — it is the one the diagram's own label
can say in a line — and every component is one click away. One real defect is fixed: a container
needs more than 24 components to get a main view, not 17, so Immich's mobile app shows all 18
instead of hiding a three-line and a four-line one. A person choosing the main components, as a
rule that survives regeneration, is the right way to do better, and is not built.

**2026-10-09 — The system has a description; a component's box says what it does**
The context view's own box had a name and nothing else: no file says what a system is for, and
the system is not an element a label could land on. The model now carries the system's
description, `--label` is asked for it under the id `system`, the validator lets that one
operation through without an element, and it is remembered until the system gains or loses a
container. A component's box shows the first sentence of its explanation, marked as a model's like
any description — in a view of 24 components or fewer, and never from an answer about an earlier
version of the code. The view carries it; the model's component does not, so nothing a model wrote
enters the architecture's fingerprint through it.

**2026-10-09 — A rank too wide to read is folded**
With descriptions on them, the sixteen main components of Immich's server laid out as two ranks ten
boxes wide — a strip in either orientation, since few arrows are drawn among them. When neither
orientation is within twice as wide as tall, a rank of more than five boxes is folded: each box past
the fifth is put a rank below the one five places before it, by an invisible constraint, and the
result is kept only if its shape is nearer a page's. Arrow labels and the note on a shared
component are now wrapped in the app where the engine wraps them, so neither runs under a box.

**2026-10-09 — A label run starts from what is remembered**
`--label` ignored remembered labels and applied only what the new answer held, while the plain run
after it applied both — so the two runs gave different models and the second recorded a version
nothing had caused. Remembered labels are now applied before a new run, which writes over them.

**2026-10-09 — A front end's components are the features its layers share**
Immich's web app has no `album.service.ts`-style convention across its code, so its components
were its folders: `lib/components`, `lib/modals`, `lib/utils`. It is laid out by layer, and a
feature's name runs across the layers: `album.service.ts`, `AlbumEditModal.svelte`,
`album-utils.ts`, `components/album-page/`, `routes/(user)/albums/`. Where the suffix rule does not
carry an application, that is now read: the layer is the role; a file's name is the longest run of
its leading words that the code itself uses as a name — the stem of a file with a counted suffix,
or a directory inside a layer — with plurals, `-page` and a router's `(group)` and `[param]`
segments set aside; a feature is a name in two layers or more, of at least three files. A name made
only of layer words (`shared-components`, `widget`) is not a feature. Everything else stays with
its folder, and the folders remain as the second view. Measured on Immich: web 15 folders → 41
components, 26 of them features holding about half its files (`asset`, `admin`, `timeline`, `user`,
`album`, `auth`, `people`, `workflow`, `shared-link`…); mobile 18 → 54. The server, which has the
suffix convention, is unchanged at 75. The rule is names, so it is as good as the naming: `people`
and `person` are two features in the web app because the code spells them two ways.

**2026-10-09 — A main view draws each component's strongest uses**
The full component view says "used by most" on a box and leaves those arrows out, which makes
seventy-five components readable. Carried into the main view it failed: the main components of a
tightly knit application are nearly all used by most, so Immich's mobile app drew sixteen boxes and
no line, with 155 uses between them. A main view now draws, for each component, its two strongest
uses of the others — by number of imports — and says so on its boundary, with the count it chose
from. Every use is still in the inspector and in the full view. Where a container declares no
route, page or job, the boundary says the components are its largest, since that is the rule that
picked them.

**2026-10-09 — Checked against the vision: on path for a system, off it for anything small**
The team asked whether the product is still what the vision describes — able to explain what an AI
built whether it is a full-stack project, a script, a page or an app. Tried on three projects
written for the question, not assumed:

- A single Python script that reads a CSV and calls an API: refused — "no deployable Compose file
  and no application manifest found".
- A single HTML page with one script that fetches a list: refused, the same way.
- A six-file React app with two pages and Supabase as its backend: documented, thinly and partly
  wrongly. Supabase — the whole backend — is not drawn; four pages are reported where there are
  two; and it gets eleven arc42 documents, seven of them stubs.

Against the vision (`docs/vision.md` §1.1, §1.2, D-13): "understand software an AI built" holds for
a system — context, containers, components, data, features, flows, cited explanations, all working
on Immich. "Whatever its size" does not: a project with no manifest is rejected, and output is not
sized to the project. "What the AI did" — the change per session or commit, and plan against code
(F-38, F-40, F-41) — is not started; `archdoc diff` is its base and no more. The vibe coder, who the
vision says starts from a guided story, is not served: what exists is reference documentation.

Why: 8 and 9 Oct went into making Immich's C4 picture good. Worth doing, and it pulled the work
toward architecture documentation for large systems — the narrower product the vision was written
to move beyond. Order agreed to get back: (1) accept a project with no manifest, output sized to
it; (2) make the small app right — hosted backends recognised, pages counted once; then (3) a
change summary a person reads, on `archdoc diff`; (4) plan against code. The team chose 1 and 2 now.

**2026-10-09 — A project with no manifest is documented, on one page**
The first two steps back toward the vision. (1) Where no manifest describes anything that runs,
the repository is read as what its files are: Python files are a tool a person runs, a page with
scripts beside it is a web front end, scripts alone are a tool — cited at the file that starts it,
where a manifest's line would be. A script's way in is the file that says it is run directly
(`if __name__ == "__main__"`), a page's is its HTML file, with its `<title>`. (2) A project of one
application, nothing deployed beside it and thirty source files or fewer gets one page — what it
is, does, reaches, is made of, is built on — and no arc42 chapters and nothing to fill in; they
appear when it grows. "Related" in the plan no longer counts a person reaching an application,
which had quietly turned every web app into a twelve-chapter system. Also: a call to a name that
holds a URL (`API = "https://…"`, `requests.get(API)`, `fetch(API)`) is a call to that URL, resolved
within the file; hosted backends — Supabase, Firebase, Clerk, Appwrite, Convex and their kind — are
in the catalog, since they are the whole backend of most first versions; Next's `pages/` rule
applies only to a Next application; and the application at a repository's root is identified by
its name, not by ".". Measured on the three test projects: all documented, each on one page, the
script's API, the page's fetch and the app's Supabase drawn, two pages reported for two.
Not done: inline `<script>` in a page is not read; a tiny project in the app still shows the full
navigation; the one page is not yet the guided story the vision gives a vibe coder.

**2026-10-09 — A small project is told as a story, and its page's own scripts are read**
What was left of the two steps. The one page and the app's Overview now open with the same story,
assembled from facts in the order someone who did not write the code asks: what is this, how do I
use it, what does it talk to, what does it keep, what is it made of, what is it built on — each
sentence cited ("You run `python report.py`." at `report.py:20`). Only the first line can be a
model's, where `--label` wrote a description, and it is marked. This is the vision's "a vibe coder
starts from a story" (§2.7), for the size where a story fits; a system still opens on its numbers.
For such a project the app drops what only a system needs: the containers level, and counts of
containers, stores and relationships. "Tiny" is decided from the model alone, so the app asks the
same question of any stored version. A page with no manifest is itself read: its `<script>` blocks
are its code, as a Svelte component's are, and a call one makes is cited at its line in the page.
Three test subjects are kept beside Immich in `subjects/`: `small-script`, `small-page`,
`small-app`. They are written for the purpose; no project an AI actually built has been through
archdoc yet, and that is the next thing to learn from.

**2026-10-09 — What is designed and not built is shown, marked, in the local app**
The surface spec's rule 3 hid every unearned view, and the top bar carried "only controls that
work today". The team asked for the opposite where the gap is the app's, not the repository's: the
design has controls and screens the app does not have yet, and hiding them made them easy to
forget. Twenty pieces are now placeholders where they will go — dashed, labelled *planned*, each
opening a "Not built yet" page that says what it will do and which spec section describes it: the
freshness pill, Run, Publish and Settings in the top bar; Flows, Deployment, Intent vs actual and
Ask the map in the navigation; Correct this… in the inspector; Step through and Show on the diagram
on a flow; Two commits and a change summary on Changes; the Ask slot on the Overview. One list,
`web/src/planned.ts`, feeds them all; building one removes its entry and its placeholder. Rule 3
still holds for evidence: a view this repository has no evidence for stays hidden. Placeholders
are not shown in a published site, which is for readers of the documentation, not of archdoc's
plans. The comparison was made against `docs/surface-spec.md`, not against the Claude Design
files, which could not be read at first (no design authorization).

**2026-10-09, later — the Claude Design files read, and the list completed from them**
Once `/design-login` was run, the five surface files (Foundations, Screens, Controls, Topbar,
Themes) were read. They draw fourteen pieces the spec did not list: a plain-language reading of
every interpreted summary, a component page's neighbours diagram, the data it touches and its
outbound calls, its citations and next and previous links, the citation hover preview, the
explorer's lens and share card, the inspector's tabs and history, unresolved and egress counts in
the status bar, the moved tag on the canvas, coverage as a percentage with unresolved grouped by
reason, progress badges in the navigation, copying and downloading a request, and printing with
citations in the margin. They are in the list, `web/src/planned.ts`, each naming its design file;
nine have a placeholder, and five — a hover, a style, a badge — are marked as having none. The
top bar now follows the design's order: Run, Publish, Uncommitted, Settings, then the status pill.
One thing already built did not follow the design and was fixed: interpreted prose on a component
page was italic, where the design underlines it with dots so a mostly interpreted page stays
readable.

**2026-10-09 — The navigation and the Overview follow the design**
Compared side by side with `Surface Screens` at the team's request. Built now, from data the app
already had: the Architecture explorer card at the top of the navigation (containers and
components counted, a box per container in its kind's hue); the navigation in the design's order —
Explorer, Components diagram, Deployment, saved views, Components, Features, Flows, Data model,
Dependencies, Changes, Coverage, Documents, Intent vs actual, then Corrections and Network runs —
with the unbuilt ones in place and marked, rather than in a separate group; a `?` button for the
shortcut sheet; on the Overview the design's stat strip (applications, containers, components,
entities, flows, entry points, external systems), the trust strip in four (coverage, unresolved,
interpreted, egress), the containers sketch with only containers, outlined by kind, what changed
said in names with parts counted under their container, "where to start" with this system's own
numbers, and the Ask slot docked at the foot of every reading page. Two differences are deliberate:
coverage is the share of elements and relationships with no gap, which archdoc measures, not the
design's share of outbound references resolved, which it does not yet; and the component pages in
the tree — each component under Components — are a placeholder (`wiki-tree`), since Immich has 179.

**2026-10-09 — A data-flow view, built from facts (F-16)**
F-16 was out for this phase (`feature-inventory.md`); brought back at the team's request, after
comparing with Archify's data-flow diagrams: stages as columns, labelled arrows, stores set apart.
Archify's agent decides every column, label and PII mark; archdoc keeps its rules instead. The view
is the container view, staged by a rule — an actor is People; an application no other calls but
that calls one is a Client; any other application a Service; data stores and queues Stores;
external systems Outside — so the same model draws the same picture. What an arrow says moves comes
from the code: every query in a container's code is gathered into `Model.Access` (not only what a
flow reaches, which stops at a depth), and the arrow into the store the container's tables live in
names the tables written and counts the ones only read, citing a query of each. Access is its own
list, not edges between components and tables: edges would change the facts every component's
explanation was written from and mark all of them stale. Left for later: what the other arrows
carry, sensitivity labels (which would be interpretation, marked so), the main path, and one
table's lineage — option (b).
*Seen in the app the same night: not what the team meant. The Archify diagrams in question are its
sequence diagrams, and the design's Flow screen — see the next entry. Whether this view stays is
open (`.claude/NOTES.md`).*

**2026-10-09 — The Flows screen: planned, to build later**
What the team asked for is the design's Flow screen (`Surface Screens`, "Flows · assets · arc42 §6";
spec §5.6), drawn the way Archify draws a sequence: one flow, stepped through. Agreed as the plan,
not started.
- **Every flow, main ones first.** One screen shows any of the flows extraction already has (Immich:
  364 — 299 routes, 65 jobs); none is drawn by hand, as Archify's agent does. The index opens on the
  main flows, picked by a stated rule — the most tables touched, jobs queued, listeners reached,
  calls that leave — as the main components view picks sixteen; the rest by search and by
  component, the one-to-three-step ones (Immich: 95) folded. arc42 §6, which picks its eight by width
  alone, uses the same rule. A curated set only, Archify's way, was the alternative, and was not chosen.
- **Phase 1, the screen.** An index (`#screen=flows`) and a page per flow: the design's header
  (the code's own summary as title, else method and path; "traced from" cited; the handling
  component linked), the diagram beside a step list, step-through (buttons and arrow keys, the
  current step in magenta, later ones faded, reduced motion respected, every step in an export).
  Linked from each Features row and from component pages.
- **Phase 2, the diagram.** Lane cards by kind — a class with its component and role, a table in
  teal with its store, a queued job, an event's listener, an unknown target in ochre; a caller lane
  first (a route: the API's clients, from the OpenAPI facts; a job: its queue); arrows styled by
  what the code shows (call, table write or read, queued or emitted, unresolved, cut), with a
  legend; activation bars from call depth; a band per call the handler's service makes, labelled
  with the call; a Simple / Every step toggle that hides self-calls and helpers that lead nowhere
  new, keeping them in the list.
- **Phase 3, on canvas.** The flow over the explorer's component view: its components numbered in
  step order, the rest dimmed.
- **Not drawn, on purpose:** return arrows (the code records no return values), "security" arrows
  (which call is the check would be a guess), prose per step (model-written). The last may come as
  a paid, marked option: `--explain` writing one sentence per band, cited to its steps.

**2026-10-09 — The CLI: what each command may do, said and enforced**
Tried command by command at the team's request. What was wrong was not style: `generate` with no path
wrote into the current directory (it documented archdoc itself that day); `--label` and `--explain`
spent money with no estimate and no confirmation; "explain" meant three things; `scan` still spoke
of Compose only; per-command help failed; reading `history` or `runs` created a database. Decided,
with the team: commands are grouped by what they may do — write (`init`, `generate`, `export`), read
(`status`, `scan`, `show`, `diff`, `history`, `runs`, `serve`), ask Claude (`label`, `explain`) — and
the grouping is enforced. Writing needs an explicit path; reading writes nothing. `label` and
`explain` became commands, so `generate` never costs money: a promise that is easy to trust and to
state in a demo; the old flags are refused with a pointer, not kept working, so the promise holds.
A paid command estimates from the request's size (2.5 bytes a token, answers measured on Immich's
runs), asks at a terminal, and refuses with no one to ask unless `--yes`; `--dry-run` prints the
requests, built by the same functions the real ones are and tested to be equal. `show` answers from
the committed model, so a coding agent can ask what a part is and where that is proven — a first
step towards F-27 that needs no protocol. Exit codes: 0 done, 1 failed, 2 used wrongly.


**2026-10-09 — Supabase's overview: data is not configuration, examples are not containers, and
twelve external systems are drawn**
Supabase's context and container views drew 389 external systems and 59 containers. Almost none of
it was architecture: 336 "systems" were the `url` of each company in the www site's survey and
showcase lists, 759 citations came from Monaco copied into studio's `public/`, and 38 containers
were sample apps under `examples/`. Decided: a URL that is a field of one record among three or
more in a list literal is data, not a setting (`HostRef.Row`); `public/` and `static/` (served as
they are) and `*.min.js` are not read, except in a page with no manifest; RFC 2606's reserved
domains (`.example`, `.test`, `.invalid`) are placeholders. An application under `examples/`,
`example/` or `samples/` is `RoleExample`, not a container, unless nothing else runs; a front-end
package that exports code another package depends on is a library (Supabase's `ui`, `ui-patterns`,
`marketing`, `dev-tools`). With more than 18 external systems, the context and container views
draw the 12 the most containers reach, ranking those seen used over those only configured, then
by citations. The figure says how many it left out, the element tables still list every one, and
`context:all` and `container:all` show them all in the app. Result on Supabase: 28 external
systems (12 drawn) and 17 containers. Immich is unchanged. **Rejected:** folding hosts named like
the system into it. Immich's `tiles.immich.cloud` and `version.immich.cloud` are real services
outside the repository. LayoutVersion 13, and a stored layout is reused only if it places every
element of the view (`render.Places`). Without that check, an unchanged model kept a layout made
for a different cut and drew arrows to boxes that did not exist.

**2026-10-09 — Java and C# are read**
Asked for by the team after the Supabase work. gotreesitter already ships both grammars; the two add
0.85 MB to the binary (47.9 → 48.8 MB). A Java module is found by `pom.xml` (a pom beside a
`build.gradle` is kept, the Gradle file dropped) or `build.gradle(.kts)`, read by pattern; a .NET
project by its `.csproj`, whose SDK says most of what it is. Both readers fill the facts TypeScript
does — annotations and attributes are decorators — so the routes, tables and flows machinery
mostly carries over. What differs, and why:
- **C# imports namespaces, not files.** A file uses the files that declare the types it names: a
  type index over the project, resolved as `ByName`. Usings of the project's own namespaces are
  not imports; others are packages.
- **Addresses live in configuration.** `application.properties`/`.yml` and `appsettings*.json` are
  read for hosts, every profile, as `Source.Settings`; any URL in them is configured, and a
  connection string names its server (`Server=sqlserver,1433` → `sqlserver`).
- **Data models live in class libraries** (eShopOnWeb: entities in ApplicationCore, the DbContext
  in Infrastructure). The table classes of the libraries a service references are read as schema
  files: tables, not components. An EF table's class is the one beside its context — Web's
  `Basket` view component is not the `Basket` entity.
- **Jib/buildpacks publish an image under the module's name**, so a Compose service running
  `acme/shop-vets-service` is tied to module `shop-vets-service` — exact, Java modules only.
- A Spring Boot *starter* names an external system by itself (`spring-ai-starter-model-openai`);
  a Spring Data call through a repository field queries its entity's table, by the method's verb;
  a C# class given an interface is followed into its one implementation. A controller that renders
  views answers a GET with a page, and a service that serves pages is reached by a person.
Measured on spring-petclinic, spring-petclinic-microservices and eShopOnWeb (SHAs in PROGRESS):
the microservices' gateway→customers/visits and genai→vets calls from the code, eShopOnWeb's 14
tables with their keys; Immich and Supabase byte-identical to before. **Not done:** Kotlin; JPA
column names under Spring's snake_case naming; EF fluent configuration (`ToTable`); a call that
leaves for another container as a flow step; Razor markup; Maven/NuGet dependencies matched to
imports.

**2026-10-19 — After the current work: a platform, verifiable wherever it runs**
Raised in review, adopted by the team; discussed 17–19 Oct in `docs/hosted-proposal.md`.
archdoc becomes both a local tool anyone can use and a hosted service, with a business as an aim —
**after** the current state is wrapped up, on a plan of its own. Positioning moves from "the local,
verifiable alternative" to **"verifiable, wherever it runs"**: locality is an option offered, not
the identity. The engine is free under the FSL, the platform closed, in two repositories. First
user: a solo developer who directed an AI rather than writing the code. Readable before complete:
plain answer first, the evidence one step behind. Nothing is built yet, so `product-definition.md`
§7 and `vision.md` §2.2 still stand; both are amended when the platform work starts.
→ `docs/hosted-proposal.md` §8

**2026-10-19 — Code frozen; the platform's stack**
The code is frozen for new features until the platform's development environment exists; setting
it up — the engine's public API, a shared viewer, the repository split — is allowed under the
freeze, since it adds no capability. Backend Go; **Postgres** with the engine's output in `JSONB`,
not MongoDB — the platform's own data is relational and needs transactions, and only the engine's
output has an unsettled shape; pgx, sqlc, goose, and **River** as the queue, inside Postgres;
S3-compatible object storage for sites. Frontend stays **React + Vite**, now with TanStack Router
and Query, Radix and React Hook Form + Zod, as a single-page app — not Vue (a rewrite) and not
Next.js (a Node server to serve search for a few pages).
→ `docs/platform-plan.md`

**2026-10-19 — One app, and systems of several repositories**
After the first platform design round the team found it had designed by adding: plain sentences on
top of the old density, platform screens beside the existing app (every Explore entry linked out to
it), local and hosted drawn as different places, and a menu of up to twenty entries with duplicates.
Decided: **one app** — local, hosted and published share one shell, navigation and set of pages, and
a feature appears only where it can work; a **density budget** for every screen and menu; **plain
names** first; six menu entries and Settings, every existing screen moved rather than cut. And a new
level: a **system** groups repositories, its map shows how they link — cited at both ends, with
version drift — grouped by the user first, suggested by archdoc second, never guessed. The plan's
shared viewer becomes a shared app with an adapter per place.
→ `docs/platform-surface.md` §4, §12; `docs/platform-plan.md` step 2

**2026-10-19 — The platform's data: fingerprints, one transaction, models in the API**
Settled before step 5 so none of it is retrofitted. `JSONB` normalises key order and whitespace,
so a run stores a fingerprint of the engine's original bytes, and the raw `model.json` in object
storage; versions are runs with distinct fingerprints. A run and its River job are created in one
transaction. Repositories carry public or private from the first table. The `JSONB` is the truth;
projection tables only when a query needs them. In the engine's API, `Diff` takes two models and
the SQLite history is optional, since the platform has no clone to diff and keeps history in `runs`.
→ `docs/platform-plan.md` steps 1, 5
*Amended 2026-10-21: two hashes, not one — the bytes' for proof, and the engine's own fingerprint
(`Fingerprint`, F-50) for versions, so local and hosted agree on what a version is. Recorded in
`../archdoc-platform/docs/decisions.md`.*

**2026-10-20 — A static website at the root domain; the Landing leaves the app**
The platform needs pages for strangers — how it works, trust, pricing, docs — that search engines
can find. A static **Astro** site (Starlight for docs) at the root domain holds them, in `site/` of
the private platform repository; the app moves to its own subdomain and stays a pure single-page
app, keeping only **Start** for the link box. Three origins: website, app, generated sites. The
gallery is built with the website by running the engine at pinned commits, so the website needs no
platform. The docs' text lives in the engine repository, versioned with the code.
*Revised the same day: the website has a repository of its own, not `site/` — below.*
→ `docs/platform-plan.md` §7 "The website"; `docs/platform-surface.md` §5.1, §14

**2026-10-20 — SeaweedFS for local object storage, not MinIO**
MinIO's community edition is no longer open: maintenance mode, no published images. Of the
S3-compatible replacements, **SeaweedFS** — Apache 2.0, written in Go, mature, one container with
`weed server -s3`. Garage is AGPL and needs a layout and key bootstrap before first use; RustFS is
the closest drop-in for MinIO but young. Apache 2.0 also matters for piece E, where a self-hosted
install may ship it. Production uses a provider's S3 (open question 5); only the S3 API is assumed.
→ `docs/platform-plan.md` §1, step 4

**2026-10-20 — The website in a repository of its own**
`archdoc-website`, private, beside the engine and the platform. It depends on the engine — the app
package, the CLI, the docs — and on nothing of the platform's; its links to the app are URLs. Its
own repository keeps that true by construction and lets it deploy alone. One rule spans the two
private repositories: the website never runs ahead of the platform's engine version.
→ `docs/platform-plan.md` §2, §7

**2026-10-20 — The development environment: a Dev Container on Docker Compose**
Of three levels — services in Docker, everything that runs in Docker, a Dev Container — the third:
Docker and an editor are all anyone installs. Not one container: the workspace (tools, terminal,
the API under a debugger) is one, and Postgres, SeaweedFS, an egress proxy and the worker are their
own. The worker runs locked down as in production, reaching only GitHub through the proxy, so step
6's lockdown is tested on every local run. It lives in the platform repository and mounts the
folder holding all three; the engine keeps no Dev Container and its CI a bare runner (hard rule 7).
→ `docs/platform-plan.md` step 4

**2026-10-21 — Visibility: the engine public, the platform and the website private**
As the plan intended: the engine is the free product under the FSL; the platform and the website
are closed. For a day the reverse held — the new repositories public, the engine briefly private —
and every flow from the engine would have needed credentials. Private depends on public, never the
reverse, so nothing needs a token to read the engine. The engine was public before this plan, so
step 3 has no review before publishing: what it holds was already readable.
→ `docs/platform-plan.md` §2, step 3

**2026-10-21 — The platform's documents leave this repository; its decisions are logged there**
`docs/platform-plan.md` and `docs/hosted-proposal.md` moved to the private `archdoc-platform`, which
is the source for the three repositories and holds everything confidential. Entries above that point
at either file mean its copy there. From here on this log holds the engine's own decisions; the
product's, the platform's, and those touching more than one repository go to
`archdoc-platform/docs/decisions.md`. `platform-surface.md` stays: it specifies the public app.
→ `CLAUDE.md`, "Read this before anything else"

**2026-10-21 — The engine's public API: one door, the CLI its first client**
The module root, package `archdoc`, is the pipeline's only door. Its types are aliases of
`internal/core`, renamed from `internal/archdoc` so the names do not clash. Strict over minimal: every
command goes through it — not only the four the platform needs — and CI fails if `cmd/archdoc`
imports `internal/`, so the seam cannot erode. The library prints nothing on its own: lines go to a
caller's `Log` writer, which keeps the command's output byte-identical; a paid run asks a caller's
`Consent`, so the terminal prompt stays in the CLI. History is an option, off for a throwaway clone.
`serve` is a public `server` package, so the API never imports `net/http`. A stream of progress
events for the Generating screen is new capability, and waits for the freeze to lift.
→ `archdoc.go`, `generate.go`; `CLAUDE.md`, package map

**2026-10-21 — One app, a Source per place, capabilities instead of a mode flag**
`web/` is an npm workspace: `@archdoc/app` holds the shell and every page; `host` is the build the
binary embeds. The app reads every value through a Source its host gives it — by the paths of archdoc
serve's API, so screens barely changed, and the platform's hosted Source answers the same paths per
repository. Typed methods per endpoint were the alternative: a clearer contract, but every call site
and every adapter rewritten now. The nine checks of `published` became named capabilities — history,
edit, runDetails, plans, links, place — so a feature asks what the place can do, never which place.
Structure only: the §4 redesign, and TanStack Router with it, wait for the freeze to lift.
→ `web/README.md`, "Places and capabilities"; `web/app/src/source.ts`

**2026-10-22 — A system: a folder of repositories, linked by what their manifests prove**
The system level (platform-surface §4.6) starts with code links: one repository's manifest requiring
a package another's manifest names — exact names, cited at both ends, never guessed; images, calls,
contracts and distribution later. Every manifest's name and requirements go into the model as
`manifests`, outside the fingerprint, so no repository gains a version for it; Go's requirements are
read now, but kept out of the dependencies page, where unread Go code would show every package as
never imported. A system is the documented repositories directly inside a folder, served by `archdoc
serve` with each repository's API under `/repos/{name}/`. Drift is counted by git from a pinned
commit or tag to the documented one — the store's second use of git. Home waits: locally it needs a
process that knows more than one folder.
→ `internal/system`; `internal/serve/system.go`; `web/app/src/screens/SystemMap.tsx`

**2026-10-22 — Home on this machine: a list in the user's configuration folder**
`archdoc home` serves every place this machine remembers, each under `/at/{id}/` as `archdoc serve`
would serve it alone. The list is a file in the user's configuration folder, never a repository:
what someone looked at is theirs. The command keeps it — `generate` adds a folder, `serve` and
opening from Home record each repository's version then, which "changed since you last opened it"
counts from — and the library never does, so the platform's worker writes nothing to its home. A
second command over `archdoc serve` with no path, which already means this folder. With one place
there is no Home (§5.3): it opens that place. Generating from Home waits for updating from the app.
→ `internal/recent`; `internal/serve/home.go`; `web/app/src/screens/Home.tsx`

**2026-10-22 — Ask and "Did it build what I asked?": the facts chosen locally, every request agreed to**
Both run in the local app on the person's own key, on the model `--explain` uses, and absent on the
website until accounts decide whose key pays. What is sent is chosen without a model: the parts,
routes, tables and calls that share the question's or requirement's words, at most forty — and a
question that names nothing here is answered "nothing to cite" without asking. Each request shows
what it sends and roughly what it costs, and goes only when agreed to; answers are remembered in the
local history by what was asked, so asking again is free. Ask runs at low effort, a plan check at
medium — one request for the whole plan. Plans follow D-9 (b): the person names the files, in
`.archdoc/plans.json`; hard rule 2 keeps its scope.
→ `internal/semantic/ask.go`, `intent.go`; `internal/serve/ai.go`; `web/app/src/screens/Ask.tsx`, `PlanCheck.tsx`


**2026-10-23 — `archdoc mcp`: the agent's questions answered locally, the protocol written by hand**
A coding agent asks what a person asks `show`, `status` and the app's Impact — so `archdoc mcp`
offers exactly those, as six read-only tools that print what the CLI prints, read from the committed
model: nothing written, no model asked, no connection. One repository per server, started by the
agent where it works. The protocol is written by hand rather than with an SDK: an agent's stdio
server needs four methods, and the SDKs carry HTTP transports that would put an HTTP client outside
`internal/semantic` (hard rule 3) — a library has to spare us something hard (stack-decision §2.3).
An agent names classes, which the model holds only as flows' participants, so `show` and `impact`
answer for a class too.
→ `cmd/archdoc/mcp.go`, `mcp_tools.go`; platform-surface §5.7

**2026-10-23 — The GitHub Action: built from its own source, one comment, offline**
`action.yml` at the root, so a workflow names `cruzambrociogl/archdoc@<version>`: on a pull request,
what merging would change in the architecture (base against the merge commit checked out), on the
run's summary and — when asked — as one comment, edited as later pushes change it; `check` fails
when the committed model no longer matches the code; `site` generates and builds the site. Until
there are releases (not before the presentation) it builds archdoc from its own checkout, the web
app only for a site. Its work is a script (`action/run.sh`) that runs locally too; CI runs the Action
itself on a fixture. Never `label` or `explain`: a key in CI is the owner's decision, later.
→ `action.yml`, `action/run.sh`; `.github/workflows/ci.yml` (Action); hosted-proposal B

**2026-10-23 — Arranging anywhere, saving where the app can write; links leave in a new tab**
S-6 made arranging the live app's alone. Reading a crowded diagram needs it everywhere, so a box, or
a boundary by its name, can be dragged on a published site and on an older version too; only the
latest version in `archdoc serve` writes `layout.yaml`, and elsewhere a move stays on that screen.
Each move can be undone and redone, and a padlock (a per-viewer choice, in browser storage) keeps
every box in place. A boundary is held by its name only: draggable whole, the system's covered the
canvas and turned every pan into a move. A link to the repository host — a citation, a document's
link — opens in a new tab, so the docs stay open; the editor's link opens where it is.
→ `web/app/src/screens/explorer/Explorer.tsx`, `scene.ts`; `ui/Cite.tsx`, `ui/safeMarkdown.ts`; surface-spec S-6, §11.2

**2026-10-30 — A common table expression is not a table**
Kysely's `.with('cte', (qb) => …)` names a query that later calls read as if it were a table, so
Immich's flows and accesses held tables that do not exist: `cte`, `agg`, `mapping`, `shared`, `res`,
`today`, `duplicates` — 16 queries. A name a method's `.with` or `.withRecursive` declares, by string
or by callback, is the CTE's everywhere in that method except inside its own definition, where it
still means the table it shares a name with: `.with('album', (db) => db.insertInto('album'))` keeps
the write. Inside a recursive CTE the name is always the CTE. Nothing else changed on any subject.
→ `internal/code/script.go` (`commonTables`); `TestCommonTableExpressionsAreNotTables`

**2026-10-30 — A registry lists what it imports; it does not use it**
Immich's `services/index.ts` imports every service to export one array for NestJS to provide; its
repositories, controllers and commands are listed the same way. Counted as imports, those four files
"used" almost every component: 133 of the server's 1,694 uses. A file whose top level is only imports
and exports made of imported names is a registry, cited at its export, and its imports draw no uses.
A re-exporting index is not one: its importers do use what it re-exports, and the chain is kept until
imports can be resolved through it. Only Immich changed among the subjects.
→ `internal/code/script.go` (`registryOf`), `core.SourceFile.Registry`, `internal/model/components.go`

**2026-11-01 — A command is followed; a page calls the routes its generated client names**
A command a class runs is followed from its run method, as a route is from its handler: Immich's 13
server commands now reach the tables they change, through `CliService`. One a builder declares
(`program.command('upload')`) names no method and has no flow. A page has no handler, but a client
generated from an OpenAPI document names each function after an operation's `operationId`, and the
operation is a route the code declares: a page whose own files import `getAllAlbums` from the client
calls `GET /api/albums`. Each step cites the call where a function makes it, the import otherwise, and
names the operation's line. The components a page uses are not read: pages share them. Immich: 31 of
55 pages, through `@immich/sdk`. Facts now hold the names a TypeScript import brings in (types left
out) and each operation's `operationId` at its line. No other subject changed.
→ `internal/model/flows.go`, `internal/model/api.go` (`pageCalls`), `internal/code/script.go` (`importedNames`), `internal/extract/api.go`; `TestFlowsFollowCommands`, `TestPagesCallRoutesThroughAGeneratedClient`

**2026-11-01 — What a job leads to is followed**
Immich's processing pipeline was missing from its flows. `JobService.onDone` queues the next job in a
switch on the finished job's name: after thumbnails, faces, smart search, OCR and video encoding. The
metadata job's flow also ran out of steps before the event that queues the file move. Now a job
queued in a switch case records the case, and the job that case is for ends its flow with the step,
matched by name. A cut flow keeps what its handler hands on: the jobs it queues, and the events it
emits with what their listeners queue. A call a class makes on itself is kept only if it leads
somewhere, as a function's already was; at the depth limit, one that plainly cannot is dropped
instead of cutting the flow. Immich: upload → metadata → file move → thumbnails → faces, video, OCR,
smart search → duplicates, in the facts; 492 fewer steps, cut flows 69 → 44, no flow lost a table or
job, 18 more reached. eShopOnWeb's eight one-arrow flows, an endpoint calling its own `HandleAsync`,
are gone; petclinic loses a validation helper.
→ `internal/code/script.go` (`caseOf`), `core.Mention.Case`, `internal/model/flows.go` (`queuedAfter`, `whenDone`, `handOffs`, `leaf`, `leadsOut`); `TestJobsQueuedWhenAJobIsDone`, `TestCutFlowsKeepWhereTheyLead`

**2026-11-18 — The local version is one command: `archdoc`, in the project**
> **Partly replaced on 23 Nov** (below, "`archdoc` opens the app; `archdoc .` documents a folder"): the
> bare command no longer works out where it is, and `library`, `init`, `show` and the other reading
> commands are gone into the app. One archdoc per machine, `restart`, `.archdoc/` only and AI never
> automatic still hold.
Installing and using archdoc should take no configuration. A bare `archdoc` documents where it is
run and opens the app; the subcommands stay for scripts and anyone who wants the flags. Some
configuration is given up for that.
- **It writes only `.archdoc/`.** That holds the model the app reads. The Markdown documentation in
  `docs/architecture/` is written only when asked for, by `archdoc generate` or from the app, so a
  first look does not leave a dozen new files in the person's working tree.
- **It finds the project.** Run in a subfolder, it moves up to the git root. Run in a folder that
  holds several repositories, it opens Home with all of them.
- **There is one archdoc per machine.** A second `archdoc`, in another project, adds that project to
  the one already serving and opens its page, instead of failing on port 7474.
- The bare command is the one exception to "the commands that write need a path". The subcommands
  keep the rule.
- AI is never part of the one command. The app's *Update with AI* becomes *Enrich with AI*, a
  deliberate step that still says what it sends and costs first. The key stays in
  `ANTHROPIC_API_KEY` and nothing stores it.
- `archdoc update` and `archdoc uninstall` are added. Connecting a coding agent in one step
  (`archdoc connect claude`) is on hold.
- **Built the same day.** `archdoc.Locate` finds the place; `GenerateOptions.DocsIfThere` writes the
  documents only where they are; the app's updates use it too, and the Documents screen writes them
  on request. Home's server is the machine's archdoc. It records itself in the user's configuration
  folder (`running.json`), takes any free port when another program has 7474, and stops when
  `archdoc restart` asks. That request goes to 127.0.0.1 only, from `internal/serve`, the package the
  network boundary already lets serve: no request leaves the machine.
- **Home here is the library.** Nav F calls a project's first page Home, so this machine's list of
  projects is the *library*, and `archdoc home` is `archdoc library`. It is there with one project
  too, which reverses platform-surface §5.3's "with one repository there is no Home" for this
  machine: the library is where the next project appears.
- `update` and `uninstall` wait: nothing is published to update from yet.

**2026-11-18 — The record: what archdoc made, in one file, for a site built elsewhere**
A site could be built only where the repository is: the coverage report, the documents, what
rules.yaml did and which of the person's sections exist all come from it. `archdoc export --record`
writes `.archdoc/record.json` instead — the model, the coverage report, the documents archdoc wrote,
those two answers, the commit, the remote and the diagrams' arrangement — and `BuildSiteFromRecord`
builds the site from it with no checkout: the same server answers, and the diagrams are drawn from
the model as generate draws them, so the two sites match file for file (`record_test.go`). Not the
facts: they carry far more of the code's own text (Immich: 13 MB against a 2.5 MB record). Every
string in the record's model is bounded to `MaxExcerpt` (300) characters — nothing on Immich reaches
it. `ReadRecord` reads one from anyone: format first, then strictly, the commit and remote in
archdoc's own forms, the model validated. `RecordFormat` follows the model's shape, which a test pins.
→ `record.go`; `internal/serve/export.go` (`ExportFrom`, `Captured`); `cmd/archdoc/export.go`

**2026-11-18 — The system explained: Interpret, from facts, in two requests**
`archdoc.Interpret` explains a whole system: a thesis, its features, concepts and areas, up to three
key scenarios told through the background work they set off, and a review — each claim citing facts
and marked. Rules seed the groups (a table with its audit table; components with the plumbing as one
seed; entry points joined across kinds, so a feature cannot be drawn by container); Haiku names and
merges the seeds, never splitting one; Sonnet writes from a summary of the groups. *Same day: Haiku
writes too (below).* Facts only, no
code. Nothing is sent back for repair: an unknown ID, a seed left out, a citation that resolves
nowhere and a scenario whose steps go backwards are fixed in code and counted. Before sending, the
Consent sees both requests and an upper estimate (Immich: about 8¢; measured, about 5¢); a cap
refuses a run estimated above it. The rules and the two requests are a port of experiments run in
Python; on Immich, the Go requests match them, the writing request byte for byte. No CLI flag yet,
and no file written: the caller keeps the result.
→ `interpret.go`; `internal/semantic/interpret*.go`

**2026-11-18 — The explanation is written by Haiku, not Sonnet**
Measured on three repositories (Immich, petclinic's microservices, a 21-line script), Haiku 5.5's
writing matched Sonnet 5.5's — the same thesis, a fuller upload scenario on Immich, review points
Sonnet missed — at a twentieth of the cost: Immich's first read about 1¢ instead of 5¢, a small one a
fraction of a cent. Haiku slips more, so three repairs were added in code, each counted: an ID it
shortened (`job:AssetDelete`, `route:POST /api/assets`, `web/workflow`) made whole when it matches one
fact alone; two scenario steps it started at the same flow step merged; the review cut at eight points.
On Immich they bring 12 of its 14 points through instead of 9. Haiku has no server-side refusal
fallback, so none is sent to it. Sonnet stays a choice: `InterpretOptions.WriteModel`. One run each, so
how much Haiku varies between runs is not measured.
→ `internal/semantic/interpret.go`, `interpret_fix.go`; `interpret.go`

**2026-11-18 — `archdoc interpret`; a note on each diagram; the answers' order kept**
- **The command.** `archdoc interpret <path>` runs inside Generate, as label and explain do: its
  Consent is asked with theirs, before anything is written, and its two requests go out only once
  the documentation is written, so a failed explanation costs the documentation nothing. The result
  is kept in `.archdoc/interpretation.json` (committed, like the model), with the architecture's
  fingerprint: an unchanged architecture is not asked about again unless `--again`. Every request is
  in the run log. `--model claude-sonnet-5-5` writes on Sonnet; `--cap` refuses a run estimated above it.
- **What to notice.** The writing request lists the diagrams the app draws and asks for one or two
  sentences on what to notice in each, cited like any claim; a note for a diagram that does not exist,
  a second for one diagram, or one citing nothing that resolves is dropped. A diagram named by its
  title is taken for its name.
- **Order.** Structured outputs are written in the order the schema lists the fields, and a Go map
  sends them alphabetically — the thesis last, after the notes. In two of six measured runs Haiku left
  it empty. The schemas are now sent in the order written (the thesis first, a sentence before what it
  cites), and an empty thesis is asked for once more, paid for; twice empty, the run fails.
- **Measured** (Haiku, three runs each on Immich, petclinic's microservices and the small script):
  about 1¢ a run on Immich, a third of a cent on petclinic, a tenth on the script. Between runs the
  concepts agree at 0.70–0.84 and the areas at 0.58–0.75; the features vary more (0.38–0.46: the
  same features, cut differently). With the order fixed (three more runs on Immich), no thesis came
  back empty; the notes fell to one to three a run, and one run of three had many unresolved citations.
→ `generate.go`, `interpret.go`, `cmd/archdoc/paid.go`; `internal/semantic/interpret*.go`

**2026-11-18 — The explanation's citations: groups get IDs, and four more slips repaired**
Raw answers from Immich (kept by `archdoc interpret`'s run log) showed what still failed after the
earlier repairs: Haiku cites archdoc's own groups by name — "area:Shared foundation", "system:Albums",
"Photo and video library" — since the summary gave them none to cite. Each concept, area and system
in the summary now carries an ID (`concept:N`, `area:N`, `system:N`, a feature in the result as
`feature:N`), and a group cited by a name no other group shares is taken for its ID. Also repaired:
a diagram's name cited for the part it draws (`component:svc:immich-server`), a seed's whole line
copied for its ID ("asset (with asset_audit)"), and a flow's ID with words after it ("…, then
background jobs"). Three runs through `archdoc interpret` on a copy of Immich (3.2¢): one citation
dropped in all, every review point and note kept; replayed with the last two repairs, every concept
placed and two or three scenarios of three kept — the rest dropped for steps that go backwards.
→ `internal/semantic/interpret_fix.go`, `interpret_input.go`

**2026-11-18 — The app shows the system explained**
The shared app reads the explanation at `/api/interpretation` — only for the version whose architecture
it explains — and shows Home's tour, the review, features by purpose, scenarios on one player (played
on the parts, as a sequence, as steps; the step in the address), the C4 dynamic diagram, what to notice
beneath each diagram, the areas of the divided container, and which features and scenarios cross a part.
Without an explanation each view says so and the facts' version stands in. What it lights follows the
engine's rules over the facts, ported, not new ones: a table sits in its container's one relational
store, a job in its one queue store. `test/explained.browser.mjs` checks it in Chrome against the
explanation the server holds.
→ `web/app/src/screens/explained/Explained.tsx`, `web/app/src/explain.ts`, `internal/serve` (`/api/interpretation`)

**2026-11-19 — Go is read: each program a container, each package a part**
archdoc documented itself as a NestJS shop: its own Go was not read, and its test fixtures were taken
for the system. Now:
- **testdata is never the system.** Discovery, the Compose search and the code reader skip it — Go's
  convention and its tools' — so a fixture's Compose file or manifest no longer names or shapes it.
- **Each main package is an application**, named by its folder: one module often builds several
  programs, deployed apart (`cmd/api`, `cmd/worker`). Its role is judged from its own files, each at
  its line: a command-line framework, a web framework, a server it starts itself, River's jobs, then
  its arguments. A program under `scripts/`, `tools/`, `hack/`, `docs/` or `experiments/` is tooling.
  The module stays as a library, for what requires it by its path.
- **Its code is the main package and every package of the module it imports**, followed by import.
  A package is a directory, Go's own unit, so each is a part; the root package is named as it is
  imported. An import is tied to the file declaring what the importer uses of it.
- **Read with Go's own parser** (`go/parser`), not a tree-sitter grammar: exact, and already in the
  binary. The go tool's folder rule applies, not the other languages' — a package may be called build.
- **Routes** from net/http's ServeMux (method patterns included), chi, gin, echo, fiber and
  gorilla/mux, with group prefixes written in the same function; the handler by package, type and
  method, its doc comment's first sentence as its summary. **Commands** from cobra, urfave/cli, a
  table of the program's own and a switch on its first argument. **Jobs** from River: the kind a
  type's `Kind()` returns, worked by a `Work` method, where the program registers that worker.
- **A module's SQL schema** is a program's when it reaches the package keeping it, or talks to a
  database at all; one that does neither has no tables. Two programs on one database both show them.
- Every other test subject's model is byte-identical before and after.
- Not yet: periodic jobs scheduled through a helper; routes mounted from another function (chi's
  `Mount`, a ServeMux under `StripPrefix`). Flows: the entry below.
→ `internal/extract/golang.go`, `internal/code/golang.go`, `internal/model/code.go` (`goEntries`),
`internal/model/components.go` (`goPackages`), `internal/model/dependencies.go` (`goRequirement`)

**2026-11-19 — Go flows: calls tied by the types the code states**
A Go route's, job's or command's flow follows the program's own calls, tied as the compiler ties
them as far as the code says: s.store.Finish(…) is Store.Finish because s is the receiver, a
*Service, whose field store is a *store.Store. A local takes the type of what it is given — a value
made in place, a constructor's first result — an interface the one type of the program with all its
methods, and a promoted method its embedded type's. What the code does not state (a value from a map,
a function passed in) is not guessed. Steps end at the tables a function's SQL names — a string of
SQL, or a constant holding one, as sqlc generates them: INSERT INTO writes, UPDATE updates, DELETE
FROM deletes, FROM and JOIN read; a WITH's names, functions in FROM and IS DISTINCT FROM are none —
at the jobs it queues (a River job's arguments made in place; one another program works says
which), and at requests to an address made at run time. The same tables feed the data view's access.
- A type is a lifeline, a package's functions share one. A call within a part is a step only if it
  leads beyond it — a table, a job, a request, another part — so a package's small helpers drop out.
- A step repeated under the same call is drawn once; under another call it is kept: every query of a
  sqlc Queries is one lifeline's, and which query reads which table is the point.
- A function written inside another is its own Func — a route's handler often is — and what it does
  counts for the one it is written in too: a goroutine's or a transaction's callback is its work.
- The depth (4) and length (40) are the other languages'. archdoc's own commands run its whole
  pipeline and reach the length; a service's routes mostly fit.
→ `internal/code/golang_flow.go`, `internal/model/flows_go.go`; `TestGoFuncsFollowTheTypes`, `TestSQLTables`, `TestAGoFlow`

**2026-11-19 — A schema several programs read is drawn once, in their database**
A Go module's migrations are reached by every program that imports the package keeping them — a
platform's api, worker and seed — and each drew the same tables as its own: three data views of one
schema. A table read from one file is one table. Its home is the relational store the programs keep
it in, when every one of them that connects to one connects to the same; else the first program.
Each program still finds the tables by name, so its flows and queries are unchanged, and its access
still says which program writes what. The data view's key calls its arrows foreign keys, and its
Mermaid line names the key's columns, optional when every one of them may be empty.
→ `internal/model/data.go` (`shareTables`), `internal/render/views.go`, `figure.go`, `mermaid.go`; `TestSharedSchemaIsDrawnOnce`, `TestDataViewKeysAndLines`

**2026-11-19 — A boundary is reshaped by its edge; what is saved is still where the boxes are**
A sparse component view comes out of the engine as tall columns, and making it wide meant dragging
every box. Pulling a boundary's side now lays out what it holds again in rows that fit the width
(its top or bottom: columns that fit the height), in the order they were read, so what sat together
stays together; a boundary inside moves as one piece with its boxes. The boundary keeps no size of
its own: a stored size would disagree with its boxes the moment one moved. So `layout.yaml`, the
engine's `arrange.Apply` and every renderer are unchanged — a reshape is many moves made at once, one
step to undo. Rejected: a per-view "left to right" switch, which re-runs the layout — less control,
and a new saved setting. A data-flow stage is not reshaped: its columns are kept in step.
→ `web/app/src/screens/explorer/scene.ts` (`reshapeStart`, `reshape`), `parts.tsx`, `Explorer.tsx`; `test/reshape.test.ts`

**2026-11-20 — The record's site test leaves out when each was built**
`TestASiteFromTheRecordIsTheRepositorysSite` failed about one run in two under `-race`: a version's
model says when it was made — the repository's when the test documented it, the record's when its
site was built — and the two fell in different seconds. The test already set the timed files aside,
as "the same content but for when each was built"; a model file's `created_at` is now set aside too.
No output changed. 0 failures in 12 runs, from 6 in 12.
→ `record_test.go`

**2026-11-23 — `archdoc` opens the app; `archdoc .` documents a folder**
The user found the bare command's "work out where I am" too hard to get used to, and asked for fewer
commands, each always doing the same thing, with the rest as buttons in the app. The plan is the
platform's `docs/local-version.md`; this is its first step.
- **`archdoc`** opens this machine's archdoc on the projects list, wherever it is run; it documents
  nothing. **`archdoc .` / `archdoc <path>`** documents that folder — a repository, or each one in a
  folder of them — and opens it; with nothing to document, or in the home folder, it says so and
  opens the list. A name that looks like a path but is no folder is an error, not an unknown command.
- **It runs in the terminal, like Expo:** a panel with the address, the number of projects and
  whether this terminal has a key; `o` opens the browser, `q` or Ctrl-C quits. No service: a service
  would need the key stored, and the key stays `ANTHROPIC_API_KEY`.
- **A second terminal joins** the running archdoc, and says so when it has a key the running one
  lacks (`running.json` now records whether it has one). **`restart` asks first** when the running
  archdoc is updating or explaining something: it asks it, through the gated `/api/machine/busy`,
  for the locks its own process holds.
- **The first documenting run creates `.archdoc/rules.yaml`** and says once what `.archdoc/` is and
  that it can be committed or ignored — archdoc never writes `.gitignore` itself.
- **Removed:** `library`, `init`, `scan`, `show`, `history`, `runs`, `label`, `explain` — each now
  answers where its work went in the app. Kept for CI, out of the short help: `generate`, `export`,
  `status`, `diff` (`archdoc help ci`). Hidden: `serve`, which archdoc's own development and browser
  tests use, and `interpret`, until the app can explain the whole system.
- Messages that named the removed commands, in the engine and the app, now point to Enrich with AI
  or the app's pages.
→ `cmd/archdoc/open.go`, `cli.go`, `main.go`; `internal/serve/machine.go` (`Busy`, `Key`), `home.go`; `read.go` (`ErrNothingToDocument`); `TestTheMachineSaysItsKeyAndWhatItIsDoing`, `TestBareArchdocDocumentsNothing`, `TestTheHomeFolderIsNotAProject`, `TestTheFirstRunCreatesTheCorrectionsFile`

**2026-11-23 — The app explains the whole system, forgets a project, and says archdoc stopped**
The second step of the local plan (the platform's `docs/local-version.md`): what the removed commands
did, as buttons.
- **Explain the whole system** is a third choice in Enrich with AI, beside the descriptions and what
  each part does: Generate's `Interpret`, through the app's update, shown first with its two requests
  and cost like the others and sent only within what was agreed to. Already explained for this
  architecture, it is not offered, and the menu says so. A page with no explanation has *Explain it
  with AI…*, which opens that menu. `archdoc interpret` is removed, and with it the CLI's last paid
  run: its `--model` (Sonnet) and `--cap` are given up locally.
- **Remove from the list**, on each project's card, asked once on the card: the list only
  (`recent.Forget`) — the folder's `.archdoc/` stays and `archdoc .` there brings it back. Behind the
  session token like every action; refused while the app is updating that project.
- **archdoc stopped**: on this machine, nothing answering means archdoc was quit, so the band says
  so — "archdoc stopped at 14:02. Run archdoc in a terminal: this page reconnects on its own." —
  and the page stays readable. The projects list reads itself again every few seconds, so it shows
  the band too, and a project documented in a terminal appears without a reload.
- `scan --considered`, removed in the first step, is not lost: the app's coverage page lists every
  file discovery looked at and why it was or wasn't used.
→ `internal/serve/update.go` (`Run.Interpret`), `home.go` (`/api/home/forget`), `machine.go` (`busyIn`); `server/server.go`; `internal/recent` (`Forget`); `web/app/src/shell/Update.tsx`, `Notice.tsx` (`downNotice`), `HomeSite.tsx`, `screens/Library.tsx`; `TestTheAppsUpdateIsGenerate`, `TestHomeServesEveryRememberedPlace`, `TestForgetTakesOnePlaceOff`

**2026-11-23 — Projects: the list redrawn, Add a project with archdoc's own picker, Share with your team**
The third step of the local plan (the platform's `docs/local-version.md`). The user settled the name:
the library is **Projects**, as on the platform — a project's first page keeps "Home".
- **The list is drawn after the platform's Projects screen**, without its organisation and people:
  the question, one sentence, *+ Add a project*, and a card each — name, Repository or System, its
  path from `~`, the status lines as before, and Open, Update, Show in folder, Share with your team,
  Remove from the list. Update on a card updates each repository through its own page's endpoint
  and follows it there.
- **Add a project** is archdoc's own folder picker: a web page cannot learn a folder's path. The
  machine's archdoc lists folders from the home folder down — never above it, hidden ones left out —
  marking git repositories, folders holding several (added as one system) and what is on the list;
  the chosen one is documented as `archdoc <path>` documents it (an `Adder` package server gives
  `internal/serve`), then opened. Behind the session token, as every action.
- **Show in folder** opens the system's file manager on the project's folder.
- **Share with your team** links each repository to the platform's `/o/new/project`, filled in from
  its remote (GitHub, GitLab or Bitbucket; another remote is said, not linked). The platform's address
  is `ARCHDOC_URL`, as CI's publishing reads it; until archdoc is published it defaults to the
  platform in its Dev Container, and becomes the published address at the first release.
→ `internal/serve/projects.go`, `home.go`; `server/server.go` (`add`); `web/app/src/screens/Projects.tsx` (was `Library.tsx`), `shell/HomeSite.tsx`; `TestThePickerListsFoldersFromHomeDown`, `TestAddAProject`, `TestShowInFolder`, `TestShareNamesTheRepositoryOnItsProvider`, `TestAddingAProjectDocumentsAndRemembersIt`

**2026-11-23 — `archdoc mcp` is registered once; the texts say the local version as it is**
The fourth step of the local plan (the platform's `docs/local-version.md`).
- **One registration for every project**: `claude mcp add --scope user archdoc -- archdoc mcp`. Started
  without a path, it answers for the repository around the folder the agent starts it in, found as
  `archdoc .` finds it; an undocumented one answers "run archdoc . there first", in the agent's reply.
- **The skill relies on MCP.** Its fallback to `archdoc show` went with `show`; without MCP an agent
  has `status` and `diff`, and is told never to run `archdoc` or `archdoc .` itself — they keep
  running in the terminal and would hang it.
- **The texts**: the README (commands, a walkthrough with real output from Immich, the app's pages by
  their names now), `web/README.md`, the CHANGELOG, `how-it-works.md`, a note under the catalog's
  `SUR` table, the Action's comment, and the platform's `how-to-use.md`. The design documents keep
  the commands they were written with.
→ `cmd/archdoc/mcp.go` (`mcpRoot`), `mcp_tools.go`, `cli.go`; `skills/archdoc/SKILL.md`; `README.md`; `TestMCPFindsTheRepositoryAroundItsFolder`

**2026-11-24 — A local model, through an adapter in the engine, not a gateway**
The user asked whether a local model (Qwen, DeepSeek) could answer in Claude's place, and chose an
adapter over pointing the Claude client at Ollama's Anthropic-style API (it would not be held to the
schema, effort or fallbacks archdoc sends) or a gateway such as LiteLLM (one more process for a
person to run, hiding whether the schema was enforced and how tokens were counted).
- **`semantic.New` chooses**: `ARCHDOC_MODEL_URL` set sends every request to an OpenAI-compatible
  server, as `ARCHDOC_MODEL`, with the schema as `response_format` `json_schema` — the constrained
  decoding Ollama, LM Studio, llama.cpp and vLLM apply. Unset, Claude, as before. Everything above
  `Completer` — prompts, retries, citation checks, the validator — is unchanged.
- **Said, not assumed**: runs are reported, logged and priced under `semantic.Answering`'s name, so
  a run log never says Claude wrote what a local model did; the local model costs a known zero; the
  app's "Sends … to" names it (`semantic.Destination`); a local model counts as able to run AI.
- **The Recorder wraps the local client's transport**, so *What left this machine* holds those bytes
  too — still `internal/semantic`, the network boundary unchanged.
- **A cut prompt is refused**: Ollama truncates a prompt beyond its context window and answers
  anyway. More than ten bytes per token read means it was cut.
- **Reasoning in `<think>` tags is dropped** from the answer. The hosted platform keeps Claude.
- **Measured the same day** (the platform's `docs/experiments/2026-11-24-local-models/`): the whole
  system explained by gpt-oss:20b and qwen3:14b on a 24 GB Mac, on the three repositories Haiku was
  measured on — 1–7 minutes a run, free. Neither matches Haiku: claims the facts don't support, a
  grouping that fails on Immich, citations written into the prose. gpt-oss:20b is the better; the
  README recommends it. Offered as a choice labelled so, with Claude recommended.
→ `internal/semantic/local.go`, `egress.go` (`Recorder.Transport`, `Cost`); `generate.go`, `interpret.go`, `status.go`, `paid.go` (`CanAsk`, `LocalModel`); `internal/serve/ai.go`, `update.go`, `machine.go`; `cmd/archdoc/open.go`; `web/app/src/api.ts`, `shell/Update.tsx`, `screens/Ask.tsx`, `PlanCheck.tsx`; `TestALocalModelLabelsLikeClaude`, `TestAPromptCutByTheContextWindowIsRefused`, `TestTheEnvironmentChoosesTheLocalModel`

**2026-11-24 — Ollama through its own API, told the context window**
The plan's Enhance with AI (the platform's `docs/local-version.md` §14.4): nobody should have to start
Ollama with a larger window. Its OpenAI-style API cannot take one, so the adapter looks once at the
server (`/api/version`, then `/api/show` for the model's own context length) and, for Ollama, sends
`/api/chat` with the schema as `format` and `num_ctx` sized to the request: its prompt at about three
bytes a token plus its answer, rounded up to a power of two from 8,192 — so a run's requests mostly
share one size and the model is not reloaded between them — and never more than the model holds. The
look carries nothing from the repository and is not in the run log. Checked on the user's machine:
plain `gpt-oss:20b` loaded at 32,768, the small script explained in 45 s. Any other server is asked as
before.
→ `internal/semantic/local.go` (`server.look`, `contextWindow`); `TestOllamaIsToldTheContextWindowItNeeds`, `TestTheContextWindowIsSizedAndCapped`, `TestARequestLongerThanTheModelHoldsIsRefused`

**2026-11-24 — Where AI runs: remembered for the machine, the environment over it**
The plan's Enhance with AI (the platform's `docs/local-version.md` §14.4). `semantic.Current` is where
AI runs: `ARCHDOC_MODEL_URL` first (*environment*), then the app's choice in `settings.json` in archdoc's
settings folder beside the Projects list (*settings*), then online (*default*). `Choose` writes it, and
refuses while the environment decides. No key is ever stored: online still reads `ANTHROPIC_API_KEY`.
`Look` asks Ollama (`:11434/api/tags`) and LM Studio (`:1234/v1/models`) for their models, a second and
a half at most, carrying nothing from the repository — not a run, not in the run log; the models
measured on 24 Nov come first with their notes. The app reads both at `GET /api/ai` and chooses at
`/api/ai/where`, behind the session token. Each test package that reaches it points the settings file
at a temporary one, so a person's own choice never changes what a test sends.
→ `internal/semantic/where.go`; `internal/serve/where.go`; `main_test.go` in the root, `semantic` and `serve`; `TestWhereAIRunsIsChosenAndRemembered`, `TestTheEnvironmentDecidesOverTheApp`, `TestLookFindsTheLocalServersAndTheirModels`, `TestTheAppChoosesWhereAIRuns`

**2026-11-24 — Enhance again, and Stop**
The plan's Enhance with AI (the platform's `docs/local-version.md` §14.5, §14.9). `ExplainOptions.Again`
asks every part anew, as if nothing were remembered; the memory still takes the new answers in, each
replacing the last about its part. With `InterpretOptions.Again`, which existed, the app's `Run.Again`
is *Enhance again*; without it only what is missing is asked — *Write about the new parts*, which
needed nothing new. **Stop** (`/api/update/stop`, behind the session token) cancels the app's own run:
the request in flight is dropped, and explaining already keeps every answer received before a failed
request, so what was written stays. The page is told `stopped`. A run from a terminal is that
terminal's to stop.
→ `generate.go` (`ExplainOptions.Again`); `internal/serve/update.go` (`Run.Again`, `stopUpdate`); `server/server.go`; `TestExplainAgainAsksEveryPartAnew`, `TestEnhanceAgainAndStop`

**2026-11-24 — What the button shows: each enhancement recorded, each answer its own model**
The plan's Enhance with AI (the platform's `docs/local-version.md` §14.3, §14.9).
- **Found, and fixed:** an answer remembered for a part was stamped with the model set *now*, so after
  moving from Haiku to a local model every remembered answer claimed the local model. `Remembered`
  keeps `model` and `at`; the part's explanation takes its own. A memory from before keeps the old
  behaviour.
- **The model's shape is unchanged.** Putting `at` on `core.Explanation` would raise `RecordFormat`, and
  the platform would refuse records from this engine until its pin moved. The date is local: in the
  memory file, which no record carries.
- **`.archdoc/enhanced.json`**: each run that asked a model, newest first, twenty kept — when, where,
  which models, cost, and what it wrote (descriptions, parts, the whole system). Written even when a
  later step fails, so what was paid for is accounted for; committed like the model, so a clone says
  it too. A whole-system explanation that failed is in the run log, not here.
- **`GET /api/ai/enhanced`** reads files and history only: the enhancements, what AI wrote of the
  latest version by model, whether the whole system explains this architecture, and the parts an
  enhancement would ask about now — *the 4 new parts*.
→ `enhanced.go`; `internal/semantic/explain.go` (`Remembered`); `internal/serve/where.go` (`aiEnhanced`); `TestAnAnswerKeepsTheModelThatWroteIt`, `TestExplainAgainAsksEveryPartAnew`, `TestTheButtonSaysWhatAIWroteAndWhatIsMissing`

**2026-11-24 — Enhance with AI, in the app**
The plan's §14.8 step 3, built from `design/Enhance with AI.dc.html` as the user settled it (§14.9).
- **One button** (`web/app/src/shell/Enhance.tsx`), last in the bar: its faces from `/api/ai/enhanced`
  and `/api/updating` — *new* (filled, ✦), *done*, *N left*, *running* (from the progress the engine
  now reports: "writing what each part does · 12 of 40"), *failed*. It opens the form (from the dry
  run, as before, with `again`), the done state, running with Stop, the failure, and **Where AI runs**
  (`/api/ai`, `/api/ai/where`). The status menu lost Enrich; `NotExplained` lost its link; a part's
  "No description" shows only when the rest is enhanced; Home has `FirstNotice`; the marks band waits
  for the first enhancement on this machine.
- **Checked on the user's machine, not in CI**: petclinic enhanced end to end with `gpt-oss:20b`
  through the app in headless Chrome — 8 minutes, free; Stop part-way, then *Write about the part
  left* (one part, a minute). Two fixes came of it: "N new" read as "added since" for a part the model
  had not answered (now *N left*, "added since, or not answered last time"), and the time estimate
  now counts what is asked (about 20 s a part with gpt-oss:20b) rather than a flat five minutes.
- **Not as drawn**: on a phone the button stays in the bar with its sign alone, and what it opens is
  a sheet from the bottom, rather than moving into the drawer; the platform's *being written* face
  waits for the hosted pipeline to say so.
→ `web/app/src/shell/Enhance.tsx`, `TopBar.tsx`, `Update.tsx`, `Notice.tsx`, `Rail.tsx`; `screens/Overview.tsx`, `Component.tsx`, `explained/Explained.tsx`; `styles/shell.css`, `tokens.css`; `generate.go` (progress); "Enrich" → "Enhance" in every message

**2026-11-24 — The app sees a commit land (behind, as a strip)**
The platform's `docs/local-version.md` §15.2, step 1 of §15.7. `/api/updating`, which the app already
asks every three seconds on this machine, also says `head` — the commit checked out — and `documented`,
the latest version's commit, read by `store.LatestCommit` without decoding a model. When they differ
the notice band shows a status strip, "The code moved on: you're on 5ffb518; these docs are from
1d76b00", with Update and Later; the status pill reads the same live values, where it read the summary
once at load. No false "behind" after an update that changed nothing: `Save` moves the latest version's
commit to the one just read. Update stays the person's click. Checked live on a scratch copy of
petclinic: an empty commit showed within five seconds; Update cleared it.
→ `internal/store/store.go` (`LatestCommit`); `internal/serve/update.go`; `web/app/src/shell/Notice.tsx`, `updating.ts`, `TopBar.tsx`; `TestTheAppSeesACommitLand`

**2026-11-24 — Each request priced on its own; the explain run's model a choice**
Found preparing the platform's measurement (the platform's `docs/local-version.md` §15.4): `Cost` was
given a run's total tokens, and Haiku's long-prompt price (past 100,000 tokens, per prompt) applied to
any run whose requests added up past it. Immich's 155 parts, about 1,000 tokens each, were estimated at
17¢ instead of 3.6¢ — and recorded the same way in the run log and `enhanced.json`. Now `Report.spent` prices each reply as it comes back, and `estimate` prices each
planned request; the whole system's requests were already priced one by one. Sonnet has no such step and
was unaffected. Also `ExplainOptions.Model`, so a caller can ask another model about each part — the
measurement's need, and the switch's.
→ `internal/semantic/semantic.go` (`Report.spent`); `paid.go` (`estimate`); `generate.go` (`ExplainOptions.Model`), `enhanced.go`, `status.go`, `internal/serve/ai.go`; `TestEachRequestIsPricedOnItsOwn`, `TestTheEstimatePricesEachRequest`

**2026-11-24 — Haiku for descriptions and what each part does**
Measured with the user's approval (the platform's `docs/experiments/2026-11-24-haiku-labels-parts/`, 13.1¢):
Haiku against Sonnet on the small script and petclinic, and Haiku on all of Immich. Labels and part
explanations read alike — Haiku keeps closer to the facts, Sonnet adds readings they don't show — at
about a twentieth of the price: petclinic 0.42¢ against 7.67¢, Immich's 155 parts 4.2¢. `semantic.Model`
and `semantic.ExplainModel` are Haiku; Sonnet stays a caller's choice. The one gap — Haiku left the user
undescribed where Sonnet wrote a line unasked — is answered in the label prompt, which now asks for every
actor too; not measured again (a paid run).
→ `internal/semantic/semantic.go`; `TestTokensAreReportedFromTheResponse` (the default's price); README's status example

**2026-11-24 — EnhanceModel: descriptions and parts on a model alone**
For the platform writing all three (its `docs/local-version.md` §15.4): its worker explains from the
model the sandboxed engine wrote, holding the key and never the code, so labels and parts need a
model-only door, as the whole system has `Interpret`. `EnhanceModel(ctx, m, EnhanceOptions)` runs
Generate's label and explain steps on `m` — the same plans, Consents, checks and per-request pricing —
and returns the model, a `Memory` (the label and part memories, opaque JSON the caller keeps per
project) and the `Enhancement`. The model arrives with `rules.yaml` applied, where Generate applies rules
after labels: so `unruled` drops any operation over a value whose provenance is the rules — a person's
correction still wins. A Consent answering `ErrStopped` sends nothing and still applies what was
remembered: a version the allowance stopped reads as the last one written, and fingerprints the same.
Two rules found building the platform's side: descriptions are asked for only while an element lacks one,
and a label run then fills only what had none — a remembered description keeps its words. Otherwise every
version would pay again, and new wording would change its fingerprint and make a version nothing caused.
→ `enhance.go`; `TestEnhanceModelWritesOnAModelAlone`, `TestEnhanceModelStoppedStillRecalls`

**2026-11-24 — The button's platform states, and the strips**
The platform's `docs/local-version.md` §15.7 step 5, from `design/Enhance with AI.dc.html` as §15.8 settled
it. Off this machine the button reads the version's AI state through the Source (`/api/ai/version`,
`usePlatformAI`, asked again every five seconds while it is being written): enhanced, running, *Not
enhanced* (hollow square) for the month or the pause, and *Enhancing failed* (triangle) only where the
answer carries the month — that is, for Admins and Owners; everyone else reads a failure as *Not
enhanced*. Its popover: what was written and by which model; the reason; for Admins and Owners the month in
one line and, when the answer allows, the estimate and *✦ Explain now* (`act('/api/ai/explain')`). No
*Enhance again* there (§15.8). Where the platform says nothing — a published site — the explanation alone
decides, as before. The notice band adds a status strip on the platform for a version without AI,
*Details* opening the button (`enhanceEvent`); the website's repository page adds "main has moved on…"
with *Document the latest*, from `Runs.head`. Notices may carry an `aside`; the local behind strip uses it.
→ `web/app/src/shell/Enhance.tsx` (`PlatformButton`, `usePlatformAI`), `Notice.tsx`, `TopBar.tsx`, `Website.tsx`; `source.ts` (`Runs.head`)

**2026-11-24 — A local model is shown the schema it answers in**
Found on the user's machine: archdoc-platform, enhanced with `gpt-oss:20b`, had no Scenarios. Its run log
showed why: the three scenarios were the right flows, but each story was in `flow` and each flow's raw lines
were copied as `steps`, so every one was dropped ("its flow was not given"). Ollama's and the OpenAI-style
servers' structured outputs constrain the answer to the schema without showing it to the model. Two
changes: `withSchema` adds the schema to a local request's instructions; the write schema's scenario fields
carry descriptions — `flow` only the id after "steps of", `steps` sentences of the model's own, `from` the
step number — and the prompt says the same. Checked twice on a copy of archdoc-platform, free: one
scenario of eight steps, then three, none dropped. A repair in code was not made: the story's sentences
carry no step numbers, and archdoc does not guess which step a sentence starts at. Claude reads the same
descriptions; not measured again (a paid run).
→ `internal/semantic/local.go` (`withSchema`), `interpret.go` (`writeSystem`, `WriteSchema`)

**2026-11-24 — Plan hidden**
The user: "plan implies that the user have worked with plans and we don't have any way to know that, so for
now hide it". `planShown` (`web/app/src/route.ts`) is false: the menu's Plan entry, Home's "See the check"
and the `/plan` address (which opens Home) all follow it. The page, its check and the server's endpoints
stay, unseen, for when archdoc can tell that a person works from plans.
→ `web/app/src/route.ts` (`planShown`), `shell/Nav.tsx`, `screens/home/ReturnVisit.tsx`, `App.tsx`

**2026-11-24 — archdoc may read the project's own README and docs, to explain it**
Agreed with the user for the quality round (the platform's `docs/local-version.md` §16.3): to explain what a
system is for, the model reads the project's README and docs, test names, what its users see, and the first
lines of each handler — each cited at its file and line. archdoc still never writes a person's own file.
`CLAUDE.md`'s rule 2 ("never read them either") changes when this is built, and says what is read and why,
as it says of the plan files a person names today.

**2026-11-24 — The documentation as a PDF, the team's chapters in it**
The user: "it would be nice to be able to download arc42 documentation as pdf". Three choices, each as
suggested: the team's chapters go in; the browser makes the PDF; built straight away. *Download › PDF* on
the Documentation page opens the whole documentation as one sheet over the app — a cover (the commit the
chapters name in their stamp, the date that version was recorded, the PDF's date, "a snapshot"), the
contents with who wrote each chapter, the twelve chapters in order, a page each, and the coverage report —
and the print window opens once the diagrams have loaded. The page's title is the file's name. Not a Go
PDF library: the diagrams stay vector, the text selectable, nothing is added to the binary, and the same
page works in all three places. The team's chapters are read by `GET /api/yours/{file}`: only the seven
files `render.Sections()` names as theirs, a plain file (`Lstat` — never a link), up to 1 MB, served
`no-store`, never written. The published-site export never asks for it, and a site built from a record
refuses it, so no record or site carries their writing (tested); there each chapter says where it is.
Rule 2 now names this read. The stubs and the index say "never changed" instead of "never read".
→ `internal/serve/serve.go` (`yours`), `web/app/src/pdf.ts`, `screens/DocumentPdf.tsx`, `screens/Documents.tsx` (`Download`), `styles/page.css`; `internal/render/stubs.go`, `index.go`

**2026-11-25 — Ask is a conversation; "What left this machine" is "What was sent to AI"**
The user, on Ask in the rail: a progress indicator while the answer is written, like the documentation's;
follow-ups as a chat in the rail, each still confirmed; and the runs page's name and its links. Built:
each question is the person's, set right, with its confirmation (Ask, or Cancel, which puts the words back
in the box), then what is happening — the facts chosen, "Writing the answer with … · 4 s", a pulsing dot
and a moving bar — then the answer. The box for a follow-up stays at the rail's foot, closed while a
question waits to be asked or is being written. A follow-up carries the conversation: its last three
questions with their answers go in the request, its own facts come first (up to 30) and the earlier
questions' fill the rest, the confirmation says so, and it is remembered against the questions before it
(a first question's key is unchanged, so what was remembered still answers). The page is **What was sent
to AI** (`/about/sent-to-ai`): its old name was wrong for a local model, where nothing leaves. Its link
is in the Enhance with AI box only, in every state; Ask and the plan check no longer carry it. With a
local model the confirmation says it's free and nothing leaves. An effect must not return
`scrollIntoView()`: newer Chrome returns a promise, which React then calls as the cleanup.
→ `internal/semantic/ask.go` (`Earlier`, `Recent`, `ConversationFacts`, `AnswerKey`, `AskPrompt`), `internal/serve/ai.go`, `web/app/src/screens/Ask.tsx`, `shell/Rail.tsx`, `screens/NetworkRuns.tsx`, `shell/Enhance.tsx`, `route.ts`, `styles/page.css`

**2026-11-25 — The documents show archdoc's own four tags**
The Documentation page showed the HTML archdoc writes in its own chapters as text: each diagram's
`<details>` around its Mermaid, and the `<sup>` beside a value saying where it was found (notes, 24 Nov).
Raw HTML in the Markdown is still text, since the documents carry strings from someone else's code, but
for the four tags archdoc writes itself, which GitHub shows as tags too: `<details>`, `<summary>`,
`<sup>` and `<sub>` (who interpreted a passage). Only bare: one with anything inside its brackets, an
attribute or a handler, stays text, and DOMPurify still sanitises the whole, so a string from the code
holding one of the four can only fold or shrink some text. On screen the Mermaid is folded under its
diagram, the notes set small, and who interpreted a passage a quiet line. The PDF's own handling of
`<sup>` is gone: its chapters now arrive the same way, and keep the same small notes.
→ `web/app/src/ui/markdownHtml.ts` (`rawHtml`), `ui/safeMarkdown.ts`, `pdf.ts` (`onPaper`), `styles/page.css`; `test/markdown.test.ts`

**2026-11-25 — Three documents better without a model**
Most runs are never enhanced, so the generated chapters improve from the facts alone (the quality round,
in the platform's plan). **The runtime view** tells a flow whole — a job it queues is followed into what
that job queues, listed in the order they run — and a job another flow queues is no start of its own. The
flows told are chosen by a stated rule over the old "reach the most participants": each next one adds
the most the ones before did not show — a table written or a job set off twice, a table read once — a
flow that writes itself before one that only sets off jobs, a person's before a request's. Tables nearly
every flow writes, or reads, are said once and left out of the lines (`sessions`; `users`), kept apart
so a core table every route reads for a permission still shows where it is written. Every flow is a line
at the end; each job's sequence is drawn once. **The glossary** is grouped — what it keeps, the jobs, the
parts, what is outside — a table told by its columns and the flows that write and read it, a name given
its container only when its own section repeats it. **The deployment view** opens with its shape in
sentences: built and pulled, what the outside reaches, what an internal network cuts off, what waits for
what. Checked on archdoc-platform and Immich; Immich's uploading now reads as the process it is.
→ `internal/render/runtime.go`, `glossary.go`, `deploystory.go`; `runtime_test.go`

**2026-11-25 — Forks and failures read from the code**
A flow followed calls in order and never read an `if`; how a process forks and fails is its most important
part, so it is read as a fact, never written by the model (rule 4). TypeScript and Go first. **A branch**
is the body of an if (its condition as written), an else (negated: `a <= 1`, `!ready`), a switch case, a
catch, a function given a name (`in reject(…)`): each step carries the conditions it is made under,
joined with `&&`. **A stop** is a throw — a rethrow of a bare name is none — or a return under a branch or
a loop; a callback's return is the callback's. It **fails** only where the code shows it: a throw, a
panic, an error the function makes, an HTTP status of 400 or more, given or carried in a value made in
place, an error made in place for a call. **An error only handed on is no stop** — under `err != nil`,
returning the error, or, returning nothing, giving it to every call — since every call can fail. A helper
that leads nowhere is no step, but its failures stay as the caller's. With it, three gaps the documents
step found: a Go flow cut at forty steps goes on and keeps, up to twenty more, the steps that lead
somewhere — a table changed, a job queued, a request out — so a job a long flow queues near its end is
no longer queued by nobody; River's periodic jobs are schedules, in the call or through a helper (`every hour`); and an
application's own calls are callers of the route they reach — a client's function outside the pages, a
request a helper sends to a path, its method the helper's `options.method || 'POST'`; one that could be
several routes is none. The runtime view draws a condition as an `opt` box and a stop as a note (✕ where
it fails), and lists them. Conditions and stops are short code excerpts in the record (format 2, 80
characters). Not yet: Python, Java, C# (a straight flow), a TypeScript flow's steps past its cut, requests
where no API document says the app calls the server. Checked on archdoc, archdoc-platform and Immich —
Immich's upload ends as a duplicate when the checksum is already there; byte-identical runs.
→ `internal/code/forks.go`, `golang_forks.go`, `golang_river.go`, `requests.go`; `internal/model/flows.go`,
`flows_go.go`, `api.go` (`requests`); `internal/render/runtime.go`, `arc42.go` (`FlowMermaid`); `record.go`;
tests in `forks_test.go` of each

**2026-11-25 — The evidence an explanation reads**
The explanation read names, routes and tables, and never what the project's people wrote, so it guessed
from names. It now reads, beside the facts, the evidence of what things are for: **the README's
paragraphs** under their headings and **each document's title and opening** (documentation folders, never
`docs/architecture`, never archdoc's own files); **tests' names** — describe and it, a Go test's doc
comment, a Python test in words — a few from each file so many speak; **the words each page shows** —
titles, headings, buttons, labels, and translation keys given their English words from the locale file;
**doc comments** of each flow's handler and of the method it calls first. And how each flow forks: a
system's line carries how it fails, a flow given step by step its conditions and early stops. Each
excerpt is in the model, bounded, cited at its line and citable by its ID (`readme:N`, `doc:N`, `test:N`,
`ui:N`, `code:N`), so a sentence that rests on it shows where; records are format 3 and carry it, so a
published record is explained from the same evidence. The handler's first lines, planned, are not sent:
the forks carry a process's conditions and failures as facts, and a handler's body is mostly a call on.
Rule 2 gains a third read; what the explanation sends is a new mode, `structure-summaries-and-excerpts`,
and Enhance with AI says so before anything is sent. Immich's two requests grew from about 43,000 to
81,000 tokens, under a cent with Haiku.
→ `internal/extract/evidence.go`, `internal/code/shown.go`, `internal/model/evidence.go`,
`internal/semantic/interpret_evidence.go`; `web/app/src/explain.ts`, `shell/Enhance.tsx`; tests in
`evidence_test.go` of each and `interpret_evidence_test.go`

**2026-11-25 — Features as processes**
A feature was a group of entry points made by rule from where they were declared — a path's first segment,
the component handling it — then named; the test set showed features that followed the code's layout. A
feature is now **one process, followed end to end**, and its smallest units are **chains**: entry points
joined by how data moves. A chain is keyed by the first table its members write — the one the path names,
when a flow writes several — leaving out the tables a quarter of the entry points touch and those the
schema hangs from, which a fifth of the tables reference (measured: Immich's users, touched by 14% of its
entry points, made one chain of 40 — signing in, managing users, four commands); what writes
nothing joins the first such table it reads; a job queued from one place joins it when it has no table
of its own or its chain is background work alone, and a place that queues four jobs or more dispatches
them and joins none; a page joins the chain most of its routes are in. Two keyed chains never join
through a reader or a page, so no chain grows into most of the system (tried: on Immich, chaining joins
made one of 144). A chain whose every member is followed and calls nothing at all is **alone**: a ping
and sending mail both make one call archdoc does not follow, so one call is not enough. Chains are facts,
in the model and in a record (format 4). The grouping request merges chains into processes — each with
what starts it and what it ends in — and names the **supporting** ones, no process of the system's users;
every chain is in one process or supporting. Each scenario is an **example of a feature**, told with a
person and a moment, which are all it makes up; one flow is given for each of the five largest features.
The app draws a feature as its main chain's flow standing still on a rail — what starts it, from the
facts: the pages and apps that call it, its schedule, what queues it, or "a request" — each step with its
condition and its data, where it ends early, the background in lanes; Scenarios are grouped as examples
of their feature, each with its path through it. Before AI, Features lists the chains, those alone at its
foot. Steps carry no sentence yet: one request per feature is the next step's work.
→ `internal/model/chains.go`; `internal/semantic/interpret*.go`; `web/app/src/process.ts`,
`screens/explained/Processes.tsx`, `styles/process.css`; tests in `chains_test.go`, `interpret_test.go`,
`web/app/test/process.test.ts`

**2026-11-25 — The grouping request has room to think**
On Immich the grouping answer was cut off at 16,000 tokens — gpt-oss's with the evidence step, Haiku's with
features as processes. A rerun through a relay that kept the local model's answers showed why: it thought
for about 12,500 tokens before an answer of 1,700, and thinking counts against the same cap. The grouping
request's cap is now 32,000 (1.6¢ at most with Haiku), and a request with a cap above 16,000 is streamed,
since the API will not hold open one that may run past ten minutes; the writing request keeps 16,000. The
same rerun's writing answer cited bare numbers ("1", "2"), so nothing resolved: the instruction now shows
what an ID looks like.
→ `internal/semantic/interpret.go` (`GroupCap`), `claude.go` (`streamFrom`); `interpret.go`; `interpret_test.go`

**2026-11-25 — A chain left out joins the process it shares most with**
gpt-oss placed about 50 of Immich's 181 chains and left the rest out; each became a feature of its own by
rule, 134 in all. A chain left out now joins the process it shares the most with, by the model's own
placements: a job one queues or a route one's pages call that the other holds weighs one, a table both
touch weighs one over the number of chains that touch it, and tables a quarter of the chains touch count
for nothing. When that says nothing — the same with two processes, or no link at all — the part that
handles it decides: the process holding more than half of the placed entry points that part handles, so a
part spread across processes places nothing and no process gathers the leftovers. Otherwise it stays a
feature of its own. Replayed on the local runs' saved groupings: Immich 134 features to 45, the platform 16
to 13; archdoc unchanged, its routes all in one part and tied to no page. Measured on a full local rerun:
Immich 67 features (the model's own grouping varies from run to run), the platform 10, archdoc 17.
→ `internal/semantic/interpret_fix.go` (`nearest`); `interpret_test.go`

**2026-11-26 — A scenario that names its feature is told on that feature's flow**
The same rerun wrote 1, 1 and 0 scenarios where the one before wrote 4 to 5. A second run through the relay
showed why: each flow's heading names the feature it is an example of, and gpt-oss copied that ID as the
scenario's flow ("feature:1"), so every scenario was dropped as a flow not given. One flow is given for each
feature, so the feature's ID — brackets and any name after it set aside — now stands for its flow, and is
counted as a fix. *Replaced the same day by depth, below: a scenario is now told along a flow archdoc
chose, so the model names none.*
→ `internal/semantic/interpret_fix.go` (`leadingID`); `interpret_input.go` (`summary`); `interpret_test.go`

**2026-11-26 — Depth: the work split, each part its own request, then checked**
The writing request told the thesis, the review, the notes and every scenario at once, and the features
had one line each. Now, after the grouping, each feature whose main flow has three steps or sets something
off is told in a request of its own: what it does, its flow in runs of steps — numbered as the flow's, so
each sentence sits on the rail where its run starts — how it fails, what it sets off. The writing request
is given those accounts and writes the thesis, the review and the notes. The scenarios are chosen by rule,
one for each of the eight largest features told, and each is walked in its own request along that
feature's flow: the model never names a flow, which removes the way gpt-oss lost its scenarios. Then a
check reads every sentence that cites — the thesis, the accounts, the review, the notes — beside what it
cites, in batches of forty, and keeps, rewrites or drops it; the thesis is rewritten at most. A process's
steps and a scenario's are told along the flow, not from citations, and are not checked. Online, requests
of one kind go four at once; to a local model, one at a time. Every request is planned before any is
sent, those after the grouping sized by the largest chains worth telling.
A trial on archdoc with gpt-oss (free, every answer kept) changed five things before any measurement:
scenarios copied the instruction's example ("Maya backs up a photo"), so the instruction says what to write
and shows none; steps opened with "Step 1:", now set aside; "None" for a sentence is none; a feature's
request lists the IDs of what its flows touch, since the model invented component IDs it was never shown;
and 11 of 32 accounts numbered their sentences 1, 2, 3 instead of the flow's lines, which would put each
on the wrong step — the instruction now says which numbers, and an account whose last sentence would
stand for more than half the flow has its steps set aside. How a process fails and what it sets off are
not checked: told from the flow, which the check is not shown, true sentences were cut. Haiku's first
answer on archdoc then wrote run-on titles, and four of seven people were Maya — each scenario is asked
apart: a title is now a short sentence, and each request is given its own first name. Measured on
Haiku: features found level (65%), stories found 10% to 23%, scenarios 6 to 21 over three repositories,
13.7¢ against 9.1¢. Kept.
→ `internal/semantic/interpret_depth.go`; `interpret.go`; `interpret_fix.go` (`walk`, `newCiter`); the app's
`process.ts` (`saysOn`)

**2026-11-26 — Facts for the overview: ports, what a built service runs, keys, proxies, Dev Containers, dev servers**
A diagram drawn by hand showed what the engine missed (F-58 to F-63). The port is kept on each arrow
but left out of the fingerprint, so an upgrade mints no version, and a moved port is a protocol change.
A call through a proxy keeps the caller's arrow and records the proxy (`via`): the C4 views stay logical,
the deployment view draws the route. A variable's name ties code to configuration only where both state
it — the code names it, a Dev Container sets it — and a key's name says what service it is for, its
value never read. A dev server's own port stays off the person's arrow: a shipped app is served elsewhere.
→ `PROGRESS.md`, "Facts for the overview"; `internal/model/egress.go`, `devenv.go`, `devserver.go`, `sdk.go`

**2026-11-26 — OpenAI and Gemini online, beside Claude**
The user asked for other providers' keys beside Anthropic's, narrowed to OpenAI and Gemini (the
platform's `docs/local-version.md` §18). The 24 Nov adapter carries them; no SDK of theirs, no gateway.
- **`semantic.Providers`**: Anthropic (`ANTHROPIC_API_KEY`, its SDK as before), OpenAI (`OPENAI_API_KEY`),
  Gemini (`GEMINI_API_KEY`, its OpenAI-compatible endpoint; never `GOOGLE_API_KEY`, often another
  service's). Two models each, the cheaper the default, read from the providers' lists the same day and
  marked *not yet measured*: `gpt-5.4-mini` and `gpt-6.1-terra`, `gemini-3.5-flash-lite` and
  `gemini-3.8-flash`. A request for Haiku goes to the default, one for Sonnet to the other; a model
  chosen for the provider answers both. Never a provider's largest.
- **The adapter, asked as a provider**: no look at the server (it would be a request outside the run
  log); the key from its variable as a bearer token, read when sent, a missing one refused before
  sending; `max_completion_tokens`, which OpenAI's newer models need and Gemini takes; the effort as
  `reasoning_effort`; the schema strict, and repeated in the instructions only where the provider isn't
  known to show it (Gemini, until checked). Output is what the total holds beyond the prompt: Gemini
  leaves its thinking out of `completion_tokens` and bills it. `content_filter` is a refusal. A refused
  key is said in the provider's name without its message, which at OpenAI repeats part of the key; Gemini's
  400 "API key not valid" is a refused key. The cut-prompt check stays a local server's.
- **Where AI runs** gains `Provider`: `ARCHDOC_MODEL_URL`, then `ARCHDOC_PROVIDER`, then the app's choice,
  then the first provider whose key is set, Claude first. A chosen provider stays chosen when its key
  goes: not ready, rather than another sending. `Choice.Var` names the variable that decided.
- **Said, not assumed**: the provider in each enhancement and each run (`runs.provider`, added to older
  logs; empty is before), `Destination` "OpenAI, on your key", the no-key refusal naming the chosen
  provider's variable, the panel "keys for Claude and OpenAI in this terminal", the running archdoc's
  record of its keys by variable, so a terminal can say which one it lacks. Prices from the providers'
  pages, Gemini 3.8 Flash's introductory price until 2027; cached input is priced as input, so a figure
  is at most what was billed.
- **Not yet**: the app's card, its texts (the next step), and the check against the real APIs, paid.
→ `internal/semantic/providers.go`, `local.go` (`Hosted`, `chat`), `where.go`, `egress.go`; `enhanced.go`, `generate.go`, `interpret.go`, `paid.go` (`AIKeys`); `internal/store/runs.go`, `store.go`; `internal/serve/where.go`, `update.go`, `machine.go`, `ai.go`, `serve.go`; `cmd/archdoc/open.go`, `cli.go`; `TestOpenAIIsAskedAsAProvider`, `TestGeminiIsAskedAndItsThinkingCounted`, `TestAProvidersRefusalIsSaidInItsName`, `TestTheProviderIsChosen`, `TestTheEnvironmentNamesTheProvider`, `TestExplainOnlineWithOpenAI`, `TestARunSaysWhoAnswered`, `TestThePanelNamesTheKeys`

**2026-11-26 — The overview: our own zones, Graphviz only for the arrows, vendors' logos**
A picture of the whole system by where it runs, beside the C4 diagrams. Graphviz's layered layout ranks
by arrow direction, so outside services land anywhere and arrows cross the page; here archdoc places every
box in its zone, callers left of what they call, and neato only routes the arrows between boxes it may not
move. Logos are allowed on diagrams: a reader knows a stack at a glance (Simple Icons, CC0, embedded and
never fetched; a technology without one keeps its kind's icon). Left out: tools under docs/, examples/,
tests/, and parts with no arrow — the C4 diagrams still draw them.
→ `internal/render/overview.go`, `overview_svg.go`, `marks.go`; `PROGRESS.md`, "The overview"

**2026-11-26 — Where AI runs, in the app, with OpenAI and Gemini**
The card the plan sketched (the platform's `docs/local-version.md` §18.3), built without a design round,
from the blocks the box already had. Online with Claude (recommended), OpenAI or Gemini, then this
machine: each provider says its key was found, by its variable — never more — or, when chosen, the two
lines to set it; OpenAI and Gemini, chosen, list their two models (default, stronger, *not yet measured*);
Gemini adds that its free tier lets Google use what it is sent, its paid tier doesn't (its terms, read the
same day). No sentence about training for Claude or OpenAI: that waits on the trust page's decision.
- **Who answered comes from the records**, not the model's name (`web/app/src/ai.ts`): the enhancement
  that lists the model, else its name, and only where a name can't be a local model's — `gpt-oss:20b`,
  the local model archdoc recommends, starts like OpenAI's. Claude stays "online", as it always was;
  another provider is "online with OpenAI". The run log names it beside the model.
- **Enhancing again** compares the model each ask now goes to (the preview says) with the one that wrote:
  Haiku to Sonnet now says it replaces, as it should have.
- A refused key, in the box and in Ask, is said in the provider's name with its variable.
- Checked in Chrome on a fixture, with only a fake `OPENAI_API_KEY`: OpenAI chosen by default, the
  estimate at its price, Gemini's steps, OpenAI's stronger model remembered; nothing sent.
→ `web/app/src/ai.ts`, `api.ts`, `shell/Enhance.tsx`, `screens/Ask.tsx`, `NetworkRuns.tsx`, `styles/shell.css`; `README.md`, `CHANGELOG.md`, `docs/how-it-works.md`; `web/app/test/ai.test.ts`



**2026-11-26 — A bare fetch is a GET, only where nothing could say otherwise**
`fetch(url)` sends GET by the standard, so a request with no options, or options written out naming no
method, is read as GET and tied to its route. A spread, an options variable or a method from a variable
leave it unknown: archdoc does not read what they hold, and a guess would tie the wrong route. Same for
`got`, `ky` and `axios` called bare. Found on Box office, where `fetch('/api/events')` sat beside a POST.
→ `internal/code/requests.go`, test `TestBareFetchSendsGet`

**2026-11-26 — A tag is a person's word: rules only**
Some things about a part no file says: that the mail server is temporary, that the model's API is optional.
`rules.yaml` takes `tag:` beside the other corrections, cited at its rule; the overview shows it on the
box. The model may never set one — it would be the model saying what only the team knows. A service a
rule makes external is drawn outside under its new name, reached at its own host: a host is the service's
key, never the name a rule gives it.
→ `internal/core/ops.go` (`SetTag`); `internal/render/overview.go`

**2026-11-26 — The documents carry the explanation**
What Enhance with AI wrote about the whole system stayed in the app; the documents were facts without
explanation. Now the generated sections carry it where they ask for it — the context the thesis, the
building blocks the areas, the runtime view each process told above its flow and the rest after, the
glossary the concepts — each block marked Written by AI and each sentence with what it rests on. Four of
the person's chapters the code can show get a draft beside them: introduction and goals, solution strategy
(only with areas, or it repeats the introduction), cross-cutting concepts, risks — each a
`.draft.generated.md` of archdoc's own, inside the write set rule 2 names; the person's file is neither read
nor written. Constraints, decisions and quality requirements stay questions: code shows what was built,
not what was intended. All of it is written from the kept explanation, and only when that explanation is of
this very architecture, so a run that does not enhance writes the same bytes. Measured on Haiku: the drafts
about 3 of 5 usable and 3 to 4 accurate. With it, a worked example from a made-up library in the feature
and scenario instructions (level on Haiku), and a local model asked at temperature 0.3, a provider never
told one. A Haiku grouping answer once named every chain by an ID the engine did not know; an entry point
named for its chain, or a chain's ID with its line after it, is now read as that chain.
→ `internal/render/explained.go`; `explained.go`; `generate.go`; `internal/serve/serve.go` (`docs`); the app's
`screens/Documents.tsx`, `pdf.ts`; `internal/semantic/interpret_depth.go`, `local.go`, `interpret_fix.go`


**2026-11-26 — Chains: told from what a person starts; commands apart; the table a path names last**
Three changes to how entry points join and which one names a chain, found on Box office, whose feature
"Buyers buy and refund tickets" was walked through its refund and whose organisers' feature through its
seed. (1) A route a page or the app's code calls ranks first as a chain's main, before what reaches
most. (2) A command keeps to its own side: it joins commands by the tables they write and read, and the
jobs it queues; a route never joins a command's chain. A developer's terminal and a person in the app
are different processes. (3) Of the tables a route writes that its path names, the key is the one named
last. Immich: 199 of 202 chains the same; nine told from another member, each one the web app calls;
its three admin commands apart.
→ `internal/model/chains.go`, test `TestChainsByLastNameAPersonsStartAndCommandsApart`


**2026-11-27 — Start over: archdoc's files to the Trash, a person's only when ticked, then read again**
A project's card in Projects can take out what archdoc wrote and read the project again, so it opens
as on its first day — version 1, no AI. (First built as Remove archdoc's files, which left the project
off the list; the same day the user chose the whole start over, and no separate removal: one thing.) A button with a confirmation, not a key beside `q` in the terminal: one keypress must not
lose a version history or paid explanations. archdoc's own files are judged as completeness judges
them — the write set by name, chapters by size and time, rules.yaml against its template — and go;
what a person wrote (chapters written in, corrections, saved layouts and views, plans) goes only when
ticked, named one by one. Everything moves to the Trash in one folder per repository, never deleted;
a person's other files in docs/architecture are never offered. Hard rule 2 holds: a person's file is
only moved, at their own choice. Then the place is read again as Add a project reads it.
→ `remove.go`, `internal/trash`, tests `TestRemoveTakesOnlyWhatArchdocWroteUnlessAsked`, `TestStartingAProjectOver`


**2026-11-27 — Remove the AI's work: the facts and every version stay**
Beside Start over, which throws away the history, a way back to the facts alone: in Enhance with AI,
what models wrote goes — labels.json, interpretations.json, interpretation.json, enhanced.json, and
the answers Ask and the plan check remember — and a plain update writes the version and the documents
without it. Older versions keep what AI wrote then: they are the record. Descriptions count in the
fingerprint, so the update records a version where AI had written any. What was sent to AI keeps its
runs: that is what was sent and paid, not the AI's work. Reachable without AI set up — it asks no model.
→ `internal/serve/ai.go` (`forgetAI`), test `TestRemoveTheAIsWork`


**2026-11-28 — What archdoc couldn't read: measured, by folder and why, in the menu**
The coverage report said what it read and what it couldn't resolve, but never what it didn't read:
on Immich, Android's Kotlin, iOS's Swift, the Terraform, SQL query files and shell scripts went
unmentioned. Every file of code is now measured against the files the readers took in — not against a
copy of their rules — and each one not read gets a reason: a language archdoc doesn't read, code
outside every application it reads, or left out by design (tests, tools' configuration, what is served
as is, copies a tool made, packages that are no running part). Reported by folder: a folder for one
reason is one line, a folder inside another folds into it, small folders of one language are gathered.
An Android build is native code, not a library. "No description" left this report for the AI's.
A menu entry, *Not read*, beside Reference — the user's call; drawn without a design round (spec §18).
**Reversed the same day:** no menu entry of its own — the report is Coverage's third tab (below).
Tried on Immich first, read, then built.
→ `internal/extract/unread.go`, `internal/render/coverage.go`, tests `TestUnreadSaysWhatWasNotReadAndWhy`, `TestNotReadLines`


**2026-11-28 — Coverage: three tabs; what the AI's check took out is kept**
What archdoc knows became *Coverage*, a menu entry under In detail, with three tabs: what was read,
what the AI wrote, what wasn't read — the user's choice over a separate *Not read* entry. Each tab is
the same diagram marked differently, so they read as one place; the third tags each box with its
folders not read, files read in part and calls not followed, and says under the picture what has no
box. The AI's part of the report: whether it was asked, parts not written about, a whole system
explained for an earlier architecture, parts with no description ("no description" left the checks'
list for here), and — new in the engine — the sentences the check took out or rewrote, kept with what
was first written (Interpretation.LeftOut) instead of only counted. No new instruction to the model.
Tried on box-office with Haiku, about 3 cents: nothing taken out, 10 sentences rewritten.
→ `internal/semantic/interpret_depth.go` (`applyCheck`), `web/app/src/screens/trust/Trust.tsx`, tests `TestDepthTellsEachFeatureThenItsScenarioThenChecks`, facts.test.ts


**2026-11-28 — A rewrite keeps no fact's label; Coverage's diagram on asking**
The check is shown each fact as "[code:19] …", and its rewrites sometimes copied the label into the
sentence: "a draft (code:19), and…". Taken out in code, not by a new instruction: a bracketed group
holding only labels of the facts that sentence cites goes; any other brackets stay; the citations stay
with the sentence. Coverage's diagram is now shown on asking — the user found it took the page and
added little — so What the AI wrote lists its words part by part; the tabs align with the page; the ⋯
menu dropped the version (the bar's picker) and What archdoc knows (Coverage).
→ `internal/semantic/interpret_depth.go` (`withoutLabels`), test `TestRewritesKeepNoLabels`
**Widened the same day:** the thesis and the other first drafts carried labels too — "(svc:api)",
"(code:2, code:8)", "feature:1" — so Interpretation.Unlabel takes them out of everything an
explanation says, when it is made and whenever one is read (the local server, ReadInterpretation, and
any other reader that serves one): any bracketed group of labels by their known shapes, and a bare
feature:N named by its feature. Explanations already written read cleanly without being asked again.
→ `internal/semantic/unlabel.go`, test `TestUnlabel`


**2026-11-28 — Show the AI's work: a view, filtered where the app reads**
The user wanted to compare the documentation from the code alone with the AI's, without losing the AI's
work or paying for it again. A switch in Enhance with AI's box, not a removal: kept per project in the
browser (localStorage), for every model and every place. It filters where the app reads — the project's
pages get a Source that answers the explanation as missing and drops every value marked as the model's
(descriptions, technologies, arrows' words, parts' explanations) — so no screen can show the AI by
mistake, and none needed changing; the box alone reads past it. Remove the AI's work stays apart.
→ `web/app/src/aiview.tsx`, `web/app/src/aiwork.ts`, test `aiwork.test.ts`

**2026-11-28 — What is downloaded says archdoc made it; what is committed stays the team's**
A diagram downloaded as SVG or PNG gains a strip at its foot — the mark, "archdoc", "Every box and
arrow read from the code", and the commit and day it was read from. Mermaid, Structurizr DSL and
C4-PlantUML start with a comment that says the same; the PDF's cover starts with the mark and the
name, and every page's foot names archdoc, the project, its commit and the page. Only downloads: the
files written into `docs/architecture/` are the repository's documentation, drawn by the same
functions, and stay unbranded; a chapter downloaded as Markdown is that file, as it is. The mark is the
favicon's drawing — two boxes and the arrow between them — until a logo is designed.
→ `internal/render/brand.go`, `internal/serve/serve.go`, `web/app/src/ui/Brand.tsx`, `screens/DocumentPdf.tsx`, test `brand_test.go`
Changed 2 Dec: the logo is chosen (`docs/brand.md`), and the mark never goes inside the reader's
drawing — a downloaded picture's strip is words alone; the PDF is redesigned (below).

**2026-12-02 — The PDF as a document: its own page edges, chapters named at the top, flows drawn**
Every page edge is the PDF's: the project and the chapter at the top, the commit and day at the foot
left, "archdoc · page n of N" right; the cover's edges are filled empty. An edge left alone is filled
by the browser's print with its date, the tab's title and the address — what made it look printed from
a web page. Each chapter prints on pages of its own name (CSS named pages), so it heads every page it
fills; chapters not written yet run on together ("8–11 · Not written yet"). Under each title, one line
says who wrote it and its file, in place of a label; the model AI wrote with is said once there, not
after each sentence. Sequences are drawn, not printed as Mermaid: read back from the Mermaid
(`paperSequence.ts`), names at 60° over narrow lanes (a flow has up to thirty), a row a step, a table so
it breaks between steps. The cover is signed at its foot with the large lockup; a colophon ends it.
→ `screens/DocumentPdf.tsx`, `ui/PaperSequence.tsx`, `paperSequence.ts`, `pdf.ts`, `styles/page.css`; tests `pdf.test.ts`, `paperSequence.test.ts`

**2026-12-02 — The chapters follow arc42's template inside, not only its twelve sections**
The user: the documentation should follow the arc42 standard. Read against the template as published
(version 9.1.3, Nov 2026): the twelve sections matched, their insides did not. Now each generated chapter
writes arc42's own sub-sections, numbered as the template numbers them — 3.1 Business Context and 3.2
Technical Context (new: the channels across the system's edge); 5.1 Whitebox Overall System and 5.2
Level 2, a white box per container whose code was read, with its component diagram (it was only on the
index); 6.1… a runtime scenario each; 7.1 Infrastructure Level 1 — with archdoc's evidence tables a level
down. The glossary is one Term / Definition table. The team's chapters ask under 1.1–1.3, one sub-section
a concept in 8, 10.1–10.2, and so do AI's drafts beside them. 11 is "Risks and Technical Debts", as the
template titles it; no file is renamed. The index credits the template, its version and its authors.
→ `internal/render/arc42std.go`, `arc42.go`, `glossary.go`, `stubs.go`, `explained.go`, `index.go`; test `arc42std_test.go`

**2026-12-02 — The PDF says what it proves, and is archdoc's**
The PDF looked professional and could have come from any tool. archdoc's character is its promise, so
the cover opens with it: the three marks as the app draws them — proven (traced of all), written by AI,
couldn't be resolved — each with how much. Citations take the citation's magenta and AI's words its
blue, as on screen. Under each chapter's title, the lockup's ruler: a tick a chapter, short where none is
written, the head at the one being read. The cover opens as the app's bar does, the lockup at every
page's top left (the brand's own picture: a page edge takes text or an image), the colophon is signed
with the large lockup and credits arc42; the coverage report is the appendix.
→ `screens/DocumentPdf.tsx`, `ui/PaperRuler.tsx`, `ui/lockupFile.ts`, `pdf.ts` (`proofOf`, `marked`, `isCitation`), `styles/page.css`

**2026-12-02 — The C4 diagrams laid out as the overview is: a grid, arrows in lanes; two looks apart**
The user: with many arrows the C4 diagrams read as spaghetti — most of all a container's components —
and the overview's organisation should be theirs. Graphviz placed and curved them; on Box Office's api,
fifteen components and forty-one imports crossed the whole picture. archdoc now places a C4 view itself
(`c4grid.go`): layers, callers above what they call (a cycle broken where it keeps most arrows down);
people above the boundary, outside systems below, the parts whose arrows are said on the box in a band at
the foot; aligned columns, each box near what calls it; arrows at right angles along the channels between
rows and the gaps between columns, each line on its own track. Where arrows carry no words the arrows
into one box share their last stretch and one arrowhead; where they do, each keeps its own, with its
label on it. What the grid does not draw — networks inside the boundary, the data views — Graphviz still
places, re-routed at right angles (`c4route.go`). The looks: archdoc's takes the overview's — the logos
of what a box runs, its zone-like boundary, chips on the arrows; Classic C4 is sober — C4's blues,
centred, the type in brackets, a plain boundary, plain labels.
→ `internal/render/c4grid.go`, `c4route.go`, `logos.go`, `layout.go` (LayoutVersion 14); app `screens/explorer/parts.tsx`, `scene.ts`, `styles/explorer.css`; tests `c4grid_test.go`

**2026-12-02 — Outside systems beside a narrow system; arrows that say the same arrive together**
The user: the diagrams came out more vertical than horizontal; Box Office's outside systems would sit
better on the right. A C4 view is laid out both ways — the outside systems below the system, or in a
column beside it, each level with what calls it, its arrow straight across or on a lane of its own,
the labels in a column before them — and the one nearer a page's shape is kept. Beside only where it
reads cleanly: every caller the rightmost box of its row, no outside system calling in; otherwise
below (Immich's three-wide system keeps them below). The arrows into one box that say the same thing —
seven services that each "depend on" a registry — share their last stretch, one arrowhead and one
label; each different saying keeps its own. On six test subjects' 44 C4 views, no two arrows run on
one line but out of one box or into one, and every arrowhead is on its target.
→ `internal/render/c4side.go`, `c4grid.go` (LayoutVersion 16); tests `c4grid_test.go`


**2026-12-02 — The Data view as an entity-relationship diagram**
The user: the Data view's boxes needed better organisation, the kind of each relationship, and a mark
for primary and foreign keys. The tables go on the grid, each table a key points at above the tables
pointing at it; a long chain of keys (Box Office's organisers to check-ins) folds into rows in that
order — never below what it points at — when that comes nearer a page's shape. Each line carries its
columns' names and crow's-foot ends read from the keys alone: exactly one, or zero or one where the key
may be null, at the table pointed at; zero or many, or zero or one where the key is unique or is its
table's one primary key, at the table holding it. A relation an ORM declares without a column says no
kind. Columns gain `unique` (SQL, TypeORM, SQLAlchemy, JPA; record format 6), and each row a PK, FK or
UQ badge. The key lists only the ends and badges a diagram uses.
→ `internal/render/erd.go`, `svg.go`, `c4grid.go` (LayoutVersion 17); `web/app` explorer; tests `erd_test.go`, `test/erd.test.ts`
