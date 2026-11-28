import type { ReactNode } from 'react'
import { useEffect, useRef, useState } from 'react'
import type { FolderListing, HomePlace, HomeRepo, HomeResponse, PickFolder, Removable, RemovableRepo, StartedOver } from '../api'
import { movedOn } from '../api'
import { oursSays, yoursSays } from '../removal'
import { number } from '../sentence'
import { WebsiteBar } from '../shell/WebsiteBar'
import type { Homes, Source } from '../source'
import { Eyebrow, Failure, Loading, TruthMark } from '../ui/marks'

const day = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })
const and = (items: string[]) => (items.length <= 1 ? items.join('') : `${items.slice(0, -1).join(', ')} and ${items[items.length - 1]}`)
const times = (n: number) => (n === 1 ? 'once' : n === 2 ? 'twice' : `${number(n)} times`)
const changed = (p: HomePlace) => (p.repos ?? []).some((r) => r.since > 0)
const stale = (p: HomePlace) => (p.repos ?? []).some((r) => movedOn(r.commit, r.head))
const message = (e: unknown) => (e instanceof Error ? e.message : String(e))
const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms))

/** Whether the page is phone-wide: a card a row, and the icons named. */
function usePhone(): boolean {
  const q = '(max-width: 640px)'
  const [on, setOn] = useState(() => typeof matchMedia !== 'undefined' && matchMedia(q).matches)
  useEffect(() => {
    if (typeof matchMedia === 'undefined') return
    const m = matchMedia(q)
    const change = () => setOn(m.matches)
    m.addEventListener('change', change)
    return () => m.removeEventListener('change', change)
  }, [])
  return on
}

/** A card's panel: Start over, Share with your team, or Remove from the list. */
type PanelKind = 'again' | 'share' | 'remove'
interface Open {
  id: string
  kind: PanelKind
  /** Where its notch points: the middle of the icon that opened it, from the grid's left edge. */
  notch: number
}
/** What Start over did, kept on the card afterwards. */
interface Started {
  moved: number
  to: string[]
  yours: boolean
}

/**
 * Projects, on this machine (the platform's docs/local-version.md §6; the library until 23 Nov 2026,
 * and Home before that): every project archdoc has documented here — a repository, or a folder of
 * them read as one system — with the hosted Projects card's look (UI consistency, 6; Projects on this
 * machine): one centred column, two cards a row, a serif name, its folder in mono, its lines, and its
 * actions as links over a rule — Open, Update — with the occasional ones as icons. An icon's panel —
 * Start over, Share with your team, Remove from the list — opens under the card's row, the row's
 * width, with a notch at the icon, so the cards keep lining up.
 */
