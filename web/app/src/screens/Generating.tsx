import { useEffect, useState } from 'react'
import type { Branches, HostedRun, Runs } from '../source'
import { WebsiteBar, engineHome } from '../shell/WebsiteBar'
import { hostName, hostOf, link } from '../shell/line'

type Phase = NonNullable<HostedRun['phase']>

// What a read is doing, then what it did: each phase as the line that says so. The commit, once known.
const at = (c: string) => (c ? ` at ${c}` : '')
const steps: { phase: Phase; now: (c: string) => string; done: (c: string) => string }[] = [
  { phase: 'resolving', now: () => 'Finding the latest commit', done: (c) => (c ? `Found the latest commit, ${c}` : 'Found the latest commit') },
  { phase: 'cloning', now: (c) => `Fetching the code${at(c)}`, done: (c) => `Fetched the code${at(c)}` },
  { phase: 'generating', now: () => 'Reading the code and drawing the architecture', done: () => 'Read the code and drew the architecture' },
  { phase: 'storing', now: () => 'Publishing the documentation', done: () => 'Published the documentation' },
]

/**
 * Generating (platform-surface §5.2): is it working, and what is it finding? While a read runs, what
 * it has done and what it is doing; when it fails, which of the designed failures it is — each a
 * screen, not an error — and what to do next. What it is finding, part by part, waits for the engine
 * to report its progress (6.17); until then the phases are what can be said.
 */
export function Generating(props: { run?: HostedRun; error?: Error; runs: Runs; onRun: (id: number) => void; onStart: () => void }) {
  const { run: r } = props
  const working = !!r && (r.status === 'queued' || r.status === 'running')
  const now = useNow(working)
  const [again, setAgain] = useState<{ asking: boolean; error?: string }>({ asking: false })

  const repo = r ? `${r.owner}/${r.name}` : ''
  const c = r?.commit?.slice(0, 7) ?? ''
  const elapsed = r ? duration(now - Date.parse(r.started_at ?? r.queued_at)) : ''
  const doing = (p: Phase | null) => steps.find((s) => s.phase === p)?.now(c).toLowerCase()

  let q = 'What happened?'
  let sentence = ''
  let lines: string[] = []
  let act: { label: string; onClick?: () => void; href?: string; sub?: string } | undefined
  const tryAgain = (sub?: string) => ({
    label: again.asking ? 'Asking…' : 'Try again',
    sub,
    onClick: () => {
      setAgain({ asking: true })
      props.runs.request(r!.repository).then(props.onRun, (e: Error) => setAgain({ asking: false, error: e.message }))
    },
  })
  const another = { label: 'Show another repository', onClick: props.onStart }
  const machine = 'On your own machine there is no limit.'

  if (props.error || !r) {
    sentence = props.error?.message ?? ''
    act = another
  } else if (r.status === 'queued') {
    q = 'Is it working, and what is it finding?'
    sentence = `Waiting to start reading ${repo}.`
    lines = [`In the queue · ${elapsed}`]
  } else if (r.status === 'running') {
    q = 'Is it working, and what is it finding?'
    const i = Math.max(0, steps.findIndex((s) => s.phase === r.phase))
    const p = r.phase === 'generating' ? r.progress : undefined
    if (p) {
      // What the engine says it is doing, and what it has found so far (6.17).
      const found = p.found ?? []
      sentence = `Reading ${repo}. ${found.length ? `${found[0]} so far; now ` : 'Now '}${p.doing}.`
      lines = [...steps.slice(0, i).map((s) => s.done(c)), ...found.map((f) => f.charAt(0).toUpperCase() + f.slice(1)), `${p.doing.charAt(0).toUpperCase()}${p.doing.slice(1)} · ${elapsed}`]
    } else {
      sentence = `Reading ${repo}: ${steps[i].now(c).toLowerCase()}.`
      lines = [...steps.slice(0, i).map((s) => s.done(c)), `${steps[i].now(c)} · ${elapsed}`]
    }
  } else if (r.failure === 'not_found') {
    q = 'Can archdoc read this?'
    sentence = `${hostName(hostOf(r.owner))} shows no public repository at ${repo}. It may be private, or not exist — private repositories need an account, which the website doesn’t have yet.`
    act = another
  } else if (r.failure === 'too_big') {
    q = 'Can archdoc read this?'
    sentence = `${repo} is too big for the website’s reader. ${machine}`
    act = { label: 'Run it on your machine', href: engineHome, sub: engineHome.replace('https://', '') }
  } else if (r.failure === 'timed_out') {
    sentence = `The read stopped at the time limit${r.phase ? ` while ${doing(r.phase)}` : ''}. Nothing was kept.`
    act = tryAgain(`or run it on your machine, where there is no limit`)
  } else if (r.failure === 'nothing') {
    q = 'Can archdoc read this?'
    sentence = `archdoc found nothing it reads in ${repo} ${where(r.ref)}: no Compose file, no application manifest, and no Python, JavaScript or HTML files.`
    act = another
  } else if (r.failure === 'stopped') {
    sentence = `The read was interrupted partway: the reader stopped, and nothing was wrong with ${repo}. Nothing was kept.`
    act = tryAgain()
  } else {
    sentence = `The read of ${repo} failed. Nothing was kept.`
    act = tryAgain('if it keeps failing, the repository may have moved')
  }
  const failed = r?.status === 'failed'

  return (
    <div className="shell">
      <WebsiteBar onStart={props.onStart}>
        {r && (
          <nav className="crumbs" aria-label="Where you are">
            <span className="crumb current mono" aria-current="page">
              {repo}
            </span>
          </nav>
        )}
        {working && (
          <span className="status-pill gen-pill" role="status">
            <span className="gen-dot" aria-hidden="true" /> Updating…
          </span>
        )}
      </WebsiteBar>
      <main className="shell-main page">
        <div className="reading generating" aria-live="polite">
          <div className="page-q">{q}</div>
          <p className="overview-answer">{sentence}</p>
          {lines.length > 0 && (
            <ol className="gen-lines">
              {lines.map((l, i) => (
                <li key={i} className={working && i === lines.length - 1 ? 'now' : ''}>
                  {l}
                </li>
              ))}
            </ol>
          )}
          {failed && r.error && r.failure !== 'nothing' && <p className="gen-error mono">{r.error}</p>}
          {r?.failure === 'nothing' && <OtherBranches run={r} runs={props.runs} onRun={props.onRun} />}
          <div className="gen-foot">
            {act &&
              (act.href ? (
                <a className="btn btn-ink" href={act.href} target="_blank" rel="noopener noreferrer">
                  {act.label}
                </a>
              ) : (
                <button className="btn btn-ink" onClick={act.onClick} disabled={again.asking}>
                  {act.label}
                </button>
              ))}
            {act?.sub && <span className="muted small">{act.sub}</span>}
            {working && <span className="muted small">Leave this open, or come back to this link; the result will be here.</span>}
          </div>
          {again.error && <p className="gen-error">{again.error}</p>}
        </div>
      </main>
    </div>
  )
}

