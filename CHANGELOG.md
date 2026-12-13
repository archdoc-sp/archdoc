# Changelog

What changed in archdoc, per tagged version, for those who use it. Newest first. Decisions and their
reasons are in `docs/decisions.md`; what is done against the plan is in `PROGRESS.md`; this file says
what is different for a user.

## Unreleased

- **Overview opens for a project with one part and nothing it talks to.** It stopped with "Something went
  wrong": its drawing had no arrows, written as nothing rather than an empty list. Versions already read
  open too.

- **The website reads public repositories on GitLab and Bitbucket too.** Paste a link to one on
  gitlab.com or bitbucket.org — the repository, or the link the host shows for a branch, a tag or a
  commit — as on GitHub. Each gets an address that is its host's link without `https://`:
  `/gitlab.com/group/project`, `/bitbucket.org/workspace/repository`; GitHub's addresses are
  unchanged. Start, the branch menu and every message name the host the link is on.

- **Publishing from CI says when a run starts.** The Action's `mode: started`, in a job of its own beside
  generate, tells archdoc the run started — no file, no checkout, and it never fails the run — so the
  project's page shows it at once instead of when the record arrives. When generate fails, the publish
  job tells archdoc the run sent no record. The GitLab template and the Bitbucket pipe
  (`ARCHDOC_SEND: started`) do the same.

- **Show the AI's work, or hide it.** Enhance with AI's box has a switch: off, every page reads as from
  the code alone — no description, explanation, feature or scenario the AI wrote — and the button says
  *AI hidden*; on, it is all back at once. Nothing is removed or asked again, so it costs nothing; the
  choice is kept per project in this browser. It works the same for every model, local or online, and
  where archdoc is hosted. *Remove the AI's work* still throws it away.
- **Enhance with AI where archdoc is hosted says what it did, as it does locally.** By which model, when
  and what it cost; what it wrote, counted — descriptions, parts, the whole system; *What was sent to
  AI*, stage by stage with its tokens and cost; and, for those who manage a private project, *Enhance
  again*, which asks for everything anew.

- **A repository read again with nothing changed no longer loops.** On the website, a branch whose
  latest commit was read and found the same architecture is not said to have moved on — before, its
  notice and the "nothing changed" answer took turns forever. And Got it and Later stay answered in
  this browser after a reload; a new read or commit asks again.

- **Enhance with AI where archdoc is hosted is offered, not done for you.** A version read free shows *Enhance
  with AI*, filled; its panel says what the AI would write and what is sent, and *Enhance* asks for it.
  The button follows it while it is written, and offers to read the page again when it's done.

- **Explanations no longer carry a fact's label in their words.** The AI sometimes wrote the labels
  of the facts it was given into its sentences — "a NestJS API (svc:api)", "the order paid
  (code:27)", "The main path is feature:1: …". Every sentence of an explanation now reads without
  them, and a feature named by number is named by name; the citations stay with the sentence. It
  applies to explanations already written too, when they are read — no need to explain again.
- **The tour's strip on Home is a bar across the top, as designed.** It stays flush with the top while
  the page scrolls — the text no longer shows above it — its steps sit over the reading column, each
  the bar's height with its underline at the bar's edge, and the last step lights at the page's end.
- **Coverage is lighter.** Each tab opens on its sentence and its detail; the diagram is there on
  asking, behind *Show it on the diagram*. What the AI wrote lists, part by part, what it wrote. The
  tabs line up with the page. The ⋯ menu no longer repeats the version — the bar's picker has it — or
  What archdoc knows, which is Coverage.

- **Coverage, in the menu: what was read, what the AI wrote, and what wasn't.** What archdoc knows is
  now *Coverage*, under In detail, in three tabs, each the same diagram marked a different way. *What
  was read*: what archdoc read and proved, with every application's code and file. *What the AI
  wrote*: the words AI wrote, marked. *What wasn't read*: each box tagged with its folders not read,
  its files read in part and the calls it couldn't follow, what has no box said under the picture, and
  the whole report, opening with one sentence — "archdoc read 5 applications: 1,761 files of code. It
  couldn't read the Kotlin, C and Java in mobile/android/app, the SQL in server/src/queries and the
  Swift in mobile/ios, and 9 more…" — then by reason: code not read at all, by folder and why; files
  read only in part; calls, imports and connections it couldn't follow; what the AI didn't write —
  whether it was asked, the parts it hasn't written about, a whole system explained for an earlier
  version, parts with no description, and the sentences it wrote that archdoc's check took out or
  rewrote to say only what the facts support, with what it first said; what was left out on purpose;
  and what reading code can't tell. Home and the tour link to it. An Android build is now said to be
  a phone app's native code, not a library. The committed coverage document opens the same way.

