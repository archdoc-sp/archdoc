// The whole documentation as one document, to save as a PDF (decisions, 24 Nov 2026): the twelve
// arc42 chapters in order — the ones archdoc writes, and the team's own — then what archdoc could
// not see, behind a cover that says which commit it is from and when. A PDF is a snapshot
// (product-definition §8): it says so, and names the commit, so nobody reads it as current.
//
// What each chapter shows depends on the place. On this machine the team's chapters are read when
// the PDF is made — the one read of them, through /api/yours. A published site and the platform
// don't carry them, so there the PDF says where each one is instead. A chapter nobody has started
// shows the questions it asks of this system, as the Documents screen does.
//
// Pure: the screen (screens/DocumentPdf.tsx) fetches and renders; this decides what and how.

/** A chapter's state, as the Documents screen names it. */
export type ChapterState = 'generated' | 'not started' | 'written' | 'may be stale' | 'missing' | 'unknown'

/** What the PDF shows for a chapter. */
export type Shows =
  | 'document' // archdoc's chapter, as committed
  | 'theirs' // the team's chapter, read for the PDF
  | 'questions' // not started: the questions it asks of this system
  | 'elsewhere' // the team's, not carried here: where it is
  | 'gone' // the file is not there

export interface Chapter {
  number: number
  title: string
  file: string
  by: 'archdoc' | 'team'
  state: ChapterState
  shows: Shows
  /** The API path the text comes from; none for what is said without reading. */
  path?: string
}

export interface Section {
  number: number
  title: string
  file: string
  state: string
}

/** AI's draft of a chapter a person owns, beside it: "11-risks-and-technical-debt.draft.generated.md". Not a chapter. */
export const isDraft = (f: string) => /\.draft\.generated\.md$/.test(f)

/** The draft beside a chapter a person owns: "11-risks-and-technical-debt.md" → its draft's file. */
export const draftOf = (chapter: string) => chapter.replace(/\.md$/, '.draft.generated.md')

/** arc42's chapters, by number, titled as its template titles them — as the engine's Sections() does (a test holds them together). */
export const arc42Titles: Record<number, string> = {
  1: 'Introduction and Goals',
  2: 'Architecture Constraints',
  3: 'Context and Scope',
  4: 'Solution Strategy',
  5: 'Building Block View',
  6: 'Runtime View',
  7: 'Deployment View',
  8: 'Cross-cutting Concepts',
  9: 'Architecture Decisions',
  10: 'Quality Requirements',
  11: 'Risks and Technical Debts',
  12: 'Glossary',
}

/** "05-building-block-view.generated.md" → [5, "Building Block View"]: arc42's title for its chapters, else the file's words. */
export function fromFile(f: string): [number | undefined, string] {
  const m = f.match(/^(\d+)-(.+?)\.generated\.md$/)
  if (!m) return [undefined, f]
  const n = Number(m[1])
  if (arc42Titles[n]) return [n, arc42Titles[n]]
  const words = m[2].replace(/-/g, ' ')
  return [n, words.charAt(0).toUpperCase() + words.slice(1)]
}

/**
 * The chapters in arc42's order, and what the PDF shows for each. `generated` is what archdoc wrote
 * (/api/docs), `sections` the team's chapters as the file system reports them (/api/completeness).
 * `reads` is whether this place can read the team's chapters: only on this machine.
 */
export function chapters(generated: string[], sections: Section[], reads: boolean): Chapter[] {
  const ours: Chapter[] = generated
    .filter((f) => /^\d+-.+\.generated\.md$/.test(f) && !isDraft(f))
    .map((f) => {
      const [number, title] = fromFile(f)
      return { number: number!, title, file: f, by: 'archdoc', state: 'generated', shows: 'document', path: `/api/docs/${encodeURIComponent(f)}` }
    })
  const theirs: Chapter[] = sections.map((s) => {
    const state = (['not started', 'written', 'may be stale', 'missing', 'unknown'].includes(s.state) ? s.state : 'unknown') as ChapterState
    const base = { number: s.number, title: s.title, file: s.file, by: 'team' as const, state }
    if (state === 'missing') return { ...base, shows: 'gone' }
    if (state === 'not started') return { ...base, shows: 'questions', path: `/api/questions?section=${s.number}` }
    return reads ? { ...base, shows: 'theirs', path: `/api/yours/${encodeURIComponent(s.file)}` } : { ...base, shows: 'elsewhere' }
  })
  return [...ours, ...theirs].sort((a, b) => a.number - b.number)
}

