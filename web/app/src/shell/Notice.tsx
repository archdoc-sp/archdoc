import type { ReactNode } from 'react'
import { createContext, useContext, useEffect, useState } from 'react'
import type { Summary, Version } from '../api'
import { notAnswering } from '../api'
import { retryFailed, useConnection } from '../connection'
import { aiFailure } from '../screens/Ask'
import type { Capabilities } from '../source'
import { useCapabilities, useSource } from '../source'
import { behind, lookNow, loadedAt, useUpdating } from './updating'
import { notEnhancedWhy, openEnhance, usePlatformAI } from './Enhance'

const DISMISSED = 'archdoc.notices.answered'
const DISMISSED_KEPT = 200

/** The notices answered in this browser, by id. */
function readDismissed(): string[] {
  try {
    const v = JSON.parse(localStorage.getItem(DISMISSED) ?? '[]')
    return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string') : []
  } catch {
    return []
  }
}

/**
 * A notice above the page (platform-surface §4.8; App.dc.html): what happened, in one sentence;
 * what is still true; what to do, if anything. The page under it never changes on its own — a
 * notice says that something did, and the reader chooses.
 */
export interface Notice {
  id: string
  glyph: 'warn' | 'info' | 'changed'
  what: ReactNode
  still?: ReactNode
  todo?: ReactNode
  acts?: { label: string; on: () => void; primary?: boolean; dismiss?: boolean }[]
  /** Folded to its first sentence, with "What still works" to open the rest. */
  fold?: boolean
  /** A few words beside the actions: "free · a few seconds" (Banners, 24 Nov). */
  aside?: string
}

const NoticeContext = createContext<Notice[]>([])

/** Notices a host gives the app about what it shows — the website's, about the run it opened. */
export const NoticeProvider = NoticeContext.Provider

const glyphs = { warn: '!', info: 'i', changed: 'Δ' }

const time = (ms: number) => new Date(ms).toLocaleTimeString(undefined, { hour: 'numeric', minute: '2-digit' })
const day = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })

/**
 * Nothing answers (§4.8). On this machine that means archdoc stopped — q or Ctrl-C in its terminal,
 * or the terminal closed (the platform's local-version.md §4): run it again, and the page, still
 * readable, reconnects on its own.
 */
export function downNotice(down: { since: number; offline: boolean }, place: Capabilities['place']): Notice {
  const since = time(down.since)
  const still = 'This page keeps working with what it already loaded. Pages not opened yet wait for it.'
  if (down.offline)
    return { id: 'offline', glyph: 'warn', what: `You’re offline since ${since}.`, still, todo: 'It reconnects on its own when the network is back.', acts: [{ label: 'Try now', on: retryFailed, primary: true }], fold: true }
  return {
    id: 'down',
    glyph: 'warn',
    what: place === 'local' ? `archdoc stopped at ${since}.` : `${notAnswering[place][0].toUpperCase()}${notAnswering[place].slice(1)} since ${since}.`,
    still: place === 'hosted' ? `The problem is on archdoc’s side, not yours. ${still}` : still,
    todo: place === 'local' ? 'Run archdoc in a terminal: this page reconnects on its own.' : 'Nothing to do here; it tries again on its own.',
    acts: [{ label: 'Try now', on: retryFailed, primary: true }],
    fold: true,
  }
}

