import { useState } from 'react'
import type { CodeRead, CoverageResponse, NotReadLine } from '../api'
import { componentLevel, useInterpretation } from '../api'
import { Cite } from '../ui/Cite'
import type { Route } from '../route'
import { useCapabilities } from '../source'
import { useEnhanced } from '../shell/Enhance'
import { useUpdating } from '../shell/updating'
import { TruthMark } from '../ui/marks'

const ruleNames: Record<string, string> = {
  'VAL-03': 'Relationships that state no protocol',
  'VAL-06': 'Elements missing a description or a technology',
}

function CodeRow({ c, go }: { c: CodeRead; go: (r: Partial<Route>) => void }) {
  if (!c.read) {
    return (
      <div className="read-row">
        <div className="mono small">
          {c.app}/ <span className="muted">· not read</span>
        </div>
        <div className="read-why">
          <TruthMark state="unresolved" /> {c.language}: archdoc has no reader for it yet, so this container's inside is not drawn.
          {c.schemas?.length ? ` Its tables are read from ${c.schemas.length} schema ${c.schemas.length === 1 ? 'file' : 'files'}: ${c.schemas.join(', ')}.` : ''}
        </div>
      </div>
    )
  }
  const own = (c.imports.path ?? 0) + (c.imports.alias ?? 0) + (c.imports.module ?? 0) + (c.imports.name ?? 0)
  return (
    <div className="read-row">
      <div className="mono small">
        {c.root}/{' '}
        {c.container && (
          <button className="text-link" onClick={() => go({ screen: 'architecture', level: componentLevel(c.container) })}>
            · {c.components} components
          </button>
        )}
      </div>
      <div className="read-why">
        {c.language} · {c.files.toLocaleString()} files · {c.lines.toLocaleString()} lines · {own.toLocaleString()} imports of its own code resolved,{' '}
        {(c.imports.package ?? 0).toLocaleString()} of packages
        {c.unresolved.length > 0 ? ` · ${c.unresolved.length} unresolved` : ' · none unresolved'}
        {c.partial.length > 0 && ` · ${c.partial.length} ${c.partial.length === 1 ? 'file' : 'files'} parsed in part`}
      </div>
      {c.settings?.length ? (
        <div className="read-why">
          Addresses also read from {c.settings.length} configuration {c.settings.length === 1 ? 'file' : 'files'}: <span className="mono">{c.settings.join(', ')}</span>
        </div>
      ) : null}
      {c.unresolved.map((u, i) => (
        <div key={i} className="read-why">
          <TruthMark state="unresolved" /> <span className="mono">{u.spec}</span> <Cite p={u.provenance} compact />
        </div>
      ))}
    </div>
  )
}

/** The way to the report from Home and What archdoc knows: how many things archdoc couldn't read. */
export function notReadSays(r?: CoverageResponse): string {
  const n = r?.not_read?.length ?? 0
  return n ? `${n} ${n === 1 ? 'thing' : 'things'} archdoc couldn’t read` : 'What archdoc couldn’t read'
}

/** A section's heading: a serif title, its count, and one line saying what it holds — easy to find while scrolling. */
function Head(props: { id: string; title: string; count?: string; sub?: string; folds?: boolean }) {
  return (
    <>
      <h2 className="cov-head" id={props.id}>
        {props.folds && <span className="cov-fold" aria-hidden="true" />}
        <span>{props.title}</span>
        {props.count !== undefined && <span className="cov-count">{props.count}</span>}
      </h2>
      {props.sub && <p className="cov-sub">{props.sub}</p>}
    </>
  )
}

/** Scrolls to a section: the app's own addresses use the #, so sections are reached by script, not by anchor. */
const jump = (id: string) => document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })

/** A reason as a sentence starts: capitalised, but for archdoc, whose name is always lower case. */
const opening = (why: string) => (why.startsWith('archdoc') ? why : why.charAt(0).toUpperCase() + why.slice(1))

/** A folder as the report names it: the repository's top has no name of its own. */
const folderName = (f: string) => (f === '.' ? 'the top folder' : `${f}/`)
const files = (n: number) => `${n.toLocaleString()} ${n === 1 ? 'file' : 'files'}`

function NotReadRow({ n }: { n: NotReadLine }) {
  return (
    <div className="read-row">
      <div className="small">
        <TruthMark state="unresolved" /> <span className="mono">{n.folders.map(folderName).join(', ')}</span>{' '}
        <span className="muted">
          · {files(n.files)} of {n.language}
        </span>
      </div>
      <div className="read-why">{opening(n.why)}.</div>
      {n.examples && n.examples.length > 0 && <div className="read-why mono muted small">{n.examples.join(' · ')}</div>}
    </div>
  )
}