- **A project's card is quieter.** Open and Update stay as words; Show in folder, Share with your team,
  Start over and Remove from the list are icons at the card's right, each named on hover, and the
  cards of a row keep their actions on one line.
- **Start a project over, from its card.** In Projects, **Start over…** says what archdoc wrote in the
  project — `.archdoc/` with its version history and AI explanations, the generated documents and
  diagrams, the chapters nobody has written in — moves it to the Trash, in one folder you can put back,
  and reads the project again: it opens as on its first day, version 1, no AI. Nothing is deleted. What
  you wrote — chapters written in, corrections in `rules.yaml`, a saved layout — stays unless you tick
  it, and your own files beside them are never touched. macOS and Linux.
- **Remove the AI's work, in Enhance with AI.** What a model wrote in a project — the descriptions,
  what each part does, the whole system explained, the answers Ask and the plan check remember — goes,
  and archdoc reads the project again without it: the facts and every version stay, the next version
  has no AI in it, and Enhance asks anew. Free; nothing is sent. What was sent to AI keeps its record of
  every request and what it cost. It is there whether or not AI is set up in the terminal.

- **Features are told from what a person starts.** A chain of entry points is now told from the route a
  page or the app's own code calls — buying from the hold a buyer asks for, not the payment webhook that
  writes more. A route under another thing's path, `/orders/:id/refund`, is the refund's process when it
  writes a table of its own, so buying and refunding are no longer one feature. And a command — a seed,
  an import, an admin tool — is kept apart from what people do in the app: it joins other commands and
  the jobs it queues, never a route's chain, so a seed command is no longer the walk-through of the
  feature it fills the tables for. On Immich, 199 of 202 chains are unchanged; its three admin commands
  now stand apart.

- **A web app's pages reach the API even when Compose already joins them.** A front end that holds a
  client of the API's OpenAPI document calls that API — but where the Compose file also gives it the
  API's address (`API_URL: http://api:3000`), the arrow it drew stopped archdoc from knowing so: pages had
  no flows, routes no callers, and the pages joined no feature. The arrow stays as Compose draws it; the
  pages, the requests and the features now follow the API. A request archdoc ties to a route also leaves
  the list of addresses computed at run time. Found on Box office, a new test subject.
- **`fetch('/events')` is a GET.** A bare `fetch`, `got`, `ky` or `axios` with no method is read as the
  GET it sends, where nothing else could set one: options archdoc cannot read, a spread, or a method from
  a variable leave it unknown.
- **NestJS's own `@OnEvent('order.paid')`** is followed like `@OnEvent({ name: 'order.paid' })`: what
  emits the event continues in its listeners.

- **OpenAI and Gemini, beside Claude.** Enhance with AI, Ask and the plan check run online on whichever
  key is set where archdoc starts — `ANTHROPIC_API_KEY`, `OPENAI_API_KEY` or `GEMINI_API_KEY`, read from
  the terminal, never from a file. **Where AI runs** lists the three, says which keys it found (never a
  key itself), and remembers your choice, and for OpenAI and Gemini which of their two models; with
  nothing chosen the first key found answers, Claude first. Claude stays recommended: OpenAI's and
  Gemini's models are not yet measured against it. What it sends, where, and what it should cost is said
  before anything is sent, priced at each provider's rates; each enhancement and each run in *What was
  sent to AI* says who answered. The terminal says which keys it has — "keys for Claude and OpenAI in this
  terminal" — and which one the running archdoc lacks. `ARCHDOC_PROVIDER` decides for CI and scripts.
