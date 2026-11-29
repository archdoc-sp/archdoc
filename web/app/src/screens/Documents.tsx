import { useEffect, useState } from 'react'
import { DownGlyph } from '../ui/Lens'
import { safeMarkdown } from '../ui/safeMarkdown'
import type { CompletenessResponse, DocsResponse, Summary, Version } from '../api'
import { useApi, useEditorLink, useLinkTarget, when } from '../api'
import { useCapabilities, useSource } from '../source'
import type { Route } from '../route'
import { Eyebrow, Failure, Loading } from '../ui/marks'
import { lookNow, useUpdating } from '../shell/updating'
import { DocumentPdf } from './DocumentPdf'
import { draftOf, fromFile, isDraft } from '../pdf'

type State = 'generated' | 'not started' | 'written' | 'may be stale' | 'missing' | 'unknown'

interface Entry {
  number?: number
  title: string
  file: string
  state: State
  modified?: string
}

const isGenerated = (f: string) => /\.generated\.md$/.test(f)

const stateNote: Record<State, string> = {
  generated: 'archdoc writes this and overwrites it on every run.',
  'not started': 'Still the stub archdoc created.',
  written: 'Someone has written in it since the stub.',
  'may be stale': 'Written before the architecture last changed — it may describe a system that no longer exists.',
  missing: 'The file is gone. The next generate recreates the stub.',
  unknown: 'archdoc has no record of the stub it created here, so it cannot tell whether it has been written.',
}

/**
 * The arc42 reader (surface-spec §5.10): the documentation as it is committed. Generated sections
 * render here; the sections a person owns are not shown (OUT-03) — the app shows what the file
 * system reports about them, and, for one nobody has started, the questions this system raises,
 * regenerated from the model. Download gives the whole documentation as a PDF, the team's chapters
 * in it (DocumentPdf), or the chapter on screen as committed.
 */
export function Documents(props: {
  version: number | null
  route: Route
  go: (r: Partial<Route>, o?: { keep?: boolean; replace?: boolean }) => void
  summary: Summary
  versions: Version[]
}) {
  // Read again when an update ends: the one this screen's button starts writes the documents.
  const ended = useUpdating()?.last?.finished ?? ''
  const docs = useApi<DocsResponse>(`/api/docs#${ended}`)
  const comp = useApi<CompletenessResponse>(`/api/completeness${props.version ? `?version=${props.version}` : ''}#${ended}`)

  if (docs.error) return <Failure error={docs.error} />
  if (comp.error) return <Failure error={comp.error} />
  if (!docs.data || !comp.data) return <Loading what="the documentation" />

  const all = (docs.data.generated ?? []).filter((f) => f.endsWith('.md'))
  // AI's drafts are shown beside the chapter each is for, not as chapters of their own.
  const gen = all.filter((f) => !isDraft(f))
  if (!gen.length) return <NotWritten dir={docs.data.dir} />
  const sections: Entry[] = [
    ...gen
      .filter((f) => /^\d/.test(f))
      .map((f): Entry => {
        const [number, title] = fromFile(f)
        return { number, title, file: f, state: 'generated' }
      }),
    ...comp.data.sections.map((s): Entry => ({ number: s.number, title: s.title, file: s.file, state: s.state as State, modified: s.modified })),
  ].sort((a, b) => (a.number ?? 99) - (b.number ?? 99))
  const extras: Entry[] = gen
    .filter((f) => !/^\d/.test(f))
    .map((f) => ({ title: f.startsWith('index') ? 'Index' : f.startsWith('coverage') ? 'Coverage — what archdoc could not see' : f, file: f, state: 'generated' }))

  const open = props.route.doc ?? extras.find((e) => e.file.startsWith('index'))?.file ?? sections[0]?.file
  const entry = [...extras, ...sections].find((e) => e.file === open)
  const count = (s: State) => sections.filter((e) => e.state === s).length
  const current = entry?.state === 'generated' ? entry.file : undefined

  return (
    <div className="documents">
      <aside className="doc-rail">
        <div className="doc-rail-head">
          <Eyebrow>arc42 · docs/architecture/</Eyebrow>
          <div className="doc-meter" aria-hidden="true">
            {sections.map((e) => (
              <span key={e.file} className={`seg seg-${e.state.replace(/ /g, '-')}`} />
            ))}
          </div>
          <div className="doc-counts">
            {count('generated')} generated · {count('written')} written · {count('may be stale')} may be stale · {count('not started')} not started
            {count('unknown') > 0 && ` · ${count('unknown')} unknown`}
          </div>
          <Download summary={props.summary} versions={props.versions} chapter={current} />
        </div>
        {extras.map((e) => (
          <DocItem key={e.file} e={e} on={e.file === open} onClick={() => props.go({ screen: 'docs', doc: e.file })} />
        ))}
        <div className="doc-rail-rule" />
        {sections.map((e) => (
          <DocItem key={e.file} e={e} on={e.file === open} onClick={() => props.go({ screen: 'docs', doc: e.file })} />
        ))}
      </aside>

      <div className="doc-main">
        {entry ? (
          entry.state === 'generated' ? (
            <Generated entry={entry} onOpen={(f) => props.go({ screen: 'docs', doc: f })} dir={docs.data.dir} />
          ) : (
            <Yours
              entry={entry}
              dir={docs.data.dir}
              changed={comp.data.architecture_changed}
              version={props.version}
              draft={all.includes(draftOf(entry.file)) ? draftOf(entry.file) : undefined}
            />
          )
        ) : (
          <p className="muted">No documents yet.</p>
        )}
      </div>
    </div>
  )
}

