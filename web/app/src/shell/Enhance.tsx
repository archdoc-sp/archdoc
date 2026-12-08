import { useEffect, useRef, useState } from 'react'
import type { AIProvider, AIWhere, Enhanced, Interpretation, Model, UpdateAsk, UpdatePreview } from '../api'
import { anthropic, shortModel } from '../api'
import { keyRefused, online, providerName, whereOf } from '../ai'
import type { Route } from '../route'
import { dollars } from '../screens/Ask'
import type { Source } from '../source'
import { useCapabilities, useSource } from '../source'
import { useAIView, useRawSource } from '../aiview'
import { copyText } from './copy'
import type { Updating } from './updating'
import { lookNow, useUpdating } from './updating'
import { toast } from './Toast'

/**
 * Enhance with AI (the platform's docs/local-version.md §14; design/Enhance with AI.dc.html): one
 * button, last in the top bar, for everything AI does — writing, writing again, choosing where AI
 * runs, and saying what was written and by which model. Nothing else on a page starts AI; the notes
 * that say something is missing name this button. Nothing is sent until the person presses Enhance,
 * and every state that can send says first what it sends, where, and roughly what it costs.
 *
 * On this machine it does all of that. Elsewhere archdoc explains every version it publishes, so
 * the same place only says what was written, by which model.
 */

