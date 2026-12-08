import { aiHint, useEnhanced } from '../../shell/Enhance'
import { useEffect, useMemo, useRef, useState } from 'react'
import type { Interpretation, Model, ModelResponse, Scenario, SceneResponse, Summary, Version } from '../../api'
import { useApi } from '../../api'
import type { Route } from '../../route'
import { levelName } from '../../route'
import { Failure, Loading, TruthMark } from '../../ui/marks'
import { useCapabilities } from '../../source'
import { hiddenWhy } from '../../aiwork'
import { ViewDiagram } from '../explorer/ViewDiagram'
import { PartsMap } from '../../ui/PartsMap'
import { askIt } from '../../shell/ask'
import { ReturnVisit } from '../home/ReturnVisit'
import { PathStrip } from './Processes'
import type { Highlight } from '../explorer/scene'
import { buildSequence, playedArrows, settle } from '../../sequence'
import {
  boxesOfAll,
  featureFacts,
  citeTarget,
  featureSlugs,
  scenarioAt,
  scenarioReach,
  scenarioSlugs,
  stepSplit,
  stepsLine,
} from '../../explain'

// The views that explain (platform-surface §16–17; app-design-screens §2, §8, §9): the tour of a
// first visit, the review, features by purpose, scenarios read three ways, and the C4 dynamic
// diagram. Each reads the explanation the engine stored and the facts it cites — nothing is drawn the
// explanation did not write — and every block a model wrote carries its mark.

type Go = (r: Partial<Route>, o?: { keep?: boolean; replace?: boolean }) => void

const q = (version: number | null) => (version ? `?version=${version}` : '')
const qa = (version: number | null) => (version ? `&version=${version}` : '')

/**
 * A claim's mark, and the line that says what it is: written by AI from the facts, each one cited.
 * Pointing at it says which model, where and when (§14.9): "Written by AI · gpt-oss:20b, on this
 * machine · 24 Nov".
 */
export function AIMark({ line, by }: { line?: string; by?: string }) {
  const enhanced = useEnhanced()
  return (
    <span className="written-by-ai" title={by ? aiHint(by, enhanced?.history) : undefined}>
      <TruthMark state="interpreted" /> {line ?? 'Written by AI from the facts'}
    </span>
  )
}

/** A claim's citations, each opening what it names. An ID that names nothing here is left out. */
export function Cites({ ids, model, it, go }: { ids: string[]; model: Model; it: Interpretation; go: Go }) {
  const shown = ids.map((id) => ({ id, t: citeTarget(id, model, it) })).filter((c) => c.t)
  if (!shown.length) return null
  return (
    <span className="cites" aria-label="What this rests on">
      {shown.map(({ id, t }) =>
        t!.to ? (
          <button key={id} className="cite-chip" title={t!.title ?? id} onClick={() => go(t!.to!)}>
            {t!.label}
          </button>
        ) : (
          <span key={id} className="cite-chip" title={t!.title ?? id}>
            {t!.label}
          </span>
        ),
      )}
    </span>
  )
}

/**
 * A version with no explanation (§4.8, the state without AI): why, in one sentence, and that what
 * archdoc proves stands without it. Locally it names the button that explains it, Enhance with AI — the
 * one place AI is started (§14.1).
 */
export function NotExplained({ why, go, onFeatures }: { why?: string; go: Go; onFeatures?: boolean }) {
  const can = useCapabilities()
  // Show the AI's work, off: the explanation is there, and hidden — said once, the way back with it.
  const hidden = why === hiddenWhy
  const plain = hidden
    ? 'The AI’s work is hidden: this reads as from the code alone, and every fact in it is proven. Enhance with AI, at the top, shows it again.'
    : !why || /not explained —/.test(why)
      ? 'This version isn’t enhanced.'
      : why[0].toUpperCase() + why.slice(1) + (why.endsWith('.') ? '' : '.')
  return (
    <div className="not-explained" role="note">
      <TruthMark state="proven" />
      <span>
        {plain}
        {!hidden && ' Everything here is proven from the code; the explanations written by AI are absent.'}
        {!hidden && can.update && (!why || /Enhance with AI/.test(why)) && (
          <>
            {' '}
            <strong>Enhance with AI</strong>, at the top, writes it.
          </>
        )}{' '}
        {!onFeatures && (
          <button className="link-btn" onClick={() => go({ screen: 'features' })}>
            What it does, from the facts →
          </button>
        )}
      </span>
    </div>
  )
}

function useFacts(version: number | null) {
  const m = useApi<ModelResponse>(`/api/model${q(version)}`)
  const scene = useApi<SceneResponse>(`/api/scene?view=container${qa(version)}`)
  return { model: m.data?.model, scene: scene.data, error: m.error ?? scene.error }
}

// ——— Home, a first visit: the tour ———

const tourParts = ['What is it?', 'What is it for?', 'What happens when…?', 'What should you know?']

