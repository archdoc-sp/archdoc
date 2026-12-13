// The shapes `archdoc serve` returns, and the one way the app fetches them. The app computes
// nothing of its own: every value on screen is one of these, as the engine stored it.

import { createContext, useContext, useEffect, useState } from 'react'
import type { Capabilities, Place } from './source'
import { useSource } from './source'
import { reached, unanswered, unreachable, useConnection } from './connection'

/** What nothing answering means, in each place. */
export const notAnswering: Record<Capabilities['place'], string> = {
  local: 'archdoc isn’t answering',
  published: 'this site isn’t answering',
  hosted: 'archdoc isn’t answering',
}

export type { Place }

export type Origin = 'extraction' | 'catalog' | 'rules' | 'model'

export interface Provenance {
  origin?: Origin
  file: string
  line: number
  column?: number
  note?: string
}

export interface Node {
  id: string
  name: string
  name_provenance?: Provenance
  kind: string
  description?: string
  description_provenance?: Provenance
  technology?: string
  technology_provenance?: Provenance
  evidence: 'declared' | 'referenced'
  parent?: string
  networks?: string[] | null
  /** The application's own code, and what ties it to this element (a manifest, a build line). */
  dir?: string
  dir_provenance?: Provenance
  /** A component's files, in path order, and their total lines. */
  files?: string[]
  lines?: number
  /** A table's columns, as the code declares them. */
  columns?: Column[]
  /** In a component view: most of the others use it, so its box says so and no arrow is drawn into it. */
  used_by?: number
  among?: number
  /** The mirror: it uses most of the others, so no arrow is drawn out of it. */
  uses_many?: number
  provenance: Provenance
}

export interface Column {
  name: string
  type?: string
  primary?: boolean
  nullable?: boolean
  /** Unique: a foreign key that is unique makes its relationship one to one. */
  unique?: boolean
  /** The table it references, by element ID. */
  references?: string
  provenance: Provenance
}

export interface Edge {
  from: string
  to: string
  label?: string
  label_provenance?: Provenance
  technology?: string
  traffic?: boolean
  provenance: Provenance[] | null
  /** How many imports a component edge stands for; its provenance cites one per importing file, at most ten. */
  weight?: number
}

export interface Model {
  name: string
  source: string
  nodes: Node[] | null
  edges: Edge[] | null
  entries?: Entry[]
  unresolved?: Unresolved[]
  flows?: Flow[]
  /** What the repository's people wrote about it, read to explain it: README, documents, tests' names, pages' words, doc comments. */
  evidence?: Excerpt[]
  /** The entry points joined by how data moves between them: the units a process is made of, largest first. */
  chains?: Chain[]
  explanations?: Explanation[]
  dependencies?: Package[]
  /** External systems a context or container view leaves out: the ones the fewest containers reach. */
  folded?: number
}

/** A package a container's manifest declares, and where its code imports it (F-14). */
export interface Package {
  container: string
  name: string
  version?: string
  dev?: boolean
  imports: number
  components?: string[]
  provenance: Provenance
}

/** What a model wrote about an element, every sentence citing the lines it rests on (F-19, F-36). */
export interface Explanation {
  element: string
  claims: { text: string; facts: string[]; cites: Provenance[] }[]
  fingerprint: string
  /** The element's facts changed since this was written; it is the last answer, not a current one. */
  stale?: boolean
  provenance: Provenance
}

/**
 * Entry points joined by how data moves between them — what writes a table with what reads it, a route
 * with the jobs only it queues, a page with the routes it calls. A fact; an explanation merges them.
 */
export interface Chain {
  /** "chain:" and its main entry's id. */
  id: string
  /** The way in it is named by: the one a person or a schedule starts that reaches most. */
  main: string
  /** Entry ids, main first. */
  members: string[]
  /** How they joined: "writes album", "queues AssetDelete", "its pages call their routes". */
  why?: string[]
  writes?: string[]
  reads?: string[]
  /** The jobs it queues that are chains of their own. */
  sets_off?: string[]
  /** Where its main flow ends: the last jobs it sets off, or its last call. */
  last?: string
  /** Followed, and calls nothing at all. */
  alone?: boolean
}

