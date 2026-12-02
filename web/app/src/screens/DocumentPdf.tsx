import type { ReactNode } from 'react'
import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import type { CompletenessResponse, DocsResponse, Summary, Version } from '../api'
import { useEditorLink } from '../api'
import { useSource } from '../source'
import type { Chapter } from '../pdf'
import { byline, chapters, cssText, forPaper, modelsIn, onPaper, openingOf, pagesOf, pdfName, stampOf, titleOf } from '../pdf'
import type { PaperSequence as Sequence } from '../paperSequence'
import { splitSequences } from '../paperSequence'
import { safeMarkdown } from '../ui/safeMarkdown'
import { PaperSequence } from '../ui/PaperSequence'
import { Lockup } from '../shell/BrandLockup'

/** A chapter on paper: its text, with each sequence diagram drawn where its Mermaid was. */
type Part = { html: string } | { sequence: Sequence }

interface Read {
  chapter: Chapter
  parts?: Part[]
  /** The models whose words it carries, named once under its title. */
  models?: string[]
  error?: string
}

interface Whole {
  chapters: Read[]
  coverage?: Part[]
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
      const render = (md: string): Part[] =>
        splitSequences(forPaper(md)).map((p) => ('sequence' in p ? { sequence: p.sequence } : { html: safeMarkdown(p.markdown, (html) => onPaper(html, inPdf, svg)) }))
      let stamp: { commit?: string; tool?: string } = {}
      const read = await Promise.all(
        list.map(async (c): Promise<Read> => {
          if (!c.path) return { chapter: c }
          try {
            if (c.shows === 'questions') {
              const q = JSON.parse(await text(c.path)) as { markdown: string }
              return { chapter: c, parts: render(q.markdown) }
            }
            const md = await text(c.path)
            if (c.by === 'archdoc') {
              if (!stamp.commit) stamp = stampOf(md)
              return { chapter: { ...c, title: titleOf(md, c.title) }, parts: render(md), models: modelsIn(md) }
            }
            return { chapter: c, parts: render(md), models: modelsIn(md) }
          } catch (e) {
            return { chapter: c, error: e instanceof Error ? e.message : String(e) }
          }
        }),
      )
      const coverageText = generated.includes('coverage.generated.md') ? await text('/api/docs/coverage.generated.md').catch(() => '') : ''
      if (live) setWhole({ chapters: read, coverage: coverageText ? render(coverageText) : undefined, ...stamp })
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
  const pages = pagesOf(whole?.chapters.map((r) => r.chapter) ?? [])
  // The last words, at the end of the last section, on its page: what made it, and whose the team's chapters are.
  const colophon = (
    <p className="pdf-colophon">
      Made by archdoc{whole?.tool ? ` ${whole.tool}` : ''}, from commit {short ?? 'unknown'}, on {day(new Date().toISOString())}. Every element and
      relationship in the chapters written from the code is traced to the file and line that declare it. The team’s chapters are theirs:
      archdoc puts them here and never changes them.
    </p>
  )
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
            <style>{pageFrame(name, whole.chapters, pages, short, documented, !!whole.coverage)}</style>
            <section className="pdf-cover">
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
                <dt>Printed</dt>
                <dd>{day(new Date().toISOString())}</dd>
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

              {/* archdoc signs the cover at its foot: the project is what the page is about (docs/brand.md). */}
              <div className="pdf-signature">
                <Lockup large />
                <p>Made with archdoc: every box and arrow read from the code.</p>
              </div>
            </section>

            {whole.chapters.map((r, i) => (
              <ChapterPage
                key={r.chapter.file}
                read={r}
                project={name}
                continues={pages.get(r.chapter.file)?.continues ?? false}
                host={link(`docs/architecture/${r.chapter.file}`)}
                end={!whole.coverage && i === whole.chapters.length - 1 ? colophon : undefined}
              />
            ))}

            {whole.coverage && (
              <section className="pdf-chapter" id="pdf-coverage">
                <h1 className="pdf-chapter-title">What archdoc could not see</h1>
                <div className="pdf-opening">
                  <span>From the code · rewritten each time archdoc runs</span>
                  <span className="pdf-opening-file">docs/architecture/coverage.generated.md</span>
                </div>
                <Parts parts={whole.coverage} />
                {colophon}
              </section>
            )}

          </>
        )}
      </div>
    </div>,
    document.body,
  )
}

/**
 * The page's frame, for print (Chrome reads it): each chapter on pages of its own name, its number and
 * title at the top right and the project at the top left; at the foot, the commit and the day on the
 * left, and archdoc with the page's number on the right. Every edge says something, even the cover's,
 * where it is empty: an edge left alone is filled by the browser with its date, the tab's title and the
 * address. A browser without page margins prints none of it; the cover still says it all.
 */