/** The one notice that matters most now: the connection, then a newer version, then the host's. */
export function NoticeBand({ summary }: { summary: Summary }) {
  const can = useCapabilities()
  const source = useSource()
  const platformAI = usePlatformAI(null)
  const { down } = useConnection()
  const given = useContext(NoticeContext)
  const updating = useUpdating()
  const busy = updating?.running ? updating : undefined
  // An update started here that ended since this page loaded — and changed nothing, or stopped: a
  // new version has a notice of its own.
  const end = !busy && updating?.last && Date.parse(updating.last.finished) > loadedAt ? updating.last : undefined
  const newer = useNewer(summary, busy?.since)
  // What the reader answered — Got it, Later — kept in this browser: each notice's id names its event
  // (a read, a commit, a version), so a new one shows again and an answered one stays answered.
  const [dismissed, setDismissed] = useState<string[]>(readDismissed)
  const dismiss = (id: string) => () =>
    setDismissed((d) => {
      const next = [...d.filter((x) => x !== id), id].slice(-DISMISSED_KEPT)
      try {
        localStorage.setItem(DISMISSED, JSON.stringify(next))
      } catch {
        /* storage off: answered for this page only */
      }
      return next
    })

  const notices: Notice[] = []
  if (down) notices.push(downNotice(down, can.place))
  if (busy) {
    // Two updates at once (surface-spec §11.5): this page waits for the one running, and says so.
    notices.push({
      id: `updating-${busy.since}`,
      glyph: 'info',
      what: busy.mine
        ? `${busy.ai ? 'Enhancing with AI, started here,' : 'An update started here'} is running, since ${time(Date.parse(busy.since ?? ''))}.`
        : `An update ${busy.by === 'the app' ? 'started in the app' : 'started in the terminal'} is running: ${busy.by}, since ${time(Date.parse(busy.since ?? ''))}.`,
      still: busy.doing ? `Now ${busy.doing}${busy.found?.length ? ` — ${busy.found.join(', ')} so far` : ''}.` : undefined,
      todo: 'These docs stay as they are until it ends; then this page says what changed.',
      acts: [],
    })
  }
  if (end && (end.error || !end.changed) && !dismissed.includes(`ended-${end.finished}`)) {
    const id = `ended-${end.finished}`
    notices.push(
      end.error
        ? {
            id,
            // Stopping is the person's own act, not something wrong: a status, not a warning.
            glyph: end.stopped ? 'info' : 'warn',
            what: end.stopped
              ? 'Enhancing with AI was stopped.'
              : end.ai
                ? aiFailure(end.error, 'Enhancing with AI')
                : `The update stopped: ${end.error.replace(/\.$/, '')}.`,
            still: end.ai ? 'What was written before it stopped is kept.' : 'These docs are as they were.',
            acts: [{ label: 'Got it', on: dismiss(id), dismiss: true }],
          }
        : {
            id,
            glyph: 'info',
            what: end.ai
              ? `Enhanced with AI: what it wrote is in, and the architecture is as it was in version ${end.version}.`
              : `Updated: the architecture is as it was in version ${end.version}.`,
            still: 'This page shows what it loaded until you choose.',
            acts: [
              { label: 'Show it', on: () => location.reload(), primary: true },
              { label: 'Later', on: dismiss(id), dismiss: true },
            ],
          },
    )
  }
  if (newer && !dismissed.includes(`newer-${newer.id}`)) {
    notices.push({
      id: `newer-${newer.id}`,
      glyph: 'changed',
      what: (
        <>
          The architecture changed: archdoc recorded a new version, from commit <span className="mono">{newer.commit.slice(0, 7)}</span> on {day(newer.created_at)}.
        </>
      ),
      still: `This page stays on version ${summary.latest_version} until you choose.`,
      acts: [
        { label: 'Show it', on: () => location.reload(), primary: true },
        { label: 'Later', on: dismiss(`newer-${newer.id}`), dismiss: true },
      ],
    })
  }
  // Behind (local-version §15.2): a commit landed past the one documented. Update is the person's
  // click, though it is free: the page never changes on its own. Gone once an update has run.
  if (can.update && !busy && behind(updating) && !dismissed.includes(`behind-${updating!.head}`)) {
    const id = `behind-${updating!.head}`
    notices.push({
      id,
      glyph: 'changed',
      what: (
        <>
          The code moved on: you’re on <span className="mono">{updating!.head!.slice(0, 7)}</span>; these docs are from{' '}
          <span className="mono">{updating!.documented!.slice(0, 7)}</span>.
        </>
      ),
      aside: 'free · a few seconds',
      acts: [
        {
          label: 'Update',
          primary: true,
          on: () =>
            void source.act('/api/update').then(
              () => lookNow(source),
              () => lookNow(source),
            ),
        },
        { label: 'Later', on: dismiss(id), dismiss: true },
      ],
    })
  }
  // On the platform, a version without AI says so once, on every page (§15.8), and Details opens the button.
  if (!can.update && platformAI && ['month', 'paused', 'failed'].includes(platformAI.state)) {
    notices.push({
      id: `not-enhanced-${platformAI.state}`,
      glyph: 'info',
      what: <>Not enhanced: {notEnhancedWhy(platformAI)}</>,
      still: platformAI.can_explain
        ? 'Everything proven is here. You can explain it now.'
        : platformAI.state === 'failed' && platformAI.month === undefined && can.private
          ? 'Everything proven is here. An Admin or Owner can explain it now.'
          : 'Everything proven is here.',
      acts: [{ label: 'Details', on: openEnhance }],
    })
  }
  notices.push(...given.filter((n) => !dismissed.includes(n.id)).map((n) => ({ ...n, acts: n.acts ?? [{ label: 'Got it', on: dismiss(n.id), dismiss: true }] })))

  const top = notices[0]
  return top ? <Band key={top.id} n={top} /> : null
}