const message = (e: unknown) => (e instanceof Error ? e.message : String(e))
const day = (iso?: string) => (iso ? new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short' }) : '')

/** The hint on a ◇ a model wrote: "Written by AI · gpt-oss:20b, on this machine · 24 Nov"; "gpt-5.4-mini, online with OpenAI". */
export function aiHint(model?: string, history?: Enhanced['history']): string {
  if (!model) return 'Written by AI'
  const when = history?.find((e) => e.models.includes(model))?.at
  return `Written by AI · ${shortModel(model)}, ${whereOf(model, history)}${when ? ` · ${day(when)}` : ''}`
}

/** Did AI write anything of the latest version? */
export function enhancedAny(e?: Enhanced): boolean {
  return !!e && ((e.descriptions?.count ?? 0) > 0 || (e.parts?.count ?? 0) > 0 || !!e.system)
}

// A part by its full name — "customers-service/model" — since parts of different apps share short ones.
const partName = (p: { id: string; name: string }) => p.id.replace(/^cmp:/, '') || p.name

// The model that wrote most of what is there: the whole system's, else the parts', else the descriptions'.
function mainModel(e?: Enhanced): string | undefined {
  const top = (by?: Record<string, number>) => Object.entries(by ?? {}).sort((a, b) => b[1] - a[1])[0]?.[0]
  return e?.system?.by[0] ?? top(e?.parts?.by) ?? top(e?.descriptions?.by)
}

// ——— What AI wrote, read once per repository and again when an update ends ———

interface EnhancedWatch {
  state?: Enhanced
  listeners: Set<(e: Enhanced) => void>
  seen?: string
}
const enhancedWatches = new Map<Source, EnhancedWatch>()

async function loadEnhanced(source: Source, w: EnhancedWatch) {
  try {
    const e: Enhanced = await (await source.get('/api/ai/enhanced')).json()
    w.state = e
    w.listeners.forEach((l) => l(e))
  } catch {
    /* the connection's notice says so */
  }
}

/** What AI wrote of the latest version, on this machine; undefined elsewhere, or until it is read. */
export function useEnhanced(): Enhanced | undefined {
  const source = useSource()
  const can = useCapabilities()
  const updating = useUpdating()
  const [e, setE] = useState<Enhanced | undefined>(() => enhancedWatches.get(source)?.state)
  const ended = updating?.last?.finished ?? ''
  useEffect(() => {
    if (!can.update) return
    let w = enhancedWatches.get(source)
    if (!w) {
      w = { listeners: new Set() }
      enhancedWatches.set(source, w)
    }
    w.listeners.add(setE)
    if (w.state) setE(w.state)
    if (!w.state || w.seen !== ended) {
      w.seen = ended
      void loadEnhanced(source, w)
    }
    return () => {
      w.listeners.delete(setE)
    }
  }, [can.update, source, ended])
  return e
}

// ——— The button ———

type Face = 'new' | 'done' | 'added' | 'run' | 'fail'

function faceOf(e: Enhanced | undefined, u: Updating | undefined): Face {
  if (u?.running && u.mine && u.ai) return 'run'
  const last = u?.last
  if (last?.ai && last.error && !last.stopped && (!e?.history[0] || Date.parse(last.finished) > Date.parse(e.history[0].at))) return 'fail'
  if (!enhancedAny(e)) return 'new'
  return e?.missing?.parts.length ? 'added' : 'done'
}

// "writing what each part does · 12 of 40" → 12, 40
function progressOf(doing?: string): { n: number; of: number } | undefined {
  const m = /(\d+) of (\d+)/.exec(doing ?? '')
  return m ? { n: +m[1], of: +m[2] } : undefined
}

/** The sign on the button: a line-drawn sparkle, in the button's colour (§14.9). What AI wrote keeps ◇. */
export function Sparkle() {
  return (
    <svg className="enh-sparkle" aria-hidden="true" width="13" height="13" viewBox="0 0 14 14" fill="none" stroke="currentColor" strokeWidth="1.3" strokeLinejoin="round">
      <path d="M7 1.2l1.4 4.4L12.8 7 8.4 8.4 7 12.8 5.6 8.4 1.2 7l4.4-1.4z" />
    </svg>
  )
}

const Diamond = (props: { hid?: boolean }) => <span className={`enh-diamond ${props.hid ? 'hid' : ''}`} aria-hidden="true" />

/**
 * The button in the top bar. On this machine it opens everything AI does; elsewhere, given the
 * version's explanation, it says what was written and by which model.
 */
export function EnhanceButton(props: {
  go: (r: Partial<Route>) => void
  it?: Interpretation
  version?: number | null
  open: boolean
  onToggle: () => void
  onClose: () => void
}) {
  const can = useCapabilities()
  const enhanced = useEnhanced()
  const updating = useUpdating()
  const { shown } = useAIView()

  const platform = usePlatformAI(props.version ?? null)
  if (!can.update) return <PlatformButton ai={platform} it={props.it} version={props.version ?? null} open={props.open} onToggle={props.onToggle} onClose={props.onClose} />

  const face = faceOf(enhanced, updating)
  const hidden = !shown && (face === 'done' || face === 'added')
  const p = progressOf(updating?.doing)
  const model = mainModel(enhanced)
  return (
    <div className="pop-anchor enh-anchor">
      <button
        className={`btn enh-btn ${face === 'new' ? 'btn-ink enh-new' : 'btn-outline'} ${face === 'fail' ? 'enh-fail' : ''} ${props.open ? 'on' : ''}`}
        onClick={props.onToggle}
        aria-expanded={props.open}
      >
        {face === 'fail' ? <span className="enh-warn" aria-hidden="true">⚠</span> : face === 'new' ? <Sparkle /> : <Diamond hid={hidden} />}
        <span className="enh-label">
          {face === 'new' && 'Enhance with AI'}
          {face === 'run' && (
            <>
              Enhancing…{p && <span className="enh-model mono"> {p.n} of {p.of}</span>}
            </>
          )}
          {face === 'fail' && 'Enhancing failed'}
          {hidden && 'AI hidden'}
          {!hidden && (face === 'done' || face === 'added') && (
            <>
              Enhanced · <span className={`enh-model ${/[:\d]/.test(shortModel(model)) ? 'mono' : ''}`}>{shortModel(model)}</span>
            </>
          )}
        </span>
        {face === 'added' && <span className="enh-new-count">{enhanced?.missing?.parts.length} left</span>}
        {face === 'run' && (
          <span className="enh-bar" aria-hidden="true">
            <span style={{ width: p ? `${Math.round((100 * p.n) / p.of)}%` : '30%' }} className={p ? '' : 'enh-ind'} />
          </span>
        )}
      </button>
      {props.open && <EnhancePop face={face} enhanced={enhanced} updating={updating} go={props.go} onClose={props.onClose} />}
    </div>
  )
}

function PopHead(props: { title: string; sign: 'spk' | 'dia' | 'none'; onClose: () => void }) {
  return (
    <div className="enh-head">
      {props.sign === 'spk' ? <Sparkle /> : props.sign === 'dia' ? <Diamond /> : null}
      <span className="enh-title">{props.title}</span>
      <button className="enh-close" onClick={props.onClose} aria-label="Close">
        ×
      </button>
    </div>
  )
}

// ——— What the button opens ———

type View = { kind: 'main' } | { kind: 'form'; again: boolean; only?: UpdateAsk['what'][] } | { kind: 'where'; back: View } | { kind: 'forget' }

function EnhancePop(props: { face: Face; enhanced?: Enhanced; updating?: Updating; go: (r: Partial<Route>) => void; onClose: () => void }) {
  const source = useSource()
  const can = useCapabilities()
  const [where, setWhere] = useState<AIWhere | undefined>()
  const [view, setView] = useState<View>({ kind: 'main' })
  const look = () =>
    source
      .get('/api/ai')
      .then((r) => r.json())
      .then(setWhere, () => setWhere({ can: false }))
  useEffect(() => {
    void look()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [source])

  const close = props.onClose
  // Free, and asks no model: reachable whether or not AI is set up here.
  if (view.kind === 'forget' && props.face !== 'run') return <ForgetAI enhanced={props.enhanced} onCancel={() => setView({ kind: 'main' })} onDone={close} />
  if (!where) return <Pop onClose={close} title="Enhance with AI" sign="spk"><p className="enh-sub">Looking at what this machine has for AI…</p></Pop>

  if (view.kind === 'where' || (!where.ready && props.face !== 'run')) {
    return (
      <Pop onClose={close} title="Enhance with AI" sign="spk">
        <WhereAIRuns
          where={where}
          ready={!!where.ready}
          onChosen={setWhere}
          onLook={look}
          onDone={view.kind === 'where' ? () => setView(view.back) : close}
          doneLabel={view.kind === 'where' ? 'Done' : 'Close'}
        />
        {view.kind !== 'where' && can.update && enhancedAny(props.enhanced) && <ForgetRow onForget={() => setView({ kind: 'forget' })} />}
      </Pop>
    )
  }
  const changeWhere = () => setView({ kind: 'where', back: view })

  if (props.face === 'run') return <Running updating={props.updating} where={where} onClose={close} />
  if (view.kind === 'form' || props.face === 'new')
    return (
      <Form
        again={view.kind === 'form' && view.again}
        only={view.kind === 'form' ? view.only : undefined}
        enhanced={props.enhanced}
        where={where}
        onChange={changeWhere}
        onCancel={props.face === 'new' ? close : () => setView({ kind: 'main' })}
        onStarted={() => setView({ kind: 'main' })}
        go={props.go}
        close={close}
      />
    )
  if (props.face === 'fail')
    return (
      <Pop onClose={close} title="Enhancing failed" sign="none">
        <div className="enh-warning" role="alert">
          <span aria-hidden="true">⚠</span>
          <div>
            <strong>{failure(props.updating?.last?.error)}</strong>
            <span className="enh-sub">{props.enhanced && enhancedAny(props.enhanced) ? 'What was written before it stopped is kept.' : 'Nothing was written; the page is as it was.'}</span>
          </div>
        </div>
        <WhereLine where={where} onChange={changeWhere} />
        <div className="pop-actions enh-actions">
          <button className="link-btn" onClick={() => props.go({ screen: 'runs' })}>
            What was sent to AI →
          </button>
          <span className="enh-spacer" />
          <button className="btn btn-outline" onClick={close}>
            Close
          </button>
          <button className="btn btn-ink" onClick={() => setView({ kind: 'form', again: false })}>
            Try again
          </button>
        </div>
      </Pop>
    )
  return (
    <Done
      enhanced={props.enhanced}
      where={where}
      onChange={changeWhere}
      onAgain={(only) => setView({ kind: 'form', again: !only, only })}
      onForget={() => setView({ kind: 'forget' })}
      go={props.go}
      close={close}
    />
  )
}

function Pop(props: { title: string; sign: 'spk' | 'dia' | 'none'; onClose: () => void; children: React.ReactNode }) {
  return (
    <div className="pop enh-pop" role="dialog" aria-label={props.title}>
      <PopHead title={props.title} sign={props.sign} onClose={props.onClose} />
      {props.children}
    </div>
  )
}

/** A failure in one plain sentence: what happened, and that it cost nothing where it didn't. */
function failure(error?: string): string {
  if (!error) return 'Enhancing stopped.'
  const refused = keyRefused(error)
  if (refused) return `${refused.company} refused the key. This try cost nothing.`
  // The engine's own lead-ins say which step failed; the cause after them is what to act on.
  const cause = error.replace(/^(labelling failed, nothing written|explaining failed, nothing written|the explanation failed; the documentation is written): /, '')
  return cause[0].toUpperCase() + cause.slice(1) + (cause.endsWith('.') ? '' : '.')
}

/** The provider AI runs on, as this machine has it; Claude's from the older found when the engine lists none. */
function chosenProvider(where: AIWhere) {
  const id = where.choice?.provider || 'anthropic'
  return where.found?.providers?.find((p) => p.id === id) ?? (id === 'anthropic' ? { id, name: 'Claude', key: !!where.found?.key, models: [] as { name: string }[] } : undefined)
}

/** The model a provider other than Claude answers as: the one chosen, else its default. Claude's is chosen request by request. */
function providerModel(where: AIWhere): string | undefined {
  const p = chosenProvider(where)
  if (!p || p.id === 'anthropic') return undefined
  return where.choice?.model || p.models[0]?.name
}

/** Where AI runs, in one line, with Change. */
function WhereLine(props: { where: AIWhere; onChange: () => void }) {
  const c = props.where.choice
  const local = c?.where === 'local'
  const server = props.where.found?.servers.find((s) => c?.url && s.url === c.url)?.name ?? 'a server'
  const p = chosenProvider(props.where)
  const model = providerModel(props.where)
  return (
    <div className="enh-where">
      <span className="enh-muted">Where AI runs</span>
      <strong>{local ? 'On this machine' : `Online — ${providerName(c?.provider)}`}</strong>
      <span className="enh-ok">{local ? `✓ ${server} · ${c?.model}` : p?.key ? `✓ Key found${model ? ` · ${model}` : ''}` : ''}</span>
      {c?.by === 'environment' ? (
        <span className="enh-muted">set in the terminal</span>
      ) : (
        <button className="link-btn enh-change" onClick={props.onChange}>
          Change
        </button>
      )}
    </div>
  )
}

/**
 * Roughly how long, from what was measured on 24 Nov: online, under a minute; on this machine with
 * gpt-oss:20b, about a minute for the descriptions, 20 s a part, and two to five minutes for the whole
 * system (petclinic, 8 min in all) — qwen3:14b about half as fast again.
 */
function timeOf(where: AIWhere, chosen: UpdateAsk[]): string {
  if (where.choice?.where !== 'local') return 'under a minute'
  const m = where.choice.model ?? ''
  let s = 0
  for (const a of chosen) s += a.what === 'label' ? 60 : a.what === 'explain' ? 20 * a.requests : 180
  if (m.startsWith('qwen3')) s *= 1.5
  const min = Math.max(1, Math.round(s / 60))
  return `about ${min} minute${min === 1 ? '' : 's'} with ${m}`
}

const jobs: Record<UpdateAsk['what'], { title: string; sub: string }> = {
  label: { title: 'Descriptions', sub: 'One line for each part whose code states none' },
  explain: { title: 'What each part does', sub: 'From its routes, jobs, tables and calls' },
  interpret: { title: 'The whole system', sub: 'What it’s for, its features, key scenarios, a review' },
}

/** What to write, what it sends, where, and what it should cost and take — then Enhance. */
function Form(props: {
  again: boolean
  only?: UpdateAsk['what'][]
  enhanced?: Enhanced
  where: AIWhere
  onChange: () => void
  onCancel: () => void
  onStarted: () => void
  go: (r: Partial<Route>) => void
  close: () => void
}) {
  const source = useSource()
  const [preview, setPreview] = useState<{ data?: UpdatePreview; error?: string }>({})
  const [off, setOff] = useState<Partial<Record<UpdateAsk['what'], boolean>>>(() =>
    props.only ? Object.fromEntries((['label', 'explain', 'interpret'] as const).filter((w) => !props.only!.includes(w)).map((w) => [w, true])) : {},
  )
  const [start, setStart] = useState<{ asking?: boolean; error?: string }>({})
  const choice = props.where.choice

  useEffect(() => {
    let live = true
    setPreview({})
    source.act<UpdatePreview>('/api/update/preview', { label: true, explain: true, interpret: true, again: props.again }).then(
      (data) => live && setPreview({ data }),
      (e) => live && setPreview({ error: message(e) }),
    )
    return () => {
      live = false
    }
  }, [source, props.again, choice?.where, choice?.model])

  const title = props.again ? 'Enhance again' : 'Enhance with AI'
  if (preview.error)
    return (
      <Pop onClose={props.close} title={title} sign="spk">
        <p className="pop-note" role="alert">{`What it would send couldn’t be worked out: ${preview.error}`}</p>
      </Pop>
    )
  if (!preview.data)
    return (
      <Pop onClose={props.close} title={title} sign="spk">
        <p className="enh-sub">Working out what it would send — archdoc reads the repository first, free and offline…</p>
      </Pop>
    )

  const { asks, to = anthropic } = preview.data
  const chosen = asks.filter((a) => !off[a.what])
  const total = { usd: chosen.reduce((n, a) => n + a.usd, 0), known: chosen.every((a) => a.known) }
  const local = choice?.where === 'local'
  const before = mainModel(props.enhanced)
  // The model the engine says each ask goes to: the one that writes now.
  const now = asks[0]?.model
  const replacing = props.again && before && now && now !== before

  const send = async () => {
    setStart({ asking: true })
    try {
      const agreed = Object.fromEntries(chosen.map((a) => [a.what, a]))
      await source.act('/api/update', { label: !!agreed.label, explain: !!agreed.explain, interpret: !!agreed.interpret, again: props.again, agreed })
      lookNow(source)
      props.onStarted()
    } catch (e) {
      setStart({ asking: false, error: message(e) })
    }
  }

  return (
    <Pop onClose={props.close} title={title} sign="spk">
      {replacing ? (
        <p className="enh-box">
          {title} with {shortModel(now)}, {local ? 'on this machine' : online(choice?.provider)} — it replaces what {shortModel(before)} wrote. {shortModel(before)}’s answers stay in the run log.
        </p>
      ) : (
        !props.again && <p className="enh-sub">Writes what the code can’t say. Nothing is sent until you press Enhance.</p>
      )}
      <div className="pop-q">What it writes</div>
      {asks.length === 0 && <p className="enh-sub">Nothing to write: every part has an answer for what it is now, and the whole system is explained for this architecture.</p>}
      {asks.map((a) => (
        <label key={a.what} className="enh-check">
          <input type="checkbox" checked={!off[a.what]} onChange={(e) => setOff((o) => ({ ...o, [a.what]: !e.target.checked }))} />
          <span>
            <span className="enh-strong">{jobs[a.what].title}</span>
            <span className="enh-sub">
              {a.what === 'explain' && !props.again && enhancedAny(props.enhanced) && props.enhanced?.missing?.parts.length
                ? `Only what isn’t written about yet: ${props.enhanced.missing.parts.map(partName).join(', ')}`
                : jobs[a.what].sub}
            </span>
          </span>
        </label>
      ))}
      {chosen.length > 0 && (
        <div className="enh-box enh-sends">
          <span aria-hidden="true">⇥</span>
          <span>
            {local
              ? 'Nothing leaves this machine.'
              : `Sends names, paths, the code’s own summaries and short excerpts — its conditions, tests’ names, README and docs, never a file whole — to ${to}.`}
            <span className="enh-sub">
              {local ? 'Free' : dollars(total)} · {timeOf(props.where, chosen)} <span className="enh-estimate">estimate</span>
            </span>
          </span>
        </div>
      )}
      {asks.length > 0 && !chosen.length && <p className="enh-sub">Choose at least one thing to write.</p>}
      <WhereLine where={props.where} onChange={props.onChange} />
      <div className="pop-actions enh-actions">
        <button className="link-btn" onClick={() => props.go({ screen: 'runs' })}>
          What was sent to AI →
        </button>
        <span className="enh-spacer" />
        <button className="btn btn-outline" onClick={props.onCancel}>
          Cancel
        </button>
        {chosen.length > 0 && (
          <button className="btn btn-ink" disabled={start.asking} onClick={send}>
            {props.again ? 'Enhance again' : 'Enhance'}
          </button>
        )}
      </div>
      {start.error && (
        <p className="pop-note" role="alert">
          {start.error}
        </p>
      )}
    </Pop>
  )
}

/** Enhanced: by which model, when, for what; what it wrote; what is missing since. */
function Done(props: {
  enhanced?: Enhanced
  where: AIWhere
  onChange: () => void
  onAgain: (only?: UpdateAsk['what'][]) => void
  onForget: () => void
  go: (r: Partial<Route>) => void
  close: () => void
}) {
  const can = useCapabilities()
  const e = props.enhanced
  const last = e?.history[0]
  const by = mainModel(e)
  const missing = e?.missing?.parts ?? []
  const stale = e?.system && !e.system.current
  return (
    <Pop onClose={props.close} title="Enhanced with AI" sign="dia">
      <p className="enh-strong">
        Enhanced with AI by {shortModel(by)}, {whereOf(by, e?.history)}
        {last ? ` · ${day(last.at)}` : ''}
        {last && last.where === 'online' && last.cost_known ? ` · $${last.cost.toFixed(3)}` : ''}.
      </p>
      <div className="pop-q">What it wrote</div>
      <ul className="enh-wrote">
        {!!e?.descriptions?.count && (
          <li>
            <Diamond /> Descriptions of {e.descriptions.count} part{e.descriptions.count === 1 ? '' : 's'}
          </li>
        )}
        {!!e?.parts?.count && (
          <li>
            <Diamond /> What {e.parts.count} part{e.parts.count === 1 ? '' : 's'} do{e.parts.count === 1 ? 'es' : ''}
          </li>
        )}
        {e?.system?.current && (
          <li>
            <Diamond /> The whole system: what it’s for, {e.system.features} features, key scenarios, a review of {e.system.review} points
          </li>
        )}
      </ul>
      {(missing.length > 0 || stale) && (
        <div className="enh-box">
          <strong>Since then:</strong>{' '}
          {missing.length > 0 &&
            `${missing.length} part${missing.length === 1 ? ' isn’t' : 's aren’t'} written about yet — added since, or not answered last time: ${missing.map(partName).join(', ')}. `}
          {stale && 'The architecture changed: the whole system is explained for an earlier one.'}
        </div>
      )}
      <AISwitch />
      <WhereLine where={props.where} onChange={props.onChange} />
      {can.update && <ForgetRow onForget={props.onForget} />}
      <div className="pop-actions enh-actions">
        <button className="link-btn" onClick={() => props.go({ screen: 'runs' })}>
          What was sent to AI →
        </button>
        <span className="enh-spacer" />
        {missing.length > 0 ? (
          <>
            <button className="btn btn-outline" onClick={() => props.onAgain()}>
              Enhance again…
            </button>
            <button className="btn btn-ink" onClick={() => props.onAgain(stale ? ['explain', 'interpret'] : ['explain'])}>
              Write about the {missing.length === 1 ? 'part' : `${missing.length} parts`} left
            </button>
          </>
        ) : (
          <>
            <button className="btn btn-outline" onClick={props.close}>
              Close
            </button>
            <button className="btn btn-ink" onClick={() => props.onAgain(stale ? ['interpret'] : undefined)}>
              {stale ? 'Explain the whole system again' : 'Enhance again…'}
            </button>
          </>
        )}
      </div>
    </Pop>
  )
}

/**
 * Remove the AI's work: what models wrote here goes — the descriptions, what each part does, the whole
 * system, the answers Ask and the plan check remember — and archdoc reads the project again, so its
 * next version has no AI in it. Free: nothing is sent. The facts and every version before stay, and
 * What was sent to AI keeps its record of what was sent and what it cost.
 */
function ForgetAI(props: { enhanced?: Enhanced; onCancel: () => void; onDone: () => void }) {
  const source = useSource()
  const { setShown } = useAIView()
  const [state, setState] = useState<{ busy?: boolean; error?: string }>({})
  const e = props.enhanced
  const parts = (n: number) => `${n} part${n === 1 ? '' : 's'}`
  const wrote: string[] = []
  if (e?.descriptions?.count) wrote.push(`the descriptions of ${parts(e.descriptions.count)}`)
  if (e?.parts?.count) wrote.push(`what ${parts(e.parts.count)} do${e.parts.count === 1 ? 'es' : ''}`)
  if (e?.system) wrote.push('the whole system')
  const said = wrote.length <= 1 ? wrote.join('') : `${wrote.slice(0, -1).join(', ')} and ${wrote[wrote.length - 1]}`
  const remove = async () => {
    setState({ busy: true })
    try {
      await source.act('/api/ai/forget')
      lookNow(source)
      // Nothing is left to hide: the switch goes back on, for the next enhancement.
      setShown(true)
      toast('Removed. These docs are from the code alone; Enhance asks anew.')
      props.onDone()
    } catch (err) {
      setState({ error: message(err) })
    }
  }
  return (
    <Pop onClose={props.onDone} title="Remove the AI’s work" sign="dia">
      {/* What it removes, what stays, and that it is free — and that the switch is the reversible choice. */}
      <div className="enh-forget-what">
        <Diamond />
        <strong>Removes what AI wrote here</strong>
        <span />
        <span>
          {said ? `${said}, and ` : ''}the answers Ask and <span className="nowrap">Did it build what I asked?</span> remember.
        </span>
      </div>
      <ul className="enh-forget-marks">
        <li>
          <span className="enh-mark ok" aria-hidden="true">
            ✓
          </span>
          Free: nothing is sent. archdoc reads the project again; its next version has no AI in it.
        </li>
        <li>
          <span className="enh-mark ok" aria-hidden="true">
            ✓
          </span>
          The facts and every version stay. What was sent to AI keeps its record of what was sent and what it cost.
        </li>
        <li>
          <span className="enh-mark warn" aria-hidden="true">
            !
          </span>
          There is no undo: enhancing again asks anew, and is paid again. To only set it aside, turn off Show the AI’s work.
        </li>
      </ul>
      {state.error && (
        <p className="pop-note" role="alert">
          {state.error}
        </p>
      )}
      <div className="pop-actions enh-actions">
        <span className="enh-spacer" />
        <button className="btn btn-outline" disabled={state.busy} onClick={props.onCancel}>
          Cancel
        </button>
        <button className="btn btn-ink" disabled={state.busy} onClick={() => void remove()}>
          {state.busy ? 'Removing…' : 'Remove the AI’s work'}
        </button>
      </div>
    </Pop>
  )
}

/** Remove the AI's work, on a row of its own under Where AI runs: an ink link, and what it does. */
function ForgetRow({ onForget }: { onForget: () => void }) {
  return (
    <div className="enh-forget-row">
      <button className="enh-forget-link" onClick={onForget}>
        Remove the AI’s work…
      </button>
      <span className="enh-sub">Back to the facts alone, free; Enhance asks anew.</span>
    </div>
  )
}

/** Running: what it is doing now, how long so far, and Stop. */
function Running(props: { updating?: Updating; where: AIWhere; onClose: () => void }) {
  const source = useSource()
  const [now, setNow] = useState(Date.now())
  const [stopping, setStopping] = useState<string | undefined>()
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(t)
  }, [])
  const u = props.updating
  const p = progressOf(u?.doing)
  const since = u?.since ? Math.max(0, Math.round((now - Date.parse(u.since)) / 1000)) : 0
  const took = since < 60 ? `${since} s` : `${Math.floor(since / 60)} min ${since % 60} s`
  const doing = u?.doing ? u.doing[0].toUpperCase() + u.doing.slice(1) : 'Starting'
  const local = props.where.choice?.where === 'local'
  return (
    <Pop onClose={props.onClose} title="Enhancing with AI" sign="dia">
      <p className="enh-strong">{doing}</p>
      <span className="enh-progress" aria-hidden="true">
        <span style={{ width: p ? `${Math.round((100 * p.n) / p.of)}%` : '30%' }} className={p ? '' : 'enh-ind'} />
      </span>
      <p className="enh-sub">
        {took} so far · {local ? `on this machine, with ${props.where.choice?.model}: nothing leaves it` : `online, with ${providerName(props.where.choice?.provider)}`}. Closing this doesn’t stop it: the band under the bar follows it.
      </p>
      <div className="pop-actions enh-actions">
        <span className="enh-spacer" />
        <button
          className="btn btn-outline"
          disabled={stopping === 'asking'}
          onClick={async () => {
            setStopping('asking')
            try {
              await source.act('/api/update/stop')
              lookNow(source)
            } catch (e) {
              setStopping(message(e))
            }
          }}
        >
          {stopping === 'asking' ? 'Stopping…' : 'Stop'}
        </button>
        <button className="btn btn-outline" onClick={props.onClose}>
          Close
        </button>
      </div>
      {stopping && stopping !== 'asking' && (
        <p className="pop-note" role="alert">
          {stopping}
        </p>
      )}
    </Pop>
  )
}