/** One piece of evidence, cited by its id: readme:N, doc:N, test:N, ui:N, code:N. */
export interface Excerpt {
  id: string
  /** The entry it is about: a page's words, a flow's doc comments. */
  of?: string
  text: string
  provenance: Provenance
}

/** What an entry sets off, followed through the code (F-12). */
export interface Flow {
  entry: string
  participants: { id: string; name: string; kind: 'class' | 'module' | 'table' | 'job' | 'route' | 'unresolved'; component?: string; element?: string }[]
  /** when: the conditions a step is made under, as the code writes them. */
  steps: { from: string; to: string; call: string; depth: number; note?: string; when?: string; provenance: Provenance }[]
  cut?: boolean
  /** Where it stops early, read from the code: before the step numbered before; fails when it ends in an error. */
  exits?: { before: number; at: string; depth: number; fails?: boolean; when?: string; what: string; provenance: Provenance }[]
}

export interface Summary {
  name: string
  root: string
  source: string
  commit: string
  /** On this machine, the commit checked out now: when it isn't the version's, the code has moved on since. */
  head?: string
  latest_version: number
  versions: number
  runs: number
  frontend_built: boolean
  /** A project small enough for one page: told as a story, shown without the levels a system needs. */
  tiny?: boolean
  story?: { text: string; provenance?: Provenance; interpreted?: boolean }[]
  /** What the navigation's explorer card says: containers, components, tables, flows, ways in, unresolved calls. */
  counts?: Partial<Record<'containers' | 'components' | 'tables' | 'flows' | 'entries' | 'unresolved', number>>
  /** Each container's kind, in model order: what the card draws. */
  kinds?: string[]
  /** The system has a data-flow view: its containers by stage, from who puts data in to where it is kept. */
  dataflow?: boolean
  /** The system has an overview: something that runs. */
  overview?: boolean
}

/** A rectangle on a drawing, its top-left corner and size, in points. */
export interface Rect {
  x: number
  y: number
  w: number
  h: number
}

/** The overview laid out by the engine (render.OverviewLayout): zones, boxes and routed arrows, in points. */
export interface OverviewResponse {
  version: number
  title: string
  drawing: {
    width: number
    height: number
    zones: { id: string; label: string; note?: string; kind: 'compose' | 'closed' | 'machine' | 'browser' | 'phone'; parent?: string; rect: Rect }[]
    boxes: { id: string; name: string; tech?: string; host?: string; style: 'person' | 'container' | 'store' | 'proxy' | 'external'; marks?: string[]; tag?: string; zone?: string; rect: Rect }[]
    arrows: { from: string; to: string; chip?: string; points: { x: number; y: number }[]; chip_at: { x: number; y: number } }[]
    /** Outside services not drawn — past the twelve the most arrows reach — and where the drawing says so. */
    more?: number
    more_at?: { x: number; y: number }
  }
  /** The logos its boxes carry, by Simple Icons' slug. */
  marks: Record<string, { title: string; hex: string; path: string }>
}

export interface Version {
  id: number
  created_at: string
  commit: string
  source: string
  /** On the website: when the read that made it began, so how long it took can be said. */
  started_at?: string
}

export interface ModelResponse {
  version: number
  created_at: string
  commit: string
  model: Model
  context: Model
  container: Model
  /** The containers that have a component view. */
  components: string[]
}

/** A container whose code was read: it opens onto its components. */
export interface Opening {
  id: string
  name: string
  components: number
}