/**
 * What wasn't read (Coverage's third tab): the edge of the map, by reason — code not read at all (a
 * language archdoc doesn't read, or code outside every application it reads), code read only in part,
 * what was read but couldn't be followed, what the AI didn't write and what it was taken out, what was
 * left out by design, and what reading code can't tell. The tab's band says the first sentence. Every
 * line is a count of files, a finding of the checks, or a stated limit — the same report as
 * docs/architecture's coverage page — and the AI's part is its own record.
 */
export function NotReadReport(props: { c: CoverageResponse; go: (r: Partial<Route>) => void; version: number | null }) {
  const [open, setOpen] = useState<Record<string, boolean>>({})
  const r = props.c
  const ai = useAIUnsaid(r, props.version)
  const notRead = r.not_read ?? []
  const partial = (r.code ?? []).filter((x) => x.partial.length > 0)
  const partialCount = partial.reduce((n, x) => n + x.partial.length, 0)
  const imports = (r.code ?? []).flatMap((x) => x.unresolved)
  // "No description" is what AI writes, not something archdoc failed to read: it stays out of here.
  const gaps = r.gaps.map((g) => ({ ...g, gaps: g.gaps.filter((x) => x.message !== 'no description') })).filter((g) => g.gaps.length > 0)
  const gapCount = gaps.reduce((s, g) => s + g.gaps.length, 0)
  const calls = r.unresolved ?? []
  const followCount = calls.length + imports.length + gapCount + r.unconnected.length
  const leftOut = r.left_out ?? []
  const toElement = (element: string) => {
    const edge = element.split(' → ')
    props.go({ screen: 'architecture', level: 'container', focus: edge.length === 2 ? `${edge[0]}>${edge[1]}` : element })
  }
  const more = (key: string, total: number, shown: number) =>
    total > shown && (
      <button className="text-link gap-more" onClick={() => setOpen((o) => ({ ...o, [key]: true }))}>
        Show all {total}
      </button>
    )
  return (
    <div className="cov-report">
      <nav className="cov-jumps" aria-label="Sections of this tab">
        {[
          ['cov-not-read', 'Not read at all', r.not_read ? String(notRead.length) : ''],
          ...(partialCount > 0 ? [['cov-partial', 'Read in part', String(partialCount)]] : []),
          ['cov-follow', 'Couldn’t follow', String(followCount)],
          ['cov-ai', 'The AI didn’t write', ai.rows.length ? String(ai.rows.length) : ''],
          ...(leftOut.length > 0 ? [['cov-left-out', 'Left out on purpose', leftOut.reduce((n, l) => n + l.files, 0).toLocaleString()]] : []),
          ['cov-limits', 'Beyond what code can tell', ''],
        ].map(([id, label, n]) => (
          <button key={id} className="cov-jump" onClick={() => jump(id)}>
            {label}
            {n && <span className="cov-count">{n}</span>}
          </button>
        ))}
      </nav>

      <section className="coverage-part">
        <Head id="cov-not-read" title="Not read at all" count={r.not_read ? String(notRead.length) : undefined} sub="Code archdoc found and has no way to read, by folder: none of it is in these docs." />
        {r.not_read === undefined ? (
          <p className="lede-quiet">This report was made by an archdoc that didn’t list what it couldn’t read yet. Update, and it will.</p>
        ) : notRead.length === 0 ? (
          <p className="lede-quiet">Nothing: archdoc read all the code it found, but for what it left out by design (below).</p>
        ) : (
          (open.notread ? notRead : notRead.slice(0, 12)).map((n, i) => <NotReadRow key={i} n={n} />)
        )}
        {more('notread', notRead.length, 12)}
      </section>

      {partialCount > 0 && (
        <section className="coverage-part">
          <Head id="cov-partial" title="Read in part" count={String(partialCount)} sub="Files the parser could only partly read. What it could read of them is used; the rest may hide a call or an import." />
          {partial.map((x) => {
            const shown = open['partial:' + x.app] ? x.partial : x.partial.slice(0, 6)
            return (
              <div key={x.app} className="read-row">
                <div className="small">
                  <span className="mono">{x.root}/</span> <span className="muted">· {files(x.partial.length)}</span>
                </div>
                <div className="read-why mono small">{shown.join(' · ')}</div>
                {more('partial:' + x.app, x.partial.length, 6)}
              </div>
            )
          })}
        </section>
      )}

      <section className="coverage-part">
        <Head id="cov-follow" title="Read, but couldn’t follow" count={String(followCount)} sub="Calls, imports and connections archdoc read, but couldn’t tell where they lead." />
        {followCount === 0 && <p className="lede-quiet">Nothing: every call, import and connection archdoc read, it followed.</p>}
        {calls.length > 0 && (
          <div className="gap-group">
            <div className="gap-head">
              <TruthMark state="unresolved" />
              <span className="gap-title">Calls whose address is known only at run time</span>
              <span className="mono small">{calls.length}</span>
            </div>
            <p className="gap-note">The code makes these calls, and nothing in it names where they go: they are listed, and no arrow is guessed.</p>
            {(open.calls ? calls : calls.slice(0, 8)).map((u, i) => (
              <div key={i} className="gap-row static">
                <span className="mono">{u.what}</span> <Cite p={u.provenance} compact />
              </div>
            ))}
            {more('calls', calls.length, 8)}
          </div>
        )}
        {imports.length > 0 && (
          <div className="gap-group">
            <div className="gap-head">
              <TruthMark state="unresolved" />
              <span className="gap-title">Imports of its own code that match no file</span>
              <span className="mono small">{imports.length}</span>
            </div>
            <p className="gap-note">Usually a file a tool generates at build time, which the repository doesn’t hold.</p>
            {imports.map((u, i) => (
              <div key={i} className="gap-row static">
                <span className="mono">{u.spec}</span> <Cite p={u.provenance} compact />
              </div>
            ))}
          </div>
        )}
        {gaps.map((g) => {
          const shown = open[g.rule] ? g.gaps : g.gaps.slice(0, 12)
          return (
            <div key={g.rule} className="gap-group">
              <div className="gap-head">
                <TruthMark state="unresolved" />
                <span className="gap-title">{ruleNames[g.rule] ?? g.rule}</span>
                <span className="mono small">
                  {g.rule} · {g.gaps.length}
                </span>
              </div>
              {shown.map((gap, i) => (
                <button key={i} className="gap-row" onClick={() => toElement(gap.element)} title="Open in the explorer">
                  <span className="mono">{gap.element}</span>
                  <span className="muted">{gap.message}</span>
                </button>
              ))}
              {more(g.rule, g.gaps.length, 12)}
            </div>
          )
        })}
        {r.unconnected.length > 0 && (
          <div className="gap-group">
            <div className="gap-head">
              <TruthMark state="unresolved" />
              <span className="gap-title">Elements nothing reaches and that reach nothing</span>
              <span className="mono small">{r.unconnected.length}</span>
            </div>
            <p className="gap-note">
              Rarely true of a running system: the connection is usually made in application code or at deploy time, where configuration cannot see it.
              The element is drawn unconnected rather than joined up on a guess.
            </p>
            <div className="gap-row static">
              <span className="mono">{r.unconnected.join(', ')}</span>
            </div>
          </div>
        )}
      </section>

      <section className="coverage-part">
        <Head id="cov-ai" title="What the AI didn’t write" count={ai.rows.length ? String(ai.rows.length) : undefined} sub={ai.sub} />
        {ai.rows.map((row, i) => (
          <div key={i} className="read-row">
            <div className="small">
              <TruthMark state="unresolved" /> {row.title}
            </div>
            {row.why && <div className="read-why">{row.why}</div>}
            {row.items && row.items.length > 0 && (
              <div className="read-why small">
                {(open['ai:' + i] ? row.items : row.items.slice(0, 8)).map((t, k) => (
                  <div key={k} className={row.quoted ? 'cov-quote' : 'mono'}>
                    {t}
                  </div>
                ))}
                {more('ai:' + i, row.items.length, 8)}
              </div>
            )}
          </div>
        ))}
      </section>

      {leftOut.length > 0 && (
        <section className="coverage-part">
          <details>
            <summary>
              <Head id="cov-left-out" title="Left out on purpose" count={files(leftOut.reduce((n, l) => n + l.files, 0))} folds />
            </summary>
            <p className="cov-sub">Code archdoc saw and chose not to read: tests, tools’ configuration, libraries others use. Nothing is missing because of it.</p>
            {leftOut.map((l, i) => (
              <div key={i} className="read-row">
                <div className="small">
                  {opening(l.why)} <span className="muted">· {files(l.files)}</span>
                </div>
                <div className="read-why mono small">{l.folders.map(folderName).join(', ')}</div>
              </div>
            ))}
          </details>
        </section>
      )}

      <section className="coverage-part">
        <Head id="cov-limits" title="Beyond what reading code can tell" sub="Not gaps in this repository: the limits of the evidence." />
        {r.limits.map((l) => (
          <div key={l.limit} className="read-row">
            <div className="small">{l.limit.replace(/\*/g, '')}</div>
            <div className="read-why">needs: {l.needed}</div>
          </div>
        ))}
      </section>

    </div>
  )
}

