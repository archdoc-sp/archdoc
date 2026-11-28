import { useEffect, useMemo, useState } from 'react'
import type { CoverageResponse, Model, ModelResponse, SceneResponse, Session, Summary } from '../../api'
import { useApi } from '../../api'
import type { Route } from '../../route'
import { Failure, Loading } from '../../ui/marks'
import { ViewDiagram } from '../explorer/ViewDiagram'
import { NotReadReport, ReadDetail, notReadSays } from '../Coverage'
import { aiHighlight, aiSentence, aiWritten, and, outsideThePicture, readHighlight, readSentence, unreadHighlight } from './facts'

type Go = (r: Partial<Route>, o?: { keep?: boolean; replace?: boolean }) => void

/**
 * Coverage (platform-surface §17.3, §18; app-design-screens §14): what archdoc knows, in three archdoc
 * views on Apps and services — the system drawn by how much of it archdoc read, by which words the AI
 * wrote, and by where reading stopped — each with one sentence, its key and the diagram, and below it
 * the tab's detail: what was read; or, for what wasn't, the whole report by reason (NotReadReport).
 * About these docs — every count, the version, what was sent to AI — is one step away.
 */
export function Trust(props: { route: Route; go: Go; version: number | null; summary: Summary; session?: Session; onNames?: (names: Record<string, string>) => void }) {
  const { route, go } = props
  const tab: 'read' | 'ai' | 'unread' = route.screen === 'written' ? 'ai' : route.screen === 'unread' ? 'unread' : 'read'
  const ai = tab === 'ai'
  const q = props.version ? `&version=${props.version}` : ''
  const coverage = useApi<CoverageResponse>('/api/coverage')
  // Apps and services as Architecture shows it; a project too small for it is drawn in its context.
  const scene = useApi<SceneResponse>(`/api/scene?view=${props.summary.tiny ? 'context' : 'container'}${q}`)
  // The explanations the AI wrote live in the whole model.
  const model = useApi<ModelResponse>(ai ? `/api/model${props.version ? `?version=${props.version}` : ''}` : null)

  const nodes = useMemo(() => new Map((scene.data?.model.nodes ?? []).map((n) => [n.id, n])), [scene.data])
  const name = (id: string) => nodes.get(id)?.name ?? id.replace(/^[a-z]+:/, '')
  // The diagram is there on asking: the tab's sentence and its detail say what it holds.
  const [diagram, setDiagram] = useState(false)
  const onNames = props.onNames
  useEffect(() => {
    if (!scene.data || !onNames) return
    const names: Record<string, string> = {}
    for (const n of scene.data.model.nodes ?? []) names[n.id] = n.name
    onNames(names)
  }, [scene.data, onNames])

  const error = coverage.error ?? scene.error ?? model.error
  if (error) return <Failure error={error} />
  if (!coverage.data || !scene.data || (ai && !model.data)) return <Loading what="what archdoc knows" />

  const c = coverage.data
  const drawn = { ...scene.data.model, explanations: model.data?.model.explanations }
  const ids = (scene.data.model.nodes ?? []).map((n) => n.id)
  const move = (patch: Partial<Route>, replace = false) => go({ screen: route.screen, q: route.q, all: route.all, ...patch }, { replace })
  const commit = props.session?.commit ?? props.summary.commit
  const unreadCount = c.not_read?.length
  const outside = tab === 'unread' ? outsideThePicture(c) : []
  const title = { read: 'How much of this picture can you trust?', ai: 'Which words did the AI write?', unread: 'What didn’t archdoc read, or the AI write?' }[tab]
  const line = { read: readSentence(c, name), ai: aiSentence(drawn), unread: c.summary ?? readSentence(c, name) }[tab]
  const highlight = { read: () => readHighlight(c, ids), ai: () => aiHighlight(drawn), unread: () => unreadHighlight(c, ids) }[tab]()

  return (
    <div className="part-view coverage-view">
      <div className="explorer-toolbar part-bar">
        <div className="map-group" role="tablist" aria-label="Coverage">
          <button role="tab" aria-selected={tab === 'read'} className={`lens-btn ${tab === 'read' ? 'on' : ''}`} onClick={() => go({ screen: 'about' })}>
            What was read
          </button>
          <button role="tab" aria-selected={ai} className={`lens-btn ${ai ? 'on' : ''}`} onClick={() => go({ screen: 'written' })}>
            What the AI wrote
          </button>
          <button role="tab" aria-selected={tab === 'unread'} className={`lens-btn ${tab === 'unread' ? 'on' : ''}`} onClick={() => go({ screen: 'unread' })}>
            What wasn’t read{unreadCount ? <span className="lens-count">{unreadCount}</span> : null}
          </button>
        </div>
      </div>

      <div className="part-body">
        <div className="band">
          <div className="band-kind">Coverage · an archdoc view</div>
          <h1 className="band-title">{title}</h1>
          <p className="band-line">{line}</p>
          <p className="band-meta">
            Version {props.session?.version ?? props.summary.latest_version}
            {commit ? ` from commit ${commit.slice(0, 7)}` : ''}
            {c.source ? `, read from ${c.source}` : ''}.
          </p>
        </div>

        <button className="link-btn cov-diagram-toggle" aria-expanded={diagram} onClick={() => setDiagram((d) => !d)}>
          {diagram ? 'Hide the diagram' : 'Show it on the diagram'}
        </button>
        {diagram && (
          <>
            {tab === 'ai' ? <AIKey /> : tab === 'unread' ? <UnreadKey /> : <ReadKey />}
            <ViewDiagram scene={scene.data} find={route.q ?? ''} highlight={highlight} onFind={(v) => move({ q: v || undefined }, true)} />
            {outside.length > 0 && (
              <p className="cov-outside">
                Not on the picture: {and(outside.map((l) => `the ${l.language} in ${l.folders.map((f) => (f === '.' ? 'the top folder' : f + '/')).join(', ')}`))}.
              </p>
            )}
          </>
        )}

        {ai && <AIWords m={drawn} />}

        {tab === 'read' && (
          <>
            <button className="part-more" onClick={() => go({ screen: 'unread' })}>
              <span>
                <span className="part-more-title">{notReadSays(c)}</span>
                <span className="part-more-sub">Code not read and why, files read in part, calls that couldn’t be followed, what the AI didn’t write</span>
              </span>
              <span aria-hidden="true">→</span>
            </button>
            <ReadDetail c={c} go={go} />
          </>
        )}
        {tab === 'unread' && <NotReadReport c={c} go={go} version={props.version} />}

        <button className="part-more" onClick={() => go({ screen: 'report' })}>
          <span>
            <span className="part-more-title">About these docs</span>
            <span className="part-more-sub">Every count, the version, what reading the code cannot tell, and what was sent to AI</span>
          </span>
          <span aria-hidden="true">→</span>
        </button>
      </div>
    </div>
  )
}

