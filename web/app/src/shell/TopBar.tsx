import { useEffect, useRef, useState } from 'react'
import { AccountButton } from './AccountButton'
import { BrandLockup } from './BrandLockup'
import type { Interpretation, Session, Summary, Version } from '../api'
import { movedOn } from '../api'
import { useCapabilities, useSource } from '../source'
import type { Route } from '../route'
import { levelName, sectionOf, titles } from '../route'
import type { Theme } from '../theme'
import { TruthMark } from '../ui/marks'
import type { MarkKind } from '../ui/markInfo'
import { MarkGlyph } from '../ui/markInfo'
import { useParent } from './parent'
import { UpdateButton } from './Update'
import { EnhanceButton, enhanceEvent } from './Enhance'
import { copyText } from './copy'
import { loadedAt, useUpdating } from './updating'

// The theme button shows the theme in use — a sun, a moon, or a screen for the system's — and says
// what a click turns it to. Not ◐ ○ ●: ◐ is the interpreted mark, and a filled circle read as either.
export const themeLabel: Record<Theme, string> = {
  system: "Theme: your system's · click for light",
  light: 'Theme: light · click for dark',
  dark: "Theme: dark · click for your system's",
}

export function ThemeIcon({ theme }: { theme: Theme }) {
  return (
    <svg className="theme-icon" aria-hidden="true" width="15" height="15" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round">
      {theme === 'light' ? (
        <>
          <circle cx="8" cy="8" r="3" />
          <path d="M8 1.5V3M8 13v1.5M1.5 8H3M13 8h1.5M3.4 3.4l1.06 1.06M11.54 11.54l1.06 1.06M3.4 12.6l1.06-1.06M11.54 4.46l1.06-1.06" />
        </>
      ) : theme === 'dark' ? (
        <path d="M13.5 9.6A5.8 5.8 0 0 1 6.4 2.5a5.8 5.8 0 1 0 7.1 7.1z" />
      ) : (
        <>
          <rect x="1.75" y="2.5" width="12.5" height="8.5" rx="1.2" />
          <path d="M6 14h4M8 11v3" />
        </>
      )}
    </svg>
  )
}

type Menu = 'status' | 'share' | 'more' | 'line' | 'enhance' | null

/** How long the read that made a version took, on the website: "9 s", "2 min 5 s". */
function took(v?: Version): string {
  if (!v?.started_at) return ''
  const s = Math.round((Date.parse(v.created_at) - Date.parse(v.started_at)) / 1000)
  if (!(s >= 0)) return ''
  return s < 60 ? `${s} s` : `${Math.floor(s / 60)} min ${s % 60} s`
}