/** A command to type, with Copy — none for the key's line, whose value is the person's own. */
function Command(props: { text: string; copy?: boolean }) {
  const [copied, setCopied] = useState(false)
  return (
    <div className="enh-cmd">
      <span className="mono">{props.text}</span>
      {props.copy !== false && (
        <button className="link-btn" onClick={() => copyText(props.text).then(setCopied)}>
          {copied ? 'Copied' : 'Copy'}
        </button>
      )}
    </div>
  )
}

const gb = (bytes?: number) => (bytes ? `${Math.round(bytes / 1e9)} GB` : '')

/** Online with Claude when nothing else lists them: an engine from before there were providers. */
const claudeOnly = (key: boolean): AIProvider[] => [{ id: 'anthropic', name: 'Claude', company: 'Anthropic', key_var: 'ANTHROPIC_API_KEY', key, models: [] }]

/** What a provider's choice says under it: what it costs, where names and paths go, how good, how fast. */
function providerSub(p: AIProvider): string {
  if (p.id === 'anthropic') return 'About 1¢ · names and paths go to Anthropic · the best quality · seconds'
  return `Priced before anything is sent · names and paths go to ${p.company} · not yet measured against Claude · seconds`
}

/**
 * Where AI runs (the platform's docs/local-version.md §14.4, §18.3): online with Claude, OpenAI or
 * Gemini, or on this machine — each with what was found and its next step. A key is only ever said to be
 * found, by its variable; its value never reaches the app.
 */