/** Home's first visit (app-design-screens §2): the explanation in four parts, under a strip that follows the page. */
export function Tour(props: { it: Interpretation; summary: Summary; version: number | null; go: Go; seen?: number; versions: Version[] }) {
  const { it, go } = props
  const { model, scene, error } = useFacts(props.version)
  const can = useCapabilities()
  const refs = useRef<(HTMLElement | null)[]>([])
  const strip = useRef<HTMLElement | null>(null)
  const [at, setAt] = useState(0)
  const [picked, setPicked] = useState(0)
  // The current part is the last whose top has passed under the strip; at the page's end, the last
  // part, which may be too short ever to reach it.
  useEffect(() => {
    const on = () => {
      const edge = (strip.current?.getBoundingClientRect().bottom ?? 0) + 24
      let i = 0
      let last = 0
      refs.current.forEach((el, j) => {
        if (!el) return
        last = j
        if (el.getBoundingClientRect().top <= edge) i = j
      })
      const page = strip.current?.closest('.shell-main')
      if (page && page.scrollTop > 0 && page.scrollTop + page.clientHeight >= page.scrollHeight - 2) i = last
      setAt(i)
    }
    on()
    window.addEventListener('scroll', on, true)
    return () => window.removeEventListener('scroll', on, true)
  }, [])
  if (error) return <Failure error={error} />
  if (!model || !scene) return <Loading q="What is this?" what="its explanation" />

  const name = props.summary.name
  const features = it.features ?? []
  const scenarios = it.scenarios ?? []
  const review = it.review ?? []
  const shown = features.slice(0, 5)
  const f = shown[picked]
  const boxes = (scene.model.nodes ?? []).filter((n) => ['application', 'datastore', 'queue'].includes(n.kind))
  const fLit = f ? boxesOfAll(featureFacts(f, model), model) : []
  const used = boxes.filter((b) => fLit.includes(b.id)).length
  const busiest = boxes
    .filter((b) => b.kind === 'application')
    .map((b) => ({ b, n: features.filter((x) => boxesOfAll(featureFacts(x, model), model).includes(b.id)).length }))
    .sort((a, b) => b.n - a.n)[0]?.b
  // Three questions to ask it (Nav F, Home): AI answers two where it can be asked; the third is the
  // busiest part's, read from the code. Without AI, each opens where the facts answer it.
  const asks: { l: string; go: () => void }[] = [
    { l: 'Where is the data kept?', go: can.ask ? () => askIt('Where is the data kept?') : () => go({ screen: 'data' }) },
    ...(busiest ? [{ l: `What happens if ${busiest.name} is down?`, go: () => go({ screen: 'part', focus: busiest.id, question: 'down' }) }] : []),
    { l: 'What does it send outside?', go: can.ask ? () => askIt('What does it send outside?') : () => go({ screen: 'overview' }) },
  ]
  const parts = [
    ...(features.length ? [1] : []),
    ...(scenarios.length ? [2] : []),
    ...(review.length ? [3] : []),
  ]
  const order = [0, ...parts]

  return (
    <>
      <nav className="tour-strip" aria-label="The tour" ref={strip}>
        <div className="tour-strip-in">
          <span className="tour-strip-name">The tour</span>
          {order.map((p, i) => (
            <button
              key={p}
              className={`tour-step ${i === at ? 'on' : ''} ${i < at ? 'done' : ''}`}
              aria-current={i === at ? 'step' : undefined}
              onClick={() => refs.current[i]?.scrollIntoView({ behavior: 'smooth', block: 'start' })}
            >
              <span className="tour-n">{i + 1}</span> {tourParts[p]}
            </button>
          ))}
          <span className="tour-time muted">about three minutes</span>
        </div>
      </nav>
      <div className="reading tour">
        <h1 className="visually-hidden">{name}</h1>
        {props.seen !== undefined && props.version === null && <ReturnVisit seen={props.seen} versions={props.versions} go={go} />}

        <section ref={(el) => void (refs.current[0] = el)} className="tour-part">
          <div className="page-q">1 · What is it?</div>
          <p className="tour-thesis interp-sentence">{it.thesis.text}</p>
          <Cites ids={it.thesis.cites ?? []} model={model} it={it} go={go} />
          <div className="tour-mark">
            <AIMark line="Written by AI from the facts · every sentence opens onto what it rests on" by={it.calls?.at(-1)?.model} />
            <button className="link-btn" onClick={() => go({ screen: 'written' })}>
              How much can you trust it? →
            </button>
          </div>
          {asks.length > 0 && (
            <div className="tour-ask">
              <span>Or ask it something:</span>
              {asks.map((a) => (
                <button key={a.l} className="tour-ask-q" onClick={a.go}>
                  {a.l}
                </button>
              ))}
            </div>
          )}
        </section>

        {features.length > 0 && (
          <section ref={(el) => void (refs.current[order.indexOf(1)] = el)} className="tour-part">
            <div className="page-q">{order.indexOf(1) + 1} · What is it for?</div>
            <p className="tour-say">Pick a feature to see which parts of {name} it uses.</p>
            <div className="tour-features">
              <ul className="tour-feature-list">
                {shown.map((x, i) => (
                  <li key={x.name + i}>
                    <button className={`tour-feature ${i === picked ? 'on' : ''}`} aria-pressed={i === picked} onClick={() => setPicked(i)}>
                      <span className="tour-feature-name">{x.name}</span>
                      <span className="tour-feature-says">{x.says}</span>
                    </button>
                  </li>
                ))}
                <li>
                  <button className="tour-feature-all" onClick={() => go({ screen: 'features' })}>
                    All {features.length} features →
                  </button>
                </li>
              </ul>
              <div className="tour-map">
                <PartsMap model={scene.model} lit={new Set(fLit)} label={f ? `The parts ${f.name} uses, lit` : undefined} />
                {f && (
                  <p className="tour-map-line">
                    <span>
                      <em>{f.name}</em> uses {used} of the {boxes.length} parts.
                    </span>
                    <button className="link-btn" onClick={() => go({ screen: 'feature', focus: featureSlugs(it)[picked] })}>
                      Open the feature →
                    </button>
                  </p>
                )}
              </div>
            </div>
          </section>
        )}

        {scenarios.length > 0 && (
          <section ref={(el) => void (refs.current[order.indexOf(2)] = el)} className="tour-part">
            <div className="page-q">{order.indexOf(2) + 1} · What happens when…?</div>
            <p className="tour-say">
              {scenarios.length === 1 ? 'One story explains' : `${scenarios.length} stories explain`} how {name} works. Play one and watch it cross the parts, step by step.
            </p>
            <ScenarioCards it={it} model={model} go={go} />
          </section>
        )}

        {review.length > 0 && (
          <section ref={(el) => void (refs.current[order.indexOf(3)] = el)} className="tour-part">
            <div className="page-q">{order.indexOf(3) + 1} · What should you know?</div>
            <p className="tour-say">What an architect would point out, reading the same facts.</p>
            <Points points={review.slice(0, 3)} model={model} it={it} go={go} />
            {review.length > 3 && (
              <button className="link-btn" onClick={() => go({ screen: 'review' })}>
                All {review.length} points →
              </button>
            )}
          </section>
        )}

        <section className="tour-close">
          <p className="tour-say">
            That is {name}, in {order.length} {order.length === 1 ? 'part' : 'parts'}.
          </p>
          <p className="tour-close-line">The next time you open it, this page starts with what changed since today.</p>
          <div className="tour-doors">
            <button className="btn btn-ink" onClick={() => go({ screen: 'architecture', level: 'container' })}>
              See the architecture, as C4 →
            </button>
            <button className="btn btn-outline" onClick={() => go({ screen: 'reference' })}>
              Every part, in Reference →
            </button>
            <button className="btn btn-outline" onClick={() => go({ screen: 'unread' })}>
              What archdoc couldn’t read, or the AI write →
            </button>
          </div>
        </section>
      </div>
    </>
  )
}

