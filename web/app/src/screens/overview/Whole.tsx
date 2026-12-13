import { useEffect, useState } from 'react'
import type { Interpretation, ModelResponse, OverviewResponse } from '../../api'
import { useApi } from '../../api'
import { Notice } from '../explained/Explained'
import { useCapabilities, useSource } from '../../source'
import type { Route } from '../../route'
import { Failure, Loading } from '../../ui/marks'
import { pngOf, save } from '../../ui/download'
import { Lens, DownGlyph } from '../../ui/Lens'

type Go = (r: Partial<Route>, o?: { keep?: boolean; replace?: boolean }) => void
type Drawing = OverviewResponse['drawing']
type Box = Drawing['boxes'][number]

// The app's kind icons (ui/kinds.ts), on a 16-unit grid, and the zones' own.
const glyphs: Record<string, string> = {
  person: 'M8 7a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5z M3 14c0-3 2.2-5 5-5s5 2 5 5',
  container: 'M2 3h12v10H2z M2 6h12',
  proxy: 'M2 3h12v10H2z M2 6h12 M5 9.5h6 M9 8l2 1.5-2 1.5',
  store: 'M3 4c0-1.1 2.2-2 5-2s5 .9 5 2v8c0 1.1-2.2 2-5 2s-5-.9-5-2z M3 4c0 1.1 2.2 2 5 2s5-.9 5-2',
  external: 'M8 2a6 6 0 1 0 0 12A6 6 0 0 0 8 2z M2 8h12 M8 2c2 2 2 10 0 12 M8 2c-2 2-2 10 0 12',
  lock: 'M4 7.5h8v6H4z M5.5 7.5V5.5a2.5 2.5 0 0 1 5 0v2',
  machine: 'M3 3.5h10v7H3z M1.5 12.5h13',
  browser: 'M2 3h12v10H2z M2 6h12 M4 4.5h1 M6 4.5h1',
  phone: 'M5 1.5h6v13H5z M7.5 12.5h1',
}

// What fits a line of a box, by the size of its letters: the engine's own measure, so the app and
// the file cut a name at the same place.
const clip = (s: string, n: number) => (s.length > n ? s.slice(0, Math.max(n - 1, 1)) + '…' : s)

/**
 * The overview (the decisions of 26 Nov): the whole system in one picture — where each part runs, what
 * it talks to, over which protocol and port. Not C4, so not in Architecture: like Data, a diagram of its
 * own kind, with its title and key above it and no Classic look. The engine lays it out and routes its
 * arrows; the app draws exactly that, as the file Download saves. Selecting a box lights it and its
 * arrows and says what it reaches and what reaches it; Find a part dims what does not match. Both live
 * in the address, so a link opens on the same box.
 */