/** The component view of a container is the level `component:<container id>`; its data view `data:<container id>`. */
export const componentLevel = (id: string) => `component:${id}`
export const dataLevel = (id: string) => `data:${id}`
/** A container's code by folder, where its components are features: `structure:<container id>`. */
export const structureLevel = (id: string) => `structure:${id}`
export const structureOf = (level?: string) => (level?.startsWith('structure:') ? level.slice('structure:'.length) : undefined)
export const componentOf = (level?: string) => (level?.startsWith('component:') ? level.slice('component:'.length) : undefined)
export const dataOf = (level?: string) => (level?.startsWith('data:') ? level.slice('data:'.length) : undefined)
/** A large container's main components — the few that handle the most: `main:<container id>`. */
export const mainLevel = (id: string) => `main:${id}`
/** The context and container views draw the external systems the most containers reach; `<level>:all` is every one. */
export const overview = (level?: string) => level === 'context' || level === 'container'
export const mainOf = (level?: string) => (level?.startsWith('main:') ? level.slice('main:'.length) : undefined)
/** The container a level is inside of, whichever lens. */
export const insideOf = (level?: string) => componentOf(level) ?? dataOf(level) ?? structureOf(level) ?? mainOf(level)

// The layout a view is drawn at (internal/archdoc/layout.go), and the scene that pairs them.
export interface Point {
  x: number
  y: number
}

export interface Rect {
  x: number
  y: number
  w: number
  h: number
}

export interface Layout {
  version: number
  width: number
  height: number
  boxes: { id: string; rect: Rect }[] | null
  groups?: { name: string; label?: string; internal?: boolean; system?: boolean; stage?: boolean; rect: Rect; label_at: Point }[] | null
  paths?: { from: string; to: string; curve: Point[]; tip?: Point; label_at?: Point }[] | null
}

/** A technology's logo, from the overview's catalog: its name, colour and 24×24 path. */
export interface Logo {
  title: string
  hex: string
  path: string
}

export interface SceneResponse {
  /** The logos of the technologies its boxes run, for archdoc's look: each box's, and each drawing. */
  logos?: { of: Record<string, string[]>; marks: Record<string, Logo> }
  version: number
  /** "context", "container", or "component:<container id>". */
  view: string
  model: Model
  layout: Layout
  components: Opening[]
  /** Containers whose code declares tables; `components` here counts their tables. */
  data: Opening[]
  /** One small application: the containers level would only repeat the context. */
  tiny?: boolean
  /** The system has a data-flow view. */
  dataflow?: boolean
  /** The system has a deployment view: a Compose file that runs its services. */
  deployment?: boolean
  /** What the diagram is (rule 23): its C4 type and scope, its plain name. */
  heading?: { title: string; plain: string; c4: boolean }
  /** A data view's relationships: each foreign key's columns and the kind at each end — "one",
   *  "zero-one" or "zero-many" — read from the keys; no ends where no column says. */
  relations?: { from: string; to: string; columns?: string[]; from_end?: string; to_end?: string }[]
  /** Its key: exactly the box styles it uses, the arrow, and italics where AI wrote words. */
  key?: { style: string; label: string }[]
  /** Containers with more components than a diagram shows: they open on their main ones. */
  main?: Opening[]
  /** Containers whose components are features, and so have a by-folder view too; counts their folders. */
  structure?: Opening[]
  /** How many elements the container view holds: what the system box opens onto. */
  containers: number
  /** Calls the code makes to an address computed at run time, by the container and component they leave from. */
  unresolved?: Unresolved[]
  /** How layout.yaml met this view: what a person placed, what is new since, what names nothing. */
  arrangement: { file: string; hash: string; placed: string[]; new: string[]; stale: string[] }
}