function WhereAIRuns(props: { where: AIWhere; ready: boolean; onChosen: (w: AIWhere) => void; onLook: () => Promise<void>; onDone: () => void; doneLabel: string }) {
  const source = useSource()
  const [error, setError] = useState<string | undefined>()
  const c = props.where.choice
  const found = props.where.found
  const env = c?.by === 'environment'
  const servers = found?.servers ?? []
  const local = c?.where === 'local'
  const providers = found?.providers?.length ? found.providers : claudeOnly(!!found?.key)
  const chosen = local ? undefined : c?.provider || 'anthropic'

  const choose = async (where: 'online' | 'local', o: { provider?: string; url?: string; model?: string } = {}) => {
    setError(undefined)
    try {
      const r = await source.act<{ choice: AIWhere['choice']; ready: boolean }>('/api/ai/where', { where, ...o })
      props.onChosen({ ...props.where, choice: r.choice, ready: r.ready })
    } catch (e) {
      setError(message(e))
    }
  }
  const firstModel = servers.flatMap((s) => s.models.map((m) => ({ s, m })))[0]

  return (
    <>
      {!props.ready && <p className="enh-sub">AI isn’t set up on this machine yet. Choose where it runs; each says what it needs, and nothing is sent until you press Enhance.</p>}
      <div className="pop-q">Where AI runs</div>
      {env && (
        <p className="enh-box">
          {c?.var === 'ARCHDOC_PROVIDER'
            ? `Set in the terminal by ARCHDOC_PROVIDER: online with ${providerName(c.provider)}.`
            : `Set in the terminal by ${c?.url ? 'ARCHDOC_MODEL_URL' : 'ARCHDOC_MODEL'}: ${c?.model} at ${c?.url}.`}{' '}
          Unset it there, then run archdoc restart, to choose here.
        </p>
      )}
      {providers.map((p) => {
        const on = chosen === p.id
        const claude = p.id === 'anthropic'
        return (
          <div key={p.id} className={`enh-choice ${on ? 'on' : ''}`}>
            <label className="enh-radio">
              <input type="radio" name="enh-where" checked={on} disabled={env} onChange={() => void choose('online', { provider: p.id })} />
              <strong>Online — {p.name}</strong> {claude && <span className="enh-tag">recommended</span>}
            </label>
            {p.key ? (
              <p className="enh-ok">✓ {p.key_var} found</p>
            ) : on ? (
              <>
                <p className="enh-sub">No key. Set {p.key_var} in a terminal, then run archdoc restart there.</p>
                <Command text={`export ${p.key_var}=…`} copy={false} />
                <Command text="archdoc restart" />
              </>
            ) : (
              <p className="enh-sub">No key — set {p.key_var} in a terminal, then archdoc restart.</p>
            )}
            {on &&
              !claude &&
              p.models.map((m, i) => (
                <label key={m.name} className="enh-radio enh-model-row">
                  <input
                    type="radio"
                    name={`enh-model-${p.id}`}
                    checked={(c?.model || p.models[0]?.name) === m.name}
                    disabled={env}
                    onChange={() => void choose('online', { provider: p.id, model: i === 0 ? '' : m.name })}
                  />
                  <span className="mono">{m.name}</span>
                  <span className="enh-muted">{[i === 0 ? 'default' : 'stronger', m.note].filter(Boolean).join(' · ')}</span>
                </label>
              ))}
            <p className="enh-sub">{providerSub(p)}</p>
            {on && p.id === 'gemini' && <p className="enh-sub">On Gemini’s free tier Google may use what it’s sent to improve its products; with billing on, it doesn’t.</p>}
          </div>
        )
      })}
      <div className={`enh-choice ${local ? 'on' : ''}`}>
        <label className="enh-radio">
          <input
            type="radio"
            name="enh-where"
            checked={local}
            disabled={env || !firstModel}
            onChange={() => firstModel && void choose('local', { url: firstModel.s.url, model: firstModel.m.name })}
          />
          <strong>On this machine</strong>
        </label>
        {servers.length === 0 && (
          <>
            <p className="enh-sub">Nothing found. Install Ollama (ollama.com), then:</p>
            <Command text="ollama pull gpt-oss:20b" />
          </>
        )}
        {servers.map((s) => (
          <div key={s.kind}>
            <p className="enh-ok">✓ {s.name} running</p>
            {s.models.length === 0 && (
              <>
                <p className="enh-sub">It has no model yet:</p>
                <Command text={s.kind === 'ollama' ? 'ollama pull gpt-oss:20b' : 'Download a model in LM Studio'} copy={s.kind === 'ollama'} />
              </>
            )}
            {s.models.map((m) => (
              <label key={m.name} className="enh-radio enh-model-row">
                <input
                  type="radio"
                  name="enh-model"
                  checked={local && c?.url === s.url && c?.model === m.name}
                  disabled={env}
                  onChange={() => void choose('local', { url: s.url, model: m.name })}
                />
                <span className="mono">{m.name}</span>
                <span className="enh-muted">{[m.note, gb(m.bytes)].filter(Boolean).join(' · ')}</span>
              </label>
            ))}
          </div>
        ))}
        <p className="enh-sub">Free · nothing leaves · rougher: plainer writing, more claims the facts don’t support, weak on a large project · 1–7 minutes</p>
      </div>
      <p className="enh-sub">A key is looked for in the order shown. Ollama and LM Studio are found the same way. Your choice is remembered for this machine.</p>
      {error && (
        <p className="pop-note" role="alert">
          {error}
        </p>
      )}
      <div className="pop-actions enh-actions">
        <button className="link-btn" onClick={() => void props.onLook()}>
          Look again
        </button>
        <span className="enh-spacer" />
        <button className="btn btn-outline" onClick={props.onDone}>
          {props.doneLabel}
        </button>
      </div>
    </>
  )
}

