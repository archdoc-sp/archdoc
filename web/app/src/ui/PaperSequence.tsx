import type { Lane, PaperSequence as Sequence, Row } from '../paperSequence'

/**
 * A sequence diagram on paper (the PDF's Runtime View), in the app's sequence drawing: a head per
 * participant, dashed lifelines, ink arrows, a dashed one into the background, ✕ in a ring where it
 * fails. A page is narrow and a flow can have thirty participants, so the names stand at an angle over
 * narrow lanes and each step's words sit in a column beside its arrow, one row a step. Rows are a
 * table's: a long flow breaks between steps, and the names come again at the top of the next page.
 */

/** The lanes' width on the page, at most; a narrower flow keeps its lanes at their widest. */
const LANES = 360
const PAD = 12
const Y = 11 // where a row's arrow runs, from its top
const GLYPHS = 16 // the lanes' feet under the names

const spacing = (n: number) => (n <= 1 ? 34 : Math.max(12, Math.min(34, LANES / (n - 1))))
const shortName = (s: string) => (s.length > 30 ? s.slice(0, 29) + '…' : s)

export function PaperSequence({ sequence, label }: { sequence: Sequence; label: string }) {
  const { lanes } = sequence
  const gap = spacing(lanes.length)
  const font = lanes.length > 16 ? 9 : 10.5
  const at = new Map(lanes.map((l, i) => [l.key, PAD + i * gap]))
  const x = (key: string) => at.get(key) ?? PAD
  const width = PAD * 2 + (lanes.length - 1) * gap
  const byKey = new Map(lanes.map((l) => [l.key, l]))
  // The heads' band: tall enough for the longest name, at 60°.
  const longest = Math.max(...lanes.map((l) => shortName(l.name).length))
  const band = Math.ceil(longest * font * 0.6 * Math.sin(Math.PI / 3)) + GLYPHS + 10
  const kinds = new Set(lanes.map((l) => l.kind))
  const stops = sequence.blocks.flatMap((b) => b.rows).filter((r) => r.type === 'stop')

  const lifelines = (
    <>
      {lanes.map((l) => (
        <line key={l.key} x1={x(l.key)} x2={x(l.key)} y1={0} y2="100%" className="pseq-life" />
      ))}
    </>
  )

  // `when`: a condition whose box holds only this stop, said on the same row.
  const row = (r: Row, i: number, when?: string) => {
    if (r.type === 'stop') {
      const cx = x(r.at)
      return (
        <tr key={i} className={`pseq-row pseq-stop ${r.fails ? 'fails' : 'returns'}`}>
          <td className="pseq-lanes">
            <svg width={width} height="100%" aria-hidden="true">
              {lifelines}
              <circle cx={cx} cy={Y} r={5.5} className="pseq-ring" />
              <text x={cx} y={Y + 3} textAnchor="middle" className="pseq-ring-text">
                {r.fails ? '✕' : '↩'}
              </text>
            </svg>
          </td>
          <td className="pseq-says">
            {when !== undefined && (
              <>
                <span className="pseq-when-word">When</span> <code>{when}</code>{' '}
              </>
            )}
            <span className="pseq-stop-word">{r.fails ? 'it fails' : 'it ends early'}</span> <code>{r.what}</code>
          </td>
        </tr>
      )
    }
    const x1 = x(r.from)
    const x2 = x(r.to)
    const to = byKey.get(r.to)
    const later = to?.kind === 'job' || r.reply
    const dir = x2 >= x1 ? 1 : -1
    return (
      <tr key={i} className="pseq-row">
        <td className="pseq-lanes">
          <svg width={width} height="100%" aria-hidden="true">
            {lifelines}
            <g className={`pseq-call ${later ? 'later' : ''} ${to?.kind === 'unresolved' ? 'unresolved' : ''}`}>
              {x1 === x2 ? (
                <path d={`M${x1} ${Y - 4} h9 v8 h-6`} className="pseq-line" fill="none" />
              ) : (
                <>
                  <line x1={x1} x2={x2 - dir * 5} y1={Y} y2={Y} className="pseq-line" />
                  <path d={`M${x2} ${Y} L${x2 - dir * 6} ${Y - 3.5} L${x2 - dir * 6} ${Y + 3.5}z`} className="pseq-head" />
                </>
              )}
              <circle cx={x1} cy={Y} r={1.8} className="pseq-from" />
            </g>
          </svg>
        </td>
        <td className="pseq-says">
          <span className="pseq-n">{r.n}</span> <code>{r.call}</code>
          <span className="pseq-to">
            {' '}
            → {to ? to.name : r.to}
            {to && to.kind !== 'code' && to.kind !== 'unresolved' ? ` · ${to.kind === 'job' ? 'queued job' : to.kind}` : ''}
          </span>
        </td>
      </tr>
    )
  }

  return (
    <figure className="pseq" aria-label={label}>
      <table className="pseq-table">
        <colgroup>
          <col style={{ width: width }} />
          <col />
        </colgroup>
        <thead>
          <tr>
            <th className="pseq-lanes pseq-heads">
              {/* The names as text, turned: an SVG's text is cut short where a table's head repeats on paper. */}
              <div className="pseq-band" style={{ height: band, width }} aria-hidden="true">
                {lanes.map((l) => (
                  <span key={l.key} className={`pseq-name ${l.kind}`} style={{ left: x(l.key) + 2, fontSize: font }}>
                    {shortName(l.name)}
                  </span>
                ))}
                <svg width={width} height={GLYPHS} className="pseq-glyphs">
                  {lanes.map((l) => (
                    <Glyph key={l.key} lane={l} x={x(l.key)} gap={gap} />
                  ))}
                </svg>
              </div>
            </th>
            <th className="pseq-says pseq-says-head" />
          </tr>
        </thead>
        {sequence.blocks.map((b, bi) =>
          b.type === 'opt' && b.rows.length === 1 && b.rows[0].type === 'stop' ? (
            <tbody key={bi} className="pseq-opt">
              {row(b.rows[0], 0, b.when)}
            </tbody>
          ) : b.type === 'opt' ? (
            <tbody key={bi} className="pseq-opt">
              <tr className="pseq-row pseq-when">
                <td className="pseq-lanes">
                  <svg width={width} height="100%" aria-hidden="true">
                    {lifelines}
                  </svg>
                </td>
                <td className="pseq-says">
                  <span className="pseq-when-word">Only when</span> <code>{b.when}</code>
                </td>
              </tr>
              {b.rows.map((r, i) => row(r, i))}
            </tbody>
          ) : (
            <tbody key={bi}>{b.rows.map((r, i) => row(r, i))}</tbody>
          ),
        )}
      </table>
      <figcaption className="pseq-key">
        <span>
          {sequence.steps} {sequence.steps === 1 ? 'step' : 'steps'}, in the order the code makes them
        </span>
        <span>
          <svg width="14" height="8" aria-hidden="true">
            <line x1="0" x2="14" y1="4" y2="4" className="pseq-line" />
          </svg>{' '}
          while the caller waits
        </span>
        {(kinds.has('job') || sequence.blocks.some((b) => b.rows.some((r) => r.type === 'step' && r.reply))) && (
          <span>
            <svg width="14" height="8" aria-hidden="true">
              <line x1="0" x2="14" y1="4" y2="4" className="pseq-line later" />
            </svg>{' '}
            later, in the background
          </span>
        )}
        {kinds.has('table') && (
          <span>
            <svg width="12" height="9" aria-hidden="true">
              <rect x="0.6" y="0.6" width="10.8" height="7.8" rx="3.9" className="pseq-glyph table" />
            </svg>{' '}
            a table
          </span>
        )}
        {kinds.has('job') && (
          <span>
            <svg width="12" height="9" aria-hidden="true">
              <rect x="0.6" y="0.6" width="10.8" height="7.8" rx="1" className="pseq-glyph job" />
            </svg>{' '}
            a queued job
          </span>
        )}
        {stops.length > 0 && <span>✕ fails · ↩ ends early</span>}
      </figcaption>
    </figure>
  )
}

/** A lane's foot under its name: what it is — code, a table (rounded), a queued job (dashed). */
function Glyph({ lane, x, gap }: { lane: Lane; x: number; gap: number }) {
  const w = Math.min(11, gap - 3)
  return (
    <g>
      <rect x={x - w / 2} y={2} width={w} height={8} rx={lane.kind === 'table' ? 4 : 1} className={`pseq-glyph ${lane.kind}`} />
      <line x1={x} x2={x} y1={10} y2={GLYPHS} className="pseq-life" />
    </g>
  )
}