- **The documentation as a PDF.** Documentation › *Download* › *PDF* puts the whole arc42 documentation
  on one page, ready for the browser's *Save as PDF*: a cover with the commit and the dates, the contents,
  each chapter on its own page with its diagrams, and what archdoc could not see. On your machine it holds
  the chapters your team wrote — archdoc reads them for this and nothing else, and never changes them; a
  chapter nobody started shows its questions. A published site doesn't carry the team's chapters, so its
  PDF says where each one is. *Download* also gives the chapter on screen as Markdown. The stubs and the
  index now say archdoc never *changes* your chapters, rather than never reads them.
- **Plan is hidden for now.** "Did it build what you asked?" assumes a person works from a plan or spec,
  and archdoc has no way to know they do: no menu entry, no link from Home, and its address opens Home.
  The page and its check stay, for when there is a way.
- **Scenarios come back with a local model.** A local server holds the answer to its schema but never
  shows it to the model, which then could not tell one text field from another: `gpt-oss:20b` wrote each
  scenario's story into the field for its flow's id and copied the flow's lines as its steps, so archdoc
  dropped all three and Scenarios disappeared. The local adapter now puts the schema, with what each field
  is for, into the instructions, and the scenario fields say what goes in them. On archdoc-platform,
  `gpt-oss:20b` now keeps one to three scenarios a run, where it kept none.
- **Enhance with AI on the platform.** The same button says what the AI did with the version on screen:
  *Enhanced · Haiku*, *Enhancing…*, *Not enhanced* — the month used up, or AI paused — or, to those who
  can act, *Enhancing failed*; Admins and Owners see the month and can *Explain now*. A version without
  AI says so in a strip on every page, *Details* opening the button. A public repository whose branch
  moved on since the version shown says so, with *Document the latest*. The local "code moved on" strip
  is one line, with "free · a few seconds"; "not explained" reads *isn't enhanced*.
- **`EnhanceModel`**: descriptions and what each part does written on a model alone, where the
  repository is not — what a service holding the key, and never the code, runs. The same requests and
  checks as Generate's; what was answered comes back as a `Memory` to keep per project, so a later
  version asks only about what changed; a value from `rules.yaml` is never written over.