/**
 * Home's notice, the first time (§14.2): these docs come from the code alone, and the button adds the
 * rest. After a run that stopped part-way it says what was written and what wasn't. On this machine
 * only, and gone once the whole system is explained.
 */
export function FirstNotice() {
  const can = useCapabilities()
  const e = useEnhanced()
  if (!can.update || !e || e.system?.current) return null
  const parts = e.parts?.count ?? 0
  const desc = e.descriptions?.count ?? 0
  return (
    <div className="enh-notice" role="note">
      <Diamond />
      <div>
        {enhancedAny(e) ? (
          <>
            <strong>The whole system isn’t explained for this architecture.</strong>
            <span>
              AI wrote {[desc ? `descriptions of ${desc} parts` : '', parts ? `what ${parts} parts do` : ''].filter(Boolean).join(' and ')}; what the system is for, its
              features, key scenarios and a review are missing. <strong>Enhance with AI</strong>, at the top, writes them.
            </span>
          </>
        ) : (
          <>
            <strong>These docs come from the code alone.</strong>
            <span>
              AI adds what the code can’t say — what the system is for, its features, key scenarios and a review — with <strong>Enhance with AI</strong>, at the top.
            </span>
          </>
        )}
      </div>
    </div>
  )
}

// ——— On the platform (local-version §15.5, §15.8) ———