export function Whole(props: {
  version: number | null
  /** The app's address, which keeps the selection and the find; without one — a system's map — they are the screen's own. */
  route?: Route
  go?: Go
  /** Where the drawing is served, and its file: a repository's overview unless a system's is given. */
  api?: string
  svg?: string
}) {
  const q = props.version ? `?version=${props.version}` : ''
  const r = useApi<OverviewResponse>(props.api ?? `/api/overview${q}`)
  // What to notice, beneath it as beneath Architecture: a repository's overview only, not a system's map.
  const ownPage = !props.api && !!props.route
  const it = useApi<Interpretation>(ownPage ? `/api/interpretation${q}` : null).data
  const model = useApi<ModelResponse>(ownPage && it ? `/api/model${q}` : null)
  const [zoom, setZoom] = useState<'fit' | number>('fit')
  const [copied, setCopied] = useState(false)
  const [ownSelected, setOwnSelected] = useState<string | null>(null)
  const [ownFind, setOwnFind] = useState('')
  const { route: at, go } = props
  const selected = at ? (at.focus ?? null) : ownSelected
  const query = at ? (at.q ?? '') : ownFind
  const find = query.trim().toLowerCase()
  const select = (id: string | null) => (at && go ? go({ ...at, focus: id ?? undefined }, { replace: true }) : setOwnSelected(id))
  const setQuery = (v: string) => (at && go ? go({ ...at, q: v || undefined }, { replace: true }) : setOwnFind(v))
  useEffect(() => {
    const esc = (e: KeyboardEvent) => e.key === 'Escape' && selected && select(null)
    document.addEventListener('keydown', esc)
    return () => document.removeEventListener('keydown', esc)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selected])
  if (r.error) return <Failure error={r.error} />
  if (!r.data) return <Loading />
  const { marks } = r.data
  // A version stored before the engine wrote empty lists as [] has null for them: a part that talks to nothing.
  const raw = r.data.drawing
  const d = { ...raw, zones: raw.zones ?? [], boxes: raw.boxes ?? [], arrows: raw.arrows ?? [] }
  const byId = new Map(d.boxes.map((b) => [b.id, b]))
  const chosen = selected ? byId.get(selected) : undefined
  // What is lit: the selection, what it reaches and what reaches it; and what matches the search.
  const near = new Set<string>()
  if (chosen) {
    near.add(chosen.id)
    for (const a of d.arrows) {
      if (a.from === chosen.id) near.add(a.to)
      if (a.to === chosen.id) near.add(a.from)
    }
  }
  const matches = (b: Box) => !find || [b.name, b.tech, b.host, b.tag].some((t) => t?.toLowerCase().includes(find))
  const lit = (id: string) => (!chosen || near.has(id)) && (!find || matches(byId.get(id)!))
  const arrowLit = (a: Drawing['arrows'][number]) => (!chosen || a.from === chosen.id || a.to === chosen.id) && (!find || (lit(a.from) && lit(a.to)))
  const found = find ? d.boxes.filter(matches).length : 0
  const count = (style: string) => d.boxes.filter((b) => b.style === style).length
  const n = (k: number, one: string, many: string) => `${k} ${k === 1 ? one : many}`
  const runs = count('container') + count('store') + count('proxy')
  const places: Record<string, string> = { compose: 'its Compose project', browser: 'the browser', phone: 'a phone', machine: 'this machine' }
  const where = d.zones.filter((z) => !z.parent).map((z) => places[z.kind] ?? z.label)
  const shows =
    `${n(runs, 'part', 'parts')} by where ${runs === 1 ? 'it runs' : 'they run'}` +
    (where.length ? ` — ${where.join(' and ')}${d.zones.some((z) => z.kind === 'closed') ? ', with a network that has no way out' : ''}` : '') +
    (count('external') ? ` — and ${n(count('external'), 'outside service', 'outside services')} they reach` : '') +
    '. Each arrow says its protocol and port; what it does is the C4 diagrams’.'
  // As Nav F draws it: the canvas the drawing's own size, made smaller only to fit the gutter.
  const width = `${d.width * (zoom === 'fit' ? 1 : zoom)}px`

  return (
    <div className="whole">
      {/* A diagram view, as Nav F draws Overview: the toolbar with its tools at the right; then, over the
          dotted canvas inside a 16px gutter, the heading card — title and key — its sentence and the
          drawing; a box selected opens its panel at the right, as on every canvas. */}
      <div className="explorer-toolbar whole-bar">
        <div className="toolbar-gap" />
        <label className="whole-find">
          <Lens />
          <input
            type="search"
            placeholder="Find a part"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            aria-label="Find a part"
          />
          {find && <span className="whole-found">{found === 1 ? '1 part' : `${found} parts`}</span>}
        </label>
        <div className="segmented" role="group" aria-label="Size">
          <button className={zoom === 'fit' ? 'on' : ''} aria-pressed={zoom === 'fit'} onClick={() => setZoom('fit')}>
            Fit
          </button>
          <button className={zoom === 1 ? 'on' : ''} aria-pressed={zoom === 1} onClick={() => setZoom(1)}>
            100%
          </button>
        </div>
        <Download svg={props.svg ?? `/api/overview${q ? q + '&' : '?'}format=svg`} />
      </div>
      <div className="whole-main">
      <div className="whole-body">
      <div className="c4-head whole-head">
        <div className="c4-head-title">
          <span className="c4-title">{r.data.title}</span>
          <span className="c4-plain">Where it runs, and how its parts talk</span>
        </div>
        <div className="c4-key" aria-label="Key">
          <span className="view-key-label">Key</span>
          {(
            [
              ['person', 'person'],
              ['container', 'app or service'],
              ['store', 'data'],
              ['proxy', 'proxy'],
              ['external', 'outside'],
            ] as const
          )
            .filter(([style]) => count(style) > 0)
            .map(([style, label]) => (
              <span key={style} className="view-key-item">
                <span className="c4-swatch" data-style={style === 'proxy' ? 'container' : style} />
                {label}
              </span>
            ))}
          <span className="view-key-item">
            <svg width="26" height="10" aria-hidden="true">
              <path d="M1 5H20" stroke="#6b7775" strokeWidth="1.3" />
              <path d="M19 1.5L25 5L19 8.5z" fill="#6b7775" />
            </svg>
            calls or uses, over
            <span className="whole-chip-key">protocol :port</span>
          </span>
        </div>
      </div>
      <p className="c4-shows whole-shows">{shows}</p>
      <div className="whole-canvas">
        <svg
          className="whole-svg"
          viewBox={`0 0 ${d.width} ${d.height}`}
          style={{ width, maxWidth: zoom === 'fit' ? '100%' : undefined }}
          role="img"
          aria-label={r.data.title}
          onClick={(e) => e.target === e.currentTarget && select(null)}
        >
          <defs>
            <marker id="whole-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto-start-reverse">
              <path d="M0,1 L9,5 L0,9 z" className="whole-head" />
            </marker>
          </defs>
          {d.zones.map((z) => (
            <g key={z.id} className={`whole-zone ${z.kind}`}>
              <rect x={z.rect.x} y={z.rect.y} width={z.rect.w} height={z.rect.h} rx={8} />
              {z.kind === 'compose' && marks.docker ? (
                <path d={marks.docker.path} transform={`translate(${z.rect.x + 14} ${z.rect.y + 10}) scale(${19 / 24})`} fill={marks.docker.hex} />
              ) : (
                <path className="whole-glyph" d={glyphs[z.kind === 'closed' ? 'lock' : z.kind]} transform={`translate(${z.rect.x + 14} ${z.rect.y + 12})`} />
              )}
              <text className="whole-zone-label" x={z.rect.x + 14 + (z.kind === 'compose' ? 26 : 22)} y={z.rect.y + 25}>
                {z.label}
              </text>
              {z.note &&
                (z.kind === 'closed' ? (
                  <text className="whole-zone-note" x={z.rect.x + 36 + z.label.length * 7.4 + 14} y={z.rect.y + 25}>
                    {z.note}
                  </text>
                ) : (
                  <text className="whole-zone-note" x={z.rect.x + z.rect.w - 14} y={z.rect.y + 25} textAnchor="end">
                    {z.note}
                  </text>
                ))}
            </g>
          ))}
          {d.arrows.map((a) => (
            <path key={`${a.from}>${a.to}`} className={`whole-arrow ${arrowLit(a) ? '' : 'dim'} ${chosen && arrowLit(a) ? 'lit' : ''}`} d={route(a.points)} markerEnd="url(#whole-arrow)" />
          ))}
          {d.boxes.map((b) => (
            <BoxShape key={b.id} box={b} marks={marks} dim={!lit(b.id)} on={b.id === selected} onSelect={() => select(b.id === selected ? null : b.id)} />
          ))}
          {d.arrows
            .filter((a) => a.chip && a.points.length > 1)
            .map((a) => {
              const w = a.chip!.length * 6.7 + 16
              return (
                <g key={`chip ${a.from}>${a.to}`} className={`whole-chip ${arrowLit(a) ? '' : 'dim'}`}>
                  <rect x={a.chip_at.x - w / 2} y={a.chip_at.y - 10} width={w} height={20} rx={10} />
                  <text x={a.chip_at.x} y={a.chip_at.y + 4} textAnchor="middle">
                    {a.chip}
                  </text>
                </g>
              )
            })}
          {!!d.more && d.more_at && (
            <text className="whole-more" x={d.more_at.x} y={d.more_at.y + 12}>
              and {d.more} more outside {d.more === 1 ? 'service' : 'services'} — Architecture draws every one
            </text>
          )}
        </svg>
      </div>
      </div>
      {chosen && (
        <Selected
          box={chosen}
          boxes={byId}
          zone={d.zones.find((z) => z.id === chosen.zone)?.label}
          arrows={d.arrows}
          copied={copied}
          onCopy={() => {
            navigator.clipboard?.writeText(window.location.href).then(() => setCopied(true), () => undefined)
            setTimeout(() => setCopied(false), 1500)
          }}
          onSelect={select}
          go={go}
        />
      )}
      </div>
      {ownPage && it && model.data && go && (it.notes ?? []).length > 0 && (
        <div className="explained-beneath">
          <Notice it={it} view="overview" others={['container', 'deployment', 'context']} model={model.data.model} go={go} />
        </div>
      )}
    </div>
  )
}