export function Band({ n }: { n: Notice }) {
  const [open, setOpen] = useState(!n.fold)
  const done = n.acts?.find((a) => a.dismiss)
  const acts = (n.acts ?? []).filter((a) => !a.dismiss)
  return (
    <div className={`page-notice is-${n.glyph}`} role="status" aria-live="polite">
      <span className={`page-notice-glyph glyph-${n.glyph}`} aria-hidden="true">
        {glyphs[n.glyph]}
      </span>
      <div className="page-notice-body">
        <div className="page-notice-head">
          <span className="page-notice-what">{n.what}</span>
          {n.fold && (
            <button className="link-btn" aria-expanded={open} onClick={() => setOpen((o) => !o)}>
              {open ? 'Less' : 'What still works'}
            </button>
          )}
        </div>
        {open && n.still && <div>{n.still}</div>}
        {open && n.todo && <div className="muted">{n.todo}</div>}
        {open && acts.length > 0 && (
          <div className="page-notice-acts">
            {acts.map((a) => (
              <button key={a.label} className={a.primary ? 'btn btn-ink' : 'link-btn'} onClick={a.on}>
                {a.label}
              </button>
            ))}
            {n.aside && <span className="muted">{n.aside}</span>}
          </div>
        )}
      </div>
      {/* Every dismissal is the bordered button at the notice's right (UI consistency, 9). */}
      {done && (
        <button className="tool page-notice-done" onClick={done.on}>
          {done.label}
        </button>
      )}
    </div>
  )
}

/**
 * A version newer than the one this page loaded — locally, after `archdoc generate` in a terminal
 * (§4.8, "a newer version arrives"). Asked every 15 seconds while the page is visible, in a place
 * with history; nothing on the page changes until the reader says so.
 */
function useNewer(summary: Summary, updatingSince?: string): Version | undefined {
  const source = useSource()
  const can = useCapabilities()
  const [newer, setNewer] = useState<Version>()
  useEffect(() => {
    if (!can.history) return
    let live = true
    const look = async () => {
      if (document.hidden) return
      try {
        const s: Summary = await (await source.get('/api/summary')).json()
        if (s.latest_version <= summary.latest_version) return
        const versions: Version[] = await (await source.get('/api/versions')).json()
        const v = versions.find((x) => x.id === s.latest_version)
        if (live && v) setNewer(v)
      } catch {
        /* the connection's notice says so */
      }
    }
    const t = setInterval(look, 15000)
    // An update that has just ended: look now, rather than in up to fifteen seconds.
    if (updatingSince === undefined) void look()
    return () => {
      live = false
      clearInterval(t)
    }
  }, [can.history, source, summary.latest_version, updatingSince])
  return newer
}