/** What the AI did with a version on the platform, as its endpoint says; for Admins and Owners, the month too. */
export interface PlatformAI {
  /** not_asked: read free, its AI waiting for someone to press Enhance with AI (decisions, 28 Nov). */
  state: 'enhanced' | 'running' | 'not_asked' | 'month' | 'paused' | 'failed'
  models?: string | null
  at?: string | null
  why?: string | null
  month?: { spent: number; limit: number; used_up: boolean; resets: string; paused_until?: string | null }
  can_explain?: boolean
  /** For Admins and Owners of a private project: Enhance again — every part and the whole system asked anew. */
  can_again?: boolean
  /** What the version's AI cost, in US dollars. */
  cost?: number | null
  back?: string
}

/** Opens Enhance with AI from anywhere on the page — the strip's Details. */
export const enhanceEvent = 'archdoc:enhance-with-ai'
export const openEnhance = () => window.dispatchEvent(new Event(enhanceEvent))

const platformCache = new Map<string, { at: number; ai?: PlatformAI; listeners: Set<(a?: PlatformAI) => void> }>()

/** A version's AI on the platform; undefined on this machine, on a published site, or until it is read. */
export function usePlatformAI(version: number | null): PlatformAI | undefined {
  const source = useSource()
  const can = useCapabilities()
  const key = String(version ?? 'latest')
  const [ai, setAI] = useState<PlatformAI | undefined>(() => platformCache.get(key)?.ai)
  useEffect(() => {
    if (can.update || can.place !== 'hosted') return
    let c = platformCache.get(key)
    if (!c) {
      c = { at: 0, listeners: new Set() }
      platformCache.set(key, c)
    }
    const entry = c
    entry.listeners.add(setAI)
    const look = () =>
      source
        .get(`/api/ai/version${version ? `?version=${version}` : ''}`)
        .then((r) => r.json())
        .then(
          (a: PlatformAI) => {
            entry.ai = a
            entry.at = Date.now()
            entry.listeners.forEach((l) => l(a))
          },
          () => undefined,
        )
    if (Date.now() - entry.at > 2000) void look()
    // Being written: asked again until it is done.
    const t = window.setInterval(() => entry.ai?.state === 'running' && void look(), 5000)
    return () => {
      entry.listeners.delete(setAI)
      clearInterval(t)
    }
  }, [can.update, can.place, source, key, version])
  return ai
}

/** Why a version has no AI, in one sentence. */
export function notEnhancedWhy(ai: PlatformAI): string {
  if (ai.state === 'not_asked') return 'no one has asked for its AI yet.'
  const back = ai.back ?? ai.month?.resets
  if (ai.state === 'month') return `the organisation’s AI for the month is used up${back ? `; back on ${day(back)}` : ''}.`
  if (ai.state === 'paused') return `archdoc’s AI is paused for the day${back ? `; back at ${new Date(back).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })}` : ''}.`
  return `explaining this version failed${ai.why ? ` — ${ai.why.replace(/^not explained:\s*/, '')}` : ''}.`
}

const dollarsOf = (n: number) => `$${n.toFixed(2)}`