export function Projects(props: {
  data?: HomeResponse
  error?: Error
  missing?: boolean
  /** The notice above the list: archdoc stopped. */
  band?: ReactNode
  home: Homes
  onOpen: (p: HomePlace) => void
  onAdded: (id: string) => void
  onForget: (p: HomePlace) => Promise<void>
  /** Start over: archdoc’s files to the Trash — a person’s too, when yours — then read again; the list read anew. */
  onStartOver: (p: HomePlace, yours: boolean) => Promise<StartedOver>
  onHome: () => void
}) {
  const [adding, setAdding] = useState(false)
  const [open, setOpen] = useState<Open | null>(null)
  const [started, setStarted] = useState<Record<string, Started>>({})
  const grid = useRef<HTMLDivElement>(null)
  const phone = usePhone()
  const perRow = phone ? 1 : 2
  const places = props.data?.places ?? []
  const add = (
    <button className="btn btn-ink projects-add" onClick={() => setAdding(true)}>
      <svg aria-hidden="true" width="12" height="12" viewBox="0 0 12 12" fill="none" stroke="currentColor" strokeWidth="1.6">
        <path d="M6 1.5v9M1.5 6h9" />
      </svg>
      Add a project
    </button>
  )
  const toggle = (p: HomePlace, kind: PanelKind, icon: HTMLElement) => {
    if (open?.id === p.id && open.kind === kind) return setOpen(null)
    const g = grid.current?.getBoundingClientRect()
    const r = icon.getBoundingClientRect()
    setOpen({ id: p.id, kind, notch: g ? r.left + r.width / 2 - g.left : 40 })
  }
  const at = open ? places.findIndex((p) => p.id === open.id) : -1
  const openPlace = at >= 0 ? places[at] : undefined
  return (
    <div className="shell">
      <WebsiteBar onStart={props.onHome}>
        <nav className="crumbs" aria-label="Where you are">
          <span className="crumb current" aria-current="page">
            Projects
          </span>
        </nav>
      </WebsiteBar>
      {props.band}
      <main className="shell-main page">
        <div className="projects-page">
          {props.error ? (
            <Failure error={props.error.message} whole />
          ) : !props.data ? (
            <Loading q="What do you document on this machine?" what="the projects this machine remembers" />
          ) : (
            <>
              <div className="page-q">What do you document on this machine?</div>
              {props.missing && <p className="gone-more">That address names no project this machine remembers. These are the ones it does:</p>}
              {places.length ? (
                <>
                  <h1 className="projects-head">{headSentence(places)}</h1>
                  <div className="projects-acts">{add}</div>
                  <div className="projects-cards" ref={grid}>
                    {places.map((p, i) => (
                      <Card
                        key={p.id}
                        p={p}
                        order={i * 2}
                        home={props.home}
                        open={open?.id === p.id ? open.kind : undefined}
                        started={started[p.id]}
                        onPanel={(kind, icon) => toggle(p, kind, icon)}
                        onOpen={() => props.onOpen(p)}
                        onFind={() => setAdding(true)}
                      />
                    ))}
                    {open && openPlace && (
                      <Panel
                        key={`${open.id} ${open.kind}`}
                        p={openPlace}
                        kind={open.kind}
                        notch={open.notch}
                        // After the last card of the row that holds the card: (its row + 1) · perRow cards, each two apart.
                        order={(Math.floor(at / perRow) + 1) * perRow * 2 - 1}
                        home={props.home}
                        onClose={() => setOpen(null)}
                        onForget={() => props.onForget(openPlace).then(() => setOpen(null))}
                        onStartOver={(yours) =>
                          props.onStartOver(openPlace, yours).then((r) => {
                            setStarted((s) => ({ ...s, [openPlace.id]: { moved: r.moved, to: r.to, yours } }))
                            setOpen(null)
                          })
                        }
                      />
                    )}
                  </div>
                </>
              ) : (
                <>
                  <h1 className="projects-head">No projects yet.</h1>
                  <p className="projects-p">
                    A project is a repository, or a folder of them read together as one system. archdoc reads it here, on this machine — free,
                    offline, nothing sent — and writes only <span className="mono">.archdoc/</span> inside it.
                  </p>
                  <div className="projects-acts">{add}</div>
                  <ol className="projects-steps">
                    <li>Add a project, and choose its folder.</li>
                    <li>archdoc reads it and opens its documentation here.</li>
                    <li>
                      Or, in a terminal, in the project’s folder: <span className="mono">archdoc .</span>
                    </li>
                  </ol>
                </>
              )}
            </>
          )}
        </div>
      </main>
      {adding && <AddAProject home={props.home} onClose={() => setAdding(false)} onAdded={props.onAdded} />}
    </div>
  )
}