/**
 * Download (as the diagram's, platform-surface §17.4): the whole documentation as a PDF — every
 * chapter, the team's among them, behind a cover with the commit and the date — or the chapter on
 * screen, as the Markdown archdoc committed.
 */
function Download(props: { summary: Summary; versions: Version[]; chapter?: string }) {
  const source = useSource()
  const [open, setOpen] = useState(false)
  const [pdf, setPdf] = useState(false)
  const here = source.capabilities.place === 'local'
  useEffect(() => {
    if (!open) return
    const esc = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false)
    window.addEventListener('keydown', esc)
    return () => window.removeEventListener('keydown', esc)
  }, [open])
  return (
    <div className="pop-anchor doc-download">
      <button className={`tool ${open ? 'on' : ''}`} aria-expanded={open} onClick={() => setOpen((o) => !o)} title="The documentation as a file">
        <DownGlyph /> Download
      </button>
      {open && (
        <div className="pop download-pop" role="menu">
          <button
            className="more-item"
            role="menuitem"
            onClick={() => {
              setOpen(false)
              setPdf(true)
            }}
          >
            <span>
              <span className="more-label">PDF</span>
              <span className="more-sub">
                {here ? 'the whole documentation: every chapter, the team’s too, and the diagrams' : 'the whole documentation: archdoc’s chapters, the diagrams, and where the team’s are'}
              </span>
            </span>
          </button>
          {props.chapter && (
            <a className="more-item" role="menuitem" href={source.url(`/api/docs/${encodeURIComponent(props.chapter)}`)} download={props.chapter} onClick={() => setOpen(false)}>
              <span>
                <span className="more-label">Markdown</span>
                <span className="more-sub">this chapter, as archdoc committed it</span>
              </span>
            </a>
          )}
        </div>
      )}
      {pdf && <DocumentPdf summary={props.summary} versions={props.versions} onClose={() => setPdf(false)} />}
    </div>
  )
}

/**
 * The documents aren't in the repository yet (decisions, 18 Nov 2026): a bare archdoc writes only
 * .archdoc/, so a first look leaves nothing in the working tree. Here they are written on request,
 * as archdoc generate writes them — and from then on every run keeps them current.
 */
function NotWritten({ dir }: { dir: string }) {
  const source = useSource()
  const can = useCapabilities()
  const updating = useUpdating()
  const [state, setState] = useState<{ asking?: boolean; error?: string }>({})
  const busy = !!updating?.running
  const write = async () => {
    setState({ asking: true })
    try {
      await source.act('/api/update', { docs: true })
      lookNow(source)
      setState({})
    } catch (e) {
      setState({ error: e instanceof Error ? e.message : String(e) })
    }
  }
  return (
    <div className="doc-main">
      <div className="reading">
        <Eyebrow>arc42 · docs/architecture/</Eyebrow>
        <h1 className="doc-title">The documents aren’t in the repository yet</h1>
        <p>
          Everything in this app is read from <span className="mono">.archdoc/</span>. The documents are the same architecture as files
          to commit and review: twelve arc42 chapters in Markdown, every diagram as SVG and Mermaid, and a coverage report — written
          into <span className="mono">{dir}</span>.
        </p>
        <p className="muted">
          Once written, archdoc keeps them current every time it runs. It overwrites only the files whose names say{' '}
          <span className="mono">.generated.</span>; the chapters for you to write are created once and never touched again.
        </p>
        {can.update ? (
          <div className="pop-actions">
            <button className="btn btn-ink" disabled={busy || state.asking} onClick={write}>
              {busy ? 'Writing…' : 'Write the documents'}
            </button>
          </div>
        ) : (
          <p className="muted">
            On your machine, <span className="mono">archdoc generate</span> in the project writes them.
          </p>
        )}
        {state.error && (
          <p className="pop-note" role="alert">
            {state.error}
          </p>
        )}
      </div>
    </div>
  )
}