/** What was sent to AI for the version, as the explanation records it: each call, its model, its tokens and cost. */
function PlatformSent(props: { it?: Interpretation }) {
  const calls = props.it?.calls ?? []
  const total = calls.reduce((n, c) => n + c.cost, 0)
  const known = calls.every((c) => c.cost_known)
  // One line a stage: a feature or a scenario is asked one at a time, so they add up.
  const stages: { stage: string; models: Set<string>; n: number; tokens: number; cost: number; known: boolean }[] = []
  for (const c of calls) {
    let g = stages.find((x) => x.stage === c.stage)
    if (!g) stages.push((g = { stage: c.stage, models: new Set(), n: 0, tokens: 0, cost: 0, known: true }))
    g.models.add(shortModel(c.model))
    g.n++
    g.tokens += c.input_tokens + c.output_tokens
    g.cost += c.cost
    g.known &&= c.cost_known
  }
  return (
    <>
      <p className="enh-strong">What was sent to AI</p>
      <p className="enh-sub">
        This version’s names, paths, the code’s own summaries and short excerpts — its conditions, tests’ names, README and docs, never a file whole — sent to Anthropic, from archdoc.
      </p>
      <ul className="enh-sent">
        {stages.map((g) => (
          <li key={g.stage}>
            <span>
              {stageName(g.stage)}
              {g.n > 1 ? ` · ${g.n} asks` : ''}
            </span>
            <span className="enh-muted mono">
              {[...g.models].join(', ')} · {g.tokens.toLocaleString()} tokens{g.known ? ` · $${g.cost.toFixed(3)}` : ''}
            </span>
          </li>
        ))}
      </ul>
      <p className="enh-sub">
        {known ? `Explaining the whole system cost $${total.toFixed(3)}` : 'Explaining the whole system'}; the descriptions and what each part does are asked apart, and counted in the version’s cost.
      </p>
    </>
  )
}

const STAGES: Record<string, string> = {
  group: 'Grouping: concepts, areas, processes',
  write: 'What the system is for, and its review',
  feature: 'The features',
  scenario: 'The key scenarios',
  check: 'The check of what it wrote',
}

const stageName = (s: string) => STAGES[s] ?? s.charAt(0).toUpperCase() + s.slice(1).split('_').join(' ')

/**
 * Show the AI's work: on, the documentation with what AI wrote; off, as read from the code alone. What AI
 * wrote is kept either way, and back at once, free (aiview.tsx).
 */
function AISwitch() {
  const { shown, setShown } = useAIView()
  const flip = () => {
    setShown(!shown)
    toast(shown ? 'The AI’s work is hidden. It is kept, and back at once' : 'The AI’s work is shown again')
  }
  return (
    <div className="enh-switch">
      <button className={`switch ${shown ? 'on' : ''}`} role="switch" aria-checked={shown} aria-label="Show the AI’s work" onClick={flip}>
        <span aria-hidden="true" />
      </button>
      <strong>
        Show the AI’s work <span className="enh-switch-state">· {shown ? 'on' : 'off'}</span>
      </strong>
      <span />
      <span className="enh-sub">
        {shown
          ? 'Off, these docs read as from the code alone. What AI wrote is kept, and back at once — nothing is asked again.'
          : 'Hidden: these docs read as from the code alone. What AI wrote is kept; on shows it again, free.'}
      </span>
    </div>
  )
}