/** The sentence across every project: how many, what changed since each was last opened, what never was, what is gone. */
function headSentence(places: HomePlace[]): string {
  const there = places.filter((p) => p.kind !== 'missing')
  const moved = there.filter(changed).map((p) => p.name)
  const never = there.filter((p) => !p.opened).map((p) => p.name)
  const gone = places.filter((p) => p.kind === 'missing').map((p) => p.name)
  const many = `${number(places.length)} projects`
  const out: string[] = [`${places.length === 1 ? 'One project' : many[0].toUpperCase() + many.slice(1)} on this machine.`]
  if (moved.length) out.push(`${and(moved)} changed the architecture since you last opened ${moved.length === 1 ? 'it' : 'them'}.`)
  else if (there.length > never.length) out.push(`Nothing changed the architecture since you last opened ${there.length - never.length === 1 ? 'it' : 'each one'}.`)
  if (never.length) out.push(`${and(never)} ${never.length === 1 ? 'hasn’t' : 'haven’t'} been opened here yet.`)
  const behind = there.filter(stale).map((p) => p.name)
  if (behind.length) out.push(`${and(behind)} ${behind.length === 1 ? 'has' : 'have'} new commits since ${behind.length === 1 ? 'its' : 'their'} docs.`)
  if (gone.length) out.push(`${and(gone)} ${gone.length === 1 ? 'isn’t where it was' : 'aren’t where they were'}.`)
  return out.join(' ')
}

/** The sources a project's repositories are updated through: the repository's, or each of a system's. */
function repoSources(home: Homes, p: HomePlace): Source[] {
  const source = home.open(p)
  if (p.kind === 'system' && source.system) return (p.repos ?? []).map((r) => source.system!.open(r.name))
  return [source]
}

interface UpdatingState {
  running?: boolean
  last?: { error?: string; changed: boolean; version?: number }
}

/**
 * Update, on a card: each repository read again — free, offline, as on its own page — and followed
 * here until every one has ended.
 */
async function updateAll(sources: Source[]): Promise<string> {
  await Promise.all(sources.map((s) => s.act('/api/update')))
  for (;;) {
    await sleep(1200)
    const states: UpdatingState[] = await Promise.all(sources.map((s) => s.get('/api/updating').then((r) => r.json())))
    if (states.some((u) => u.running)) continue
    const failed = states.find((u) => u.last?.error)
    if (failed) throw new Error(failed.last!.error)
    return states.some((u) => u.last?.changed) ? 'Updated: the architecture changed, and a new version is recorded.' : 'Updated: the architecture is as it was.'
  }
}

/** The card's occasional actions, drawn as the top bar's icons are: a 16-unit grid, a 1.6 stroke. */
const ICONS = {
  folder: 'M1.75 4.25h4.5l1.5 1.5h6.5v7H1.75z',
  team: 'M6 7.5a2.25 2.25 0 1 0 0-4.5 2.25 2.25 0 0 0 0 4.5zM1.75 13c.5-2.3 2.1-3.5 4.25-3.5s3.75 1.2 4.25 3.5M11 3.2a2.1 2.1 0 0 1 0 4.1M12.2 9.7c1.2.5 1.9 1.6 2.1 3.3',
  again: 'M2.75 8a5.25 5.25 0 1 0 1.6-3.8M2.75 2.5v3h3',
  remove: 'M4.5 4.5l7 7M11.5 4.5l-7 7',
}
/** What a project is, in its tile: a repository's folder, or a system's several boxes. */
const GLYPHS = {
  repository: 'M2 3.5h4.5l1.5 1.5H14v8H2z',
  system: 'M1.5 3h5v4h-5zM9.5 3h5v4h-5zM5.5 9h5v4h-5zM4 7v2M12 7v2',
}

/**
 * An icon for a card action. With a mouse its name is its tooltip and its label; on a touch screen,
 * and at phone width, the name shows under it (styles: `.projects-icon-name`).
 */
function IconButton(props: { name: string; short: string; icon: string; open?: boolean; onClick: (e: React.MouseEvent<HTMLButtonElement>) => void }) {
  return (
    <button className={`projects-icon ${props.open ? 'on' : ''}`} title={props.name} aria-label={props.name} aria-expanded={props.open} onClick={props.onClick}>
      <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d={props.icon} />
      </svg>
      <span className="projects-icon-name" aria-hidden="true">
        {props.short}
      </span>
    </button>
  )
}

