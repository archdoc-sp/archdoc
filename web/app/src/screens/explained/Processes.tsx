import { Fragment, useMemo } from 'react'
import type { Interpretation, InterpretedGroup, Model, ModelResponse, Scenario, SceneResponse, Summary } from '../../api'
import { useApi } from '../../api'
import type { Route } from '../../route'
import { Failure, Loading, TruthMark } from '../../ui/marks'
import { PartsMap } from '../../ui/PartsMap'
import { boxesOfAll, featureAt, featureFacts, featureSlugs, scenarioSlugs, stepsLine } from '../../explain'
import type { Data, Lane, Rail, RailItem, Start } from '../../process'
import { chainName, chainSlugs, entryLabel, failLabel, examplesOf, featureChains, kindsLine, mainEntry, pathOn, railOf, saysOn } from '../../process'
import { AIMark, NotExplained } from './Explained'

// Features as processes (local-version §16.4, §16.11; design "Features as processes"): a feature is
// one process, followed end to end, and a scenario one example of it. The list, a feature's page — the
// process standing still on a rail, with every branch read from the code — and Scenarios as examples.
// Before AI, the same pages show the chains the engine made by how data moves, named by their entry
// point; only AI names them as processes and says which are supporting.

type Go = (r: Partial<Route>, o?: { keep?: boolean; replace?: boolean }) => void

const q = (version: number | null) => (version ? `?version=${version}` : '')
const qa = (version: number | null) => (version ? `&version=${version}` : '')

function useFacts(version: number | null) {
  const m = useApi<ModelResponse>(`/api/model${q(version)}`)
  const scene = useApi<SceneResponse>(`/api/scene?view=container${qa(version)}`)
  return { model: m.data?.model, scene: scene.data, error: m.error ?? scene.error }
}

