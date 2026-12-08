// A sequence diagram, read back from the Mermaid a chapter carries, so the PDF can draw it rather than
// print its source. The Runtime View writes each flow this way (internal/render/arc42.go,
// FlowMermaid): participants, calls, one level of `opt` for a step taken only under a condition, and a
// note where the code stops early — ✕ when it fails, ↩ when it returns. A team's chapter may write its
// own; one that says anything else is left as the code it is.
//
// Pure: the drawing is ui/PaperSequence.tsx.

/** What a lane is: code, a table, a queued job, a route, or a call whose target only a run decides. */
export type LaneKind = 'code' | 'table' | 'job' | 'route' | 'unresolved'

export interface Lane {
  key: string
  name: string
  kind: LaneKind
}

export type Row =
  | { type: 'step'; n: number; from: string; to: string; call: string; reply: boolean }
  | { type: 'stop'; at: string; fails: boolean; what: string }

/** The rows in order; those taken only under a condition share a box. */
export type Block = { type: 'rows'; rows: Row[] } | { type: 'opt'; when: string; rows: Row[] }

export interface PaperSequence {
  lanes: Lane[]
  blocks: Block[]
  steps: number
}

const kinds: [RegExp, LaneKind][] = [
  [/ \(table\)$/, 'table'],
  [/ \(queued job\)$/, 'job'],
  [/ \(route\)$/, 'route'],
]

function lane(key: string, label: string): Lane {
  if (label === 'address computed at run time') return { key, name: 'an address computed at run time', kind: 'unresolved' }
  for (const [suffix, kind] of kinds) if (suffix.test(label)) return { key, name: label.replace(suffix, ''), kind }
  return { key, name: label, kind: 'code' }
}

/**
 * The diagram, or nothing when the text says something this drawing does not: then the chapter keeps
 * it as code, rather than the PDF drawing something it was not.
 */
export function readSequence(source: string): PaperSequence | undefined {
  const lines = source
    .split('\n')
    .map((l) => l.trim())
    .filter((l) => l && !l.startsWith('%%'))
  if (lines[0] !== 'sequenceDiagram') return undefined
  const lanes: Lane[] = []
  const known = new Set<string>()
  const ensure = (key: string) => {
    if (!known.has(key)) {
      known.add(key)
      lanes.push(lane(key, key))
    }
  }
  const blocks: Block[] = []
  let open: Block | undefined
  const rows = () => {
    if (!open) {
      open = { type: 'rows', rows: [] }
      blocks.push(open)
    }
    return open.rows
  }
  let n = 0
  for (const line of lines.slice(1)) {
    let m: RegExpMatchArray | null
    if ((m = line.match(/^(?:participant|actor)\s+([^\s]+)(?:\s+as\s+(.+))?$/))) {
      if (known.has(m[1])) continue
      known.add(m[1])
      lanes.push(lane(m[1], (m[2] ?? m[1]).trim()))
    } else if ((m = line.match(/^opt\s*(.*)$/))) {
      if (open?.type === 'opt') return undefined // one level, as the engine writes it
      open = { type: 'opt', when: m[1].trim(), rows: [] }
      blocks.push(open)
    } else if (line === 'end') {
      if (open?.type !== 'opt') return undefined
      open = undefined
    } else if ((m = line.match(/^Note\s+over\s+([^\s,:]+)(?:\s*,\s*[^\s:]+)?\s*:\s*(.*)$/i))) {
      ensure(m[1])
      const text = m[2].trim()
      const fails = text.startsWith('✕') || text.startsWith('×')
      rows().push({ type: 'stop', at: m[1], fails, what: text.replace(/^[✕×↩]\s*/, '') })
    } else if ((m = line.match(/^([^\s\-]+)\s*(-->>|->>|-->|->)\s*([^\s:]+)\s*:\s*(.*)$/))) {
      ensure(m[1])
      ensure(m[3])
      rows().push({ type: 'step', n: ++n, from: m[1], to: m[3], call: m[4].trim(), reply: m[2].startsWith('--') })
    } else {
      return undefined
    }
  }
  if (open?.type === 'opt' || n === 0) return undefined
  return { lanes, blocks, steps: n }
}

/** A chapter's Markdown, in pieces: the text, and each sequence diagram the PDF can draw. */
export type Piece = { markdown: string } | { sequence: PaperSequence; source: string }

/**
 * The Markdown cut around each fenced Mermaid sequence at the left margin. One the drawing cannot read
 * stays in the text, as code.
 */
export function splitSequences(markdown: string): Piece[] {
  const pieces: Piece[] = []
  const fence = /^```mermaid[ \t]*\n([\s\S]*?)^```[ \t]*$/gm
  let at = 0
  for (const m of markdown.matchAll(fence)) {
    const sequence = readSequence(m[1])
    if (!sequence) continue
    const before = markdown.slice(at, m.index)
    if (before.trim()) pieces.push({ markdown: before })
    pieces.push({ sequence, source: m[1] })
    at = m.index! + m[0].length
  }
  const rest = markdown.slice(at)
  if (rest.trim() || pieces.length === 0) pieces.push({ markdown: rest })
  return pieces
}