/** One project: what it is, where it is, a line per repository, and what to do. */
function Card({
  p,
  order,
  home,
  open,
  started,
  onPanel,
  onOpen,
  onFind,
}: {
  p: HomePlace
  order: number
  home: Homes
  open?: PanelKind
  started?: Started
  onPanel: (kind: PanelKind, icon: HTMLElement) => void
  onOpen: () => void
  onFind: () => void
}) {
  const repos = p.repos ?? []
  const last = [...repos].sort((a, b) => b.created_at.localeCompare(a.created_at))[0]
  const gone = p.kind === 'missing'
  const [state, setState] = useState<{ updating?: boolean; said?: string; error?: string }>({})
  const act = (f: () => Promise<string | void>) => () =>
    f().then(
      (said) => setState((s) => ({ ...s, updating: false, said: said || undefined, error: undefined })),
      (e) => setState((s) => ({ ...s, updating: false, said: undefined, error: message(e) })),
    )
  const update = act(() => {
    setState((s) => ({ ...s, updating: true, said: undefined, error: undefined }))
    return updateAll(repoSources(home, p))
  })
  const panel = (kind: PanelKind) => (e: React.MouseEvent<HTMLButtonElement>) => onPanel(kind, e.currentTarget)
  return (
    <div className={`projects-card ${gone ? 'gone' : ''} ${open ? 'open' : ''}`} style={{ order }}>
      <div className="projects-card-head">
        <span className="projects-glyph" aria-hidden="true">
          <svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.4">
            <path d={p.kind === 'system' ? GLYPHS.system : GLYPHS.repository} />
          </svg>
        </span>
        {gone ? (
          <span className="projects-card-title">{p.name}</span>
        ) : (
          <button className="projects-card-title" onClick={onOpen}>
            {p.name}
          </button>
        )}
        {p.kind === 'system' && <span className="projects-tag">System</span>}
      </div>
      <div className="projects-card-sub mono" title={p.path}>
        {p.shown ?? p.path}
        {p.kind === 'system' && ` · ${number(repos.length)} repositories`}
      </div>
      <div className="projects-card-lines">
        {gone ? (
          <div className="projects-card-line is-stale">
            <span className="home-glyph" aria-hidden="true">
              !
            </span>
            <span>{p.problem ?? 'isn’t where it was — moved, renamed or deleted'}</span>
          </div>
        ) : started ? (
          <div className="projects-card-line">
            <span className="home-glyph" aria-hidden="true">
              •
            </span>
            <span>version 1, from the code alone · opened just now</span>
          </div>
        ) : (
          repos.map((r) => <Lines key={r.root} r={r} system={p.kind === 'system'} />)
        )}
        {last && !started && !gone && (
          <div className="projects-card-line muted mono">
            <span />
            <span>
              last changed {day(last.created_at)} · version {last.version} · {last.commit.slice(0, 7)}
            </span>
          </div>
        )}
      </div>
      {started && (
        <div className="projects-card-notice" role="status">
          <span className="strong">Started over.</span>
          <span className="muted">
            archdoc’s {number(started.moved)} {started.moved === 1 ? 'file is' : 'files are'} in the Trash
            {started.to.length ? `, in ${and(started.to.map((t) => `“${t}”`))}` : ''}; {started.yours ? 'what you wrote went with them.' : 'what you wrote stayed.'}
          </span>
        </div>
      )}
      {state.said && (
        <p className="projects-card-note" role="status">
          {state.said}
        </p>
      )}
      {state.error && (
        <p className="projects-card-note pop-note" role="alert">
          {state.error}
        </p>
      )}
      <div className="projects-card-acts">
        {gone ? (
          <button className="projects-link" onClick={onFind}>
            Find it…
          </button>
        ) : (
          <>
            <button className="projects-link" onClick={onOpen}>
              Open →
            </button>
            <button className="projects-link" disabled={state.updating} onClick={update}>
              {state.updating ? 'Updating…' : 'Update'}
            </button>
          </>
        )}
        <span className="projects-icons" role="group" aria-label={`More for ${p.name}`}>
          {!gone && (
            <>
              <IconButton name="Show in folder" short="Folder" icon={ICONS.folder} onClick={act(() => home.reveal(p.id))} />
              <IconButton name="Share with your team" short="Share" icon={ICONS.team} open={open === 'share'} onClick={panel('share')} />
              <IconButton name="Start over…" short="Start over" icon={ICONS.again} open={open === 'again'} onClick={panel('again')} />
            </>
          )}
          <IconButton name="Remove from the list" short="Remove" icon={ICONS.remove} open={open === 'remove'} onClick={panel('remove')} />
        </span>
      </div>
    </div>
  )
}