const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`

// ——— What starts it ———

/** What starts a process, as an icon: a person, a schedule, another process, a request archdoc cannot link. */
export function StartIcon({ kind }: { kind: Start['kind'] | 'outside' }) {
  const common = { width: 14, height: 14, viewBox: '0 0 14 14', fill: 'none', stroke: 'currentColor', strokeWidth: 1.3, 'aria-hidden': true, className: 'start-icon' }
  switch (kind) {
    case 'person':
      return (
        <svg {...common}>
          <circle cx="7" cy="4.5" r="2.4" />
          <path d="M2.5 12.5c.6-2.6 2.4-4 4.5-4s3.9 1.4 4.5 4" />
        </svg>
      )
    case 'schedule':
      return (
        <svg {...common}>
          <circle cx="7" cy="7" r="5.3" />
          <path d="M7 3.8V7l2.2 1.4" />
        </svg>
      )
    case 'after':
      return (
        <svg {...common}>
          <path d="M1.5 7h8.5M7.5 4l3 3-3 3" />
          <circle cx="12" cy="7" r="1" />
        </svg>
      )
    case 'outside':
      return (
        <svg {...common}>
          <rect x="1.5" y="3" width="11" height="8" strokeDasharray="2 1.5" />
        </svg>
      )
  }
  return (
    <svg {...common}>
      <path d="M2 7h10M9 4l3 3-3 3" strokeDasharray="2 1.5" />
    </svg>
  )
}


// ——— The Features list ———

/** Features (§16.11): one row per process — its name, what starts it, what it ends in, its steps. */
export function FeatureList(props: { it: Interpretation; summary: Summary; version: number | null; go: Go }) {
  const { it, go } = props
  const { model, error } = useFacts(props.version)
  const rails = useMemo(() => (model ? (it.features ?? []).map((f) => railOf(mainEntry(f, model) ?? '', model)) : []), [it, model])
  if (error) return <Failure error={error} />
  if (!model) return <Loading q="What is it for?" what="its features" />
  const features = it.features ?? []
  const slugs = featureSlugs(it)
  const supporting = it.supporting ?? []
  const inFeatures = features.flatMap((f) => f.members)
  const by = it.calls?.at(-1)?.model
  return (
    <div className="reading wide">
      <div className="page-q">What is it for?</div>
      <h1 className="page-title">Features</h1>
      <p className="lede">
        {plural(features.length, 'process', 'processes')} {props.summary.name} carries out, each followed from what starts it to what it ends in.
      </p>
      <AIMark line="Named and told by AI · their steps, forks and failures are read from the code" by={by} />
      <div className="proc-list" role="list">
        <div className="proc-head" aria-hidden="true">
          <span>The process</span>
          <span>What starts it</span>
          <span>What it ends in</span>
          <span>Its steps</span>
        </div>
        {features.map((f, i) => {
          const r = rails[i]
          const ex = examplesOf(it, i).length
          return (
            <button key={slugs[i]} role="listitem" className="proc-row" onClick={() => go({ screen: 'feature', focus: slugs[i] })}>
              <span className="proc-name">
                <span className="proc-title">{f.name}</span>
                <span className="proc-line interp-sentence">{f.says}</span>
              </span>
              <span className="proc-starts">
                {f.starts ? (
                  <span className="proc-start">
                    <StartIcon kind={r?.starts[0]?.kind ?? 'outside'} /> <span className="interp-sentence">{f.starts}</span>
                  </span>
                ) : (
                  (r?.starts ?? []).slice(0, 3).map((x, j) => (
                    <span key={j} className="proc-start">
                      <StartIcon kind={x.kind} /> <span>{x.text}</span>
                    </span>
                  ))
                )}
              </span>
              <span className="proc-ends interp-sentence">{f.ends}</span>
              <span className="proc-steps">
                <span>
                  <strong>{r?.steps ?? 0}</strong> {r?.steps === 1 ? 'step' : 'steps'}
                </span>
                {r && r.jobs > 0 && <span>{plural(r.jobs, 'job', 'jobs')} in the background</span>}
                {ex > 0 && <span className="proc-ex">{plural(ex, 'example', 'examples')}</span>}
              </span>
            </button>
          )
        })}
      </div>

      {supporting.length > 0 && (
        <section className="supporting" aria-label="Supporting">
          <div className="supporting-head">
            <h2>Supporting</h2>
            <span className="muted small">
              {plural(supporting.reduce((n, x) => n + x.members.length, 0), 'entry point', 'entry points')} that are no process of the people who use {props.summary.name}
            </span>
          </div>
          <div className="supporting-rows">
            {supporting.map((x) => (
              <div key={x.chain} className="supporting-row">
                <button className="mono part-link" onClick={() => go({ screen: 'entries', focus: x.members[0] })}>
                  {entryLabel(model, x.members[0])}
                  {x.members.length > 1 ? ` +${x.members.length - 1}` : ''}
                </button>
                <span className="interp-sentence">{x.what}</span>
                <span className="muted interp-sentence">{x.who}</span>
              </div>
            ))}
          </div>
        </section>
      )}
      <p className="small muted coverage-line">
        {supporting.length ? 'Every other entry point' : 'Every entry point'} — {kindsLine(inFeatures, model)} — is in one of the {features.length}.{' '}
        <button className="link-btn" onClick={() => go({ screen: 'entries' })}>
          Every entry point, in Reference →
        </button>
      </p>
    </div>
  )
}

/**
 * Features before AI (§16.11): the chains the engine made by how data moves, named by their entry
 * point, each with its last step. Those that call nothing are set at the foot, on their own: a fact.
 * Which are supporting is AI's to say.
 */
export function ChainList(props: { summary: Summary; version: number | null; go: Go }) {
  const { go } = props
  const { model, error } = useFacts(props.version)
  if (error) return <Failure error={error} />
  if (!model) return <Loading q="What is it for?" what="what it does" />
  const chains = model.chains ?? []
  const slugs = chainSlugs(model)
  const rows = chains.map((c, i) => ({ c, slug: slugs[i] }))
  const linked = rows.filter((x) => !x.c.alone)
  const alone = rows.filter((x) => x.c.alone)
  return (
    <div className="reading wide">
      <div className="page-q">What is it for?</div>
      <h1 className="page-title">Features</h1>
      <p className="lede">
        {plural(chains.length, 'chain', 'chains')} of entry points, joined by how data moves between them: what writes a table with what reads it, a route with the jobs only it queues, a page with the routes it calls.
        Enhance with AI names them as the processes they make.
      </p>
      <p className="truth-line small">
        <TruthMark state="proven" /> Proven from the code · each named by its entry point
      </p>
      <div className="proc-list chains" role="list">
        <div className="proc-head" aria-hidden="true">
          <span>The chain</span>
          <span>What starts it</span>
          <span>Where it ends</span>
          <span>Its steps</span>
        </div>
        {linked.map(({ c, slug }) => {
          const r = railOf(c.main, model)
          return (
            <button key={c.id} role="listitem" className="proc-row" onClick={() => go({ screen: 'feature', focus: slug })}>
              <span className="proc-name">
                <span className="proc-title mono">{chainName(c, model)}</span>
                {c.why?.length ? <span className="proc-line muted small">joined: {c.why.join(', ')}</span> : null}
              </span>
              <span className="proc-starts">
                {r.starts.slice(0, 3).map((x, j) => (
                  <span key={j} className="proc-start">
                    <StartIcon kind={x.kind} /> <span>{x.text}</span>
                  </span>
                ))}
              </span>
              <span className="proc-ends mono small">{c.last}</span>
              <span className="proc-steps">
                <span>
                  <strong>{r.steps}</strong> {r.steps === 1 ? 'step' : 'steps'}
                </span>
                {r.jobs > 0 && <span>{plural(r.jobs, 'job', 'jobs')} in the background</span>}
              </span>
            </button>
          )
        })}
      </div>
      {alone.length > 0 && (
        <section className="supporting" aria-label="On its own">
          <div className="supporting-head">
            <h2>On its own</h2>
            <span className="muted small">{plural(alone.length, 'entry point that answers and calls nothing', 'entry points that answer and call nothing')}</span>
          </div>
          <div className="supporting-rows">
            {alone.map(({ c, slug }) => (
              <div key={c.id} className="supporting-row">
                <button className="mono part-link" onClick={() => go({ screen: 'feature', focus: slug })}>
                  {chainName(c, model)}
                </button>
              </div>
            ))}
          </div>
          <p className="small muted">Which of these are no process of the people who use {props.summary.name} — supporting — is AI’s to say, with Enhance with AI.</p>
        </section>
      )}
      <p className="small muted coverage-line">
        Every entry point — {kindsLine((model.entries ?? []).map((e) => e.id), model)} — is in one of the {chains.length}.{' '}
        <button className="link-btn" onClick={() => go({ screen: 'entries' })}>
          Every entry point, in Reference →
        </button>
      </p>
    </div>
  )
}

// ——— One feature: the process, standing still ———

const dataWord: Record<Data['op'], string> = { writes: 'writes', reads: 'reads', queues: 'queues', calls: 'calls', out: 'calls out:' }
const dataLine = (data: Data[]) => data.map((d) => `${dataWord[d.op]} ${d.what}`).join(' · ')

/** The ✕ in a ring: where a process ends early. */
export function FailMark() {
  return (
    <span className="fail-ring" aria-hidden="true">
      ✕
    </span>
  )
}

/**
 * The rail (Features as processes): what starts it, each step and each fork where it ends early, the
 * background in lanes, and how it ends — on one line down the left, solid while you wait, dashed after.
 */
function TheRail(props: {
  rail: Rail
  open?: number
  onOpen: (n?: number) => void
  lit?: Set<RailItem | Lane>
  ends?: string
  /** What AI says of how it fails, set before its end. */
  failsSaid?: string
  /** AI's sentences: a step's by its number on the rail; the background's apart. */
  says?: { steps: Map<number, string>; later: string[] }
  onLane: (job: string) => void
  model: Model
}) {
  const { rail, open, lit, says } = props
  const dim = (x: RailItem | Lane) => (lit && !lit.has(x) ? 'dim' : '')
  const partName = (id?: string) => (id ? ((props.model.nodes ?? []).find((n) => n.id === id)?.name ?? id.replace(/^[a-z]+:/, '')) : undefined)
  const starts = rail.starts.length
  return (
    <ol className="rail" aria-label="The process, step by step">
      <li className="rail-row r-start">
        <span className="rail-glyph g-start" aria-hidden="true" />
        <div className="rail-body">
          <div className="eyebrow-sm">{starts === 1 ? 'It starts in one place' : `It starts in ${starts} places`}</div>
          <div className="rail-starts">
            {rail.starts.map((s, i) => (
              <div key={i} className={`rail-start ${s.kind}`}>
                <span className="rail-start-head">
                  <StartIcon kind={s.kind} /> <span>{s.text}</span>
                </span>
                {s.call && <span className="mono rail-start-code">{s.call}</span>}
                {s.at && (
                  <span className="mono rail-start-code">
                    {s.at.file}
                    {s.at.line ? `:${s.at.line}` : ''}
                  </span>
                )}
              </div>
            ))}
          </div>
        </div>
      </li>
      {rail.items.map((it, i) => {
        if (it.k === 'step') {
          const isOpen = open === it.n
          const said = says?.steps.get(it.n)
          const part = partName(it.part)
          return (
            <li key={i} className={`rail-row r-step ${dim(it)}`} id={`rail-${it.n}`}>
              <span className={`rail-glyph g-step ${isOpen ? 'on' : ''}`} aria-hidden="true">
                {it.n}
              </span>
              <div className="rail-body">
                {it.folded > 0 && <div className="rail-folded">{plural(it.folded, 'call', 'calls')} inside, which touch nothing</div>}
                <button className={`rail-step ${isOpen ? 'on' : ''}`} aria-expanded={isOpen} onClick={() => props.onOpen(isOpen ? undefined : it.n)}>
                  {it.when && <span className="rail-cond mono">only if {it.when}</span>}
                  {said ? (
                    <span className="rail-says interp-sentence">{said}</span>
                  ) : (
                    <span className="rail-call mono">
                      {it.from} → {it.to}.{it.call}
                    </span>
                  )}
                  {(part || it.data.length > 0) && (
                    <span className="rail-where">
                      {part && <span className="rail-part mono">{part}</span>}
                      {it.data.length > 0 && <span className="rail-data mono">{dataLine(it.data)}</span>}
                    </span>
                  )}
                </button>
                {isOpen && (
                  <div className="rail-proof">
                    <div className="eyebrow-sm">Proven from the code</div>
                    <dl>
                      <dt>Calls</dt>
                      <dd className="mono">
                        {it.from} → {it.to}.{it.call}
                      </dd>
                      {it.when && (
                        <>
                          <dt>Only if</dt>
                          <dd className="mono">{it.when}</dd>
                        </>
                      )}
                      <dt>Cited</dt>
                      <dd className="mono cited">
                        {it.at.file}
                        {it.at.line ? `:${it.at.line}` : ''}
                      </dd>
                    </dl>
                    {said && (
                      <p className="rail-proof-ai">
                        <TruthMark state="interpreted" /> The sentence above is written by AI from these facts.
                      </p>
                    )}
                  </div>
                )}
              </div>
            </li>
          )
        }
        if (it.k === 'exit') {
          return (
            <li key={i} className={`rail-row r-exit ${it.fails ? 'fails' : ''} ${lit ? 'dim' : ''}`} id={`rail-x-${i}`}>
              <span className="rail-glyph g-fork" aria-hidden="true" />
              <div className="rail-body">
                <div className="rail-fork-q mono">{it.when ? `if ${it.when}` : 'Where it can stop'}</div>
                <div className="rail-branch">
                  <span className="rail-branch-l">
                    <span className="rail-branch-hook" aria-hidden="true" />
                    {it.when ? 'If so' : 'Here'}
                  </span>
                  <div className="rail-exit">
                    <span className="rail-exit-head">
                      {it.fails ? <FailMark /> : <span className="rail-exit-back" aria-hidden="true">↩</span>}
                      <span>
                        {it.fails ? 'Ends, failing: ' : 'Ends: '}
                        <span className="mono">{it.what}</span>
                      </span>
                    </span>
                    <span className="mono rail-exit-at">
                      in {it.in} · {it.at.file}
                      {it.at.line ? `:${it.at.line}` : ''}
                    </span>
                  </div>
                </div>
                <span className="rail-go">
                  Otherwise <span aria-hidden="true">↓</span>
                </span>
              </div>
            </li>
          )
        }
        const lanes = it.rows.flat().length
        return (
          <li key={i} className={`rail-row r-bg ${dim(it)}`}>
            <span className="rail-glyph g-none" aria-hidden="true" />
            <div className="rail-body">
              <div className="rail-divider">
                <span className="eyebrow-sm">In the background</span>
                <span>The answer has gone; what it queued runs later, from the queue.</span>
              </div>
              {says?.later.map((x, j) => (
                <p key={j} className="rail-says interp-sentence">
                  {x}
                </p>
              ))}
              {it.rows.map((row, r) => (
                <div key={r} className="rail-lanes-wrap">
                  <span className="rail-lanes-head">{r > 0 ? 'Then, what those queue' : lanes === 1 ? 'Then one job' : `Then ${row.length === 1 ? 'one job' : `${row.length} jobs, side by side`}`}</span>
                  <div className="rail-lanes" style={{ gridTemplateColumns: `repeat(${Math.min(row.length, 4)}, minmax(0, 1fr))` }}>
                    {row.map((lane) => (
                      <button key={lane.job} className={`rail-lane ${dim(lane)}`} onClick={() => props.onLane(lane.job)} title="Its own steps">
                        <span className="rail-lane-name">{lane.name}</span>
                        {lane.data.length > 0 && <span className="mono rail-data">{dataLine(lane.data)}</span>}
                        <span className="rail-lane-steps">
                          {plural(lane.steps, 'step', 'steps')}
                          {lane.fails.length > 0 ? ` · fails ${lane.fails.length === 1 ? 'one way' : `${lane.fails.length} ways`}` : ''}
                        </span>
                      </button>
                    ))}
                  </div>
                </div>
              ))}
            </div>
          </li>
        )
      })}
      {props.failsSaid && (
        <li className="rail-row r-note">
          <span className="rail-glyph g-note" aria-hidden="true">
            ✕
          </span>
          <div className="rail-body">
            <p className="rail-note interp-sentence">{props.failsSaid}</p>
          </div>
        </li>
      )}
      <li className="rail-row r-end">
        <span className="rail-glyph g-end" aria-hidden="true" />
        <div className="rail-body">
          <div className="eyebrow-sm">It ends</div>
          <span className={props.ends ? 'rail-end interp-sentence' : 'mono small'}>{props.ends || 'Where its flow ends: its last step, above.'}</span>
          {rail.cut && <span className="small muted">archdoc stopped following it here: it goes on in the code.</span>}
        </div>
      </li>
    </ol>
  )
}

/**
 * One feature (§16.11): the band, the four facts, then the process standing still on a rail beside its
 * parts, its data in and out, what it sets off, its examples and its ways in. Before AI, the same page for
 * one chain: its calls and conditions in mono, no sentences.
 */
export function OneFeature(props: { it?: Interpretation; missing?: string; route: Route; summary: Summary; version: number | null; go: Go }) {
  const { it, go, route } = props
  const { model, scene, error } = useFacts(props.version)
  const found = it ? featureAt(it, route.focus ?? '') : undefined
  const chainAt = model && !found ? chainSlugs(model).indexOf(route.focus ?? '') : -1
  const chain = model && chainAt >= 0 ? model.chains![chainAt] : undefined
  const feature: InterpretedGroup | undefined = found?.feature
  const members = feature?.members ?? chain?.members ?? []
  const main = model ? (feature ? mainEntry(feature, model) : chain?.main) : undefined
  const start = route.start && members.includes(route.start) ? route.start : main
  const rail = useMemo(() => (model && start ? railOf(start, model) : undefined), [model, start])
  const says = useMemo(() => (rail ? saysOn(rail, feature?.process) : undefined), [rail, feature])
  if (error) return <Failure error={error} />
  if (!model || !scene) return <Loading q="What is it for?" what="the process" />
  if (!rail || (!feature && !chain)) {
    return (
      <div className="reading">
        <div className="page-q">What is it for?</div>
        <p className="lede">There’s no feature at this address in this version.</p>
        <button className="link-btn" onClick={() => go({ screen: 'features' })}>
          Every feature →
        </button>
      </div>
    )
  }
  const slugs = it ? scenarioSlugs(it) : []
  const examples = it && found ? examplesOf(it, found.index) : []
  const litAt = route.lit ? slugs.indexOf(route.lit) : -1
  const litScenario: Scenario | undefined = it && litAt >= 0 ? it.scenarios![litAt] : undefined
  const path = litScenario ? pathOn(rail, litScenario) : undefined
  const opened = rail.items.find((x) => x.k === 'step' && x.n === route.step)
  const open = (patch: Partial<Route>) => go({ screen: 'feature', focus: route.focus, start: route.start, lit: route.lit, ...patch }, { replace: true })
  // The map lights the step opened, or the whole process.
  const entries = new Map((model.entries ?? []).map((e) => [e.id, e]))
  const tableIds = (names: string[]) => (model.nodes ?? []).filter((n) => n.kind === 'table' && names.includes(n.name)).map((n) => n.id)
  const facts =
    opened && opened.k === 'step'
      ? [...(opened.part ? [opened.part] : []), ...tableIds(opened.data.filter((d) => d.op === 'writes' || d.op === 'reads').map((d) => d.what))]
      : feature
        ? featureFacts(feature, model)
        : [...members, ...tableIds([...rail.writes, ...rail.reads])]
  const boxes = boxesOfAll(facts, model)
  const drawn = (scene.model.nodes ?? []).filter((n) => ['application', 'datastore', 'queue'].includes(n.kind))
  const fails: { what: string; when?: string; job?: string; i: number }[] = [...rail.fails.map((x) => ({ what: x.what, when: x.when, i: rail.items.indexOf(x) })), ...rail.items.flatMap((x) => (x.k === 'background' ? x.rows.flat().flatMap((l) => l.fails.map((f) => ({ what: f.what, when: f.when, job: l.name, i: -1 }))) : []))]
  const name = feature?.name ?? (chain ? chainName(chain, model) : '')
  const others = members.filter((m) => m !== start && entries.get(m)?.kind !== 'job')
  const by = it?.calls?.at(-1)?.model
  const chains = feature ? featureChains(feature, model) : chain ? [chain] : []

  // Show (Features as processes): every branch, or the path one example takes, lit.
  const pathName = (t: string) => {
    const w = t.split(' ')[0]
    return /^[A-Z][a-z]+$/.test(w) && !['A', 'An', 'The', 'When', 'If'].includes(w) ? `${w}’s path` : t
  }
  const showPath = (index: number, s: Scenario) => open({ lit: slugs[index], start: s.flow !== main && members.includes(s.flow) ? s.flow : undefined })
  const waits = rail.steps
  const later = rail.items.reduce((n, x) => n + (x.k === 'background' ? x.rows.flat().reduce((m, l) => m + l.steps, 0) : 0), 0)
  const setsOff = [...new Set(chains.flatMap((c) => c.sets_off ?? []))]

  return (
    <div className="reading process-view">
      <nav className="page-crumb" aria-label="Where this is">
        <button className="link-btn" onClick={() => go({ screen: 'features' })}>
          Features
        </button>
        <span className="crumb-sep" aria-hidden="true">
          ›
        </span>
        <span className="page-crumb-here">{name}</span>
      </nav>
      {!it && props.missing !== undefined && <NotExplained why={props.missing} go={go} onFeatures />}
      <div className="band">
        <div className="band-kind">{feature ? 'Feature · a process, end to end' : 'A chain · entry points joined by how data moves'}</div>
        <h1 className={`band-title ${feature ? '' : 'mono'}`}>{name}</h1>
        {feature && <p className="band-line interp-sentence">{feature.says}</p>}
        {feature?.process?.overview?.text && <p className="band-told interp-sentence">{feature.process.overview.text}</p>}
        <p className="band-meta">
          {feature ? (
            feature.mark === 'written-by-ai' ? <AIMark line="Named and told by AI · its steps, forks and failures are proven from the code" by={by} /> : <span>Made by a rule</span>
          ) : (
            <span>
              <TruthMark state="proven" /> Proven from the code{chain?.why?.length ? ` · joined: ${chain.why.join(', ')}` : ''}
            </span>
          )}
        </p>
      </div>

      <div className="proc-facts">
        <div className="proc-fact">
          <div className="eyebrow-sm">What starts it</div>
          {rail.starts.slice(0, 3).map((s, i) => (
            <span key={i} className="proc-fact-start">
              <StartIcon kind={s.kind} /> <span>{s.text}</span>
            </span>
          ))}
          {rail.starts.length > 3 && <span className="small muted">and {rail.starts.length - 3} more, on the rail</span>}
        </div>
        <div className="proc-fact">
          <div className="eyebrow-sm">{feature ? 'What it ends in' : 'Its last step'}</div>
          <span className={feature?.ends ? 'proc-fact-text interp-sentence' : 'mono small'}>{feature?.ends || chain?.last || '—'}</span>
        </div>
        <div className="proc-fact">
          <div className="eyebrow-sm">How it fails</div>
          {fails.length === 0 && <span className="small muted">{rail.straight ? 'No early end is read from its code.' : 'It ends early only without failing.'}</span>}
          {fails.slice(0, 4).map((x, i) => (
            <button
              key={i}
              className="proc-fact-fail"
              title={`${x.job ? `In ${x.job}: ` : ''}${x.when ? `if ${x.when}: ` : ''}${x.what}`}
              onClick={() => x.i >= 0 && document.getElementById(`rail-x-${x.i}`)?.scrollIntoView({ behavior: 'smooth', block: 'center' })}
            >
              <FailMark />
              <span>{failLabel(x.what)}</span>
            </button>
          ))}
          {fails.length > 4 && <span className="small muted">and {fails.length - 4} more, on the rail</span>}
        </div>
        <div className="proc-fact">
          <div className="eyebrow-sm">Its steps</div>
          <span className="proc-fact-n">{waits + later}</span>
          <span className="small muted">
            {waits} while you wait{later ? ` · ${later} in the background` : ''}
          </span>
        </div>
      </div>

      <div className="proc-cols">
        <section className="proc-main" aria-label="The process">
          <div className="proc-main-head">
            <h2>The process</h2>
            <span className="muted">every branch, standing still</span>
            {examples.length > 0 && (
              <div className="proc-show" role="group" aria-label="Show">
                <span className="muted">Show</span>
                <button className={`pill ${litScenario ? '' : 'on'}`} aria-pressed={!litScenario} onClick={() => open({ lit: undefined })}>
                  Every branch
                </button>
                {examples.map(({ s, index }) => (
                  <button key={index} className={`pill ${route.lit === slugs[index] ? 'on' : ''}`} aria-pressed={route.lit === slugs[index]} onClick={() => showPath(index, s)} title={s.title}>
                    {pathName(s.title)}
                  </button>
                ))}
              </div>
            )}
          </div>
          {start !== main && (
            <p className="small">
              From <span className="mono">{entryLabel(model, start!)}</span>{' '}
              <button className="link-btn" onClick={() => open({ start: undefined, step: undefined })}>
                back to {entryLabel(model, main!)}
              </button>
            </p>
          )}
          {litScenario && (
            <div className="proc-lit">
              <span>
                <strong>Lit: the path “{litScenario.title}” takes</strong>{' '}
                <span className="muted">— {plural([...(path ?? [])].filter((x) => 'k' in x && x.k === 'step').length, 'step', 'steps')} of the {rail.steps}</span>
              </span>
              <button className="btn btn-ink" onClick={() => go({ screen: 'scenario', focus: route.lit, way: 'played' })}>
                <PlayMark /> Play this example
              </button>
              <button className="link-btn quiet" onClick={() => open({ lit: undefined })}>
                Every branch
              </button>
            </div>
          )}
          <div className="rail-key" aria-hidden="true">
            <span>
              <span className="key-glyph k-step" /> A step, while you wait
            </span>
            <span>
              <span className="key-glyph k-later" /> In the background
            </span>
            <span>
              <span className="key-glyph k-fork" /> A fork
            </span>
            <span>
              <FailMark /> Where it ends early
            </span>
            <span>Select a step for its code</span>
          </div>
          {rail.straight && rail.items.length > 0 && <p className="small muted">No condition or early end is read in this flow: the rail is straight.</p>}
          {rail.items.length === 0 && <p className="small muted">archdoc did not follow this entry point into the code: what starts it is all that is known.</p>}
          <TheRail
            rail={rail}
            open={route.step}
            onOpen={(n) => open({ step: n })}
            lit={path}
            ends={feature?.ends}
            failsSaid={feature?.process?.fails?.text}
            says={says}
            onLane={(job) => (members.includes(job) ? open({ start: job, step: undefined }) : go({ screen: 'entries', focus: job }))}
            model={model}
          />
        </section>

        <aside className="proc-side" aria-label="Beside the process">
          <section className="proc-map">
            <div className="proc-side-head">
              <h2>Its parts</h2>
              <span className="muted">{opened ? `step ${route.step}` : `uses ${boxes.filter((b) => drawn.some((n) => n.id === b)).length} of the ${drawn.length}`}</span>
            </div>
            <PartsMap model={scene.model} lit={new Set(boxes)} height={200} label={`The parts ${name} uses, lit`} />
            <span className="proc-map-line">Lit: the parts it uses; the others are dimmed.</span>
          </section>
          <section>
            <h2>Data in and out</h2>
            {rail.writes.length > 0 || rail.reads.length > 0 || rail.queues.length > 0 ? (
              <dl className="proc-data">
                {rail.writes.length > 0 && (
                  <div>
                    <dt>Writes</dt>
                    <dd className="mono">{rail.writes.join(' · ')}</dd>
                  </div>
                )}
                {rail.reads.length > 0 && (
                  <div>
                    <dt>Reads</dt>
                    <dd className="mono">{rail.reads.join(' · ')}</dd>
                  </div>
                )}
                {rail.queues.length > 0 && (
                  <div>
                    <dt>Queues</dt>
                    <dd className="mono">{rail.queues.join(' · ')}</dd>
                  </div>
                )}
              </dl>
            ) : (
              <p className="small muted">It reaches no table and queues nothing archdoc followed.</p>
            )}
          </section>
          {setsOff.length > 0 && (
            <section>
              <h2>What it sets off in the background</h2>
              <div className="proc-rows">
                {setsOff.map((j) => (
                  <button key={j} className="proc-row-link mono" onClick={() => go({ screen: 'entries', focus: j })}>
                    {entryLabel(model, j)}
                  </button>
                ))}
              </div>
            </section>
          )}
          <section>
            <div className="proc-side-head">
              <h2>Examples</h2>
              {examples.length > 0 && <span className="muted">{plural(examples.length, 'path, played', 'paths, played')}</span>}
            </div>
            {!it && <p className="proc-none">Examples come with Enhance with AI.</p>}
            {it && examples.length === 0 && <p className="proc-none">None of the scenarios is an example of it. Its whole process is here.</p>}
            {examples.map(({ s, index }) => (
              <div key={index} className={`proc-example ${route.lit === slugs[index] ? 'on' : ''}`}>
                <span className="eyebrow-sm">Scenario · one path</span>
                <span className="proc-example-title">{s.title}</span>
                {s.moment && <span className="proc-example-moment interp-sentence">{s.moment}</span>}
                <span className="proc-example-ways">
                  <button className="btn btn-outline" aria-pressed={route.lit === slugs[index]} onClick={() => (route.lit === slugs[index] ? open({ lit: undefined }) : showPath(index, s))}>
                    {route.lit === slugs[index] ? 'Every branch' : 'Show its path'}
                  </button>
                  <button className="btn btn-ink" onClick={() => go({ screen: 'scenario', focus: slugs[index], way: 'played' })}>
                    <PlayMark /> Play it
                  </button>
                </span>
              </div>
            ))}
          </section>
          {others.length > 0 && (
            <section>
              <h2>Its other ways in</h2>
              <p className="small muted">The rail starts from {entryLabel(model, start!)}. The process starts these ways too:</p>
              <div className="proc-rows">
                {others.slice(0, 30).map((m) => (
                  <button key={m} className="proc-row-link mono" onClick={() => open({ start: m, step: undefined, lit: undefined })}>
                    {entryLabel(model, m)}
                  </button>
                ))}
                {others.length > 30 && <span className="small muted">and {others.length - 30} more, in Every entry point</span>}
              </div>
            </section>
          )}
          <section className="step-away">
            <h2>One step away</h2>
            <button className="away-row" onClick={() => go({ screen: 'entries', focus: start })}>
              <span className="away-l">Its entry point →</span>
              <span className="away-s">In Reference: the route, page or job it starts from</span>
            </button>
            {(rail.writes.length > 0 || rail.reads.length > 0) && (
              <button className="away-row" onClick={() => go({ screen: 'data' })}>
                <span className="away-l">What it stores →</span>
                <span className="away-s">In Data: the tables it writes, as concepts</span>
              </button>
            )}
          </section>
        </aside>
      </div>
    </div>
  )
}

/** The play glyph, on what plays a walk. */
function PlayMark() {
  return (
    <svg aria-hidden="true" width="9" height="9" viewBox="0 0 14 14" fill="currentColor">
      <path d="M3 1.5l9.5 5.5L3 12.5z" />
    </svg>
  )
}

// ——— Scenarios: examples of the features ———

/**
 * A walk's path through its feature, as a strip: each step of the rail filled where the walk goes,
 * hollow where it doesn't, an early end as a small ✕, the background dashed.
 */
export function PathStrip({ s, model }: { s: Scenario; model: Model }) {
  const rail = useMemo(() => railOf(s.flow, model), [s.flow, model])
  const path = pathOn(rail, s)
  return (
    <span className="path-strip" aria-label={`Its path: ${[...path].filter((x) => 'k' in x && x.k === 'step').length} of ${rail.steps} steps`}>
      {rail.items.map((x, i) => {
        if (x.k === 'step') return <span key={i} className={`path-dot ${path.has(x) ? 'on' : ''}`} />
        if (x.k === 'exit') return <span key={i} className={`path-x ${x.fails ? 'fails' : ''}`} />
        return (
          <Fragment key={i}>
            <span className="path-rule" />
            {x.rows.flat().map((l) => (
              <span key={l.job} className={`path-dot later ${path.has(l) ? 'on' : ''}`} />
            ))}
          </Fragment>
        )
      })}
    </span>
  )
}

/** Scenarios (§16.11): examples of the features, grouped by the feature each is an example of. */
export function Scenarios(props: { it?: Interpretation; missing?: string; summary: Summary; version: number | null; go: Go }) {
  const { it, go } = props
  const { model, error } = useFacts(props.version)
  const question = 'What happens when…?'
  if (!it) {
    if (props.missing === undefined) return <Loading q={question} what="its scenarios" />
    return (
      <div className="reading">
        <div className="page-q">{question}</div>
        <h1 className="page-title">Scenarios</h1>
        <NotExplained why={props.missing} go={go} />
        <p className="lede">Examples of the features come with Enhance with AI: a few walks through a process, each told with a person and a moment.</p>
      </div>
    )
  }
  if (error) return <Failure error={error} />
  if (!model) return <Loading q={question} what="its scenarios" />
  const features = it.features ?? []
  const fslugs = featureSlugs(it)
  const sslugs = scenarioSlugs(it)
  const all = (it.scenarios ?? []).map((s, index) => ({ s, index }))
  const groups = features.map((f, i) => ({ f, i, xs: examplesOf(it, i) })).filter((g) => g.xs.length)
  const loose = all.filter(({ s }) => !s.feature || !/^feature:\d+$/.test(s.feature) || Number(s.feature.slice(8)) > features.length)
  const without = features.length - groups.length
  const card = ({ s, index }: { s: Scenario; index: number }) => (
    <div key={sslugs[index]} className="scenario-card">
      <div className="scenario-card-title">{s.title}</div>
      {s.moment && <div className="scenario-card-moment interp-sentence">{s.moment}</div>}
      <div className="scenario-card-path">
        <PathStrip s={s} model={model} />
        <span>{stepsLine(s)}</span>
      </div>
      <div className="scenario-ways">
        <button className="btn btn-ink" onClick={() => go({ screen: 'scenario', focus: sslugs[index], way: 'played' })}>
          <PlayMark /> Play it
        </button>
        {s.feature && fslugs[Number(s.feature.slice(8)) - 1] && (
          <button className="btn btn-outline" onClick={() => go({ screen: 'feature', focus: fslugs[Number(s.feature!.slice(8)) - 1], lit: sslugs[index] })}>
            Its path in the feature
          </button>
        )}
      </div>
    </div>
  )
  return (
    <div className="reading wide">
      <div className="page-q">{question}</div>
      <h1 className="page-title">Scenarios</h1>
      <p className="lede">
        {all.length === 0
          ? `The explanation tells no example of ${props.summary.name}’s features: none of its flows was long enough to tell.`
          : `Examples of the features: ${all.length === 1 ? 'one walk' : `${all.length} walks`} through a process, each told with a person and a moment. They don’t cover everything; each feature’s page shows its whole process.`}
      </p>
      {all.length > 0 && <AIMark line="Told by AI · the person and the moment are made up; each step stands for proven steps of its flow" by={it.calls?.at(-1)?.model} />}
      {groups.map(({ f, i, xs }) => (
        <section key={fslugs[i]} className="scen-group">
          <div className="scen-group-head">
            <span className="eyebrow-sm">Examples of</span>
            <button className="scen-group-name" onClick={() => go({ screen: 'feature', focus: fslugs[i] })}>
              {f.name} <span aria-hidden="true">→</span>
            </button>
            {(f.starts || f.ends) && (
              <span className="scen-group-line interp-sentence">
                {f.starts}
                {f.starts && f.ends ? ' → ' : ''}
                {f.ends}
              </span>
            )}
          </div>
          <div className="scenario-cards">{xs.map(card)}</div>
        </section>
      ))}
      {loose.length > 0 && (
        <section className="scen-group">
          <div className="scen-group-head">
            <span className="eyebrow-sm">Examples</span>
          </div>
          <div className="scenario-cards">{loose.map(card)}</div>
        </section>
      )}
      {all.length > 0 && without > 0 && (
        <p className="scen-foot">
          {without} of the {features.length} features {without === 1 ? 'has' : 'have'} no example. Each one’s page shows its whole process.
        </p>
      )}
    </div>
  )
}