/** A route with its corners rounded, as the file draws it. */
function route(points: { x: number; y: number }[]): string {
  if (points.length < 2) return ''
  const dist = (a: { x: number; y: number }, b: { x: number; y: number }) => Math.abs(a.x - b.x) + Math.abs(a.y - b.y)
  const toward = (from: { x: number; y: number }, to: { x: number; y: number }, by: number) => {
    const l = dist(from, to)
    return l === 0 ? from : { x: from.x + ((to.x - from.x) / l) * by, y: from.y + ((to.y - from.y) / l) * by }
  }
  let d = `M${points[0].x},${points[0].y}`
  for (let i = 1; i < points.length; i++) {
    const p = points[i]
    if (i < points.length - 1) {
      const rad = Math.min(6, dist(points[i - 1], p) / 2, dist(p, points[i + 1]) / 2)
      const a = toward(p, points[i - 1], rad)
      const b = toward(p, points[i + 1], rad)
      d += ` L${a.x},${a.y} Q${p.x},${p.y} ${b.x},${b.y}`
    } else d += ` L${p.x},${p.y}`
  }
  return d
}

function BoxShape(props: { box: Box; marks: OverviewResponse['marks']; dim: boolean; on: boolean; onSelect: () => void }) {
  const { box: b, marks } = props
  const r = b.rect
  const state = `${props.dim ? 'dim' : ''} ${props.on ? 'on' : ''}`
  const pick = {
    onClick: props.onSelect,
    onKeyDown: (e: React.KeyboardEvent) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), props.onSelect()),
    tabIndex: 0,
    role: 'button' as const,
    'aria-pressed': props.on,
  }
  if (b.style === 'person') {
    return (
      <g className={`whole-box person ${state}`} data-id={b.id} {...pick} aria-label={b.name}>
        <rect x={r.x} y={r.y} width={r.w} height={r.h} rx={r.h / 2} />
        <path className="whole-glyph" d={glyphs.person} transform={`translate(${r.x + 18} ${r.y + (r.h - 18) / 2}) scale(${18 / 16})`} />
        <text className="whole-name" x={r.x + 46} y={r.y + r.h / 2 + 5}>
          {clip(b.name, 18)}
        </text>
      </g>
    )
  }
  const icons = (b.marks ?? []).filter((m) => marks[m])
  // Where the name starts: after the logos, or the kind's icon when there is none.
  let x = r.x + 14 + (icons.length === 0 ? 24 : 0)
  return (
    <g className={`whole-box ${b.style} ${state}`} data-id={b.id} {...pick} aria-label={[b.name, b.tech, b.host].filter(Boolean).join(', ')}>
      <title>{[b.name, b.tech, b.host].filter(Boolean).join(' · ')}</title>
      <rect x={r.x} y={r.y} width={r.w} height={r.h} rx={4} />
      <rect className="whole-cap" x={r.x} y={r.y} width={r.w} height={3} />
      {icons.length === 0 && <path className="whole-glyph" d={glyphs[b.style]} transform={`translate(${r.x + 14} ${r.y + 13}) scale(${17 / 16})`} />}
      {icons.map((m) => {
        const at = x
        x += 24
        return <path key={m} d={marks[m].path} transform={`translate(${at} ${r.y + 12}) scale(${18 / 24})`} fill={marks[m].hex} />
      })}
      {b.tag && (
        // A person's tag, from rules.yaml: top right, in the box's own colour.
        <g className="whole-tag">
          <rect x={r.x + r.w - (b.tag.length * 6.2 + 14) - 10} y={r.y + 13} width={b.tag.length * 6.2 + 14} height={18} rx={9} />
          <text x={r.x + r.w - (b.tag.length * 6.2 + 14) / 2 - 10} y={r.y + 26} textAnchor="middle">
            {b.tag}
          </text>
        </g>
      )}
      <text className="whole-name" x={x + 1} y={r.y + 28}>
        {clip(b.name, Math.max(Math.floor((r.x + r.w - 12 - (b.tag ? b.tag.length * 6.2 + 20 : 0) - x) / 7.8), 6))}
      </text>
      {b.tech && (
        <text className="whole-tech" x={r.x + 14} y={r.y + 49}>
          {clip(b.tech, Math.floor((r.w - 26) / 6.3))}
        </text>
      )}
      {b.host && (
        <text className="whole-host" x={r.x + 14} y={r.y + 66}>
          {clip(b.host, Math.floor((r.w - 26) / 6.6))}
        </text>
      )}
    </g>
  )
}

