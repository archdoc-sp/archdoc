import type { ReactNode } from 'react'
import { useEffect, useState } from 'react'
import type { FolderListing, HomePlace, HomeRepo, HomeResponse, PickFolder, Removable } from '../api'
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
const initials = (name: string) =>
  (name.match(/[A-Za-z0-9]+/g) ?? [name])
    .slice(0, 2)
    .map((w) => w[0])
    .join('')
    .toUpperCase()

/**
 * Projects, on this machine (the platform's docs/local-version.md §6; the library until 23 Nov 2026,
 * and Home before that): every project archdoc has documented here — a repository, or a folder of
 * them read as one system — drawn after the platform's Projects screen, without its organisation and
 * people. One sentence across them all, Add a project, and a card each: what changed since it was
 * last opened here, whether the code has moved on, and what to do — Open, Update, Show in folder,
 * Share with your team, Start over, Remove from the list.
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
  /** Start over: archdoc’s files to the Trash — a person’s too, when yours — then read again and opened. */
  onStartOver: (p: HomePlace, yours: boolean) => Promise<void>
  onHome: () => void
}) {
  const [adding, setAdding] = useState(false)
  const places = props.data?.places ?? []
  const add = (
    <button className="btn btn-ink" onClick={() => setAdding(true)}>
      + Add a project
    </button>
  )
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
        <div className="reading wide home">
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
                  <div className="projects-cards">
                    {places.map((p) => (
                      <Card
                        key={p.id}
                        p={p}
                        home={props.home}
                        onOpen={() => props.onOpen(p)}
                        onForget={() => props.onForget(p)}
                        onStartOver={(yours) => props.onStartOver(p, yours)}
                      />
                    ))}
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
  const out: string[] = [`${places.length === 1 ? 'One project' : `${number(places.length)} projects`} on this machine.`]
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

/** An icon with its name as its tooltip and its label, for a card action that opens a panel or acts at once. */
function IconButton(props: { name: string; icon: string; open?: boolean; onClick: () => void }) {
  return (
    <button className="projects-icon" title={props.name} aria-label={props.name} aria-expanded={props.open} onClick={props.onClick}>
      <svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d={props.icon} />
      </svg>
    </button>
  )
}

/** One project: what it is, where it is, a line per repository, and what to do. */
function Card({
  p,
  home,
  onOpen,
  onForget,
  onStartOver,
}: {
  p: HomePlace
  home: Homes
  onOpen: () => void
  onForget: () => Promise<void>
  onStartOver: (yours: boolean) => Promise<void>
}) {
  const repos = p.repos ?? []
  const last = [...repos].sort((a, b) => b.created_at.localeCompare(a.created_at))[0]
  const gone = p.kind === 'missing'
  const [state, setState] = useState<{ updating?: boolean; said?: string; error?: string; sharing?: boolean; removing?: boolean; clearing?: boolean }>({})
  const act = (f: () => Promise<string | void>) => () =>
    f().then(
      (said) => setState((s) => ({ ...s, updating: false, said: said || undefined, error: undefined })),
      (e) => setState((s) => ({ ...s, updating: false, said: undefined, error: message(e) })),
    )
  const update = act(() => {
    setState((s) => ({ ...s, updating: true, said: undefined, error: undefined }))
    return updateAll(repoSources(home, p))
  })
  return (
    <div className={`projects-card ${gone ? 'gone' : ''}`}>
      <div className="projects-card-head">
        <span className="projects-av" aria-hidden="true">
          {initials(p.name)}
        </span>
        {gone ? (
          <span className="projects-card-title mono">{p.name}</span>
        ) : (
          <button className="projects-card-title mono" onClick={onOpen}>
            {p.name}
          </button>
        )}
        <span className={`projects-tag ${gone ? 'quiet' : ''}`}>{p.kind === 'system' ? `System · ${number(repos.length)} repositories` : p.kind === 'repository' ? 'Repository' : 'Gone'}</span>
      </div>
      <div className="projects-card-sub mono" title={p.path}>
        {p.shown ?? p.path}
      </div>
      {gone ? <div className="projects-card-line">{p.problem}</div> : repos.map((r) => <Lines key={r.root} r={r} system={p.kind === 'system'} />)}
      {last && (
        <div className="projects-card-line muted mono">
          last changed {day(last.created_at)} · version {last.version} · {last.commit.slice(0, 7)}
        </div>
      )}
      <div className="projects-card-acts">
        {!gone && (
          <>
            <button className="projects-link" onClick={onOpen}>
              Open →
            </button>
            <button className="projects-link" disabled={state.updating} onClick={update}>
              {state.updating ? 'Updating…' : 'Update'}
            </button>
          </>
        )}
        <span className="projects-icons">
          {!gone && (
            <>
              <IconButton name="Show in folder" icon={ICONS.folder} onClick={act(() => home.reveal(p.id))} />
              <IconButton name="Share with your team" icon={ICONS.team} open={!!state.sharing} onClick={() => setState((s) => ({ ...s, sharing: !s.sharing }))} />
              <IconButton
                name="Start over…"
                icon={ICONS.again}
                open={!!state.clearing}
                onClick={() => setState((s) => ({ ...s, clearing: !s.clearing, removing: false }))}
              />
            </>
          )}
          <IconButton
            name="Remove from the list"
            icon={ICONS.remove}
            open={!!state.removing}
            onClick={() => setState((s) => ({ ...s, removing: !s.removing, clearing: false }))}
          />
        </span>
      </div>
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
      {state.sharing && <Share p={p} />}
      {state.removing && <Forget name={p.name} gone={gone} onForget={onForget} onCancel={() => setState((s) => ({ ...s, removing: false }))} />}
      {state.clearing && <StartOver p={p} home={home} onStartOver={onStartOver} onCancel={() => setState((s) => ({ ...s, clearing: false }))} />}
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
    <div className="projects-share">
      <p>
        On the platform your team reads the documentation without installing anything. Its CI runs archdoc on every push and publishes each version; your code
        stays where it is.
      </p>
      <ul>
        {repos.map((r) => (
          <li key={r.root}>
            {r.share ? (
              <a className="projects-link" href={r.share} target="_blank" rel="noopener noreferrer">
                Set up {r.name} on the platform ↗
              </a>
            ) : (
              <span className="muted">
                <span className="mono">{r.name}</span>: its remote isn’t on GitHub, GitLab or Bitbucket, so the platform can’t publish it from CI yet.
              </span>
            )}
          </li>
        ))}
      </ul>
    </div>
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
        {who}
        {r.since > 0 ? `the architecture changed ${times(r.since)} since you last opened it` : r.since === 0 ? 'unchanged since you last opened it' : 'not opened here yet'}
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
        <div className="projects-card-line">
          <TruthMark state="unresolved" /> {who}
          {r.unresolved} {r.unresolved === 1 ? 'thing' : 'things'} couldn’t be resolved
        </div>
      )}
    </>
  )
}