/** A card's panel, under its row: the row's width, its notch at the icon that opened it. */
function Panel(props: {
  p: HomePlace
  kind: PanelKind
  notch: number
  order: number
  home: Homes
  onClose: () => void
  onForget: () => Promise<void>
  onStartOver: (yours: boolean) => Promise<void>
}) {
  const { p } = props
  const title = { again: `Start ${p.name} over`, share: `Share ${p.name} with your team`, remove: `Remove ${p.name} from the list` }[props.kind]
  return (
    <div className="projects-panel" role="group" aria-label={title} style={{ order: props.order }}>
      <span className="projects-notch" aria-hidden="true" style={{ left: props.notch - 6 }} />
      <div className="projects-panel-head">
        <span className="projects-panel-title">{title}</span>
        <button className="link-btn muted" onClick={props.onClose}>
          Close
        </button>
      </div>
      {props.kind === 'again' && <StartOver p={p} home={props.home} onStartOver={props.onStartOver} onCancel={props.onClose} />}
      {props.kind === 'share' && <Share p={p} />}
      {props.kind === 'remove' && <Forget name={p.name} gone={p.kind === 'missing'} onForget={props.onForget} onCancel={props.onClose} />}
    </div>
  )
}

/**
 * Share with your team (local-version.md §6.1): the platform's setup for each repository, which
 * writes the CI workflow that publishes its documentation. The team reads it there without
 * installing anything; the code stays where it is.
 */
function Share({ p }: { p: HomePlace }) {
  const repos = p.repos ?? []
  return (
    <>
      <p className="projects-panel-line">
        Your team reads {p.name} on the platform, published from its CI: the code never leaves it. Set it up there, once, for {repos.length === 1 ? 'its repository' : 'each repository'}.
      </p>
      <div className="projects-rows">
        {repos.map((r) => (
          <div key={r.root} className="projects-row two">
            <span className="mono">{r.name}</span>
            {r.share ? (
              <a className="projects-link" href={r.share} target="_blank" rel="noopener noreferrer">
                Set it up on the platform →
              </a>
            ) : (
              <span className="muted">its remote isn’t on GitHub, GitLab or Bitbucket, so the platform can’t publish it from CI yet.</span>
            )}
          </div>
        ))}
      </div>
    </>
  )
}

/** A repository's status lines: what changed since it was last opened here, and what couldn't be resolved. */
function Lines({ r, system }: { r: HomeRepo; system: boolean }) {
  const who = system ? `${r.name}: ` : ''
  return (
    <>
      <div className={`projects-card-line ${r.since > 0 ? 'is-changed' : ''}`}>
        <span className="home-glyph" aria-hidden="true">
          {r.since > 0 ? 'Δ' : '•'}
        </span>
        <span>
          {who}
          {r.since > 0 ? `the architecture changed ${times(r.since)} since you last opened it` : r.since === 0 ? 'unchanged since you last opened it' : 'not opened here yet'}
        </span>
      </div>
      {movedOn(r.commit, r.head) && (
        <div className="projects-card-line is-stale">
          <span className="home-glyph" aria-hidden="true">
            !
          </span>
          <span>
            {who}out of date — <span className="mono">{r.head?.slice(0, 7)}</span> is checked out; these docs are from <span className="mono">{r.commit.slice(0, 7)}</span>
          </span>
        </div>
      )}
      {r.unresolved > 0 && (
        <div className="projects-card-line is-unres">
          <TruthMark state="unresolved" />
          <span>
            {who}
            {r.unresolved} {r.unresolved === 1 ? 'thing' : 'things'} couldn’t be resolved
          </span>
        </div>
      )}
    </>
  )
}

