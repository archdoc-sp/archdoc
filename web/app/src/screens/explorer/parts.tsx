// The diagram's parts, drawn as components from the design tokens (surface-spec §6.4): an
// element box, a boundary, and a relationship routed along the engine's stored curve.

import { createContext, useContext } from 'react'
import { BaseEdge, EdgeLabelRenderer, Handle, NodeResizer, Position, useStore } from '@xyflow/react'
import type { EdgeProps, NodeProps, Node as FlowNode, Edge as FlowEdge } from '@xyflow/react'
import { kindStyle, styleOf } from '../../ui/kinds'
import type { BoundaryData, Delta, ElementData, Mark, RouteData } from './scene'

// Below this zoom a box shows only its name and icon (semantic zoom, "Surface Foundations" 6.4).
// A diagram of a few elements — a context or container view — keeps its descriptions further out:
// fitted to the screen it sits below the usual threshold, and boxes with only names are not C4.
const DETAIL_ZOOM = 0.85
const DETAIL_ZOOM_SMALL = 0.5
const SMALL_VIEW = 20
const zoomSelector = (s: { transform: [number, number, number]; nodes: unknown[] }) =>
  s.transform[2] >= (s.nodes.length <= SMALL_VIEW ? DETAIL_ZOOM_SMALL : DETAIL_ZOOM)

/** A table: its name in a header band, then a line per column, as the committed SVG draws it. */
function TableNode({ data, selected }: { data: ElementData; selected: boolean }) {
  const n = data.node
  const cols = n.columns ?? []
  const rows = cols.length > TABLE_ROWS + 1 ? cols.slice(0, TABLE_ROWS) : cols
  return (
    <div
      className={`el el-teal el-table ${selected ? 'el-selected' : ''} ${data.dim ? 'is-dim' : ''} ${data.match ? 'el-match' : ''} ${data.delta ? `el-delta-${data.delta}` : ''}`}
      title={`${n.name} · ${cols.length} columns`}
    >
      <Handle type="target" position={Position.Top} className="el-handle" isConnectable={false} />
      <Handle type="source" position={Position.Bottom} className="el-handle" isConnectable={false} />
      {data.delta && <DeltaTag mark={data.delta} />}
      <div className="tbl-head">{n.name}</div>
      <div className="tbl-cols">
        {rows.map((c) => {
          const to = c.references?.slice(c.references.search(/[^:/]*$/))
          return (
            <div key={c.name} className={`tbl-col ${c.primary ? 'tbl-pk' : ''} ${c.references ? 'tbl-fk' : ''}`}>
              <span className="tbl-keys">
                {c.primary && <span className="tbl-badge tbl-badge-pk" title="Primary key">PK</span>}
                {c.references && <span className="tbl-badge tbl-badge-fk" title={`Foreign key to ${to}`}>FK</span>}
                {c.unique && !c.primary && <span className="tbl-badge tbl-badge-uq" title="Unique">UQ</span>}
              </span>
              <span className="tbl-name" title={c.nullable ? 'May be empty' : undefined}>
                {c.name}
                {c.nullable ? '?' : ''}
              </span>
              <span className="tbl-type">{[c.type, to && `→ ${to}`].filter(Boolean).join(' ')}</span>
            </div>
          )
        })}
        {rows.length < cols.length && <div className="tbl-col tbl-more">… {cols.length - rows.length} more</div>}
      </div>
    </div>
  )
}

// The engine draws this many columns, and counts the rest (internal/render/layout.go tableRows).
const TABLE_ROWS = 14