/** The button on the platform: what the AI did with the version on screen, and Explain now for those who may. */
function PlatformButton(props: { ai?: PlatformAI; it?: Interpretation; version: number | null; open: boolean; onToggle: () => void; onClose: () => void }) {
  const can = useCapabilities()
  const source = useSource()
  const raw = useRawSource()
  const { shown } = useAIView()
  const [asked, setAsked] = useState<{ sending?: boolean; error?: string; done?: boolean }>({})
  const [view, setView] = useState<'main' | 'sent' | 'again'>('main')
  const ai = props.ai
  // The box reads the AI's work as it is, shown or hidden: the explanation, and — open — the model.
  const q = props.version ? `?version=${props.version}` : ''
  const [rawIt, setRawIt] = useState<Interpretation>()
  useEffect(() => {
    let live = true
    raw.get(`/api/interpretation${q}`).then((r) => r.json()).then(
      (x: Interpretation) => live && setRawIt(x),
      () => live && setRawIt(undefined),
    )
    return () => {
      live = false
    }
  }, [raw, q, ai?.state])
  const [model, setModel] = useState<Model>()
  useEffect(() => {
    if (!props.open) return
    let live = true
    raw.get(`/api/model${q}`).then((r) => r.json()).then(
      (x: { model?: Model } & Model) => live && setModel(x.model ?? x),
      () => undefined,
    )
    return () => {
      live = false
    }
  }, [raw, q, props.open])
  const it = props.it ?? rawIt
  // What it wrote, counted from the model as it is: the descriptions a model wrote, the parts it explained.
  const wrote = {
    descriptions: (model?.nodes ?? []).filter((n) => n.description_provenance?.origin === 'model').length,
    parts: new Set((model?.explanations ?? []).filter((x) => x.provenance?.origin === 'model').map((x) => x.element)).size,
  }
  const cost = ai?.cost ?? (it?.cost_known ? it.cost : undefined) ?? undefined
  // Asked for, and now written: the page read what was there before, so it offers to read it again.
  const was = useRef<PlatformAI['state'] | undefined>(undefined)
  const [written, setWritten] = useState(false)
  useEffect(() => {
    if (was.current === 'running' && ai?.state === 'enhanced') setWritten(true)
    was.current = ai?.state
  }, [ai?.state])
  // Where the platform does not say — a published site — the explanation alone tells.
  const state: PlatformAI['state'] | undefined = ai?.state ?? (it ? 'enhanced' : undefined)
  if (!state) return null
  const by = ai?.models?.split(', ')[0] || it?.calls?.map((c) => c.model).find(Boolean)
  const manages = ai?.month !== undefined
  const notAsked = state === 'not_asked'
  const failedFace = state === 'failed' && manages
  const quietNo = state === 'month' || state === 'paused' || (state === 'failed' && !manages)
  const label =
    state === 'enhanced' && !shown ? (
      'AI hidden'
    ) : state === 'enhanced' ? (
      <>
        Enhanced · <span className="enh-model">{shortModel(by)}</span>
      </>
    ) : state === 'running' ? (
      'Enhancing…'
    ) : failedFace ? (
      'Enhancing failed'
    ) : notAsked ? (
      'Enhance with AI'
    ) : (
      'Not enhanced'
    )
  const explainNow = async (again = false) => {
    setAsked({ sending: true })
    try {
      await source.act('/api/ai/explain', { version: props.version, again })
      setView('main')
      setAsked({ done: true })
      platformCache.forEach((c) => (c.at = 0))
      // Read the state at once: it is being written now, and the button follows it until it is done.
      const key = String(props.version ?? 'latest')
      const a: PlatformAI = await (await source.get(`/api/ai/version${props.version ? `?version=${props.version}` : ''}`)).json()
      const c = platformCache.get(key)
      if (c) {
        c.ai = a
        c.at = Date.now()
        c.listeners.forEach((l) => l(a))
      }
    } catch (e) {
      setAsked({ error: message(e) })
    }
  }
  return (
    <div className="pop-anchor enh-anchor">
      <button className={`btn ${notAsked ? 'btn-ink' : 'btn-outline'} enh-btn ${failedFace ? 'enh-fail' : ''} ${props.open ? 'on' : ''}`} onClick={props.onToggle} aria-expanded={props.open}>
        {failedFace ? <span className="enh-warn" aria-hidden="true">⚠</span> : quietNo ? <span className="enh-square" aria-hidden="true" /> : notAsked ? <Sparkle /> : <Diamond hid={state === 'enhanced' && !shown} />}
        <span className="enh-label">{label}</span>
        {state === 'running' && (
          <span className="enh-bar" aria-hidden="true">
            <span className="enh-ind" style={{ width: '30%' }} />
          </span>
        )}
      </button>
      {props.open && (
        <div className="pop enh-pop" role="dialog" aria-label="Enhance with AI">
          <PopHead
            title={state === 'enhanced' ? 'Enhanced with AI' : state === 'running' ? 'Being enhanced' : failedFace ? 'Enhancing failed' : notAsked ? 'Enhance with AI' : 'Not enhanced'}
            sign={state === 'enhanced' ? 'dia' : notAsked ? 'spk' : 'none'}
            onClose={props.onClose}
          />
          {notAsked && (
            <>
              <p className="enh-strong">These docs come from the code alone, and every fact in them is proven.</p>
              <p className="enh-sub">
                Enhance with AI writes what the code can’t say: what each part is for and does, the features, key scenarios and a review — each sentence citing the
                facts it rests on, and marked wherever it shows.
              </p>
              {!ai?.can_explain && (
                <p className="enh-sub">
                  {can.private && !manages
                    ? 'An Admin or Owner of the organisation can enhance it.'
                    : ai?.back
                      ? `archdoc’s AI is paused for now; back ${day(ai.back)}.`
                      : manages && ai?.month?.used_up
                        ? `The organisation’s AI for the month is used up; back on ${day(ai.month.resets)}.`
                        : 'It can’t be asked for just now.'}
                </p>
              )}
            </>
          )}
          {state === 'enhanced' && view === 'main' && (
            <>
              <p className="enh-strong">
                Enhanced with AI by {shortModel(by)}, online
                {ai?.at ? ` · ${day(ai.at)}` : ''}
                {cost !== undefined ? ` · $${cost.toFixed(3)}` : ''}.
              </p>
              <div className="pop-q">What it wrote</div>
              <ul className="enh-wrote">
                {wrote.descriptions > 0 && (
                  <li>
                    <Diamond /> Descriptions of {wrote.descriptions} part{wrote.descriptions === 1 ? '' : 's'}
                  </li>
                )}
                {wrote.parts > 0 && (
                  <li>
                    <Diamond /> What {wrote.parts} part{wrote.parts === 1 ? '' : 's'} do{wrote.parts === 1 ? 'es' : ''}
                  </li>
                )}
                {!model && (
                  <li>
                    <Diamond /> Descriptions of the parts, and what each part does
                  </li>
                )}
                {it && (
                  <li>
                    <Diamond /> The whole system: what it’s for, {it.features.length} features, key scenarios, a review of {it.review?.length ?? 0} points
                  </li>
                )}
              </ul>
              <AISwitch />
            </>
          )}
          {state === 'enhanced' && view === 'sent' && <PlatformSent it={it} />}
          {state === 'enhanced' && view === 'again' && (
            <>
              <p className="enh-strong">Ask AI anew for this version?</p>
              <p className="enh-sub">
                Every part, and the whole system, is written again from the start; what it writes replaces what is here. Until it is done the page reads as it is now.
              </p>
            </>
          )}
          {state === 'running' && <p className="enh-sub">What AI writes appears when it’s done. Everything proven is here already.</p>}
          {(quietNo || failedFace) && (
            <div className={failedFace ? 'enh-warning' : 'enh-box'} role={failedFace ? 'alert' : undefined}>
              {failedFace && <span aria-hidden="true">⚠</span>}
              <div>
                <strong>{notEnhancedWhy(ai!)[0].toUpperCase() + notEnhancedWhy(ai!).slice(1)}</strong>
                <span className="enh-sub">
                  {state === 'failed' ? 'Nothing was written, and it cost nothing. ' : ''}
                  {state === 'failed' && !manages && can.private ? 'An Admin or Owner can explain it now. ' : ''}
                  Everything proven is here.
                </span>
              </div>
            </div>
          )}
          {(ai?.can_explain || view === 'again') && !asked.done && (
            <div className="enh-box enh-sends">
              <span aria-hidden="true">⇥</span>
              <span>
                Sends this version’s names, paths, the code’s own summaries and short excerpts — its conditions, tests’ names, README and docs, never a file whole — to Anthropic, from archdoc.
                <span className="enh-sub">
                  About 1¢ · a minute or two · {can.private ? 'counted against the month' : 'archdoc pays, within its day of AI'} <span className="enh-estimate">estimate</span>
                </span>
              </span>
            </div>
          )}
          {ai?.month && (
            <div className="enh-where">
              <span className="enh-muted">This month</span>
              <strong>
                {dollarsOf(ai.month.spent)} of {dollarsOf(ai.month.limit)}
              </strong>
              <span className="enh-muted">
                {ai.month.used_up ? `used up · back on ${day(ai.month.resets)}` : `${dollarsOf(Math.max(0, ai.month.limit - ai.month.spent))} left`}
              </span>
            </div>
          )}
          {!manages && !notAsked && (
            <p className="enh-sub">
              {can.private
                ? 'A version is read free; an Admin or Owner enhances it with AI when they choose, within the organisation’s month.'
                : 'A version is read free; anyone can enhance it with AI, and archdoc pays, within its day of AI.'}
            </p>
          )}
          {asked.done && state !== 'enhanced' && <p className="enh-sub">Asked: the version reads as being enhanced until it is done — a minute or two.</p>}
          {written && (
            <p className="enh-sub">
              Done.{' '}
              <button className="link-btn" onClick={() => location.reload()}>
                Reload to read what it wrote
              </button>
            </p>
          )}
          {asked.error && (
            <p className="pop-note" role="alert">
              {asked.error}
            </p>
          )}
          <div className="pop-actions enh-actions">
            {state === 'enhanced' && view === 'main' && !!it?.calls?.length && (
              <button className="link-btn" onClick={() => setView('sent')}>
                What was sent to AI →
              </button>
            )}
            {view !== 'main' && (
              <button className="link-btn" onClick={() => setView('main')}>
                ← Back
              </button>
            )}
            <span className="enh-spacer" />
            <button className="btn btn-outline" onClick={view === 'again' ? () => setView('main') : props.onClose}>
              {view === 'again' ? 'Cancel' : 'Close'}
            </button>
            {ai?.can_explain && !asked.done && (
              <button className="btn btn-ink" disabled={asked.sending} onClick={() => void explainNow()}>
                <Sparkle /> {notAsked ? 'Enhance' : 'Explain now'}
              </button>
            )}
            {state === 'enhanced' && ai?.can_again && view === 'main' && !asked.done && (
              <button className="btn btn-ink" onClick={() => setView('again')}>
                Enhance again…
              </button>
            )}
            {view === 'again' && !asked.done && (
              <button className="btn btn-ink" disabled={asked.sending} onClick={() => void explainNow(true)}>
                <Sparkle /> {asked.sending ? 'Asking…' : 'Enhance again'}
              </button>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