/** Review points, each tagged Observation or Question, with what it rests on. */
function Points({ points, model, it, go }: { points: NonNullable<Interpretation['review']>; model: Model; it: Interpretation; go: Go }) {
  return (
    <ol className="points">
      {points.map((p, i) => (
        <li key={i} className="point">
          <span className={`point-kind ${p.kind}`}>{p.kind === 'question' ? 'Question' : 'Observation'}</span>
          <span>
            <span className="interp-sentence">{p.text}</span> <Cites ids={p.cites} model={model} it={it} go={go} />
          </span>
        </li>
      ))}
    </ol>
  )
}

// ——— The review ———

/** Home › What an architect would point out (app-design.md §10, point 10): the whole review. */
export function Review(props: { it?: Interpretation; missing?: string; version: number | null; go: Go }) {
  const { model, error } = useFacts(props.version)
  if (!props.it) return <ExplainedState q="What should you know?" missing={props.missing} go={props.go} />
  if (error) return <Failure error={error} />
  if (!model) return <Loading q="What should you know?" what="the review" />
  const review = props.it.review ?? []
  const questions = review.filter((p) => p.kind === 'question').length
  return (
    <div className="reading">
      <div className="page-q">What should you know?</div>
      <h1 className="page-title">What an architect would point out</h1>
      <p className="lede">
        {review.length} {review.length === 1 ? 'point' : 'points'}, reading the same facts: {review.length - questions} the facts show, {questions} they cannot settle.
      </p>
      <AIMark line="Written by AI from the facts · each point names what it rests on" by={props.it?.calls?.at(-1)?.model} />
      <Points points={review} model={model} it={props.it} go={props.go} />
    </div>
  )
}

/** A view that needs the explanation, where there is none — or while it is read. */
function ExplainedState({ q: question, missing, go }: { q: string; missing?: string; go: Go }) {
  if (missing === undefined) return <Loading q={question} what="its explanation" />
  return (
    <div className="reading">
      <div className="page-q">{question}</div>
      <NotExplained why={missing} go={go} />
    </div>
  )
}

// ——— Scenarios ———

/** The play glyph on a Play it button (Nav F). */
export function PlayGlyph() {
  return (
    <svg aria-hidden="true" width="11" height="11" viewBox="0 0 14 14" fill="currentColor">
      <path d="M3 1.5l9 5.5-9 5.5z" />
    </svg>
  )
}