/** What archdoc read (Coverage's first tab, below its diagram): each application's code, and every file it looked at. */
export function ReadDetail(props: { c: CoverageResponse; go: (r: Partial<Route>) => void }) {
  const r = props.c
  return (
    <div className="cov-report">
      <section className="coverage-part">
        <Head id="cov-read" title="What archdoc read" sub="Each running application’s code, parsed, and every file archdoc looked at — used, or passed over and why." />
        {(r.code ?? []).map((x) => (
          <CodeRow key={x.app} c={x} go={props.go} />
        ))}
        <div className="eyebrow coverage-sub">Files</div>
        {r.read.map((f) => (
          <div key={f.file} className="read-row">
            <div className="mono small">
              {f.file} <span className={f.used ? '' : 'muted'}>· {f.used ? 'used' : 'passed over'}</span>
            </div>
            <div className="read-why">{f.why}</div>
          </div>
        ))}
      </section>
    </div>
  )
}

/** One thing the AI didn't write: a title, why, and what it names. */
interface AIRow {
  title: string
  why?: string
  items?: string[]
  /** Its items are the AI's own words, quoted. */
  quoted?: boolean
}

/**
 * What the AI didn't write: whether it was asked at all, or failed; the parts it hasn't written about;
 * a whole-system explanation of an earlier architecture, or none; the parts with no description from
 * the code or the AI; and what it wrote that archdoc took out rather than show. On this machine from
 * Enhance with AI's record; elsewhere from the explanation alone.
 */