export function ElementNode({ data, selected }: NodeProps<FlowNode<ElementData>>) {
  if (data.node.kind === 'table') return <TableNode data={data} selected={!!selected} />
  const n = data.node
  const k = kindStyle(n.kind)
  const detail = useStore(zoomSelector)
  const interp = n.description_provenance?.origin === 'model'
  const tech = n.technology || k.label

  return (
    <div
      className={`el el-${k.hue} ${n.evidence === 'referenced' ? 'el-referenced' : ''} ${selected ? 'el-selected' : ''} ${data.dim ? 'is-dim' : ''} ${data.match ? 'el-match' : ''} ${data.delta ? `el-delta-${data.delta}` : ''} ${data.hatch ? 'el-hatch' : ''}`}
      data-style={styleOf(n)}
      title={`${n.name} · ${k.label}${n.technology ? ` · ${n.technology}` : ''}${n.files ? ` · ${n.files.length} files, ${(n.lines ?? 0).toLocaleString()} lines` : ''}`}
    >
      {/* Edges follow stored routes; these handles only satisfy the graph library. */}
      <Handle type="target" position={Position.Top} className="el-handle" isConnectable={false} />
      <Handle type="source" position={Position.Bottom} className="el-handle" isConnectable={false} />
      <div className="el-cap" />
      {data.placed && <span className="el-placed" title="Placed by a person · layout.yaml — presentation, not fact" />}
      {data.isNew && <span className="el-new">new · placed automatically</span>}
      {data.delta && <DeltaTag mark={data.delta} />}
      {data.tag && <span className={`el-tag tone-${data.tone ?? 'ink'}`}>{data.tag}</span>}
      {data.unresolved ? (
        <span className="el-unresolved" title={`${data.unresolved} calls from here go to an address computed at run time — listed in the inspector, not drawn`}>
          ? {data.unresolved}
        </span>
      ) : null}
      {data.opens !== undefined && (
        <span className="el-opens" title={`Double-click to open its ${data.opens} ${n.kind === 'system' ? 'containers' : 'components'}`}>
          ⤵ {data.opens}
        </span>
      )}
      <div className="el-body">
        <div className="el-head">
          {/* archdoc's look: the logos of what it runs, as the overview draws them, or the kind's icon.
              Classic C4 draws neither (styles/explorer.css). */}
          {data.logos?.length ? (
            <span className="el-logos" aria-hidden="true">
              {data.logos.map((m) => (
                <svg key={m.title} width="16" height="16" viewBox="0 0 24 24">
                  <title>{m.title}</title>
                  <path d={m.path} fill={m.hex} />
                </svg>
              ))}
            </span>
          ) : (
            <svg className="el-kind" width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinejoin="round" strokeLinecap="round" aria-hidden="true">
              <path d={k.icon} />
            </svg>
          )}
          <span className="el-name">{n.name}</span>
        </div>
        {detail && <div className="el-tech">{tech}</div>}
        {/* Classic C4's line under the name: what it is, and what it runs, in brackets. */}
        {detail && <div className="el-c4type">[{c4Type(n.kind, n.evidence)}{n.technology ? `: ${n.technology}` : ''}]</div>}
        {detail && (n.used_by || n.uses_many) ? (
          <div className="el-desc" title="It uses, or is used by, most of the others; those arrows are in the inspector, not on the picture">
            <span>
              {n.used_by && n.uses_many
                ? `used by ${n.used_by}, uses ${n.uses_many} of ${n.among} · not drawn`
                : n.uses_many
                  ? `uses ${n.uses_many} of ${n.among} · not drawn`
                  : `used by ${n.used_by} of ${n.among} · not drawn`}
            </span>
          </div>
        ) : null}

        {detail && n.description && (
          <div className={`el-desc ${interp ? 'el-desc-interp' : ''}`}>
            {interp && <span className="mark mark-interpreted" />}
            <span>{n.description}</span>
          </div>
        )}
      </div>
    </div>
  )
}

/**
 * Reshaping a boundary by its edge, given by the canvas that can arrange: where it is not given — a
 * diagram shown read-only — the edges are only lines.
 */
export interface Reshaping {
  start: (boundary: string) => void
  to: (boundary: string, rect: { x: number; y: number; w: number; h: number }, along: 'width' | 'height') => void
  end: () => void
}
export const ReshapeContext = createContext<Reshaping | null>(null)