function DocItem({ e, on, onClick }: { e: Entry; on: boolean; onClick: () => void }) {
  return (
    <button className={`doc-item ${on ? 'on' : ''}`} onClick={onClick}>
      <span className="doc-num">{e.number ?? ''}</span>
      <span className="doc-text">
        <span className="doc-title">{e.title}</span>
        <span className="doc-state">
          <span className={`state-shape shape-${e.state.replace(/ /g, '-')}`} />
          {e.state === 'generated' ? 'generated' : `yours · ${e.state}`}
        </span>
      </span>
    </button>
  )
}

function Head({ entry, owner }: { entry: Entry; owner: string }) {
  return (
    <>
      <div className="doc-head">
        <span className="mono muted small">docs/architecture/{entry.file}</span>
        <span className="owner-chip">{owner}</span>
      </div>
      <h1 className="page-title small">
        {entry.number ? `${entry.number}. ` : ''}
        {entry.title}
      </h1>
    </>
  )
}

function Generated({ entry, onOpen }: { entry: Entry; dir: string; onOpen: (f: string) => void }) {
  const doc = useApi<string>(`/api/docs/${encodeURIComponent(entry.file)}`, 'text')
  const link = useEditorLink()
  const source = useSource()
  if (doc.error) return <Failure error={doc.error} />
  if (doc.data === undefined) return <Loading what="the document" />

  const text = doc.data.replace(/<!--[\s\S]*?-->/g, '')
  // Relative references point beside the document: generated files through the API (and
  // generated pages within this screen), the sections a person owns to their editor.
  // Sanitised after the links are rewritten (ui/safeMarkdown): the text is someone else's.
  const html = safeMarkdown(text, (raw) =>
    raw.replace(/(src|href)="(?![a-z]+:|#|\/)([^"]+)"/g, (_, attr: string, ref: string) => {
      if (attr === 'href' && isGenerated(ref)) return `href="#/reference/documentation?doc=${encodeURIComponent(ref)}" data-doc="${ref}"`
      if (/\.generated\.md$|\.svg$|\.mmd$/.test(ref)) return `${attr}="${source.url(`/api/docs/${encodeURIComponent(ref)}`)}"`
      const to = link(`docs/architecture/${ref}`)
      return to ? `${attr}="${to}"` : `${attr}="#/reference/documentation?doc=${encodeURIComponent(ref)}" data-doc="${ref}"`
    }),
  )

  return (
    <article className="doc-reading">
      <Head entry={entry} owner="Generated" />
      <div
        className="markdown-body"
        onClick={(e) => {
          const a = (e.target as Element).closest('a[data-doc]')
          if (a) {
            e.preventDefault()
            onOpen(a.getAttribute('data-doc')!)
          }
        }}
        dangerouslySetInnerHTML={{ __html: html }}
      />
      <p className="doc-foot">{stateNote.generated} Diagrams here are the committed SVGs; the explorer draws the same scene interactively.</p>
    </article>
  )
}