function Dots({ s, at, onPick }: { s: Scenario; at?: number; onPick?: (i: number) => void }) {
  const first = s.steps.findIndex((x) => x.background)
  return (
    <span className="step-dots" aria-hidden={onPick ? undefined : true}>
      {s.steps.map((x, i) => (
        <span key={i} className="step-dot-wrap">
          {i === first && i > 0 && <span className="step-rule" />}
          {onPick ? (
            <button
              className={`step-dot ${x.background ? 'later' : ''} ${at === i ? 'now' : at !== undefined && i < at ? 'past' : ''}`}
              aria-label={`Step ${i + 1}`}
              aria-current={at === i ? 'step' : undefined}
              onClick={() => onPick(i)}
            />
          ) : (
            <span className={`step-dot n ${x.background ? 'later' : ''}`}>{i + 1}</span>
          )}
        </span>
      ))}
    </span>
  )
}

/** A card per scenario: its question, its steps, the parts it crosses, and three ways in. */
function ScenarioCards({ it, model, go, full }: { it: Interpretation; model: Model; go: Go; full?: boolean }) {
  const slugs = scenarioSlugs(it)
  const name = (id: string) => (model.nodes ?? []).find((n) => n.id === id)?.name ?? id
  return (
    <div className="scenario-cards">
      {(it.scenarios ?? []).map((raw, i) => ({ s: settle(raw, model), i })).map(({ s, i }) => (
        <div key={slugs[i]} className="scenario-card">
          <div className="scenario-card-title">{s.title}</div>
          {s.moment && <div className="small muted interp-sentence">{s.moment}</div>}
          <Dots s={s} />
          <div className="muted small">{stepsLine(s)}</div>
          {full && (
            <div className="scenario-crosses">
              {boxesOfAll(s.steps.flatMap((x) => x.crosses ?? []), model).map((b) => (
                <span key={b} className="tag">
                  {name(b)}
                </span>
              ))}
            </div>
          )}
          <div className="scenario-ways">
            <button className="btn btn-ink" onClick={() => go({ screen: 'scenario', focus: slugs[i], way: 'played' })}>
              <PlayGlyph /> Play it
            </button>
            {full && (
              <>
                <button className="link-btn" onClick={() => go({ screen: 'scenario', focus: slugs[i], way: 'seq' })}>
                  Sequence
                </button>
                <button className="link-btn" onClick={() => go({ screen: 'scenario', focus: slugs[i], way: 'steps' })}>
                  Steps
                </button>
              </>
            )}
          </div>
        </div>
      ))}
    </div>
  )
}

const wayNames: Record<'played' | 'seq' | 'steps', string> = { played: 'Played on the parts', seq: 'As a sequence', steps: 'As steps' }