/**
 * Remove from the list (local-version.md §6): the list only — the folder's .archdoc/ stays, and
 * archdoc . there brings it back. Asked once, in the card's panel, before it goes.
 */
function Forget({ name, gone, onForget, onCancel }: { name: string; gone: boolean; onForget: () => Promise<void>; onCancel: () => void }) {
  const [state, setState] = useState<{ busy?: boolean; error?: string }>({})
  return (
    <>
      <p className="projects-panel-line">
        {gone ? (
          `Takes ${name} off this list. archdoc can’t find its folder; if it turns up, archdoc . there brings it back.`
        ) : (
          <>
            Takes {name} off this list only. Its folder and what archdoc keeps in it, <span className="mono">.archdoc/</span>, stay; <span className="mono">archdoc .</span> there brings
            it back as it was.
          </>
        )}
      </p>
      <div className="projects-panel-acts">
        <button
          className="btn btn-outline"
          disabled={state.busy}
          onClick={() => {
            setState({ busy: true })
            onForget().catch((e: unknown) => setState({ error: message(e) }))
          }}
        >
          Remove from the list
        </button>
        <button className="link-btn" onClick={onCancel}>
          Cancel
        </button>
      </div>
      {state.error && (
        <p className="pop-note" role="alert">
          {state.error}
        </p>
      )}
    </>
  )
}

/** What one repository's own files are, in the rows of Start over: .archdoc/, and what archdoc wrote in docs/architecture/. */
function oursRows(r: RemovableRepo, versions: number | undefined, system: boolean): { path: string; says: string }[] {
  const at = system ? `${r.name}/` : ''
  const rows: { path: string; says: string }[] = []
  if (r.ours.some((x) => x === '.archdoc' || x.startsWith('.archdoc/'))) {
    rows.push({ path: `${at}.archdoc/`, says: `${versions ? `its ${number(versions)} ${versions === 1 ? 'version' : 'versions'}` : 'its versions'}, the model and the AI’s explanations` })
  }
  const docs = r.ours.filter((x) => x.startsWith('docs/architecture/')).length
  if (docs) rows.push({ path: `${at}docs/architecture/`, says: `${docs === 1 ? 'one file' : `${number(docs)} files`} archdoc wrote, as it wrote ${docs === 1 ? 'it' : 'them'}` })
  if (!rows.length && r.ours.length) rows.push({ path: at || './', says: oursSays(r.ours) })
  return rows
}

/**
 * Start over: the project as on its first day. What archdoc wrote in it and no one changed —
 * .archdoc/ with its history and AI explanations, the generated documents and diagrams, the chapters
 * still as archdoc created them — moved to the Trash, never deleted; what a person wrote only when
 * ticked. Then archdoc reads it again, free and offline: version 1, no AI.
 */