/** What the AI wrote, part by part: its description of the part, and the first thing it says the part does. */
function AIWords({ m }: { m: Model }) {
  const { boxes } = aiWritten(m)
  const parts = (m.nodes ?? []).filter((x) => boxes.has(x.id))
  const said = new Map((m.explanations ?? []).map((x) => [x.element, x]))
  return (
    <div className="cov-report">
      <section className="coverage-part">
        <h2 className="cov-head">
          <span>What the AI wrote, part by part</span>
          <span className="cov-count">{parts.length}</span>
        </h2>
        <p className="cov-sub">Written from what archdoc read, and marked wherever it shows. The parts and the arrows themselves are proven.</p>
        {parts.length === 0 && <p className="lede-quiet">Nothing: every word here comes from the code, its configuration or archdoc’s catalog.</p>}
        {parts.map((x) => {
          const ex = said.get(x.id)
          return (
            <div key={x.id} className="read-row">
              <div className="small">
                <strong>{x.name}</strong> {ex?.stale && <span className="muted">· written for an earlier version of it</span>}
              </div>
              {x.description_provenance?.origin === 'model' && x.description && <div className="read-why">{x.description}</div>}
              {ex?.claims[0] && <div className="read-why muted">{ex.claims[0].text}</div>}
            </div>
          )
        })}
      </section>
    </div>
  )
}

/** The key of What wasn't read: the same hatch, and what a box's tag counts. */
function UnreadKey() {
  return (
    <div className="view-key" aria-label="Key">
      <span className="view-key-label">Key</span>
      <span className="view-key-item">
        <span className="key-box hatch" /> Some of its code not read, or read in part
      </span>
      <span className="view-key-item">
        <span className="key-count">2 folders not read · 7 in part</span> What wasn’t read of it
      </span>
      <span className="view-key-item">
        <span className="key-count">? 3</span> Calls it makes that couldn’t be followed
      </span>
    </div>
  )
}

/** The key of What was read: every style its diagram uses (rule 23). */
function ReadKey() {
  return (
    <div className="view-key" aria-label="Key">
      <span className="view-key-label">Key</span>
      <span className="view-key-item">
        <span className="key-box" /> Read in full
      </span>
      <span className="view-key-item">
        <span className="key-box hatch" /> Partly read, or not read
      </span>
      <span className="view-key-item">
        <span className="key-count">? 3</span> Calls to an address set at run time
      </span>
    </div>
  )
}

/** The key of What the AI wrote. */
function AIKey() {
  return (
    <div className="view-key" aria-label="Key">
      <span className="view-key-label">Key</span>
      <span className="view-key-item">
        <span className="key-box" /> From the code, its configuration or the catalog
      </span>
      <span className="view-key-item">
        <span className="key-tag">Written by AI</span> A box whose words the AI wrote
      </span>
    </div>
  )
}