/** One scenario, read three ways on one player (app-design-screens §9). */
export function OneScenario(props: { it?: Interpretation; missing?: string; route: Route; version: number | null; go: Go }) {
  const { it, go, route } = props
  const { model, scene, error } = useFacts(props.version)
  const found = it ? scenarioAt(it, route.focus ?? '') : undefined
  // A job's story happens in the background, every step of it, whatever the explanation marked.
  const s = found && model ? settle(found.scenario, model) : found?.scenario
  const total = s?.steps.length ?? 0
  const at = Math.min(Math.max((route.step ?? 1) - 1, 0), Math.max(total - 1, 0))
  const way = route.way ?? 'played'
  const [playing, setPlaying] = useState(false)
  const move = (patch: Partial<Route>, replace = true) => go({ screen: 'scenario', focus: route.focus, way, step: at + 1, ...patch }, { replace })
  const toStep = (i: number) => move({ step: i + 1 })

  // Playing moves a step about every two and a half seconds and stops at the last.
  useEffect(() => {
    if (!playing || !s) return
    if (at >= total - 1) {
      setPlaying(false)
      return
    }
    const t = setTimeout(() => toStep(at + 1), 2500)
    return () => clearTimeout(t)
  })
  // Space plays, ← → step.
  useEffect(() => {
    if (!s) return
    const on = (e: KeyboardEvent) => {
      // Typing is not playing: a key in a field is the field's. The target may be the window itself.
      const t = e.target
      if (t instanceof Element && t.closest('input, select, textarea, [contenteditable]')) return
      if (e.key === ' ') {
        e.preventDefault()
        if (at >= total - 1) toStep(0)
        setPlaying((p) => !p || at >= total - 1)
      } else if (e.key === 'ArrowRight' && at < total - 1) toStep(at + 1)
      else if (e.key === 'ArrowLeft' && at > 0) toStep(at - 1)
    }
    window.addEventListener('keydown', on)
    return () => window.removeEventListener('keydown', on)
  })

  if (!it) return <ExplainedState q="What happens when…?" missing={props.missing} go={go} />
  if (error) return <Failure error={error} />
  if (!model || !scene) return <Loading q="What happens when…?" what="the scenario" />
  if (!s) {
    return (
      <div className="reading">
        <div className="page-q">What happens when…?</div>
        <p className="lede">There’s no scenario at this address in this version’s explanation.</p>
        <button className="link-btn" onClick={() => go({ screen: 'scenarios' })}>
          Every scenario →
        </button>
      </div>
    )
  }
  const { wait, later } = stepSplit(s)
  const step = s.steps[at]
  const byField = s.feature && /^feature:\d+$/.test(s.feature) ? Number(s.feature.slice(8)) - 1 : -1
  const feature = byField >= 0 && byField < (it.features ?? []).length ? byField : (it.features ?? []).findIndex((f) => f.members.includes(s.flow))
  const end = at >= total - 1

  return (
    <div className="part-view scenario-view">
      <div className="explorer-toolbar part-bar">
        <div className="tabs" role="tablist" aria-label="How it is read">
          {(['played', 'seq', 'steps'] as const).map((w) => (
            <button key={w} role="tab" aria-selected={way === w} className={`tab ${way === w ? 'on' : ''}`} onClick={() => move({ way: w }, false)}>
              {wayNames[w]}
            </button>
          ))}
        </div>
      </div>
      <div className="part-body">
        <div className="band">
          <div className="band-kind">Scenario · one example of a feature</div>
          <h1 className="band-title">{s.title}</h1>
          {s.moment && <p className="band-line interp-sentence">{s.moment}</p>}
          <p className="band-meta">
            {total} {total === 1 ? 'step' : 'steps'}
            {later ? `: ${wait} while you wait, ${later} in the background` : ''}. Each one stands for proven steps of its flows; the person and the moment are made up.
          </p>
        </div>
        {feature >= 0 && (
          <div className="one-path">
            <span className="small">
              One path through <strong>{it.features[feature].name}</strong>
            </span>
            <PathStrip s={s} model={model} />
            <button className="link-btn" onClick={() => go({ screen: 'feature', focus: featureSlugs(it)[feature], lit: route.focus })}>
              Every branch, with this path lit →
            </button>
          </div>
        )}

        <div className="player" role="group" aria-label="The player">
          <button
            className="btn btn-ink"
            onClick={() => {
              if (end) toStep(0)
              setPlaying(end ? true : !playing)
            }}
          >
            {playing ? 'Pause' : end ? 'Replay' : 'Play'}
          </button>
          <button className="btn" disabled={at === 0} onClick={() => toStep(at - 1)} aria-label="Previous step">
            ‹
          </button>
          <button className="btn" disabled={end} onClick={() => toStep(at + 1)} aria-label="Next step">
            ›
          </button>
          <Dots s={s} at={at} onPick={toStep} />
          <span className={`step-chip ${step.background ? 'later' : ''}`}>{step.background ? 'in the background' : 'while you wait'}</span>
          <span className="muted small">space plays · ← → step</span>
        </div>
        {way !== 'steps' && (
          <p className="player-now">
            <span className="mono">
              {at + 1} of {total}
            </span>{' '}
            <span className="interp-sentence">{step.text}</span>
          </p>
        )}

        {way === 'played' && <Played s={s} at={at} model={model} scene={scene} />}
        {way === 'seq' && <AsSequence s={s} at={at} model={model} title={`Sequence for ${s.title}`} />}
        {way === 'steps' && <AsSteps s={s} at={at} onPick={toStep} />}

        <div className="step-away">
          <span className="page-q">One step away</span>
          {feature >= 0 && (
            <button className="link-btn" onClick={() => go({ screen: 'feature', focus: featureSlugs(it)[feature] })}>
              Its feature: {it.features[feature].name} →
            </button>
          )}
          <button className="link-btn" onClick={() => go({ screen: 'architecture', level: `dynamic:${route.focus}` })}>
            The same story as a C4 dynamic diagram, in Architecture →
          </button>
          <button className="link-btn" onClick={() => go({ screen: 'entries', focus: s.flow })}>
            The flow it follows, step by step →
          </button>
        </div>
      </div>
    </div>
  )
}

/**
 * Played on the parts: Apps and services, framed on the parts the story crosses. What it has reached
 * is lit and the rest dimmed; the current step's parts are outlined; the arrows the steps used carry
 * their numbers, the current one magenta and moving, with a few words; unused arrows are faint.
 */
function Played({ s, at, model, scene }: { s: Scenario; at: number; model: Model; scene: SceneResponse }) {
  const { reached, current } = scenarioReach(s, at, model)
  const crossed = useMemo(() => scenarioReach(s, s.steps.length - 1, model).reached, [s, model])
  const h: Highlight = {
    lit: new Set(reached),
    tags: new Map(current.map((b) => [b, `step ${at + 1}`])),
    tone: 'interp',
    arrows: playedArrows(s, at, model, scene.model.edges ?? []),
  }
  return <ViewDiagram scene={scene} highlight={h} subject={current[0]} frame={crossed} find="" onFind={() => {}} />
}