/** A part a box in Architecture opens as One part: an app or a store the system runs. */
const opensAsPart = (b: Box) => (b.style === 'container' || b.style === 'store') && (b.id.startsWith('svc:') || b.id.startsWith('app:'))

/**
 * The selected box: what it is, what it reaches and what reaches it, each over its protocol and port —
 * and, for a part, the way to it in Architecture; and a link to this box.
 */
function Selected(props: {
  box: Box
  boxes: Map<string, Box>
  arrows: Drawing['arrows']
  /** Where it runs: the zone the box sits in, by its label. */
  zone?: string
  copied: boolean
  onCopy: () => void
  onSelect: (id: string | null) => void
  /** Absent on a system's map, where a part has no page of its own to open. */
  go?: Go
}) {
  const b = props.box
  // A link to this box, where an address can be shared: on this machine it opens only here.
  const shareable = useCapabilities().place !== 'local' && !!props.go
  const out = props.arrows.filter((a) => a.from === b.id)
  const into = props.arrows.filter((a) => a.to === b.id)
  const row = (a: Drawing['arrows'][number], other: string) => {
    const o = props.boxes.get(other)
    return (
      <li key={`${a.from}>${a.to}`}>
        <button className="whole-link" onClick={() => props.onSelect(other)}>
          {o?.name ?? other}
        </button>
        {a.chip && <span className="whole-chip-key">{a.chip}</span>}
      </li>
    )
  }
  // The panel at the canvas's right, as on every diagram (Nav F, Overview): what the box is, where it
  // runs and answers, what it talks to, and the way to what it does.
  return (
    <aside className="whole-selected" aria-label={`${b.name}, selected`}>
      <div className="whole-selected-head">
        <div>
          <div className="whole-selected-name">{b.name}</div>
          {b.tech && <div className="whole-selected-what">{b.tech}</div>}
        </div>
        <button className="whole-selected-close" onClick={() => props.onSelect(null)} aria-label="Clear the selection">
          ×
        </button>
      </div>
      {(props.zone || b.host || b.tag) && (
        <dl className="whole-selected-facts">
          {props.zone && (
            <>
              <dt>Runs</dt>
              <dd>{props.zone}</dd>
            </>
          )}
          {b.host && (
            <>
              <dt>Address</dt>
              <dd className="mono">{b.host}</dd>
            </>
          )}
          {b.tag && (
            <>
              <dt>Named</dt>
              <dd className="mono">{b.tag}</dd>
            </>
          )}
        </dl>
      )}
      <div className="whole-selected-lists">
        {out.length > 0 && (
          <div>
            <h4>Talks to</h4>
            <ul>{out.map((a) => row(a, a.to))}</ul>
          </div>
        )}
        {into.length > 0 && (
          <div>
            <h4>Reached by</h4>
            <ul>{into.map((a) => row(a, a.from))}</ul>
          </div>
        )}
      </div>
      {opensAsPart(b) && props.go && (
        <button className="btn btn-ink whole-selected-go" onClick={() => props.go!({ screen: 'part', focus: b.id, question: 'touches' })}>
          What it does, in Architecture →
        </button>
      )}
      {shareable && (
        <button className="link-btn" onClick={props.onCopy} title="A link that opens the overview on this box">
          {props.copied ? 'Copied' : 'Copy a link to it'}
        </button>
      )}
    </aside>
  )
}