function StartOver({ p, home, onStartOver, onCancel }: { p: HomePlace; home: Homes; onStartOver: (yours: boolean) => Promise<void>; onCancel: () => void }) {
  const [what, setWhat] = useState<{ data?: Removable; error?: string }>({})
  const [yours, setYours] = useState(false)
  const [state, setState] = useState<{ since?: number; error?: string }>({})
  const [now, setNow] = useState(Date.now())
  useEffect(() => {
    let live = true
    home.removable(p.id).then(
      (data) => live && setWhat({ data }),
      (e: unknown) => live && setWhat({ error: message(e) }),
    )
    return () => {
      live = false
    }
  }, [home, p.id])
  useEffect(() => {
    if (!state.since) return
    const t = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(t)
  }, [state.since])
  if (what.error) {
    return (
      <p className="pop-note" role="alert">
        {what.error}
      </p>
    )
  }
  if (!what.data) return <p className="projects-panel-line muted">Looking at what archdoc wrote in {p.name}…</p>
  const repos = what.data.repos
  const system = p.kind === 'system'
  const versions = new Map((p.repos ?? []).map((r) => [r.name, r.version]))
  const rows = repos.flatMap((r) => oursRows(r, versions.get(r.name), system))
  const mine = repos.flatMap((r) => r.yours.map((y) => (system ? `${r.name}: ${yoursSays(y)}` : yoursSays(y))))
  const files = repos.reduce((n, r) => n + r.ours.length + (yours ? r.yours.length : 0), 0)
  const nothing = !rows.length && !mine.length
  const folder = system ? 'a folder per repository' : `“${p.name} — archdoc files”`
  const busy = state.since !== undefined
  return (
    <>
      <p className="projects-panel-line">As on its first day: archdoc reads {p.name} again, free and offline — version 1, no AI.</p>
      {nothing ? (
        <p className="projects-panel-line">archdoc has no files left in it to move first.</p>
      ) : (
        <>
          <div className="projects-rows">
            <div className="eyebrow">To the Trash, in {folder}, where you can put them back</div>
            {rows.map((r) => (
              <div key={r.path} className="projects-row">
                <span className="mono">{r.path}</span>
                <span className="muted">{r.says}</span>
              </div>
            ))}
            {!rows.length && <div className="projects-row muted">Nothing archdoc wrote is left as it wrote it.</div>}
          </div>
          {mine.length > 0 && (
            <label className="projects-yours">
              <input type="checkbox" checked={yours} disabled={busy} onChange={(e) => setYours(e.target.checked)} />
              <span className="strong">
                Also what you wrote — {mine.length === 1 ? 'one file' : `${number(mine.length)} files`}
              </span>
              <span />
              <span className="muted">
                {yours ? `Ticked, these go to the Trash too: ${and(mine)}.` : `Unticked, they stay, and ${p.name} starts over with them: ${and(mine)}.`}
              </span>
            </label>
          )}
          <p className="projects-panel-line muted small">Anything else in the folder stays.</p>
        </>
      )}
      {!what.data.trash && !nothing ? (
        <p className="pop-note" role="alert">
          archdoc can’t move files to the Trash on this system yet. Show in folder, and remove them there.
        </p>
      ) : busy ? (
        <div className="projects-running" role="status" aria-busy="true">
          <span className="strong">Starting {p.name} over</span>
          <span className="muted">
            {number(files)} {files === 1 ? 'file' : 'files'} to the Trash · reading {p.name} again, free and offline… {Math.max(0, Math.round((now - state.since!) / 1000))} s
          </span>
          <span className="projects-bar" aria-hidden="true">
            <span />
          </span>
        </div>
      ) : (
        <div className="projects-panel-acts">
          <button
            className="btn btn-ink"
            onClick={() => {
              setNow(Date.now())
              setState({ since: Date.now() })
              onStartOver(yours).catch((e: unknown) => setState({ error: message(e) }))
            }}
          >
            Start over
          </button>
          <button className="link-btn" onClick={onCancel}>
            Cancel
          </button>
        </div>
      )}
      {state.error && (
        <p className="pop-note" role="alert">
          {state.error}
        </p>
      )}
    </>
  )
}

const kindSays = (f: PickFolder) => (f.kind === 'repository' ? 'git repository' : f.kind === 'system' ? `${number(f.repos ?? 0)} git ${f.repos === 1 ? 'repository' : 'repositories'}` : 'folder')

/**
 * Add a project (local-version.md §6): archdoc's own folder picker, since a web page cannot learn a
 * folder's path — the browser's picker hands over files, never where they are. This machine's
 * archdoc lists the folders, from the home folder down, marking git repositories, folders holding
 * several (added as one system) and what is on the list already; the chosen one is read as
 * `archdoc <path>` reads it, then opened.
 */