function pageFrame(project: string, list: Read[], pages: Map<string, { name: string; head: string }>, short?: string, documented?: string, coverage?: boolean): string {
  const q = (s: string) => `"${cssText(s)}"`
  const sans = "font: 7.5pt 'Public Sans', Helvetica, Arial, sans-serif;"
  const top = `vertical-align: bottom; padding-bottom: 3mm; border-bottom: 0.5pt solid #d8dedc;`
  const foot = `vertical-align: top; padding-top: 3mm; border-top: 0.5pt solid #d8dedc;`
  const where = [short && `From commit ${short}`, documented && `documented ${day(documented)}`].filter(Boolean).join(' · ')
  const named = new Map<string, string>()
  for (const r of list) {
    const p = pages.get(r.chapter.file)
    if (p && !named.has(p.name)) named.set(p.name, p.head)
  }
  if (coverage) named.set('pdf-cov', 'What archdoc could not see')
  named.set('pdf-cover', 'Contents')
  const rules: string[] = [
    `@page { margin: 20mm 16mm 18mm;
      @top-left { content: ${q(project)}; ${sans} font-weight: 600; color: #15201e; ${top} }
      @top-center { content: ""; ${top} }
      @top-right { content: ""; ${sans} color: #46514f; ${top} }
      @bottom-left { content: ${q(where)}; ${sans} color: #46514f; ${foot} }
      @bottom-center { content: ""; ${foot} }
      @bottom-right { content: "archdoc · " counter(page) " of " counter(pages); font: 500 7.5pt 'JetBrains Mono', Menlo, monospace; color: #46514f; ${foot} } }`,
    // The cover: nothing at its edges, but said, so the browser adds nothing either. Named as its page
    // is, since a page's name outranks :first.
    `@page pdf-cover:first { @top-left { content: ""; border: 0 } @top-center { content: ""; border: 0 } @top-right { content: ""; border: 0 }
      @bottom-left { content: ""; border: 0 } @bottom-center { content: ""; border: 0 } @bottom-right { content: ""; border: 0 } }`,
    `.pdf-cover { page: pdf-cover } #pdf-coverage { page: pdf-cov }`,
  ]
  for (const [name, head] of named) rules.push(`@page ${name} { @top-right { content: ${q(head)} } }`)
  for (const r of list) {
    const p = pages.get(r.chapter.file)
    if (p) rules.push(`#pdf-${r.chapter.number} { page: ${p.name} }`)
  }
  return rules.join('\n')
}

function Parts({ parts, questions }: { parts: Part[]; questions?: boolean }) {
  return (
    <>
      {parts.map((p, i) =>
        'sequence' in p ? (
          <PaperSequence key={i} sequence={p.sequence} label="Sequence diagram" />
        ) : (
          <div key={i} className={`markdown-body${questions ? ' questions' : ''}`} dangerouslySetInnerHTML={{ __html: p.html }} />
        ),
      )}
    </>
  )
}

function ChapterPage({ read, project, host, continues, end }: { read: Read; project: string; host?: string; continues: boolean; end?: ReactNode }) {
  const c = read.chapter
  const file = `docs/architecture/${c.file}`
  return (
    <section className={`pdf-chapter${continues ? ' continues' : ''}`} id={`pdf-${c.number}`}>
      <h1 className="pdf-chapter-title">
        <span className="pdf-chapter-num">{c.number}</span> {c.title}
      </h1>
      <div className="pdf-opening">
        <span>{openingOf(c, project)}</span>
        {read.models && read.models.length > 0 && <span>Words in italics are written by AI · {read.models.join(', ')}</span>}
        <span className="pdf-opening-file">{file}</span>
      </div>
      {read.error ? (
        <p className="pdf-note">This chapter could not be read: {read.error}</p>
      ) : c.shows === 'gone' ? (
        <p className="pdf-note">The file is gone from docs/architecture/. The next time archdoc runs, it creates it again, empty.</p>
      ) : c.shows === 'elsewhere' ? (
        <p className="pdf-note">
          Written by the team, in {file}. This copy of the documentation doesn’t carry the team’s chapters, so it isn’t in this PDF
          {host ? (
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
          {c.state === 'may be stale' && (
            <p className="pdf-note">Written before the architecture last changed: it may describe a system that has moved on.</p>
          )}
          <Parts parts={read.parts ?? []} questions={c.shows === 'questions'} />
        </>
      )}
      {end}
    </section>
  )
}