export function BoundaryNode({ id, data, draggable }: NodeProps<FlowNode<BoundaryData>>) {
  const reshaping = useContext(ReshapeContext)
  const name = id.slice('boundary:'.length)
  // A data-flow stage is a column the engine keeps in step with the others: it is not reshaped.
  const reshapable = !!reshaping && draggable && !data.stage
  return (
    <div className={`boundary ${data.stage ? 'boundary-stage' : data.system ? 'boundary-system' : 'boundary-network'} ${draggable ? 'boundary-draggable' : ''}`}>
      <span className={`boundary-label at-${data.corner ?? 'tl'}`}>{data.label}</span>
      {reshapable && (
        <NodeResizer
          lineClassName="boundary-edge"
          handleClassName="boundary-corner"
          onResizeStart={() => reshaping.start(name)}
          onResize={(_, p) => reshaping.to(name, { x: p.x, y: p.y, w: p.width, h: p.height }, p.direction[0] !== 0 ? 'width' : 'height')}
          onResizeEnd={() => reshaping.end()}
        />
      )}
    </div>
  )
}

export function RoutedEdge({ id, data, selected }: EdgeProps<FlowEdge<RouteData>>) {
  if (!data) return null
  const e = data.edge
  const interp = e.label_provenance?.origin === 'model'
  // A scenario's step speaks for the arrow it uses: its numbers, or the current step's words.
  const step = data.step
  const text = step ? step.label : [e.label, e.technology].filter(Boolean).join(' · ')
  // Its words, and how it travels: a chip in archdoc's look, brackets in Classic C4's.
  const words = step ? step.label : e.label
  const how = step ? undefined : e.technology
  return (
    <>
      <BaseEdge
        id={id}
        path={data.d}
        className={`route ${selected ? 'route-selected' : ''} ${data.dim ? 'is-dim' : ''} ${step ? 'route-step' : ''} ${step?.now ? 'route-now' : ''}`}
        markerStart={data.erd?.start ? `url(#erd-${data.erd.start}${selected ? '-selected' : ''})` : undefined}
        markerEnd={
          data.erd
            ? data.erd.end
              ? `url(#erd-${data.erd.end}${selected ? '-selected' : ''})`
              : undefined
            : selected || step?.now
              ? 'url(#ad-arrow-selected)'
              : 'url(#ad-arrow)'
        }
        interactionWidth={14}
        style={e.weight && e.weight > 1 ? { strokeWidth: Math.min(4, 1.2 + Math.log2(e.weight) * 0.4) } : undefined}
      />
      {text && data.labelAt && (
        <EdgeLabelRenderer>
          <div
            className={`route-label nodrag nopan ${selected ? 'route-label-selected' : ''} ${data.dim ? 'is-dim' : ''} ${step ? 'route-label-step' : ''} ${step?.now ? 'route-label-now' : ''}`}
            style={{ transform: `translate(-50%, -50%) translate(${data.labelAt.x}px, ${data.labelAt.y}px)` }}
          >
            {data.delta && <DeltaTag mark={data.delta} inline />}
            {interp && !step && <span className="mark mark-interpreted" />}
            {words && <span className={`route-words ${interp && !step ? 'route-label-interp' : ''}`}>{words}</span>}
            {how && <span className="route-how">{how}</span>}
          </div>
        </EdgeLabelRenderer>
      )}
    </>
  )
}

const glyphs: Record<Mark, string> = { added: '+', changed: '±', words: '±' }
const titles: Record<Mark, string> = {
  added: 'Appeared since the compared version',
  changed: 'Changed since the compared version',
  words: 'Only words changed since the compared version — a name, a description or a label',
}

/** The corner tag of a change: solid for structure, hollow for words only. */
export function DeltaTag({ mark, inline }: { mark: Mark; inline?: boolean }) {
  return (
    <span className={`delta-mark ${mark === 'words' ? 'hollow' : ''} ${inline ? 'inline' : ''}`} title={titles[mark]}>
      {glyphs[mark]}
    </span>
  )
}