/** Download: the overview as the file generate commits — SVG, or a PNG drawn from it at twice its size. */
function Download(props: { svg: string }) {
  const source = useSource()
  const [open, setOpen] = useState(false)
  const [problem, setProblem] = useState<string | null>(null)
  const svg = props.svg
  const png = async () => {
    setProblem(null)
    try {
      const res = await source.get(svg)
      if (!res.ok) throw new Error(`the picture could not be fetched (${res.status})`)
      save(await pngOf(await res.text()), 'overview.png')
      setOpen(false)
    } catch (e) {
      setProblem(e instanceof Error ? e.message : String(e))
    }
  }
  return (
    <div className="pop-anchor">
      <button className={`tool ${open ? 'on' : ''}`} aria-expanded={open} onClick={() => setOpen((o) => !o)} title="The overview as a file">
        <DownGlyph /> Download
      </button>
      {open && (
        <div className="pop download-pop" role="menu">
          <a className="more-item" role="menuitem" href={source.url(svg)} download="overview.svg" onClick={() => setOpen(false)}>
            <span>
              <span className="more-label">SVG</span>
              <span className="more-sub">the picture, with its title and key</span>
            </span>
          </a>
          <button className="more-item" role="menuitem" onClick={png}>
            <span>
              <span className="more-label">PNG</span>
              <span className="more-sub">the same picture, at twice its size</span>
            </span>
          </button>
          {problem && <p className="download-problem">{problem}</p>}
        </div>
      )}
    </div>
  )
}