function useAIUnsaid(c: CoverageResponse, version: number | null): { rows: AIRow[]; sub: string } {
  const can = useCapabilities()
  const e = useEnhanced()
  const updating = useUpdating()
  const { interpretation: it } = useInterpretation(version)
  const rows: AIRow[] = []
  const asked = can.update ? !!e?.history.length : !!it
  const failed = updating?.last?.ai && updating.last.error
  if (failed) rows.push({ title: 'The last time the AI was asked, it failed', why: `${updating!.last!.error}. What it wrote before is kept.` })
  if (can.update && e && !asked)
    rows.push({ title: 'The AI hasn’t been asked here', why: 'These docs come from the code alone. Enhance with AI, at the top, writes what the code can’t say: what each part is for and does, the features, key scenarios and a review.' })
  if (!can.update && !it) rows.push({ title: 'This version isn’t explained by AI', why: 'What it is for, its features and scenarios aren’t written here.' })
  const missing = e?.missing?.parts ?? []
  if (asked && missing.length)
    rows.push({ title: `${missing.length} ${missing.length === 1 ? 'part' : 'parts'} the AI hasn’t written about`, why: 'Added since it was last asked, or not answered then. Enhance with AI writes about them, and asks only about these.', items: missing.map((p) => p.name || p.id) })
  if (asked && e?.system && !e.system.current)
    rows.push({ title: 'The whole system is explained for an earlier version', why: 'The architecture changed since: what it is for, its features and scenarios may be out of date until it is explained again.' })
  if (can.update && asked && e && !e.system)
    rows.push({ title: 'The whole system isn’t explained yet', why: 'What it is for, its features, key scenarios and a review: Enhance with AI writes them.' })
  const bare = c.gaps.flatMap((g) => g.gaps.filter((x) => x.message === 'no description').map((x) => x.element))
  if (bare.length)
    rows.push({ title: `${bare.length} ${bare.length === 1 ? 'part has' : 'parts have'} no description`, why: 'Neither the code nor the AI says what it is.', items: bare })
  const out = (it?.left_out ?? []).filter((x) => !x.now)
  if (out.length)
    rows.push({
      title: `${out.length} ${out.length === 1 ? 'sentence' : 'sentences'} the AI wrote, taken out`,
      why: 'Its check found the facts under them don’t support them, so they are not shown — left out rather than invented.',
      items: out.map((x) => `${opening(x.about)}: “${x.text}”`),
      quoted: true,
    })
  const narrowed = (it?.left_out ?? []).filter((x) => x.now)
  if (narrowed.length)
    rows.push({
      title: `${narrowed.length} ${narrowed.length === 1 ? 'sentence' : 'sentences'} rewritten to say only what the facts support`,
      why: 'The AI said more than the facts under them; its check rewrote them to say only what those facts support. What it first wrote, then what is shown:',
      items: narrowed.map((x) => `${opening(x.about)}: “${x.text}” → “${x.now}”`),
      quoted: true,
    })
  const sub = rows.length ? 'What the AI hasn’t explained here, and what it wrote that was taken out rather than shown.' : 'Nothing: the AI has written about every part and the whole system, and nothing it wrote was taken out.'
  return { rows, sub }
}