- **Descriptions and what each part does are written by Haiku**, like the whole system since 18 Nov —
  measured against Sonnet on three repositories, they read alike at about a twentieth of the price
  (Immich's 155 parts: about 4¢). Sonnet stays a choice (`LabelOptions.Model`, `ExplainOptions.Model`).
  The descriptions now ask for the people and outside systems that use it too.
- **A run of many requests on Haiku is priced as charged.** Haiku's higher price is for a single
  prompt past 100,000 tokens; archdoc applied it when a whole run passed that, so what each part does
  for a large repository was shown — and recorded — at about five times its cost (Immich: 17¢ shown,
  3.6¢ the real estimate). Each request is now priced on its own, before sending and after.
- The model asked about each part can be chosen (`ExplainOptions.Model`), as the label run's could.
- **The app sees a commit land.** When the commit checked out moves past the one the docs are from,
  a strip says so — "The code moved on: you're on 5ffb518; these docs are from 1d76b00" — with
  **Update**, free, offline, a few seconds. It asks every few seconds, so it shows without a reload,
  and the status pill follows; nothing updates on its own.
- **Enhance with AI: one button for everything AI does**, last in the top bar — filled until the
  first enhancement, then *◇ Enhanced · Haiku*, *Enhancing… 12 of 40* while it runs, *N left* when parts
  aren't written about, *Enhancing failed*. It opens what it would write, send, cost and take before
  anything is sent; **Where AI runs** — online with Claude, or a model on this machine, each with
  what was found and its next step, the choice remembered; afterwards which model wrote what, and
  when, *Write about the parts left*, *Enhance again*, and **Stop** while it runs. Home says the
  first time that the docs come from the code alone. *Enrich with AI* is gone from the status menu,
  which keeps Update and Every version; the pages' notes name the button instead of a link of their
  own; a part says it has no description only when the rest is enhanced. Banners take one look per
  kind: a status strip, a warning strip in ochre, a notice in the page. Elsewhere than this machine
  the button only says what was written, by which model.
- **A local model can answer instead of Claude.** With `ARCHDOC_MODEL_URL` (an OpenAI-compatible
  server: Ollama, LM Studio, llama.cpp, vLLM) and `ARCHDOC_MODEL` set where archdoc starts, every AI
  request goes there: labels, what each part does, the whole system explained, Ask and the plan
  check. The answer is held to the same schema and passes the same checks; runs are logged in *What
  left this machine* under the local model's name and cost nothing. The app says where its requests
  go before sending, and a local model counts as able to run AI with no key. Ollama is asked through
  its own API and given the context window each request needs, so it needs no setting of its own;
  a prompt another server's window cut is refused, with how to raise it. Where AI runs can also be remembered for
  the machine — online, or a model on this machine — in archdoc's settings folder, beside the
  Projects list; `ARCHDOC_MODEL_URL` decides over it. The app looks for Ollama and LM Studio on their
  usual ports, and their models, the measured ones first. An update from the app can ask everything anew —
  every part explained again, and the whole system even for the same architecture — and can be
  stopped, keeping whatever was answered before it stopped. Each run that asked a model is recorded in
  `.archdoc/enhanced.json` — when, where, which models, what it cost and what it wrote — and an answer
  remembered for a part keeps the model that wrote it, and when, whichever model is set now.
- **`archdoc` opens the app; `archdoc .` documents a folder.** A bare `archdoc` opens **Projects** —
  every project on this machine — wherever it is run, and documents nothing. `archdoc .` (or
  `archdoc <path>`) documents that folder — a repository from any folder of it, or each one in a
  folder of them — and opens it. archdoc runs in that terminal, with a small panel: `o` opens the
  browser, `q` or Ctrl-C quits. A second terminal joins it, and says when it has an API key the
  running one lacks; `archdoc restart` asks first when something is running in the app.
- **Fewer commands; the rest are buttons.** `library`, `init`, `scan`, `show`, `history`, `runs`,
  `label`, `explain` and `interpret` are gone, each saying where its work went: a part's page,
  Changes, *What left this machine*, and **Enrich with AI**, which now also explains the whole
  system. Nothing in the terminal costs money. The first `archdoc .` creates `.archdoc/rules.yaml`.
  `archdoc help` is short; `archdoc help ci` lists `generate`, `export`, `status` and `diff`, which
  CI runs as before.
- **Projects.** The list is drawn like the platform's: *+ Add a project* chooses a folder with
  archdoc's own picker, and each card has Update, Show in folder, Share with your team — the
  repository set up on the platform, from its remote — and Remove from the list. A page left open
  says when archdoc stopped, and reconnects when it is back.
- **`archdoc mcp` is registered once for every project** — `claude mcp add --scope user archdoc --
  archdoc mcp` — and answers for the repository around the folder the agent starts it in.

- **Scenarios are drawn as the design draws them.** *As a sequence* is a UML sequence from the flow
  the story follows: a lifeline per app or service it crosses — or, where those are too few, the
  parts of the one app it runs in — a message per call between them with its step's number and what
  it does ("writes asset", "queues AssetExtractMetadata"), the answer coming back dashed, a part's own
  work a note, and what runs later in a grey group, dashed. *Played on the parts* frames the parts the
  story crosses; the arrows its steps used carry their numbers, the current one magenta, moving, with
  a few words. A job's story is in the background, every step.
- **How data moves is not drawn** until it is designed: Data opens on what the system stores, and
  the documents, the exported site and the explanation's notes leave it out.
- **A long sequence scrolls in its own box,** its lifelines' heads pinned, and follows the story:
  playing or stepping keeps the current step's messages in view.
- **A database several programs share is drawn once.** Tables a Go module's migrations declare —
  read by its api, its worker and its seed — are one schema, in the database they keep it in; each
  program's flows and access still say what it reads and writes there.
- **A Go package two programs share is a part of each**, so a program's flows, access and
  dependencies name its own parts, not another program's.

- **Signing out says so.** Where a place has accounts, the page that follows says "You've signed
  out", and a page that needed the account gives way to Start.
- **Start shows what a signed-in person has**, under the link box, where the place offers it: their
  spaces with their projects, and making a project — straight there, or asking where.

- **Go is read.** Each program in a Go module — `cmd/api`, `cmd/worker` — is a container of its own,
  with its packages as its parts and what uses what between them. Its HTTP routes (net/http, chi,
  gin, echo, fiber, gorilla/mux), its commands (cobra, urfave/cli, or its own table of them) and its
  River jobs are read from the code, each at its line, a handler's doc comment as its summary.
  Each has its flow: the program's calls, followed by the types the code states, to the tables its
  SQL names (sqlc's queries included), the jobs it queues and the requests it sends.
- **Test fixtures are left alone.** Nothing under `testdata/` is taken for part of the system.
- **Reshape a boundary by its edge.** Pull a dashed boundary's side and what it holds is laid out
  again in rows that fit the new width; pull its top or bottom for columns that fit the height. A
  tall component diagram becomes a wide one in one move. It saves box positions, like any drag, and
  is one step to undo.

- **Security updates.** `golang.org/x/image` 0.43, for six advisories in the image and font decoders
  archdoc's diagrams use; archdoc now builds with Go 1.27.4, for an advisory in `net/http`. CI runs
  `govulncheck` and a secret scan on every push.

- **Publishing from your own CI.** The Action's `mode: generate` keeps the record of a checkout as an
  artifact of the run; `mode: publish`, in a job of its own, sends it to a project on archdoc's
  website with a token GitHub makes for it. GitLab CI/CD and Bitbucket Pipelines do the same
  (`ci/`). The record is exactly what is sent, and stays on the run for anyone to read.
- **A private project's documentation names files, never lines,** says Private in its bar, and has
  no Share. Where a place has accounts, the bar ends in Sign in or the person's menu.

- **The app answers questions first.** One shell for the local app and published sites: Overview,
  What changed, Map, What it does, Reference and Settings, each named in plain words. The Overview
  says what the system is in one paragraph — the repository's own description where its manifest
  has one, then how its parts call each other — with one picture and one sentence on how far to trust
  it. What changed tells each version in a sentence, grouped by what the changes mean. What it does
  turns routes into sentences. Select any part to see what it touches. Old links still open.
- **Manifest descriptions are quoted.** A `description` in package.json, pyproject.toml or
  pubspec.yaml becomes the part's description, and the root manifest's the system's — cited at its
  line, as read, never interpreted.
- **Other people's text can't run in the app.** Every document's Markdown is sanitised before it is
  shown, and the app runs under a Content-Security-Policy — sent by `archdoc serve`, and written into
  every published site's page — that allows only its own scripts.
- **Published sites show the documents' diagrams.** An exported site now carries the SVGs its
  generated documents name; before, the documents rendered with broken images.
- **The app says what went wrong, and what still works.** When `archdoc serve` stops, a notice says
  so and the page reconnects by itself; a version recorded from a terminal while the app is open is
  announced, never swapped in; a link to a page, version or part that is gone says where it went.
  The Overview's picture can be read as a list, and reduced motion is honoured.
- **A folder of repositories is one system.** `archdoc serve` on a folder holding several documented
  repositories opens the System map: how they fit together, in a sentence and a picture — each link
  one repository's requirement of another's package, cited at both ends — and how far a pinned
  commit or tag is behind. Each repository's pages open from it. Go modules' requirements are read.
- **Just `archdoc`.** In a project's folder — or any folder inside it — a bare `archdoc` documents the
  repository, free and offline, and opens it in the browser. It writes only `.archdoc/` until you ask
  for the documents (Documents › Write the documents, or `archdoc generate`); once they are there,
  every run keeps them current. In a folder of repositories it documents each one; in your home
  folder it documents nothing and opens the library.
- **One archdoc per machine.** A second `archdoc`, in another project, opens that project in the one
  already running instead of failing on the port. `archdoc restart` stops it and starts it again in
  the terminal you are in — on the same address, so open pages keep working — which is how a newly
  set `ANTHROPIC_API_KEY` is picked up.
- **The library: `archdoc library`.** Every repository, and folder of them, this machine has
  documented or served, with what changed in each since you last opened it here, what couldn't be
  resolved, and when it last changed — shown with one project too, and first in every project's
  breadcrumb. The list is a file in your user configuration folder, never in a repository.
  `archdoc home` is now `archdoc library`.
- **Enrich with AI.** The app's paid update is named for what it does; it still shows what it would
  send and cost first.
- **What changed across a system.** Beside its map, a system tells each repository's latest version
  in the sentence that repository's own What changed writes, the most recent first, and says which of
  the others require it.
- **Ask, and "Did it build what I asked?"** In the local app, on your own Anthropic key. A question in
  the search box is answered only from what archdoc read, every sentence cited; name your plan files
  and each requirement is read against the code — looks built, looks missing, couldn't check — with
  what was built that the plan didn't ask for. Both say what they send and roughly what it costs
  before sending, and remember answers so asking again costs nothing.
- **One update at a time.** `archdoc generate` holds the repository while it writes: a second run
  waits and says for whom, and the app says an update is running in the terminal, with what it is
  doing. A Map link to a part a later version removed says where it went.
- **Your coding agent can ask archdoc.** `archdoc mcp` answers Claude Code, Cursor or any MCP client
  from the documentation: what the system is, one element, route or file with its proof, every
  route or table, what a change to a part or a class touches, what changed, and whether the
  documentation is current. Every answer cited; nothing written, nothing sent.
  `claude mcp add archdoc -- archdoc mcp /path/to/repository` connects it.
  A skill, `skills/archdoc/SKILL.md`, tells the agent when to ask: what a part touches before
  changing it, and what the change did to the architecture after.
- **The archdoc Action.** `uses: cruzambrociogl/archdoc@develop` in a workflow: on a pull request,
  what it changes in the architecture, on the run's summary and as one comment kept up to date;
  `check` fails when the committed documentation no longer matches the code; `site` builds the
  site for GitHub Pages. Offline, like everything but `label` and `explain`.
- **The search box says when AI can answer.** Where Ask is available — the local app — the box reads
  "Search, or ask a question…" with a ◇ AI mark, and opening it suggests a question to try. A
  two-word question ending in "?" is offered to Ask too.
- **Arrange the Map anywhere, with undo.** Drag a box, or a boundary by its name, on a published site
  too; only `archdoc serve` saves to `layout.yaml`, and elsewhere a move stays on your screen. Undo
  and redo each move (⌘Z, ⇧⌘Z, or the buttons by the zoom), and the padlock keeps every box where it
  is. Dragging the empty canvas inside a boundary pans again, instead of moving the boundary.
- **Links to the repository open in a new tab.** A citation on a published site opens the file at
  its line on GitHub without leaving the docs — and so does every link out of the app, in the
  documents too.
- **The Overview shows how the parts fit.** Its picture puts the parts in columns by who calls whom
  — what people use, what they call, where data is kept — each opening on the Map, with an arrow only
  where a call between two columns is proven. Before, it was a grid of names.
- **The Map's boxes say their kind at a glance.** Each icon sits on a tile of its kind's colour. The
  count of calls archdoc couldn't resolve, in a box's corner, no longer changes with the theme: the
  diagram is the same drawing in light and dark.
- **The archdoc wordmark goes home**: to the library, a system's map, or the website's start — wherever is
  above the repository you are reading.
- **Update from the app, with or without AI.** On this machine the top bar says *Out of date* when
  another commit is checked out than the documentation was made from — the library says it on each card too
  — and its menu updates it: **Update**, free and offline, as `archdoc generate` does; and **Enrich
  with AI**, which first says what labels and explanations would send and roughly cost, each to tick
  or not, and then sends no more requests, and costs no more than a little over, what you agreed to.
  It needs `ANTHROPIC_API_KEY` in the shell archdoc started from (`archdoc restart` picks up a new one). One update runs at a time,
  from here or a terminal; a band above the page follows it and says how it ended.
- **`GenerateOptions.DryRun`**, in the library: every paid run's requests — label's, then explain's,
  from one reading — are put to its Consent, and the run stops: nothing sent, nothing written, and the
  repository not held.
- **archdoc is a Go library as well as a command.** `import "github.com/cruzambrociogl/archdoc"`:
  `Generate` documents a repository, `Compare` and `Diff` say what changed — between two stored
  models or two commits — `Status`, `BuildSite`, `Read`, `Find` and `OpenHistory` do what their
  commands do; `Fingerprint` says whether two models are one version, as history decides it, for a
  program that keeps models itself. The command is the API's first client and prints exactly what it
  printed before.
  `examples/library` shows a program of its own using it.

No version tagged yet. The first, `v0.1.0`, comes with the licence. Until then the state of the
engine is described in `PROGRESS.md`, "Where this stands".