function AddAProject({ home, onClose, onAdded }: { home: Homes; onClose: () => void; onAdded: (id: string) => void }) {
  const [at, setAt] = useState<string | undefined>()
  const [list, setList] = useState<{ data?: FolderListing; error?: string }>({})
  const [chosen, setChosen] = useState<PickFolder>()
  const [adding, setAdding] = useState<{ busy?: boolean; error?: string }>({})

  useEffect(() => {
    let live = true
    setChosen(undefined)
    home.folders(at).then(
      (data) => live && setList({ data }),
      (e) => live && setList({ error: message(e) }),
    )
    return () => {
      live = false
    }
  }, [home, at])
  useEffect(() => {
    const esc = (e: KeyboardEvent) => e.key === 'Escape' && !adding.busy && onClose()
    document.addEventListener('keydown', esc)
    return () => document.removeEventListener('keydown', esc)
  }, [onClose, adding.busy])

  const data = list.data
  const add = async () => {
    if (!chosen) return
    if (chosen.listed) return onAdded(chosen.listed)
    setAdding({ busy: true })
    try {
      onAdded(await home.add(chosen.path))
    } catch (e) {
      setAdding({ error: message(e) })
    }
  }
  return (
    <div className="dialog-scrim" onClick={() => !adding.busy && onClose()}>
      <div className="dialog picker" role="dialog" aria-label="Add a project" onClick={(e) => e.stopPropagation()}>
        <Eyebrow>Add a project</Eyebrow>
        <div className="picker-where">
          <span className="mono">{data?.shown ?? '…'}</span>
          <button className="tool" disabled={!data?.up || adding.busy} onClick={() => setAt(data?.up)}>
            Up
          </button>
        </div>
        {list.error ? (
          <p className="dialog-error">{list.error}</p>
        ) : !data ? (
          <p className="dialog-note">Listing the folders…</p>
        ) : !data.folders.length ? (
          <p className="dialog-note">No folders here.</p>
        ) : (
          <ul className="picker-list" role="listbox" aria-label="Folders">
            {data.folders.map((f) => (
              <li key={f.path} role="option" aria-selected={chosen?.path === f.path}>
                <button
                  className={`picker-row ${chosen?.path === f.path ? 'chosen' : ''}`}
                  disabled={adding.busy}
                  onClick={() => setChosen(f)}
                  onDoubleClick={() => f.kind !== 'repository' && setAt(f.path)}
                >
                  <span className="picker-name mono">{f.name}</span>
                  <span className="picker-kind">{kindSays(f)}</span>
                  <span className="picker-listed">{f.listed ? 'on the list' : ''}</span>
                </button>
                {f.kind !== 'repository' && (
                  <button className="tool picker-in" disabled={adding.busy} onClick={() => setAt(f.path)} aria-label={`Open ${f.name}`}>
                    ›
                  </button>
                )}
              </li>
            ))}
          </ul>
        )}
        <p className="dialog-note">
          {chosen ? (
            <>
              Chosen: <span className="mono">{`${data?.shown}/${chosen.name}`}</span>.{' '}
              {chosen.listed
                ? 'It is on the list already.'
                : chosen.kind === 'system'
                  ? `archdoc reads each of its ${number(chosen.repos ?? 0)} repositories here, on this machine — free, offline — as one system, and writes only .archdoc/ inside each.`
                  : 'archdoc reads it here, on this machine — free, offline — and writes only .archdoc/ inside it.'}
            </>
          ) : (
            'Choose a repository, or a folder holding several. › goes into a folder.'
          )}
        </p>
        {adding.busy && (
          <p className="dialog-note" role="status">
            Reading {chosen?.name} — free and offline; a large one takes a minute…
          </p>
        )}
        {adding.error && <p className="dialog-error">{adding.error}</p>}
        <div className="dialog-actions">
          <button className="tool" disabled={adding.busy} onClick={onClose}>
            Cancel
          </button>
          <button className="btn btn-ink" disabled={!chosen || adding.busy} onClick={add}>
            {chosen?.listed ? 'Open' : adding.busy ? 'Reading…' : 'Add and open'}
          </button>
        </div>
      </div>
    </div>
  )
}
