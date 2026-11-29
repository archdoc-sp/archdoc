import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import type { CompletenessResponse, DocsResponse, Summary, Version } from '../api'
import { useEditorLink } from '../api'
import { useSource } from '../source'
import type { Chapter } from '../pdf'
import { byline, chapters, forPaper, onPaper, pdfName, stampOf, titleOf } from '../pdf'
import { safeMarkdown } from '../ui/safeMarkdown'
import { BrandMark, cssText } from '../ui/Brand'

interface Read {
  chapter: Chapter
  html?: string
  error?: string
}

interface Whole {
  chapters: Read[]
  coverage?: string
  commit?: string
  tool?: string
}

const day = (iso?: string) => {
  if (!iso) return ''
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' })
}

/**
 * The whole documentation, ready to save as a PDF (decisions, 24 Nov 2026): a cover that says which
 * commit it is from and when, the contents, the twelve arc42 chapters each on its own page, and what
 * archdoc could not see. The browser makes the PDF — its print window, Save as PDF — so the diagrams
 * stay drawn, not pictured, and the text can be selected. On screen it is a sheet of paper over the
 * app, in both themes; on paper, the app is not printed at all.
 */
export function DocumentPdf(props: { summary: Summary; versions: Version[]; onClose: () => void }) {
  const source = useSource()
  const link = useEditorLink()
  const reads = source.capabilities.place === 'local'
  const [whole, setWhole] = useState<Whole>()
  const [problem, setProblem] = useState<string>()
  const [ready, setReady] = useState(false)
  const printed = useRef(false)
  const paper = useRef<HTMLDivElement>(null)
  const save = useRef<HTMLButtonElement>(null)
  const name = props.summary.name
  const close = useRef(props.onClose)
  close.current = props.onClose

  // Read every chapter, as the place answers it.
  useEffect(() => {
    let live = true
    const text = async (path: string) => {
      const r = await source.get(path)
      if (!r.ok) throw new Error(((await r.json().catch(() => ({}))) as { error?: string }).error ?? `${r.status}`)
      return r.text()
    }
    ;(async () => {
      const docs = (await (await source.get('/api/docs')).json()) as DocsResponse
      const comp = (await (await source.get('/api/completeness')).json()) as CompletenessResponse
      const generated = docs.generated ?? []
      const list = chapters(generated, comp.sections, reads)
      const inPdf = new Set(list.map((c) => c.file))
      const svg = (f: string) => source.url(`/api/docs/${encodeURIComponent(f)}`)
      const render = (md: string) => safeMarkdown(forPaper(md), (html) => onPaper(html, inPdf, svg))
      let stamp: { commit?: string; tool?: string } = {}
      const read = await Promise.all(
        list.map(async (c): Promise<Read> => {
          if (!c.path) return { chapter: c }
          try {
            if (c.shows === 'questions') {
              const q = JSON.parse(await text(c.path)) as { markdown: string }
              return { chapter: c, html: render(q.markdown) }
            }
            const md = await text(c.path)
            if (c.by === 'archdoc') {
              if (!stamp.commit) stamp = stampOf(md)
              return { chapter: { ...c, title: titleOf(md, c.title) }, html: render(md) }
            }
            return { chapter: c, html: render(md) }
          } catch (e) {
            return { chapter: c, error: e instanceof Error ? e.message : String(e) }
          }
        }),
      )
      const coverage = generated.includes('coverage.generated.md') ? render(await text('/api/docs/coverage.generated.md').catch(() => '')) : undefined
      if (live) setWhole({ chapters: read, coverage: coverage || undefined, ...stamp })
    })().catch((e) => live && setProblem(e instanceof Error ? e.message : String(e)))
    return () => {
      live = false
    }
  }, [source, reads])

  // Ready once every picture has loaded — a diagram missing from the PDF is worse than a second's wait.
  useEffect(() => {
    if (!whole || !paper.current) return
    let live = true
    const pictures = [...paper.current.querySelectorAll('img')]
    Promise.all(pictures.map((img) => (img.complete ? Promise.resolve() : new Promise((r) => ((img.onload = r), (img.onerror = r)))))).then(() => {
      if (!live) return
      setReady(true)
      save.current?.focus()
    })
    return () => {
      live = false
    }
  }, [whole])

  // The print window opens by itself once, when everything is in; Save as PDF opens it again.
  useEffect(() => {
    if (!ready || printed.current) return
    printed.current = true
    const t = setTimeout(() => window.print(), 250)
    return () => clearTimeout(t)
  }, [ready])

  // While it is open: the page's title is the PDF's file name, and only the sheet is printed.
  const commit = whole?.commit ?? props.summary.commit
  useEffect(() => {
    const before = document.title
    document.title = pdfName(name, commit)
    document.body.classList.add('pdf-open')
    const esc = (e: KeyboardEvent) => e.key === 'Escape' && close.current()
    window.addEventListener('keydown', esc)
    return () => {
      document.title = before
      document.body.classList.remove('pdf-open')
      window.removeEventListener('keydown', esc)
    }
  }, [name, commit])

  const short = commit?.slice(0, 7)
  const documented = props.versions
    .filter((v) => commit && v.commit && (v.commit.startsWith(commit) || commit.startsWith(v.commit)))
    .sort((a, b) => b.id - a.id)[0]?.created_at
  const theirs = whole?.chapters.filter((r) => r.chapter.by === 'team') ?? []
  const elsewhere = theirs.some((r) => r.chapter.shows === 'elsewhere')
  const ours = (whole?.chapters.length ?? 0) - theirs.length
  const n = (k: number) => ['no', 'one', 'two', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine', 'ten', 'eleven', 'twelve'][k] ?? String(k)

  return createPortal(
    <div className="pdf-view" role="dialog" aria-modal="true" aria-label="The documentation as a PDF">
      <div className="pdf-bar">
        <div className="pdf-bar-text">
          <span className="pdf-bar-title">The whole documentation, as a PDF</span>
          <span className="pdf-bar-sub">
            {problem
              ? 'It could not be put together.'
              : ready
                ? 'In the print window, choose Save as PDF as the destination.'
                : 'Putting the chapters together…'}
          </span>
        </div>
        <div className="pdf-bar-actions">
          <button ref={save} className="btn btn-ink" disabled={!ready} onClick={() => window.print()}>
            Save as PDF
          </button>
          <button className="btn btn-outline" onClick={props.onClose}>
            Close
          </button>
        </div>
      </div>

      <div className="pdf-paper" ref={paper}>
        {problem && (
          <p className="pdf-note" role="alert">
            {problem}
          </p>
        )}
        {whole && (
          <>
            {/* On paper, every page's foot says whose it is and where it is in the whole (Chrome's print
                reads it; a browser without page margins leaves the foot empty, the cover still says it). */}
            <style>{`@page { @bottom-left { content: "archdoc · ${cssText(name)}${short ? ` · commit ${cssText(short)}` : ''}"; font: 8pt 'Public Sans', Helvetica, Arial, sans-serif; color: #46514f; } @bottom-right { content: counter(page) " / " counter(pages); font: 8pt 'Public Sans', Helvetica, Arial, sans-serif; color: #46514f; } }`}</style>
            <section className="pdf-cover">
              <div className="pdf-brand">
                <BrandMark size={22} />
                <span className="pdf-brand-name">archdoc</span>
              </div>
              <div className="pdf-eyebrow">Architecture documentation · arc42</div>
              <h1 className="pdf-name">{name}</h1>
              <dl className="pdf-stamp">
                {short && (
                  <>
                    <dt>From commit</dt>
                    <dd className="mono">{short}</dd>
                  </>
                )}
                {documented && (
                  <>
                    <dt>Documented</dt>
                    <dd>{day(documented)}</dd>
                  </>
                )}
                <dt>This PDF</dt>
                <dd>{day(new Date().toISOString())}</dd>
                <dt>Written by</dt>
                <dd>archdoc, from the code, and the team</dd>
                {whole.tool && (
                  <>
                    <dt>archdoc build</dt>
                    <dd className="mono">{whole.tool}</dd>
                  </>
                )}
              </dl>
              <p className="pdf-snapshot">
                A snapshot. The code may have moved on since commit {short ?? 'this was made from'}; the documentation archdoc keeps current
                is in <span className="mono">docs/architecture/</span>, beside the code.
              </p>

              <h2 className="pdf-contents-head">Contents</h2>
              <ol className="pdf-contents">
                {whole.chapters.map(({ chapter: c }) => (
                  <li key={c.file}>
                    <a href={`#pdf-${c.number}`}>
                      <span className="pdf-contents-num">{c.number}</span>
                      <span className="pdf-contents-title">{c.title}</span>
                      <span className="pdf-contents-by">{byline(c)}</span>
                    </a>
                  </li>
                ))}
                {whole.coverage && (
                  <li>
                    <a href="#pdf-coverage">
                      <span className="pdf-contents-num" />
                      <span className="pdf-contents-title">What archdoc could not see</span>
                      <span className="pdf-contents-by">Written by archdoc from the code</span>
                    </a>
                  </li>
                )}
              </ol>
              <p className="pdf-key">
                archdoc writes {n(ours)} {ours === 1 ? 'chapter' : 'chapters'} from the code and rewrites them every time it runs. The other{' '}
                {n(theirs.length)} {theirs.length === 1 ? 'is' : 'are'} the team’s:
                {reads
                  ? ' archdoc never changes them, and read them only to put them here.'
                  : elsewhere
                    ? ' archdoc never changes them, and this copy of the documentation doesn’t carry them — each one says where it is.'
                    : ' archdoc never changes them.'}{' '}
                A chapter nobody has written yet shows the questions it asks of {name}.
              </p>
            </section>

            {whole.chapters.map((r) => (
              <ChapterPage key={r.chapter.file} read={r} project={name} host={link(`docs/architecture/${r.chapter.file}`)} />
            ))}

            {whole.coverage && (
              <section className="pdf-chapter" id="pdf-coverage">
                <div className="pdf-chapter-head">
                  <span className="owner-chip">Generated</span>
                  <span className="mono">docs/architecture/coverage.generated.md</span>
                </div>
                <h1 className="pdf-chapter-title">What archdoc could not see</h1>
                <div className="markdown-body" dangerouslySetInnerHTML={{ __html: whole.coverage }} />
              </section>
            )}
          </>
        )}
      </div>
    </div>,
    document.body,
  )
}

function ChapterPage({ read, project, host }: { read: Read; project: string; host?: string }) {
  const c = read.chapter
  const chip = c.by === 'archdoc' ? 'Generated' : c.shows === 'questions' ? 'Not written yet' : c.shows === 'gone' ? 'Missing' : 'Written by the team'
  return (
    <section className="pdf-chapter" id={`pdf-${c.number}`}>
      <div className="pdf-chapter-head">
        <span className="owner-chip">{chip}</span>
        <span className="mono">docs/architecture/{c.file}</span>
      </div>
      <h1 className="pdf-chapter-title">
        {c.number}. {c.title}
      </h1>
      {read.error ? (
        <p className="pdf-note">This chapter could not be read: {read.error}</p>
      ) : c.shows === 'gone' ? (
        <p className="pdf-note">The file is gone from docs/architecture/. The next time archdoc runs, it creates it again, empty.</p>
      ) : c.shows === 'elsewhere' ? (
        <p className="pdf-note">
          Written by the team, in docs/architecture/{c.file}. This copy of the documentation doesn’t carry the team’s chapters, so it isn’t
          in this PDF{host ? (
            <>
              {' '}— <a href={host}>read it on the repository host</a>.
            </>
          ) : (
            '.'
          )}{' '}
          A PDF made by archdoc on a machine with the repository includes it.
        </p>
      ) : (
        <>
          {c.shows === 'questions' && <p className="pdf-note">Nobody has written this chapter yet. These are the questions it asks of {project}, from the code:</p>}
          {c.state === 'may be stale' && (
            <p className="pdf-note">Written before the architecture last changed: it may describe a system that has moved on.</p>
          )}
          <div className={`markdown-body${c.shows === 'questions' ? ' questions' : ''}`} dangerouslySetInnerHTML={{ __html: read.html ?? '' }} />
        </>
      )}
    </section>
  )
}