export interface CoverageResponse {
  source: string
  read: { file: string; used: boolean; why: string }[]
  known: { label: string; value: string }[]
  /** Elements and relationships no check found a gap in, out of items. */
  complete: number
  items: number
  /** Elements and relationships traced to a file or the catalog, out of `of`. Absent from a report made before 17 Nov. */
  traced?: number
  of?: number
  gaps: { rule: string; gaps: { rule: string; element: string; message: string }[] }[]
  unconnected: string[]
  limits: { limit: string; needed: string }[]
  /** Each running application's code: read, with how its imports resolved, or not read yet. */
  code?: CodeRead[]
  /** Calls whose target is computed at run time. */
  unresolved?: Unresolved[]
  /** How many routes and pages the code declares. */
  routes?: number
  pages?: number
  commands?: number
  jobs?: number
  tables?: number
  tables_in?: string[]
  dependencies?: number
  /** The report's first sentence: what was read, what could not be, what only in part. Absent from a report made before 28 Nov. */
  summary?: string
  /** Code archdoc did not read and a reader should know of — a language it doesn't read, or code outside every application it reads — the largest first. */
  not_read?: NotReadLine[]
  /** What was left out by design — tests, tools' configuration, libraries — by reason. */
  left_out?: { why: string; files: number; folders: string[] }[]
}

/** One line of What archdoc couldn't read: a folder of code, or a language's small folders gathered. */
export interface NotReadLine {
  folders: string[]
  language: string
  files: number
  examples?: string[]
  why: string
}

/** A way into the system its code declares — an HTTP route (F-04, F-13). */
export interface Entry {
  id: string
  kind: string
  method: string
  path: string
  handler: string
  summary?: string
  summary_provenance?: Provenance
  container: string
  component?: string
  uses?: { name: string; component?: string; how: string; provenance: Provenance }[]
  prefix_provenance?: Provenance
  path_note?: string
  /** Where an application's own code calls the route outside its pages: the container, the call, the line. */
  callers?: { container: string; call: string; note?: string; provenance: Provenance }[]
  /** When a job runs by itself, as the code declares it: "every 24 hours", a cron expression. */
  schedule?: string
  schedule_provenance?: Provenance
  provenance: Provenance
}

/** Something the code does that could not be tied to an element (D-6). */
export interface Unresolved {
  container: string
  component?: string
  what: string
  note: string
  provenance: Provenance
}

export interface CodeRead {
  app: string
  container: string
  language: string
  read: boolean
  root?: string
  files: number
  lines: number
  components: number
  /** Schema files read beside the code, whether or not the code was. */
  schemas?: string[]
  /** Configuration files read for the addresses they hold: application.yml, appsettings.json. */
  settings?: string[]
  imports: Partial<Record<'path' | 'alias' | 'module' | 'name' | 'package' | 'unresolved', number>>
  unresolved: { spec: string; provenance: Provenance }[]
  partial: string[]
}

export interface SavedView {
  name: string
  level: string
  focus?: string
  find?: string
  dim?: boolean
}

export interface ViewsResponse {
  file: string
  hash: string
  views: SavedView[]
}

export interface Change {
  element: string
  field: string
  before: string
  after: string
}

export interface DiffResponse {
  from: number
  to: number
  structural: boolean
  empty: boolean
  diff: {
    added_nodes: Node[] | null
    removed_nodes: Node[] | null
    added_edges: Edge[] | null
    removed_edges: Edge[] | null
    changed: Change[] | null
    added_entries?: Entry[] | null
    removed_entries?: Entry[] | null
    /** The same element under another identity: renamed, or carried across the system boundary. */
    moved?: { class: 'renamed' | 're-bounded'; from: string; to: string; was: string; is: string; why: string }[] | null
  }
}

export interface Run {
  id: number
  started_at: string
  finished_at: string
  status: string
  commit: string
  egress_mode: string
  model: string
  /** Who answered: "anthropic", "openai", "gemini", or "local" — empty on a run logged before it was kept. */
  provider?: string
  requests: number
  bytes_sent: number
  tokens_in: number
  tokens_out: number
  cost_usd: number
  cost_known: boolean
}

export interface Exchange {
  method: string
  url: string
  status: number
  body: string
  /** What came back, as received; absent from runs logged before it was kept. */
  response?: string
}

export interface Op {
  kind: string
  target: string
  to?: string
  value?: string
  origin: Origin
  provenance: Provenance
}