function Yours({ entry, changed, version, draft }: { entry: Entry; dir: string; changed: string; version: number | null; draft?: string }) {
  const q = useApi<{ markdown: string }>(
    entry.state === 'not started' && entry.number ? `/api/questions?section=${entry.number}${version ? `&version=${version}` : ''}` : null,
  )
  const [copied, setCopied] = useState(false)
  const link = useEditorLink()(`docs/architecture/${entry.file}`)
  const target = useLinkTarget()
  const can = useCapabilities()

  return (
    <article className="doc-reading">
      <Head entry={entry} owner={`Yours · ${entry.state}`} />
      <div className={draft ? 'yours-pair' : undefined}>
        <div className="yours-card">
        {entry.state === 'not started' ? (
          <>
            <p className="yours-lede">
              This section is yours. archdoc created the file once and never reads or writes it again. It has not been started,
              so here are the questions this system raises — regenerated from the model, not read from the file.
            </p>
            <Eyebrow>Questions</Eyebrow>
            {q.data ? (
              <div className="markdown-body questions" dangerouslySetInnerHTML={{ __html: safeMarkdown(q.data.markdown) }} />
            ) : q.error ? (
              <Failure error={q.error} />
            ) : (
              <Loading what="the questions" />
            )}
          </>
        ) : (
          <>
            <div className="yours-facts">
              <span className="fact-key">state</span>
              <span>{entry.state}</span>
              {entry.modified && (
                <>
                  <span className="fact-key">last edited</span>
                  <span>{when(entry.modified)}</span>
                </>
              )}
              {entry.state === 'unknown' && (
                <>
                  <span className="fact-key">why unknown</span>
                  <span>
                    This repository was generated before archdoc recorded the stubs it creates (.archdoc/sections.json), so a stub and
                    a written section look alike. Open the file to see which it is.
                  </span>
                </>
              )}
              {entry.state === 'may be stale' && (
                <>
                  <span className="fact-key">why stale</span>
                  <span>The architecture changed on {when(changed)}, after this file was last edited.</span>
                </>
              )}
            </div>
            <p className="yours-note">
              No preview. This section is yours: archdoc never changes it, and reads it only to put it in the PDF, when you
              download one. The app shows only what the file system reports — when it last changed — and compares that with
              the architecture's history.
              {can.place === 'published' &&
                ' On a published site the state is judged by size alone: the files come from a fresh checkout, where every modification time is the checkout’s, so staleness is not shown here — the live app shows it.'}
            </p>
          </>
        )}
        <div className="yours-actions">
          {entry.state !== 'missing' &&
            (link ? (
              <a className="btn btn-ink" href={link} {...target}>
                {can.links === 'host' ? 'View on the repository host' : 'Open in editor'}
              </a>
            ) : (
              <span className="mono small">docs/architecture/{entry.file}</span>
            ))}
          {entry.state === 'not started' && q.data && (
            <button
              className="btn btn-outline"
              onClick={async () => {
                try {
                  await navigator.clipboard.writeText(q.data!.markdown)
                  setCopied(true)
                  setTimeout(() => setCopied(false), 1500)
                } catch {
                  /* clipboard refused */
                }
              }}
            >
              {copied ? 'Copied' : 'Copy questions'}
            </button>
          )}
          <span className="mono muted small">{stateNote[entry.state]}</span>
        </div>
        </div>
        {draft && <Draft file={draft} />}
      </div>
    </article>
  )
}

/**
 * AI's draft of a chapter a person owns, beside it: in a file of archdoc's own, rewritten on every
 * run, never in theirs. Shown whole, with Copy, so they can take what is right into their chapter.
 */
function Draft({ file }: { file: string }) {
  const doc = useApi<string>(`/api/docs/${encodeURIComponent(file)}`, 'text')
  const [copied, setCopied] = useState(false)
  if (doc.error) return <Failure error={doc.error} />
  if (doc.data === undefined) return <Loading what="the draft" />
  // The stamp and the opening note are archdoc's, not the draft's: Copy takes what is below them.
  const body = doc.data
    .replace(/<!--[\s\S]*?-->/g, '')
    .replace(/^# Draft — .*\n/, '')
    .replace(/^\s*(>.*\n)+/, '')
    .trim()
  return (
    <section className="draft-card" aria-label="A draft by AI">
      <div className="draft-head">
        <span className="ai-chip">◇ A draft by AI</span>
        <span className="small muted">
          In <span className="mono">docs/architecture/{file}</span> — archdoc rewrites it on every run and never touches your chapter. Copy what is right
          into yours.
        </span>
        <button
          className="btn btn-outline"
          onClick={async () => {
            try {
              await navigator.clipboard.writeText(body)
              setCopied(true)
              setTimeout(() => setCopied(false), 1500)
            } catch {
              /* clipboard refused */
            }
          }}
        >
          {copied ? 'Copied' : 'Copy the draft'}
        </button>
      </div>
      <div className="markdown-body" dangerouslySetInnerHTML={{ __html: safeMarkdown(body) }} />
    </section>
  )
}