/**
 * Remove from the list (local-version.md §6): the list only — the folder's .archdoc/ stays, and
 * archdoc . there brings it back. Asked once, on the card, before it goes.
 */
function Forget({ name, gone, onForget, onCancel }: { name: string; gone: boolean; onForget: () => Promise<void>; onCancel: () => void }) {
  const [state, setState] = useState<{ busy?: boolean; error?: string }>({})
  return (
    <div className="home-forget-ask" role="group" aria-label={`Remove ${name} from the list`}>
      <span>{gone ? `Remove ${name} from the list?` : `Remove ${name} from the list? Its .archdoc/ stays in the folder; archdoc . there brings it back.`}</span>
      <button
        className="btn btn-ink"
        disabled={state.busy}
        onClick={() => {
          setState({ busy: true })
          onForget().catch((e: unknown) => setState({ error: message(e) }))
        }}
      >
        Remove
      </button>
      <button className="link-btn" onClick={onCancel}>
        Cancel
      </button>
      {state.error && (
        <span className="pop-note" role="alert">
          {state.error}
        </span>
      )}
    </div>
  )
}

/**
 * Start over: the project as on its first day. What archdoc wrote in it and no one changed —
 * .archdoc/ with its history and AI explanations, the generated documents and diagrams, the chapters
 * still as archdoc created them — moved to the Trash, never deleted; what a person wrote only when
 * ticked. Then archdoc reads it again, free and offline, and opens it: version 1, no AI.
 */
function StartOver({ p, home, onStartOver, onCancel }: { p: HomePlace; home: Homes; onStartOver: (yours: boolean) => Promise<void>; onCancel: () => void }) {
  const [what, setWhat] = useState<{ data?: Removable; error?: string }>({})
  const [yours, setYours] = useState(false)
  const [state, setState] = useState<{ busy?: boolean; error?: string }>({})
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
  if (what.error) {
    return (
      <p className="projects-card-note pop-note" role="alert">
        {what.error}
      </p>
    )
  }
  if (!what.data) return <p className="projects-card-note muted">Looking at what archdoc wrote in {p.name}…</p>
  const repos = what.data.repos
  const system = p.kind === 'system'
  const ours = repos.filter((r) => r.ours.length)
  const mine = repos.flatMap((r) => r.yours.map((y) => (system ? `${r.name}: ${yoursSays(y)}` : yoursSays(y))))
  const nothing = !ours.length && !mine.length
  const folders = system ? 'a folder per repository' : `a folder named “${p.name} — archdoc files”`
  return (
    <div className="projects-share" role="group" aria-label={`Start ${p.name} over`}>
      <p>
        Starts {p.name} over, as on its first day: archdoc reads it again, free and offline, and opens it — version 1, no AI.
      </p>
      {nothing ? (
        <p>archdoc has no files left in it to move first.</p>
      ) : (
        <>
          <p>First, to the Trash, in {folders}, where you can put them back:</p>
          <ul>
            {ours.map((r) => (
              <li key={r.name}>
                {system && <span className="mono">{r.name}: </span>}
                {oursSays(r.ours)}
              </li>
            ))}
            {!ours.length && <li className="muted">Nothing archdoc wrote is left as it wrote it.</li>}
          </ul>
          {mine.length > 0 && (
            <label className="projects-remove-yours">
              <input type="checkbox" checked={yours} onChange={(e) => setYours(e.target.checked)} /> Also what you wrote: {and(mine)}.
              {!yours && ' Unticked, it stays, and the project starts over with it.'}
            </label>
          )}
          <p className="muted">Anything else in the folder stays.</p>
        </>
      )}
      {!what.data.trash && !nothing ? (
        <p className="pop-note" role="alert">
          archdoc can’t move files to the Trash on this system yet. Show in folder, and remove them there.
        </p>
      ) : (
        <div className="projects-card-acts">
          <button
            className="btn btn-ink"
            disabled={state.busy}
            onClick={() => {
              setState({ busy: true })
              onStartOver(yours).catch((e: unknown) => setState({ error: message(e) }))
            }}
          >
            {state.busy ? 'Starting over…' : 'Start over'}
          </button>
          <button className="link-btn" disabled={state.busy} onClick={onCancel}>
            Cancel
          </button>
        </div>
      )}
      {state.error && (
        <p className="pop-note" role="alert">
          {state.error}
        </p>
      )}
    </div>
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