/** What disappeared, ghosted at its last position: dashed, struck through, tagged −. */
export function Ghosts({ delta }: { delta: Delta }) {
  return (
    <>
      <svg className="ghost-paths" style={{ position: 'absolute', left: 0, top: 0, overflow: 'visible', pointerEvents: 'none' }} width={1} height={1}>
        {delta.ghostPaths.map((p) => (
          <path key={p.key} d={p.d} className="ghost-path">
            <title>{`${p.key.replace('>', ' → ')} disappeared since v${delta.from}`}</title>
          </path>
        ))}
      </svg>
      {delta.ghosts.map((g) => (
        <div
          key={g.id}
          className="ghost"
          style={{ position: 'absolute', left: g.rect.x, top: g.rect.y, width: g.rect.w, height: g.rect.h }}
          title={`${g.name} disappeared since v${delta.from}`}
        >
          <span className="delta-mark">−</span>
          <div className="ghost-name">{g.name}</div>
          {g.tech && <div className="ghost-tech">{g.tech}</div>}
        </div>
      ))}
    </>
  )
}

// Crow's-foot ends, as the engine draws them (internal/render/erd.go erdMarkers): the tip at the table.
const ERD_ENDS = {
  one: { d: 'M12 1V11M17 1V11M0 6H22', ring: false },
  'zero-one': { d: 'M10 6H22M17 1V11', ring: true },
  'zero-many': { d: 'M10 6H22M12 6L22 1M12 6L22 11', ring: true },
}

/** One end of a line between tables, drawn in a 22×12 box: for the markers, and for the key — where
 *  its ring is left open, on whatever the key sits on. */
export function ErdEnd({ end, colour, fill = 'var(--canvas)' }: { end: string; colour: string; fill?: string }) {
  const e = ERD_ENDS[end as keyof typeof ERD_ENDS]
  if (!e) return null
  return (
    <>
      <path d={e.d} stroke={colour} strokeWidth="1.3" fill="none" />
      {e.ring && <circle cx="6" cy="6" r="3.4" fill={fill} stroke={colour} strokeWidth="1.3" />}
    </>
  )
}

/** Arrowheads, defined once for every routed edge. */
export function Markers() {
  return (
    <svg className="ad-markers" aria-hidden="true">
      <defs>
        <marker id="ad-arrow" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="8" markerHeight="8" markerUnits="userSpaceOnUse" orient="auto-start-reverse">
          <path d="M0 0L8 4L0 8z" fill="var(--route, var(--edge))" />
        </marker>
        <marker id="ad-arrow-selected" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="8" markerHeight="8" markerUnits="userSpaceOnUse" orient="auto-start-reverse">
          <path d="M0 0L8 4L0 8z" fill="var(--canvas-accent)" />
        </marker>
        {[false, true].flatMap((sel) =>
          (Object.keys(ERD_ENDS) as (keyof typeof ERD_ENDS)[]).map((end) => (
            <marker key={end + sel} id={`erd-${end}${sel ? '-selected' : ''}`} viewBox="0 0 22 12" refX="22" refY="6" markerWidth="22" markerHeight="12" markerUnits="userSpaceOnUse" orient="auto-start-reverse">
              <ErdEnd end={end} colour={sel ? 'var(--canvas-accent)' : 'var(--route, var(--edge))'} />
            </marker>
          )),
        )}
      </defs>
    </svg>
  )
}

export const nodeTypes = { element: ElementNode, boundary: BoundaryNode }
export const edgeTypes = { routed: RoutedEdge }

/** What a box is in C4's words, for Classic C4's bracketed line. */
export function c4Type(kind: string, evidence?: string): string {
  if (kind === 'actor') return 'Person'
  if (kind === 'external' || evidence === 'referenced') return 'External System'
  if (kind === 'system') return 'Software System'
  if (kind === 'component') return 'Component'
  if (kind === 'module') return 'Folder'
  return 'Container'
}