export interface RulesResponse {
  file: string
  exists: boolean
  /** The rules were read from the old location at the repository root. */
  legacy?: boolean
  /** Both locations exist; the root file is ignored. */
  shadowed?: boolean
  rules: {
    line: number
    set: Record<string, string> | null
    exclude: boolean
    remove: boolean
    match: { name: string; image: string; kind: string }
    edge?: { from: string; to: string }
  }[]
  operations: Op[] | null
  /** rule is the check that raised it (RUL-05); element is where — for a rule, "rules.yaml:6". */
  findings: { rule: string; severity: string; element: string; message: string }[]
}

export interface DocsResponse {
  dir: string
  generated: string[] | null
  human: { number: number; title: string; file: string }[] | null
}

export interface CompletenessResponse {
  dir: string
  architecture_changed: string
  sections: {
    number: number
    title: string
    file: string
    state: 'missing' | 'not started' | 'written' | 'may be stale'
    modified?: string
  }[]
}

// ——— reading ———
// Every value comes through the place's Source (source.ts): archdoc serve on this machine, static
// files on a published site, the platform's API on the website. The paths are the same in all three.

/** Fetches path whenever it changes; null fetches nothing. Stale answers are never shown. */
export function useApi<T>(path: string | null, as: 'json' | 'text' = 'json') {
  const source = useSource()
  const { epoch } = useConnection()
  // A path that differs only by a trailing `#n` is fetched again: that is how a screen reloads.
  const [state, setState] = useState<{ path?: string; data?: T; error?: string }>({})
  // A read that failed is asked again when the place answers again, or on Try again.
  const retry = state.path === path && state.error !== undefined ? epoch : 0
  useEffect(() => {
    if (!path) return
    let live = true
    source
      .get(path)
      .then((r) => (as === 'json' ? r.json() : r.text()))
      .then(
        (data) => {
          reached()
          if (live) setState({ path, data: data as T })
        },
        (e: Error) => {
          if (unanswered(e)) unreachable()
          if (live) setState({ path, error: unanswered(e) ? notAnswering[source.capabilities.place] : e.message })
        },
      )
    return () => {
      live = false
    }
  }, [path, as, source, retry])
  const current = state.path === path
  return {
    data: current ? state.data : undefined,
    error: current ? state.error : undefined,
    loading: !!path && !current,
  }
}

/**
 * Where citations open, resolved by the place's Source: on this machine, the repository's own
 * files in the editor; on a published site, the repository host at the commit when a remote is
 * known, and plain text otherwise — never a guessed link (surface-spec S-3).
 */
export const RootContext = createContext<Place>({ root: '' })

export function useEditorLink() {
  const place = useContext(RootContext)
  const source = useSource()
  return (file: string, line?: number) => source.link(place, file, line)
}

/** A citation on the repository host opens in a new tab, so the docs stay open; the editor opens where it is. */
export function useLinkTarget(): { target?: string; rel?: string } {
  return useSource().capabilities.links === 'host' ? { target: '_blank', rel: 'noopener noreferrer' } : {}
}

export interface Session {
  mode: 'local' | 'published'
  remote?: string
  commit?: string
  generated_at?: string
  version?: number
  baseline?: number
}