// Where a read was: on a branch — the default, or another — or at a tag or a commit.
function where(ref = '') {
  if (ref.startsWith('commit/')) return `at commit ${ref.slice(7, 14)}`
  if (ref.startsWith('tags/')) return `at tag ${ref.slice(5)}`
  if (ref.startsWith('heads/')) return `on branch ${ref.slice(6)}`
  return 'on its default branch'
}

// How many other branches are offered as buttons; the rest are read by their own links.
const offered = 8

/** The repository's other branches, each read with one click — for a branch that held nothing archdoc reads. */
function OtherBranches(props: { run: HostedRun; runs: Runs; onRun: (id: number) => void }) {
  const { run, runs, onRun } = props
  const [found, setFound] = useState<Branches | null>()
  const [asking, setAsking] = useState<string>()
  const [error, setError] = useState<string>()
  useEffect(() => {
    runs.branches(run.repository).then(setFound, () => setFound(null))
  }, [runs, run.repository])
  if (found === undefined) return null
  const here = run.ref?.startsWith('heads/') ? run.ref.slice(6) : run.ref ? undefined : found?.default
  const others = (found?.branches ?? []).filter((b) => b !== here)
  const read = (b: string) => {
    setAsking(b)
    runs.request(link(run.owner, run.name, { tree: b })).then(onRun, (e: Error) => (setAsking(undefined), setError(e.message)))
  }
  return (
    <div className="gen-branches">
      {others.length ? (
        <>
          <p className="muted small">Read another branch:</p>
          <div className="gen-branch-list">
            {others.slice(0, offered).map((b) => (
              <button key={b} className="btn btn-outline mono" onClick={() => read(b)} disabled={!!asking}>
                {asking === b ? 'Asking…' : b}
              </button>
            ))}
          </div>
          {(others.length > offered || found?.more) && <p className="muted small">Another branch, or a tag: paste its {hostName(hostOf(run.owner))} link on the start page.</p>}
        </>
      ) : (
        <p className="muted small">{found ? `${run.owner}/${run.name} has no other branch.` : `${hostName(hostOf(run.owner))} didn’t say which other branches there are.`}</p>
      )}
      {error && <p className="gen-error">{error}</p>}
    </div>
  )
}

/** The time, each second while something is under way. */
function useNow(ticking: boolean) {
  const [now, setNow] = useState(Date.now())
  useEffect(() => {
    if (!ticking) return
    const t = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(t)
  }, [ticking])
  return now
}

function duration(ms: number) {
  const s = Math.max(0, Math.round(ms / 1000))
  return s < 60 ? `${s} s so far` : `${Math.floor(s / 60)} min ${s % 60} s so far`
}