const day = (iso?: string) => (iso ? new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short' }) : '')

// How the line pill names a line's kind: a branch by git's branch glyph, the others in a word.
const lineWord = { branch: '⎇', tag: 'tag', commit: 'commit' } as const

/**
 * The top bar (platform-surface §4.3): where you are, whether it is current, one box to search, and
 * what belongs to the page. Each part appears only where the place can do it (§4.5). What is designed
 * and not built — publishing, this machine's settings — shows only in a development build, as a
 * dashed placeholder.
 */
export function TopBar(props: {
  summary: Summary
  versions: Version[]
  route: Route
  go: (r: Partial<Route>, o?: { keep?: boolean; replace?: boolean }) => void
  onMenu: () => void
  theme: Theme
  onTheme: () => void
  onSearch: () => void
  onKeys: () => void
  session?: Session
  /** A part's name by its id, for "Inside immich-server". */
  name: (id: string) => string
  /** Opens the rail on a mark: what it means, and what you can do about it. */
  onMark: (mark: MarkKind) => void
  /** The version's explanation, where there is one: what the button says elsewhere than this machine. */
  it?: Interpretation
}) {
  const can = useCapabilities()
  const parent = useParent()
  const { summary: s, route, go } = props
  const [open, setOpen] = useState<Menu>(null)
  const bar = useRef<HTMLElement>(null)
  const toggle = (m: Menu) => setOpen((o) => (o === m ? null : m))

  // One menu at a time; a click outside or Esc closes it.
  useEffect(() => {
    if (!open) return
    const out = (e: MouseEvent) => bar.current && !bar.current.contains(e.target as Node) && setOpen(null)
    const esc = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(null)
    document.addEventListener('mousedown', out)
    document.addEventListener('keydown', esc)
    return () => {
      document.removeEventListener('mousedown', out)
      document.removeEventListener('keydown', esc)
    }
  }, [open])
  useEffect(() => setOpen(null), [route.screen])
  // The strip's Details opens Enhance with AI here (§15.8).
  useEffect(() => {
    const on = () => setOpen('enhance')
    window.addEventListener(enhanceEvent, on)
    return () => window.removeEventListener(enhanceEvent, on)
  }, [])

  // Which version is on screen, and when it was made.
  const latest = props.versions.find((v) => v.id === s.latest_version)
  const shown = route.v ? props.versions.find((v) => v.id === route.v) : latest
  const older = !!route.v && route.v !== s.latest_version
  const commit = (older ? shown?.commit : (props.session?.commit ?? s.commit)) ?? ''
  const made = older ? shown?.created_at : (props.session?.generated_at ?? latest?.created_at)
  // On this machine: is an update running, and has the code moved on since the latest version?
  const updating = useUpdating()
  const busy = !!updating?.running
  // Updated since this page loaded: what it shows is behind until the reader chooses to see it.
  const updated = !busy && !!updating?.last && !updating.last.error && Date.parse(updating.last.finished) > loadedAt
  // Behind, from what the page asks every few seconds — so a commit shows as it lands — or, before
  // the first answer, from what the page loaded with.
  const head = updating?.head ?? s.head
  const stale = can.place === 'local' && !older && !updated && movedOn(updating?.documented ?? s.commit, head)
  // Copy link (platform-surface §17.6): the address of exactly what is on screen, and a short
  // message that says the view in words.
  const [toast, setToast] = useState<string | null>(null)
  useEffect(() => {
    if (!toast) return
    const t = setTimeout(() => setToast(null), 2600)
    return () => clearTimeout(t)
  }, [toast])
  // Where you are: the repository, the section, and the page or level inside it.
  const section = sectionOf(route.screen)
  const canvas = route.screen === 'architecture' || route.screen === 'data'
  const crumbs: { label: string; mono?: boolean; on?: () => void }[] = [
    ...(parent?.crumbs ?? []).map((c) => ({ label: c.label, mono: !!c.name, on: c.open })),
    { label: parent?.repo ?? s.name, mono: true, on: () => go({ screen: 'home' }) },
    { label: titles[section], on: route.screen !== section || (canvas && route.level) ? () => go({ screen: section }) : undefined },
    ...(route.screen !== section ? [{ label: route.screen === 'part' && route.focus ? props.name(route.focus) : titles[route.screen] }] : []),
    ...(canvas && route.level ? [{ label: levelName(route.level, props.name) }] : []),
  ]

  const where = crumbs.slice((parent?.crumbs.length ?? 0) + 1).map((c) => c.label).join(' › ')
  const copyLink = () => copyText(location.href).then((ok) => setToast(ok ? `Link copied · ${where}` : 'Couldn’t copy · the address bar holds the link'))

  return (
    <header className="topbar" ref={bar}>
      <button className="topbar-menu" onClick={props.onMenu} title="Menu" aria-label="Menu">
        ☰
      </button>
      {/* The lockup goes home: the outermost level above — Start on the website, Home, a system's
          map — or, for a repository alone, its Overview. */}
      <BrandLockup onClick={parent?.home ?? parent?.crumbs[0]?.open ?? (() => go({ screen: 'home' }))} />

      <nav className="crumbs" aria-label="Where you are">
        {crumbs.map((c, i) => (
          <span key={i} className="crumb-step">
            {i > 0 && <span className="crumb-sep">›</span>}
            {c.on ? (
              <button className={`crumb ${c.mono ? 'mono' : ''}`} onClick={c.on}>
                {c.label}
              </button>
            ) : (
              <span className={`crumb current ${c.mono ? 'mono' : ''}`} aria-current="page">
                {c.label}
              </span>
            )}
          </span>
        ))}
        {can.private && (
          <span className="private-mark" title="Only the people of its organisation read it">
            Private
          </span>
        )}
      </nav>

      {/* On the website, which branch, tag or commit: each a history of its own, at its own address. */}
      {parent?.line && (
        <div className="pop-anchor line-anchor">
          <button className="status-pill line-pill" onClick={() => toggle('line')} aria-expanded={open === 'line'} title="Which branch, tag or commit">
            <span className="line-kind">{lineWord[parent.line.kind]}</span>
            <span className="status-text mono">{parent.line.label}</span>
            <span className="caret">▾</span>
          </button>
          {open === 'line' && (
            <div className="pop more-pop line-pop">
              <div className="pop-q">Which branch, tag or commit?</div>
              {parent.line.others.map((o) => (
                <button key={o.kind + o.label} className="more-item" onClick={() => (setOpen(null), o.open())}>
                  <span>
                    <span className="more-label mono">{o.label}</span>
                    <span className="more-sub">{o.kind}</span>
                  </span>
                </button>
              ))}
              <p className="line-note">
                {parent.line.others.length ? 'Another' : 'Another branch, tag or commit'}: paste its GitHub link on the start page — …/tree/
                <em>name</em> or …/commit/<em>hash</em>. Each has its own history.
              </p>
            </div>
          )}
        </div>
      )}

      {/* Is this up to date? Which commit, and when; an older version says so. */}
      <div className="pop-anchor status-anchor">
        <button className={`status-pill ${older ? 'older' : ''} ${busy && !older ? 'busy' : stale ? 'stale' : ''}`} onClick={() => toggle('status')} aria-expanded={open === 'status'}>
          <span className="status-glyph" aria-hidden="true">
            {older ? '↺' : busy ? '' : stale ? '!' : ''}
          </span>
          <span className="status-text">
            {older ? (
              <>
                Showing v{route.v} <span className="mono">{commit.slice(0, 7)}</span>
              </>
            ) : busy ? (
              'Updating…'
            ) : updated ? (
              'Updated'
            ) : stale ? (
              'Out of date'
            ) : (
              <>
                From <span className="mono">{commit.slice(0, 7) || 'no commit'}</span>
                {made ? ` · ${day(made)}` : ''}
              </>
            )}
          </span>
          <span className="caret">▾</span>
        </button>
        {open === 'status' && (
          <div className="pop status-pop">
            <div className="pop-q">Is this up to date?</div>
            <p className="pop-sentence">
              {older ? (
                <>
                  You are looking at version {route.v}, from commit <span className="mono">{commit.slice(0, 7)}</span> on {day(made)}. The latest is version {s.latest_version}.
                </>
              ) : can.place === 'published' ? (
                <>
                  This site was built from commit <span className="mono">{commit.slice(0, 7)}</span>
                  {made ? <> on {day(made)}</> : null}. It shows that version, and what changed since the one before it.
                </>
              ) : can.place === 'hosted' ? (
                <>
                  These docs were generated from commit <span className="mono">{commit.slice(0, 7)}</span>
                  {made ? <> on {day(made)}</> : null}, when someone asked for them{took(shown) ? `; reading it took ${took(shown)}` : ''}. A later
                  commit is documented the next time someone asks.
                </>
              ) : (
                <>
                  These docs were generated from commit <span className="mono">{commit.slice(0, 7) || '—'}</span>
                  {made ? <> on {day(made)}</> : null}
                  {busy ? (
                    <>. An update is running{updating?.doing ? ` — ${updating.doing}` : ''}; the band above follows it.</>
                  ) : updated ? (
                    <>. They have been updated since this page loaded: Show it, in the band above, loads them.</>
                  ) : stale ? (
                    <>
                      . The code has moved on since: <span className="mono">{head?.slice(0, 7)}</span> is checked out now. Update reads it again — free, offline, nothing sent.
                    </>
                  ) : head ? (
                    <>, the commit checked out now. Changes not yet committed aren’t compared.</>
                  ) : (
                    '.'
                  )}
                </>
              )}
            </p>
            {(
              <div className="pop-actions">
                {older && (
                  <button className="btn btn-ink" onClick={() => go({ v: undefined }, { keep: true })}>
                    Show the latest
                  </button>
                )}
                {can.update && !older && <UpdateButton busy={busy} />}
                {can.history && props.versions.length > 1 && (
                  <button className="link-btn" onClick={() => go({ screen: 'changes', v: route.v })}>
                    Every version →
                  </button>
                )}
              </div>
            )}
          </div>
        )}
      </div>

      <div className="topbar-spacer">
        {/* Where a model can be asked, the box says so — Search and Ask are one box (§4.3), and a box that
            only says "search" hides the other half. ◇ is the mark for what a model writes, here as everywhere. */}
        <button className="search-box" onClick={props.onSearch} title={can.ask ? 'Search, or ask a question (⌘K)' : 'Search (⌘K)'}>
          <svg width="12" height="12" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.6" aria-hidden="true">
            <path d="M7 12A5 5 0 1 0 7 2a5 5 0 0 0 0 10z M10.5 10.5L14 14" />
          </svg>
          <span className="search-text">{can.ask ? 'Search, or ask a question…' : 'Search parts, routes, tables and pages…'}</span>
          {can.ask && (
            <span className="search-ai" title="AI can answer a question here, from what archdoc read — the cost is shown before anything is sent">
              <TruthMark state="interpreted" /> AI
            </span>
          )}
          <kbd>⌘K</kbd>
        </button>
      </div>

      {/* Not on this machine: its address opens only here, and only while archdoc runs. */}
      {can.place !== 'local' && (
        <button className="btn btn-outline copy-link" onClick={copyLink} title="Copy a link to exactly this view">
          <svg aria-hidden="true" width="13" height="13" viewBox="0 0 14 14" fill="none" stroke="currentColor" strokeWidth="1.4">
            <path d="M6 8a2.8 2.8 0 004 0l2.2-2.2a2.8 2.8 0 00-4-4L7.4 2.6M8 6a2.8 2.8 0 00-4 0L1.8 8.2a2.8 2.8 0 004 4l.8-.8" />
          </svg>
          <span className="copy-link-text">Copy link</span>
        </button>
      )}
      {toast && (
        <div className="toast" role="status">
          {toast}
        </div>
      )}

      {/* Share, where showing someone works today: a published or hosted page's address. */}
      {can.place !== 'local' && !can.private && (
        <div className="pop-anchor">
          <button className={`btn btn-outline ${open === 'share' ? 'on' : ''}`} onClick={() => toggle('share')} aria-expanded={open === 'share'}>
            Share
          </button>
          {open === 'share' && <SharePop />}
        </div>
      )}

      {/* Enhance with AI: everything AI does, last of what belongs to the page (§14.9). */}
      <span className="enh-rule" aria-hidden="true" />
      <EnhanceButton go={go} it={props.it} version={route.v ?? null} open={open === 'enhance'} onToggle={() => toggle('enhance')} onClose={() => setOpen(null)} />

      <button className="icon-btn" onClick={props.onTheme} title={themeLabel[props.theme]} aria-label={themeLabel[props.theme]}>
        <ThemeIcon theme={props.theme} />
      </button>

      <div className="pop-anchor">
        <button className={`icon-btn more ${open === 'more' ? 'on' : ''}`} onClick={() => toggle('more')} aria-label="More" aria-expanded={open === 'more'}>
          ⋯
        </button>
        {open === 'more' && (
          <div className="pop more-pop">
            {/* The version is the bar's own picker, and what archdoc knows is Coverage, in the menu. */}
            <button className="more-item" onClick={() => (setOpen(null), props.onKeys())}>
              <span className="more-label">Keyboard shortcuts</span>
              <kbd>?</kbd>
            </button>
            <div className="more-legend">
              <div className="pop-q">What the marks mean</div>
              {(
                [
                  ['proven', 'Proven — read from the code, with the line that shows it'],
                  ['ai', 'Written by AI — from those facts, and marked'],
                  ['unres', 'Couldn’t be resolved — seen, not followed'],
                  ['notread', 'Not read — code archdoc doesn’t read yet'],
                ] as [MarkKind, string][]
              ).map(([k, text]) => (
                <button key={k} className="legend-row" onClick={() => (setOpen(null), props.onMark(k))}>
                  <MarkGlyph kind={k} /> {text}
                </button>
              ))}
            </div>
          </div>
        )}
      </div>
      <AccountButton />
    </header>
  )
}

/** How do I show someone? On a published site: this page's address, which opens it at this version. */
function SharePop() {
  const [copied, setCopied] = useState(false)
  const href = location.href
  return (
    <div className="pop share-pop">
      <div className="pop-q">How do I show someone?</div>
      <p className="pop-sentence">Send this address. It opens this page, as it is here.</p>
      <div className="copy-row">
        <span className="mono copy-text">{href}</span>
        <button
          className="btn btn-ink"
          onClick={() =>
            navigator.clipboard?.writeText(href).then(
              () => setCopied(true),
              () => setCopied(false),
            )
          }
        >
          {copied ? 'Copied' : 'Copy'}
        </button>
      </div>
    </div>
  )
}