/** As steps: the sentences, under While you wait and In the background, each with what it stands for. */
function AsSteps({ s, at, onPick }: { s: Scenario; at: number; onPick: (i: number) => void }) {
  const group = (later: boolean) => s.steps.map((x, i) => ({ x, i })).filter(({ x }) => !!x.background === later)
  return (
    <div className="as-steps">
      {[false, true].map((later) => {
        const g = group(later)
        if (!g.length) return null
        return (
          <section key={String(later)}>
            <h2 className="as-steps-head">{later ? 'In the background' : 'While you wait'}</h2>
            <ol className="as-steps-list">
              {g.map(({ x, i }) => (
                <li key={i} className={i === at ? 'now' : ''}>
                  <button className="as-step" onClick={() => onPick(i)} aria-current={i === at ? 'step' : undefined}>
                    <span className="mono as-step-n">{i + 1}</span>
                    <span className="interp-sentence">{x.text}</span>
                    <span className="muted small">
                      {x.background ? 'stands for queued jobs’ flows' : x.from === x.to ? `stands for step ${x.from} of its flow` : `stands for steps ${x.from}–${x.to} of its flow`}
                    </span>
                  </button>
                </li>
              ))}
            </ol>
          </section>
        )
      })}
    </div>
  )
}

/**
 * As a sequence (app-design-screens §9): a UML sequence diagram from the flow the story follows
 * (sequence.ts). A lifeline per part, a numbered message per call between two of them, the answer
 * dashed and unnumbered, a part's own work a note, the background a grey group with dashed arrows.
 * The current step's messages are magenta; those to come are at half strength, still readable.
 */
export function AsSequence({ s, at, model, title }: { s: Scenario; at?: number; model: Model; title: string }) {
  const seq = useMemo(() => buildSequence(s, model), [s, model])
  const { lanes, messages } = seq
  const scroller = useRef<HTMLDivElement>(null)
  // The box takes the room left below the player, so it fits the window and the player stays in view.
  useEffect(() => {
    const fit = () => {
      const box = scroller.current
      if (!box) return
      const top = Math.max(box.getBoundingClientRect().top, 0)
      box.style.maxHeight = `${Math.max(260, window.innerHeight - top - 24)}px`
    }
    fit()
    window.addEventListener('resize', fit)
    return () => window.removeEventListener('resize', fit)
  }, [lanes.length])
  // A long sequence scrolls in its own box, the lifelines' heads pinned above it; playing and stepping
  // keep the current step's messages in view — scrolled to, a third of the way down, when they are not.
  useEffect(() => {
    const box = scroller.current
    if (!box || at === undefined) return
    const now = [...box.querySelectorAll<SVGGElement>('.seq-body .seq-msg.now')].map((g) => g.getBBox())
    if (!now.length) return
    const top = HEADS + Math.min(...now.map((b) => b.y))
    const bottom = HEADS + Math.max(...now.map((b) => b.y + b.height))
    const left = Math.min(...now.map((b) => b.x))
    const right = Math.max(...now.map((b) => b.x + b.width))
    const behavior: ScrollBehavior = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth'
    const to: ScrollToOptions = { behavior }
    // What of the box is on screen: all of it, or what the window shows of it.
    const shown = Math.min(box.clientHeight, window.innerHeight - box.getBoundingClientRect().top)
    if (top < box.scrollTop + HEADS || bottom > box.scrollTop + shown) {
      // The step's messages from the top of what shows, a little room above; all of them, when they fit.
      const room = shown - HEADS
      const span = bottom - top
      to.top = Math.max(0, top - HEADS - (span < room ? Math.min(24, (room - span) / 2) : 8))
    }
    if (left < box.scrollLeft || right > box.scrollLeft + box.clientWidth) to.left = Math.max(0, left - 40)
    if (to.top !== undefined || to.left !== undefined) box.scrollTo(to)
  }, [at, seq])
  if (!lanes.length) return <p className="muted">The steps of this scenario cross no part archdoc draws.</p>
  const CHAR = 6.1
  const HEAD = 4
  const ROW = 34
  const PAD = 22
  // A lane is as far from the next as the widest message between neighbours needs, within bounds.
  const index = new Map(lanes.map((l, i) => [l.id, i]))
  const gap = lanes.map(() => 150)
  for (const m of messages) {
    if (m.kind === 'note') continue
    const a = index.get(m.from) ?? 0
    const b = index.get(m.to) ?? 0
    if (Math.abs(a - b) !== 1) continue
    const need = Math.min(300, (m.label.length + 4) * CHAR + 24)
    const left = Math.min(a, b)
    gap[left] = Math.max(gap[left], need)
  }
  const xs: number[] = []
  lanes.forEach((_, i) => xs.push(i === 0 ? PAD + 75 : xs[i - 1] + gap[i - 1]))
  const x = (id: string) => xs[index.get(id) ?? 0]
  const noteW = (t: string) => Math.max(70, Math.round(t.length * CHAR) + 16)
  const notes = messages.filter((m) => m.kind === 'note').map((m) => x(m.from) + 8 + noteW(`${m.step + 1} ${m.label}`) + PAD)
  const width = Math.max(xs[xs.length - 1] + 75 + PAD, ...notes)
  const height = HEAD + 24 + messages.length * ROW + 16 // the messages; the heads are drawn apart, pinned
  const rowY = (i: number) => HEAD + 30 + i * ROW
  const firstLater = messages.findIndex((m) => m.later)
  const lastLater = messages.length - 1 - [...messages].reverse().findIndex((m) => m.later)
  const fit = (t: string, room: number) => {
    const n = Math.max(6, Math.floor(room / CHAR))
    return t.length > n ? t.slice(0, n - 1) + '…' : t
  }
  const state = (m: (typeof messages)[number]) => (at === undefined ? '' : m.step === at ? 'now' : m.step > at ? 'to-come' : '')
  const caption = seq.inside
    ? `Inside ${seq.inside}: a lifeline per part of it the story crosses`
    : 'A lifeline per app or service the story crosses'
  return (
    <figure className="sequence scenario-sequence">
      <figcaption className="c4-head-title">
        <span className="c4-title">{title}</span>
        <span className="c4-plain">{caption} · solid, while you wait · dashed, in the background or an answer coming back</span>
      </figcaption>
      <div className="seq-scroll" ref={scroller}>
        <svg width={width} height={HEADS} className="seq-heads" aria-hidden="true">
          {lanes.map((l) => (
            <g key={l.id} className={`seq-lane seq-lane-${l.kind}`}>
              <rect x={x(l.id) - 68} y={8} width={136} height={32} rx={l.kind === 'store' ? 10 : 3} className="seq-head" />
              <text x={x(l.id)} y={28} textAnchor="middle" className="seq-head-text">
                <title>{l.name}</title>
                {fit(l.name, 124)}
              </text>
              <line x1={x(l.id)} x2={x(l.id)} y1={40} y2={HEADS} className="seq-life" />
            </g>
          ))}
        </svg>
        <svg width={width} height={height} role="img" aria-label={title} className="seq-body">
          {firstLater >= 0 && (
            <>
              <rect x={4} y={rowY(firstLater) - 22} width={width - 8} height={(lastLater - firstLater) * ROW + 34} className="seq-later" />
              <text x={10} y={rowY(firstLater) - 9} className="seq-later-label">
                In the background
              </text>
            </>
          )}
          {lanes.map((l) => (
            <line key={l.id} x1={x(l.id)} x2={x(l.id)} y1={0} y2={height - 6} className="seq-life" />
          ))}
          {messages.map((m, i) => {
            const y = rowY(i)
            const text = m.kind === 'reply' ? m.label : `${m.step + 1} ${m.label}`
            const cls = `seq-msg ${m.later ? 'later' : ''} ${m.kind === 'reply' ? 'reply' : ''} ${state(m)}`
            if (m.kind === 'note') {
              return (
                <g key={i} className={cls}>
                  <rect x={x(m.from) + 8} y={y - 13} width={noteW(text)} height={19} rx={2} className="seq-note" />
                  <text x={x(m.from) + 15} y={y + 1} className="seq-text">
                    {text}
                  </text>
                </g>
              )
            }
            const x1 = x(m.from)
            const x2 = x(m.to)
            const dir = x2 > x1 ? 1 : -1
            return (
              <g key={i} className={cls}>
                <title>{text}</title>
                <line x1={x1} x2={x2 - dir * 6} y1={y} y2={y} className="seq-line" />
                {m.kind === 'reply' ? (
                  <path d={`M${x2 - dir * 8} ${y - 4} L${x2} ${y} L${x2 - dir * 8} ${y + 4}`} className="seq-open" />
                ) : (
                  <path d={`M${x2} ${y} L${x2 - dir * 7} ${y - 4} L${x2 - dir * 7} ${y + 4}z`} className="seq-arrow" />
                )}
                <text x={(x1 + x2) / 2} y={y - 6} textAnchor="middle" className="seq-text">
                  {fit(text, Math.abs(x2 - x1) - 12)}
                </text>
              </g>
            )
          })}
        </svg>
      </div>
    </figure>
  )
}