export function when(iso?: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

export function bytes(n: number): string {
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / 1024 / 1024).toFixed(2)} MB`
}

/** A system: several repositories, and the links between them their manifests prove (§4.6). */
export interface SystemResponse {
  name: string
  repos: SystemRepo[]
  links: SystemLink[]
}

export interface SystemRepo {
  name: string
  /** Where it is on this machine: its citations open there. */
  root: string
  version: number
  commit: string
  created_at: string
  applications: number
  /** What the repository says it is for — its root manifest's description, at its line. */
  description?: string
  description_provenance?: Provenance
}

/** One repository's package requiring another's: the requirement in one, the name in the other. */
export interface SystemLink {
  from: string
  to: string
  kind: 'code'
  package: string
  version?: string
  uses: Provenance
  declares: Provenance
  /** Which of the other's code it uses: a commit or a tag, and how far the other has moved since; or the checkout beside it. */
  pin?: { kind: 'commit' | 'tag' | 'checkout'; ref: string; ahead: number }
}

/** Home: the places this machine remembers, the most recently used first (platform-surface §5.3). */
export interface HomeResponse {
  places: HomePlace[]
}

export interface HomePlace {
  id: string
  path: string
  /** The path from ~, when it is under the home folder. */
  shown?: string
  name: string
  kind: 'repository' | 'system' | 'missing'
  /** When it was last opened in the app here; absent when it never was. */
  opened?: string
  touched: string
  /** What is wrong with a place that is missing. */
  problem?: string
  repos?: HomeRepo[]
}

export interface HomeRepo {
  name: string
  root: string
  version: number
  commit: string
  /** The commit checked out now: when it isn't the version's, the code has moved on since. */
  head?: string
  created_at: string
  /** Versions recorded since the place was last opened here; -1 when it never was. */
  since: number
  unresolved: number
  /** Its containers' kinds, in model order. */
  kinds?: string[]
  /** The platform's setup for it, filled in from its remote; absent when its remote is on no provider the platform publishes from. */
  share?: string
}

/** What Start over would take from one of a place's repositories, paths relative to it. */
export interface RemovableRepo {
  name: string
  /** What archdoc wrote and no one changed. */
  ours: string[]
  /** What a person wrote — chapters written in, corrections, saved layouts — taken only when asked. */
  yours: string[]
}

/** What Start over would take from a place; trash is false where archdoc knows no Trash. */
export interface Removable {
  repos: RemovableRepo[]
  trash: boolean
}

/** Start over: how many files and folders went, the folders in the Trash they went to, and the place read again. */
export interface StartedOver {
  moved: number
  to: string[]
  /** The place's id, read again; absent where archdoc can't read it from here. */
  id?: string
}

/** One folder in Add a project's picker. */
export interface PickFolder {
  name: string
  path: string
  /** A git repository, a folder holding some (added as a system), or neither. */
  kind: 'repository' | 'system' | 'folder'
  repos?: number
  /** Its id on the projects list, when it is on it. */
  listed?: string
}

/** A folder's folders, as Add a project shows them: from the home folder down. */
export interface FolderListing {
  path: string
  /** The path as a person writes it: ~/code. */
  shown: string
  /** The folder above, unless this is the home folder. */
  up?: string
  /** Its id on the projects list, when the folder itself is on it. */
  listed?: string
  folders: PickFolder[]
}

/** What a question would send and cost, or the answer remembered for it (platform-surface §6.5). */
/** A question asked before in the conversation, and what was answered: a follow-up carries a few. */
export interface AskEarlier {
  q: string
  a: string
}

export interface AskPreview {
  question: string
  facts: number
  /** How many questions before it a follow-up carries. */
  earlier?: number
  model: string
  /** The model runs on this machine: nothing leaves it, and it costs nothing. */
  local?: boolean
  /** Where the request goes: "Anthropic, on your key", or the local model and its address. */
  to?: string
  sends: string
  bytes: number
  estimate: Estimate
  remembered?: AskAnswer
  remembered_at?: string
}

/** What one paid run of Enhance with AI would send, from a dry run of the pipeline. */
export interface UpdateAsk {
  what: 'label' | 'explain' | 'interpret'
  model: string
  sends: string
  requests: number
  bytes: number
  usd: number
  known: boolean
}

/** What Enhance with AI would send and cost; key is whether a model can be asked from where archdoc was started — a key, or a local model. */
export interface UpdatePreview {
  asks: UpdateAsk[]
  key: boolean
  /** Where the requests go: "Anthropic, on your key", "OpenAI, on your key", or the local model and its address. */
  to?: string
}

/** The last update the app ran, as it ended. */
export interface UpdateEnd {
  ai: boolean
  started: string
  finished: string
  error?: string
  version?: number
  changed: boolean
  /** The person stopped it; what was written before is kept. */
  stopped?: boolean
  log?: string
}

/** Where AI runs (Enhance with AI): online — Claude, OpenAI or Gemini, on the person's key — or a model on this machine, and who decided. */
export interface AIChoice {
  where: 'online' | 'local'
  /** Online, whose API answers: "anthropic", "openai", "gemini". */
  provider?: string
  url?: string
  /** On this machine, the local model; online, the provider's model chosen, or none for archdoc's own choice. */
  model?: string
  /** default: nothing chosen; settings: chosen in the app; environment: set in the terminal, which the app can't change — var says by which variable. */
  by: 'default' | 'settings' | 'environment'
  var?: string
}

/** A provider as this machine has it: whether its key is set where archdoc started — never the key — and the models archdoc asks it. */
export interface AIProvider {
  id: string
  name: string
  company: string
  key_var: string
  key: boolean
  models: { name: string; note?: string }[]
}

/** What this machine has for AI: each provider's key, found or not, and the local model servers with their models. key is Anthropic's, as before there were providers. */
export interface AIFound {
  key: boolean
  providers?: AIProvider[]
  servers: { kind: 'ollama' | 'lmstudio'; name: string; url: string; models: { name: string; bytes?: number; note?: string }[] }[]
}

/** GET /api/ai: where AI runs, what was found, and whether a request could be sent. */
export interface AIWhere {
  can: boolean
  choice?: AIChoice
  found?: AIFound
  ready?: boolean
}

/** One run that asked a model, as .archdoc/enhanced.json keeps it. */
export interface Enhancement {
  at: string
  where: 'online' | 'local'
  /** Online, whose API answered; none on an entry written before there were providers, which was Anthropic's. */
  provider?: string
  models: string[]
  cost: number
  cost_known: boolean
  descriptions?: number
  parts?: number
  system?: boolean
}

/** GET /api/ai/enhanced: the enhancements, newest first; what AI wrote of the latest version, by model; and what is missing. */
export interface Enhanced {
  history: Enhancement[]
  descriptions?: { count: number; by: Record<string, number> }
  parts?: { count: number; of?: number; stale?: number; by: Record<string, number> }
  system?: { current: boolean; by: string[]; features: number; review: number }
  missing?: { parts: { id: string; name: string }[] }
}

/** Where a request goes when the server does not say: Claude, on the person's key. */
export const anthropic = 'Anthropic, on your key'

/** A model by the name a person knows it: Haiku, Sonnet; a local model by its own. */
export function shortModel(m?: string): string {
  if (!m) return ''
  const claude = /^claude-(haiku|sonnet|opus)/.exec(m)
  return claude ? claude[1][0].toUpperCase() + claude[1].slice(1) : m
}

/** Whether the code has moved on since a version: its commit is not the one checked out now. */
export const movedOn = (commit?: string, head?: string) => !!commit && !!head && commit !== head

export interface Estimate {
  usd: number
  known: boolean
  tokens_in: number
  tokens_out: number
}

/** A claim: one sentence the model wrote, the facts it cites, and where each is proven. */
export interface Claim {
  text: string
  facts: string[] | null
  cites: Provenance[] | null
}

export interface AskAnswer {
  question: string
  claims: Claim[] | null
  /** What the facts did not settle, in the model's words. */
  not_found?: string
  facts: number
  model?: string
}

/** The plan a person named, what a check would send and cost, and its check (§6.3). */
export interface PlanResponse {
  files: string[]
  items: PlanItem[]
  more?: number
  problem?: string
  facts?: number
  additions?: number
  model: string
  /** Where the request goes: "Anthropic, on your key", or the local model and its address. */
  to?: string
  sends: string
  bytes?: number
  estimate?: Estimate
  /** The check for this plan and this code. */
  check?: PlanCheck
  /** The last check, for an earlier plan or earlier code. */
  earlier?: PlanCheck
  checked_at?: string
}

export interface PlanItem {
  id: string
  text: string
  provenance: Provenance
}

export interface PlanCheck {
  verdicts: { item: PlanItem; status: 'built' | 'missing' | 'unclear'; claim: Claim }[]
  extras: Claim[] | null
  facts: number
  additions: number
  model?: string
}

// ——— the system explained ———
// What Enhance with AI's whole system (and the website's Explaining phase) made of a version: the engine's
// Interpretation, read at /api/interpretation. Every claim cites facts by their IDs and carries its
// mark; the app computes nothing it did not store.

/** A claim's mark (platform-surface §4.7): proven by a rule over facts, or written by a model. */
export type Mark = 'proven' | 'written-by-ai'

export interface InterpretedClaim {
  text: string
  cites: string[]
  mark: Mark
}

/** A feature, a concept or an area: what it holds — entry, table or component IDs. */
export interface InterpretedGroup {
  name: string
  says: string
  members: string[]
  /** A feature's components, the parts its flows pass through. */
  parts?: string[]
  /** The area nearly every other one uses. */
  everywhere?: boolean
  /** A feature's: what starts the process, and what is true or visible when it is done — in AI's words. */
  starts?: string
  ends?: string
  /** A feature's chains, as the model holds them. */
  chains?: string[]
  /** A feature's process as its own request told it, along one flow; absent where none was. */
  process?: Process
  mark: Mark
}

/** A feature's process as AI told it: along the flow of its largest chain, the one its rail draws. */
export interface Process {
  /** The entry point whose flow the steps follow. */
  flow: string
  overview: InterpretedClaim
  /** The flow told in runs of its steps, numbered as its own, then its background on. */
  steps?: ScenarioStep[]
  fails?: InterpretedClaim
  background?: InterpretedClaim
}

/** A chain that is no process of the system's users: what it is, and who uses it. */
export interface Supporting {
  chain: string
  members: string[]
  what: string
  who?: string
  mark: Mark
}

export interface ScenarioStep {
  text: string
  /** The steps of the flow, as the model was given them, this sentence stands for: its own, then its background work. */
  from: number
  to: number
  background?: boolean
  /** The elements those steps touch: components, tables, jobs, routes. */
  crosses?: string[]
}

export interface Scenario {
  /** A sentence with its person: "Maya backs up a photo from her phone". */
  title: string
  /** Who, when and where — made up, and nothing else is. */
  moment?: string
  /** The feature it is an example of: "feature:2". */
  feature?: string
  /** The entry point whose flow the story follows. */
  flow: string
  steps: ScenarioStep[]
  mark: Mark
}

export interface ReviewPoint {
  text: string
  kind: 'observation' | 'question'
  cites: string[]
  mark: Mark
}

/** What to notice in one diagram, by the view's name. */
export interface DiagramNote {
  diagram: string
  text: string
  cites: string[]
  mark: Mark
}

export interface Interpretation {
  thesis: InterpretedClaim
  features: InterpretedGroup[]
  /** The chains that are no process of the system's users, listed apart. */
  supporting?: Supporting[]
  concepts: InterpretedGroup[]
  areas?: InterpretedGroup[]
  /** The container the areas divide. */
  areas_of?: string
  scenarios: Scenario[] | null
  review: ReviewPoint[] | null
  notes?: DiagramNote[]
  /** Features that look drawn by container or by kind rather than purpose: said, not changed. */
  flags?: string[]
  fixes?: Record<string, number>
  /** What the AI wrote and archdoc took out rather than show: each sentence its check found unsupported. Absent before 28 Nov. */
  left_out?: { about: string; text: string; now?: string; why: string }[]
  calls: { stage: string; model: string; input_tokens: number; output_tokens: number; cost: number; cost_known: boolean }[]
  cost: number
  cost_known: boolean
  fingerprint?: string
}

/**
 * The explanation of a version, or none. A version without one — never explained, or of an
 * architecture other than the one explained — is a state, not an error: `missing` says why.
 */
export function useInterpretation(version?: number | null) {
  const { data, error, loading } = useApi<Interpretation>(
    '/api/interpretation' + (version ? `?version=${version}` : ''),
  )
  return { interpretation: data, missing: error, loading }
}
