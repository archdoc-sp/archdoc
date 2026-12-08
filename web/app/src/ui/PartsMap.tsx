import { useEffect, useMemo, useRef, useState } from 'react'
import type { Model } from '../api'
import { arrange, H, isPerson } from './partsLayout'

/**
 * The parts map (Nav F, Home and Usage; Features as processes, "Its parts"): the system's parts by name
 * alone — who uses it at the left, then what they call, then what that keeps and calls out to — with the
 * parts a feature or an entry uses lit and the others dimmed. Names only, so it reads at a glance where
 * the C4 diagram would be too small; drag to move it, the buttons to zoom.
 */

export function PartsMap(props: {
  model: Pick<Model, 'nodes' | 'edges'>
  /** The parts lit; every part when absent. */
  lit?: Set<string>
  /** The frame's height. */
  height?: number
  label?: string
}) {
  const frame = props.height ?? 272
  // A low frame is a narrow one — beside a feature's process — and draws the parts closer.
  const { boxes, edges, width, height } = useMemo(() => arrange(props.model, frame < 240), [props.model, frame])
  const [zoom, setZoom] = useState(1)
  const [at, setAt] = useState({ x: 0, y: 0 })
  const drag = useRef<{ x: number; y: number; at: { x: number; y: number } } | null>(null)
  const box = useRef<HTMLDivElement>(null)
  const [fit, setFit] = useState(1)
  // The map drawn at the frame's width or height, whichever is tighter — never larger than its own size.
  useEffect(() => {
    const el = box.current
    if (!el) return
    const measure = () => setFit(Math.min(1.15, (el.clientWidth - 8) / width, (frame - 8) / height))
    measure()
    const ro = new ResizeObserver(measure)
    ro.observe(el)
    return () => ro.disconnect()
  }, [width, height, frame])
  const reset = () => (setZoom(1), setAt({ x: 0, y: 0 }))
  useEffect(reset, [props.model])
  const scale = fit * zoom
  const byId = new Map(boxes.map((b) => [b.id, b]))
  const on = (id: string) => {
    if (!props.lit) return true
    if (props.lit.has(id)) return true
    // People are lit when what they use is.
    const b = byId.get(id)
    return !!b && isPerson(b.kind) && edges.some((e) => e.from === id && props.lit!.has(e.to))
  }
  const lit = props.lit ? boxes.filter((b) => !isPerson(b.kind) && props.lit!.has(b.id)).length : undefined

  return (
    <div className="parts-map" style={{ height: frame }} ref={box} role="img" aria-label={props.label ?? `The parts${lit !== undefined ? `: ${lit} lit` : ''}`}>
      <div
        className="parts-map-stage"
        onPointerDown={(e) => {
          drag.current = { x: e.clientX, y: e.clientY, at }
          ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
        }}
        onPointerMove={(e) => {
          const d = drag.current
          if (d) setAt({ x: d.at.x + e.clientX - d.x, y: d.at.y + e.clientY - d.y })
        }}
        onPointerUp={() => (drag.current = null)}
        onWheel={(e) => {
          if (!e.ctrlKey && !e.metaKey) return
          e.preventDefault()
          setZoom((z) => Math.min(4, Math.max(0.5, z * (e.deltaY < 0 ? 1.12 : 1 / 1.12))))
        }}
      >
        <svg
          width={width * scale}
          height={height * scale}
          viewBox={`0 0 ${width} ${height}`}
          style={{ transform: `translate(${at.x}px, ${at.y}px)` }}
          aria-hidden="true"
        >
          <defs>
            <marker id="parts-map-tip" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto">
              <path d="M0 0L10 5L0 10z" className="parts-map-tip" />
            </marker>
          </defs>
          {edges.map((e, i) => {
            const a = byId.get(e.from)!
            const b = byId.get(e.to)!
            const back = b.x <= a.x
            const x1 = back ? a.x + a.w / 2 : a.x + a.w
            const y1 = back ? a.y + H : a.y + H / 2
            const x2 = back ? b.x + b.w / 2 : b.x
            const y2 = back ? b.y + H : b.y + H / 2
            const d = back ? `M${x1} ${y1} C${x1} ${y1 + 40} ${x2} ${y2 + 40} ${x2} ${y2 + 2}` : `M${x1} ${y1} L${x2 - 1} ${y2}`
            return <path key={i} d={d} className={`parts-map-edge ${on(e.from) && on(e.to) ? '' : 'dim'}`} markerEnd="url(#parts-map-tip)" />
          })}
          {boxes.map((b) => (
            <g key={b.id} className={`parts-map-box ${isPerson(b.kind) ? 'person' : b.kind} ${on(b.id) ? '' : 'dim'}`}>
              <rect x={b.x} y={b.y} width={b.w} height={H} rx={isPerson(b.kind) ? 8 : 0} />
              <text x={b.x + b.w / 2} y={b.y + H / 2} dominantBaseline="central" textAnchor="middle">
                {b.name}
              </text>
            </g>
          ))}
        </svg>
      </div>
      <div className="parts-map-tools">
        <button className="tool" onClick={() => setZoom((z) => Math.min(4, z * 1.25))} aria-label="Zoom in" title="Zoom in (or ⌘ and scroll)">
          +
        </button>
        <button className="tool" onClick={() => setZoom((z) => Math.max(0.5, z / 1.25))} aria-label="Zoom out" title="Zoom out">
          −
        </button>
        <button className="tool" onClick={reset} title="Fit it in the frame">
          Fit
        </button>
      </div>
    </div>
  )
}