/** The height of a sequence's pinned row of lifeline heads. */
const HEADS = 46

// ——— Architecture: the C4 dynamic diagram ———

/**
 * The dynamic diagram (app-design-screens §4, a scenario): Apps and services holding only the parts a
 * scenario crosses, each tagged with the numbers of the steps that use it. Nothing dimmed, nothing
 * moves; a row of scenarios to pick from, and the way to play it.
 */
export function Dynamic(props: { it?: Interpretation; missing?: string; route: Route; summary: Summary; version: number | null; go: Go }) {
  const { it, go } = props
  const { model, scene, error } = useFacts(props.version)
  const at = (props.route.level ?? '').replace(/^dynamic:/, '')
  const slugs = it ? scenarioSlugs(it) : []
  const found = it ? scenarioAt(it, at) ?? (slugs[0] ? scenarioAt(it, slugs[0]) : undefined) : undefined
  const per = useMemo(() => (found && model ? found.scenario.steps.map((x) => boxesOfAll(x.crosses ?? [], model)) : []), [found, model])
  if (!it) return <ExplainedState q="How is it put together?" missing={props.missing} go={go} />
  if (error) return <Failure error={error} />
  if (!model || !scene) return <Loading what="the dynamic diagram" />
  if (!found) {
    return (
      <div className="reading">
        <div className="page-q">How is it put together?</div>
        <p className="lede">The explanation tells no scenario, so there is no dynamic diagram.</p>
      </div>
    )
  }
  const s = found.scenario
  const numbers = new Map<string, number[]>()
  per.forEach((boxes, i) => boxes.forEach((b) => numbers.set(b, [...(numbers.get(b) ?? []), i + 1])))
  // Nothing is dimmed and nothing moves (app-design-screens §4): every box stays, the ones the story
  // crosses carry the numbers of their steps.
  const every = new Set((scene.model.nodes ?? []).map((n) => n.id))
  const h: Highlight = { lit: every, tags: new Map([...numbers].map(([b, ns]) => [b, ns.join(', ')])), tone: 'ink' }
  const title = `Dynamic diagram for ${props.summary.name}: ${s.title.toLowerCase()}`
  return (
    <div className="part-view">
      <div className="explorer-toolbar part-bar">
        <div className="segmented" role="group" aria-label="The scenario">
          {(it.scenarios ?? []).map((x, i) => (
            <button key={slugs[i]} aria-pressed={slugs[i] === slugs[found.index]} className={slugs[i] === slugs[found.index] ? 'on' : ''} onClick={() => go({ screen: 'architecture', level: `dynamic:${slugs[i]}` })}>
              {x.title}
            </button>
          ))}
        </div>
        <button className="link-btn" onClick={() => go({ screen: 'scenario', focus: slugs[found.index], way: 'played' })}>
          Play it, in Scenarios →
        </button>
      </div>
      <div className="part-body">
        <div className="c4-head">
          <div className="c4-head-title">
            <span className="c4-title">{title}</span>
            <span className="c4-plain">A scenario, on Apps and services</span>
          </div>
          <p className="c4-shows">
            The {numbers.size} {numbers.size === 1 ? 'part' : 'parts'} the story crosses, each with the numbers of the steps that use it. The steps are in the list beneath.
          </p>
        </div>
        <ViewDiagram scene={scene} highlight={h} find={props.route.q ?? ''} onFind={(v) => go({ screen: 'architecture', level: props.route.level, q: v || undefined }, { replace: true })} />
        <ol className="dynamic-steps">
          {s.steps.map((x, i) => (
            <li key={i} className={x.background ? 'later' : ''}>
              <span className="interp-sentence">{x.text}</span>
            </li>
          ))}
        </ol>
        <AIMark line="The steps are written by AI · each stands for proven steps of its flows" />
      </div>
    </div>
  )
}