/** The stamp archdoc writes at the top of each chapter: the build that wrote it and the commit it read. */
export function stampOf(markdown: string): { commit?: string; tool?: string } {
  const head = markdown.match(/<!--([\s\S]*?)-->/)?.[1] ?? ''
  const commit = head.match(/^\s*commit:\s*(\S+)/m)?.[1]
  const tool = head.match(/^\s*tool:\s*(.+?)\s*$/m)?.[1]
  return { ...(commit ? { commit } : {}), ...(tool ? { tool } : {}) }
}

/** A chapter's own first heading, "# 5. Building Block View" → "Building Block View", or the fallback. */
export function titleOf(markdown: string, fallback: string): string {
  const h = markdown.match(/^#\s+(?:\d+\.\s*)?(.+?)\s*$/m)?.[1]
  return h || fallback
}

const modelTag = /\s*<sup>`model: ([^`]+)`<\/sup>/g

/**
 * The Markdown as the PDF prints it: without its own title at the top (the page carries it), without
 * archdoc's stamp (the cover does), and without a folded block's Mermaid source — a folded block on
 * screen, a page of code on paper. The model's name after each thing AI wrote stays for onPaper, which
 * marks the words it follows as AI's and says the name once, under the chapter's title (modelsIn).
 */
export function forPaper(markdown: string): string {
  return markdown
    .replace(/^\s*#\s[^\n]*\n?/, '')
    .replace(/<!--[\s\S]*?-->\n?/g, '')
    .replace(/<details>[\s\S]*?<\/details>\n?/g, '')
    .replace(/\n{3,}/g, '\n\n')
}

/** The models whose words a chapter carries, each once, in the order they first appear. */
export function modelsIn(markdown: string): string[] {
  return [...new Set([...markdown.matchAll(modelTag)].map((m) => m[1].trim()))]
}

const relative = (ref: string) => !/^([a-z][a-z0-9+.-]*:|#|\/)/i.test(ref)
const escapeAttr = (s: string) => s.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;')

/**
 * Links and pictures in a chapter's HTML, for paper — before it is sanitised, never after. A link to
 * another chapter goes to it in the PDF; one to anything else beside the documents (a code file, a
 * page the PDF doesn't carry) is kept as its words. A diagram beside the documents is drawn from
 * `svg(name)`; any other picture that isn't on the web is named, not left as a broken image.
 */
export function onPaper(html: string, inPdf: Set<string>, svg: (name: string) => string): string {
  return breakable(marked(html))
    .replace(/<a href="([^"]*)"[^>]*>([\s\S]*?)<\/a>/g, (all, ref: string, words: string) => {
      if (!relative(ref)) return all
      const file = decodeURI(ref.split('#')[0])
      const n = file.match(/^(\d+)-/)?.[1]
      return n && inPdf.has(file) ? `<a href="#pdf-${Number(n)}">${words}</a>` : words
    })
    .replace(/<img src="([^"]*)"(?: alt="([^"]*)")?[^>]*>/g, (all, ref: string, alt = '') => {
      if (!relative(ref)) return all
      if (/^[A-Za-z0-9_.-]+\.svg$/.test(ref)) return `<img src="${escapeAttr(svg(ref))}" alt="${alt}">`
      return `<span class="pdf-unshown">[picture${alt ? `: ${alt}` : ''} — ${escapeAttr(ref)}, not in this PDF]</span>`
    })
}

/**
 * A path in code may break only after a slash: "api/src/payments/payments.service.ts:2" goes over
 * two lines at a folder, never inside a name. The rest of the text breaks only between words. A
 * citation — a file and its line, or a fact by its ID — is marked one, to take the citation's colour.
 */
export function breakable(html: string): string {
  return html.replace(/<code>([^<]*)<\/code>/g, (_, text: string) => {
    const cls = isCitation(text) ? ' class="cite"' : ''
    return `<code${cls}>${text.replace(/\/(?=[^/\s])/g, '/<wbr>')}</code>`
  })
}

/** A file at its line ("compose.yaml:36", "api/src/app.ts:4-9"), or a fact by its ID ("svc:api", "table:orders"). */
export function isCitation(text: string): boolean {
  const t = text.trim()
  return /^[\w@.\-/[\]()+]+\.[A-Za-z0-9]+:\d+(?:-\d+)?$/.test(t) || /^(?:svc|ext|actor|cmp|table|tbl|ui|route|code|feature|job):\S/.test(t)
}

/**
 * The truth marks, on paper as in the app: the words AI wrote — in italics, followed by the model's
 * name — are marked AI's, and the name goes (it is said once, under the chapter's title).
 */
export function marked(html: string): string {
  return html
    .replace(/<em>([\s\S]*?)<\/em>\s*<sup><code>model: [^<]*<\/code><\/sup>/g, '<em class="ai">$1</em>')
    .replace(/\s*<sup><code>model: [^<]*<\/code><\/sup>/g, '')
}

/**
 * What the documentation proves, as the cover says it: how much is traced to a file and a line, how
 * much of what is said AI wrote — on how many boxes and arrows — and what could not be resolved: calls
 * whose target only a run decides, and what the checks found missing. Nothing when the place has no
 * coverage report.
 */
export interface Proof {
  traced: number
  of: number
  aiBoxes: number
  aiArrows: number
  unresolvedCalls: number
  gaps: number
}

export function proofOf(
  coverage: { traced?: number; of?: number; unresolved?: unknown[]; gaps?: { gaps: unknown[] }[] } | undefined,
  ai: { boxes: number; arrows: number } | undefined,
): Proof | undefined {
  if (!coverage || coverage.traced === undefined || !coverage.of) return undefined
  return {
    traced: coverage.traced,
    of: coverage.of,
    aiBoxes: ai?.boxes ?? 0,
    aiArrows: ai?.arrows ?? 0,
    unresolvedCalls: coverage.unresolved?.length ?? 0,
    gaps: (coverage.gaps ?? []).reduce((k, g) => k + g.gaps.length, 0),
  }
}

/** The template the documentation follows, credited as its authors ask: what it is, its version, and theirs. */
export const arc42Version = '9.1.3'
export const arc42Credit = `Structured after arc42, the template for documentation of software and system architecture, version ${arc42Version} — created, maintained and © by Dr. Peter Hruschka, Dr. Gernot Starke and contributors. arc42.org`

/** The PDF's file name, as a browser takes it from the page's title: the project, and the commit. */
export function pdfName(project: string, commit?: string): string {
  return `${project} — architecture documentation (arc42)${commit ? ` ${commit.slice(0, 7)}` : ''}`
}

/** What the contents say of a chapter, in words a reader outside the team follows. */
export function byline(c: Chapter): string {
  switch (c.shows) {
    case 'document':
      return 'Written by archdoc from the code'
    case 'theirs':
      return c.state === 'may be stale' ? 'Written by the team · may be out of date' : 'Written by the team'
    case 'questions':
      return 'Not written yet · its questions'
    case 'elsewhere':
      return 'Written by the team · not in this PDF'
    case 'gone':
      return 'Missing'
  }
}

/** What a chapter's page says under its title: who wrote it, and how it stays current. */
export function openingOf(c: Chapter, project: string): string {
  switch (c.shows) {
    case 'document':
      return 'From the code · rewritten each time archdoc runs'
    case 'theirs':
      return c.state === 'may be stale' ? 'Written by the team · may be out of date' : 'Written by the team'
    case 'questions':
      return `Not written yet · the questions it asks of ${project}, from the code`
    case 'elsewhere':
      return 'Written by the team · not in this copy'
    case 'gone':
      return 'Missing'
  }
}

/**
 * The page a chapter prints on, and what the top of each of its pages says. A chapter starts a page of
 * its own and names itself at the top of every page it fills; chapters nobody has written yet are only
 * their questions, so those next to each other share pages: "8–11 · Not written yet".
 */
export interface PaperPage {
  /** A CSS page name, one per run of pages. */
  name: string
  /** The running head: where the reader is. */
  head: string
  /** Whether it follows the one before on the same page. */
  continues: boolean
}

export function pagesOf(list: Chapter[]): Map<string, PaperPage> {
  const out = new Map<string, PaperPage>()
  for (let i = 0; i < list.length; i++) {
    const c = list[i]
    if (c.shows !== 'questions') {
      out.set(c.file, { name: `pdf-ch-${c.number}`, head: `${c.number} · ${c.title}`, continues: false })
      continue
    }
    let j = i
    while (j + 1 < list.length && list[j + 1].shows === 'questions') j++
    const run = list.slice(i, j + 1)
    const head = run.length === 1 ? `${c.number} · ${c.title}` : `${c.number}–${run[run.length - 1].number} · Not written yet`
    run.forEach((r, k) => out.set(r.file, { name: `pdf-q-${c.number}`, head, continues: k > 0 }))
    i = j
  }
  return out
}

/** A running line in CSS `content`: quotes and backslashes taken out, so a name cannot end the string. */
export const cssText = (s: string) => s.replace(/["\\\n\r]/g, '')