// ——— Under a diagram: what to notice, and areas ———

/**
 * What to notice (app-design-screens §4, item 4; Nav F): beneath a diagram, the explanation's note on it —
 * "◇ What to notice." and its sentence. Where it wrote none for this diagram, the note of the first of
 * `others` it wrote one for, saying which diagram that is and opening it.
 */
export function Notice({ it, view, model, go, others }: { it?: Interpretation; view?: string; model?: Model; go: Go; others?: string[] }) {
  const notes = it?.notes ?? []
  const own = notes.find((n) => n.diagram === view)
  const note = own ?? (others ?? []).map((v) => notes.find((n) => n.diagram === v)).find((n) => !!n)
  if (!it || !note || !model) return null
  const name = (id: string) => (model.nodes ?? []).find((n) => n.id === id)?.name ?? id.replace(/^[a-z]+:/, '')
  const open = () => go(note.diagram.startsWith('data:') ? { screen: 'data', level: note.diagram } : { screen: 'architecture', level: note.diagram })
  return (
    <aside className="notice-block" aria-label="What to notice">
      <span className="notice-diamond" aria-hidden="true" />
      <span className="notice-text">
        <strong>
          What to notice
          {own ? (
            '.'
          ) : (
            <>
              , in{' '}
              <button className="link-btn" onClick={open}>
                {levelName(note.diagram, name)}
              </button>
              .
            </>
          )}
        </strong>{' '}
        <span className="interp-sentence">{note.text}</span> <Cites ids={note.cites} model={model} it={it} go={go} />
      </span>
    </aside>
  )
}

/** The areas of the divided container: its components by responsibility, the one used everywhere first. */
export function Areas({ it, container, model, go }: { it?: Interpretation; container?: string; model?: Model; go: Go }) {
  if (!it?.areas?.length || !container || it.areas_of !== container || !model) return null
  const name = (id: string) => (model.nodes ?? []).find((n) => n.id === id)?.name ?? id
  const areas = [...it.areas].sort((a, b) => Number(!!b.everywhere) - Number(!!a.everywhere))
  return (
    <details className="areas-block" aria-label="Its areas">
      <summary className="page-q">
        Its {areas.length} areas <AIMark line="grouped by AI from archdoc’s seeds · each component is proven" />
      </summary>
      <div className="area-tiles">
        {areas.map((a) => (
          <div key={a.name} className={`area-tile ${a.everywhere ? 'everywhere' : ''}`}>
            <div className="area-name">
              {a.name}
              {a.everywhere && <span className="tag">Used everywhere</span>}
            </div>
            <div className="small">{a.says}</div>
            <div className="area-members">
              {a.members.map((m) => (
                <button key={m} className="part-link small" onClick={() => go({ screen: 'component', focus: m })}>
                  {name(m)}
                </button>
              ))}
            </div>
          </div>
        ))}
      </div>
    </details>
  )
}
