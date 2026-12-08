// A process, as the app draws it (the engine's decisions, "Features as processes"): one flow standing
// still on a rail — what starts it, its steps with the conditions each is made under, where it ends early
// and how, the background its jobs run side by side, and how it ends — read from the flows and chains the
// engine stored. Nothing here is guessed: a start archdoc cannot link is "a request", a step the flow went
// into and found nothing in is folded, and a process whose language is not read for forks is straight.

import type { Chain, Entry, Flow, Interpretation, InterpretedGroup, Model, Process, Provenance, Scenario } from './api'
import { slug } from './explain'

/** What a step does to data: writes or reads a table, queues a job, calls a route, or calls out. */
export interface Data {
  op: 'writes' | 'reads' | 'queues' | 'calls' | 'out'
  what: string
}

/** What starts a process: a person somewhere, a schedule, another process, or a request archdoc cannot link. */
export interface Start {
  kind: 'person' | 'schedule' | 'after' | 'request'
  text: string
  /** The call that starts it there, as written: "uploadRequest". */
  call?: string
  at?: Provenance
  /** The entry it is, for an after: the process that sets it off. */
  entry?: string
}

export interface RailStep {
  k: 'step'
  /** Its number on the rail, from 1. */
  n: number
  /** Its index among the flow's steps, from 0: what a scenario's steps count by. */
  index: number
  from: string
  to: string
  call: string
  /** The component the step's code is in. */
  part?: string
  /** The conditions it is made under, as the code writes them. */
  when?: string
  data: Data[]
  /** Calls the flow went into, and found nothing in, folded before this one. */
  folded: number
  at: Provenance
}

export interface RailExit {
  k: 'exit'
  /** The flow's steps drawn before it: a scenario's path passes it only beyond. */
  index: number
  fails: boolean
  when?: string
  what: string
  /** Who stops: the participant whose code it is in. */
  in: string
  at: Provenance
}

export interface Lane {
  /** The job's entry, or its name when it is no entry of this model. */
  job: string
  name: string
  data: Data[]
  /** Its own flow's steps, all of them. */
  steps: number
  fails: { what: string; when?: string; at: Provenance }[]
  at?: Provenance
}

export interface RailBackground {
  k: 'background'
  /** Rows of jobs that run side by side: those the flow queues, then those they queue. */
  rows: Lane[][]
}

export type RailItem = RailStep | RailExit | RailBackground

export interface Rail {
  entry: string
  starts: Start[]
  items: RailItem[]
  /** Steps on the rail while someone waits; jobs in the background. */
  steps: number
  jobs: number
  fails: RailExit[]
  /** What it writes and reads, over the rail and its background; the jobs it queues. */
  writes: string[]
  reads: string[]
  queues: string[]
  /** The flow was cut where archdoc stopped following it. */
  cut: boolean
  /** No fork is known in it: a straight rail. */
  straight: boolean
}

const label = (e: Entry | undefined, id: string) => (e ? (e.kind === 'http' ? `${e.method} ${e.path}` : e.path || e.id) : id)

/** An entry point by what a person reads: "POST /api/albums", "/albums", "AssetDelete". */
export function entryLabel(model: Model, id: string): string {
  return label((model.entries ?? []).find((e) => e.id === id), id)
}

/** What a step does to data, by the participant it reaches. */
function dataOf(p: Flow['participants'][number] | undefined, call: string, model: Model): Data[] {
  if (!p) return []
  switch (p.kind) {
    case 'table':
      return [{ op: call === 'reads' ? 'reads' : 'writes', what: p.name }]
    case 'job':
      return [{ op: 'queues', what: p.name }]
    case 'route':
      return [{ op: 'calls', what: p.element ? entryLabel(model, p.element) : p.name }]
    case 'unresolved':
      return [{ op: 'out', what: call }]
  }
  return []
}

/** What starts an entry point, from the facts: who calls it and where, when it runs, what sets it off. */
export function startsOf(entry: string, model: Model): Start[] {
  const entries = new Map((model.entries ?? []).map((e) => [e.id, e]))
  const nodes = new Map((model.nodes ?? []).map((n) => [n.id, n]))
  const e = entries.get(entry)
  if (!e) return []
  const out: Start[] = []
  // The pages whose flows call it: a person, on that page.
  for (const f of model.flows ?? []) {
    const page = entries.get(f.entry)
    if (page?.kind !== 'page' || !f.participants.some((p) => p.kind === 'route' && p.element === entry)) continue
    const where = page.path === '/' || page.path === '' ? 'the home page' : page.path
    out.push({ kind: 'person', text: `A person, on ${where} in ${nodes.get(page.container)?.name ?? page.container}`, at: page.provenance })
  }
  for (const c of e.callers ?? []) {
    out.push({ kind: 'person', text: `A person, in ${nodes.get(c.container)?.name ?? c.container}`, call: c.call, at: c.provenance })
  }
  if (e.schedule) out.push({ kind: 'schedule', text: e.schedule, at: e.schedule_provenance })
  // What queues it: another process.
  for (const f of model.flows ?? []) {
    if (f.entry === entry || !f.participants.some((p) => p.kind === 'job' && p.element === entry)) continue
    out.push({ kind: 'after', text: `After ${label(entries.get(f.entry), f.entry)}`, entry: f.entry, at: entries.get(f.entry)?.provenance })
  }
  if (e.kind === 'command') out.push({ kind: 'person', text: `Someone, in a terminal: ${e.path}`, at: e.provenance })
  if (e.kind === 'page' && !out.length) out.push({ kind: 'person', text: `A person opens ${e.path}`, at: e.provenance })
  if (!out.length) out.push({ kind: 'request', text: e.kind === 'job' ? `Queued from code archdoc did not follow` : `A request to ${label(e, entry)}`, at: e.provenance })
  // A page calls the same route in many places: each page once, each caller's container once.
  const seen = new Set<string>()
  return out.filter((s) => {
    const k = s.kind + s.text
    if (seen.has(k)) return false
    seen.add(k)
    return true
  })
}

/** A job's lane: what its own flow writes, reads and queues, and where it fails. */
function laneOf(job: string, name: string, model: Model, flows: Map<string, Flow>): Lane {
  const f = flows.get(job)
  const e = (model.entries ?? []).find((x) => x.id === job)
  const lane: Lane = { job, name, data: [], steps: f?.steps.length ?? 0, fails: [], at: e?.provenance }
  if (!f) return lane
  const parts = new Map(f.participants.map((p) => [p.id, p]))
  for (const st of f.steps) {
    for (const d of dataOf(parts.get(st.to), st.call, model)) {
      if (!lane.data.some((x) => x.op === d.op && x.what === d.what)) lane.data.push(d)
    }
  }
  for (const x of f.exits ?? []) if (x.fails) lane.fails.push({ what: x.what, when: x.when, at: x.provenance })
  return lane
}

/** How deep the rail follows before it folds a call that leads nowhere: the handler and what it calls. */
const shownDepth = 1

/** The rail of an entry point's flow. */
export function railOf(entry: string, model: Model): Rail {
  const flows = new Map((model.flows ?? []).map((f) => [f.entry, f]))
  const f = flows.get(entry)
  const rail: Rail = { entry, starts: startsOf(entry, model), items: [], steps: 0, jobs: 0, fails: [], writes: [], reads: [], queues: [], cut: !!f?.cut, straight: true }
  if (!f) return rail
  const parts = new Map(f.participants.map((p) => [p.id, p]))
  const exits = [...(f.exits ?? [])].sort((a, b) => a.before - b.before)
  let x = 0
  let folded = 0
  const add = (into: string[], v: string) => void (into.includes(v) || into.push(v))
  const exitsBefore = (i: number) => {
    while (x < exits.length && exits[x].before <= i) {
      const e = exits[x++]
      const item: RailExit = { k: 'exit', index: e.before, fails: !!e.fails, when: e.when, what: e.what, in: parts.get(e.at)?.name ?? e.at, at: e.provenance }
      rail.items.push(item)
      if (item.fails) rail.fails.push(item)
      rail.straight = false
    }
  }
  f.steps.forEach((st, i) => {
    exitsBefore(i)
    const to = parts.get(st.to)
    const data = dataOf(to, st.call, model)
    // A call deep in the flow that touches nothing and is made under no condition says little: folded.
    if (st.depth > shownDepth && !data.length && !st.when) {
      folded++
      return
    }
    if (st.when) rail.straight = false
    for (const d of data) {
      if (d.op === 'writes') add(rail.writes, d.what)
      if (d.op === 'reads') add(rail.reads, d.what)
      if (d.op === 'queues') add(rail.queues, d.what)
    }
    rail.items.push({
      k: 'step',
      n: ++rail.steps,
      index: i,
      from: parts.get(st.from)?.name ?? st.from,
      to: to?.name ?? st.to,
      call: st.call,
      part: parts.get(st.from)?.component ?? to?.component,
      when: st.when,
      data,
      folded,
      at: st.provenance,
    })
    folded = 0
  })
  exitsBefore(Number.MAX_SAFE_INTEGER)

  // The background: the jobs it queues side by side, then the jobs they queue, each once.
  const seen = new Set<string>([entry])
  let row = f.participants.filter((p) => p.kind === 'job').map((p) => ({ job: p.element ?? p.name, name: p.name }))
  const rows: Lane[][] = []
  while (row.length && rows.length < 3) {
    const lanes: Lane[] = []
    const next: { job: string; name: string }[] = []
    for (const j of row) {
      if (seen.has(j.job)) continue
      seen.add(j.job)
      const lane = laneOf(j.job, j.name, model, flows)
      lanes.push(lane)
      for (const d of lane.data) {
        if (d.op === 'writes') add(rail.writes, d.what)
        if (d.op === 'reads') add(rail.reads, d.what)
      }
      const jf = flows.get(j.job)
      for (const p of jf?.participants ?? []) if (p.kind === 'job') next.push({ job: p.element ?? p.name, name: p.name })
    }
    if (lanes.length) rows.push(lanes)
    row = next
  }
  if (rows.length) {
    rail.items.push({ k: 'background', rows })
    rail.jobs = rows.reduce((n, r) => n + r.length, 0)
  }
  rail.reads = rail.reads.filter((t) => !rail.writes.includes(t))
  return rail
}

/** Every chain's address, before AI names them: its main entry point as a slug. */
export function chainSlugs(model: Model): string[] {
  const seen = new Map<string, number>()
  return (model.chains ?? []).map((c) => {
    const s = slug(entryLabel(model, c.main)) || 'chain'
    const n = (seen.get(s) ?? 0) + 1
    seen.set(s, n)
    return n === 1 ? s : `${s}-${n}`
  })
}

/** A chain's name before AI names it: "POST /api/albums, and 11 routes and 2 jobs". */
export function chainName(c: Chain, model: Model): string {
  const entries = new Map((model.entries ?? []).map((e) => [e.id, e]))
  const count = new Map<string, number>()
  for (const m of c.members.slice(1)) {
    const k = entries.get(m)?.kind ?? ''
    count.set(k, (count.get(k) ?? 0) + 1)
  }
  const kinds: [string, string, string][] = [
    ['http', 'route', 'routes'],
    ['page', 'page', 'pages'],
    ['command', 'command', 'commands'],
    ['job', 'job', 'jobs'],
  ]
  const more = kinds.flatMap(([k, one, many]) => {
    const n = count.get(k) ?? 0
    return n === 0 ? [] : [`${n} ${n === 1 ? one : many}`]
  })
  const head = entryLabel(model, c.main)
  if (!more.length) return head
  return `${head}, and ${more.length > 1 ? `${more.slice(0, -1).join(', ')} and ${more[more.length - 1]}` : more[0]}`
}

/** The chains a feature is made of, as the model holds them, largest first. */
export function featureChains(f: InterpretedGroup, model: Model): Chain[] {
  const want = new Set(f.chains ?? [])
  return (model.chains ?? []).filter((c) => want.has(c.id))
}

/**
 * The entry point a feature's rail starts from: the main entry of its largest chain — the one a person
 * or a schedule starts that reaches most — or, for an explanation made before chains, its first member.
 */
export function mainEntry(f: InterpretedGroup, model: Model): string | undefined {
  return f.process?.flow ?? featureChains(f, model)[0]?.main ?? f.members[0]
}

/**
 * What AI said of a rail's steps, where its process was told along this rail's flow: each sentence on
 * the first step drawn in the run it stands for — or the next drawn, when every step of the run is
 * folded — and the background's sentences apart, for the background drawn below.
 */
export function saysOn(rail: Rail, p: Process | undefined): { steps: Map<number, string>; later: string[] } {
  const out = { steps: new Map<number, string>(), later: [] as string[] }
  if (!p || p.flow !== rail.entry) return out
  if (p.background?.text) out.later.push(p.background.text)
  const drawn = rail.items.filter((x): x is RailStep => x.k === 'step')
  for (const st of p.steps ?? []) {
    if (st.background) {
      out.later.push(st.text)
      continue
    }
    const at = drawn.find((x) => x.index + 1 >= st.from)
    if (!at) continue
    const before = out.steps.get(at.n)
    out.steps.set(at.n, before ? `${before} ${st.text}` : st.text)
  }
  return out
}

/** The scenarios that are examples of a feature, with their indexes. */
export function examplesOf(it: Interpretation, feature: number): { s: Scenario; index: number }[] {
  return (it.scenarios ?? []).map((s, index) => ({ s, index })).filter(({ s }) => s.feature === `feature:${feature + 1}`)
}

/**
 * Which items of a rail a scenario's walk passes: every step of its flow up to the last its own steps
 * stand for, and the background jobs its later steps cross. A walk never takes an early end here: the
 * scenario says where it ends, not which exit it is.
 */
export function pathOn(rail: Rail, s: Scenario): Set<RailItem | Lane> {
  const out = new Set<RailItem | Lane>()
  if (s.flow !== rail.entry) return out
  const own = s.steps.filter((x) => !x.background)
  const last = own.length ? Math.max(...own.map((x) => x.to)) : 0
  const crossed = new Set(s.steps.filter((x) => x.background).flatMap((x) => x.crosses ?? []))
  for (const it of rail.items) {
    if (it.k === 'step' && it.index < last) out.add(it)
    if (it.k === 'background') {
      for (const row of it.rows) for (const lane of row) if (crossed.has(lane.job)) out.add(lane)
      if (it.rows.some((r) => r.some((l) => out.has(l)))) out.add(it)
    }
  }
  return out
}

/** How many entry points of each kind a set holds: "300 routes, 64 jobs, 55 pages, 18 commands". */
export function kindsLine(ids: string[], model: Model): string {
  const entries = new Map((model.entries ?? []).map((e) => [e.id, e]))
  const n = (k: string) => ids.filter((id) => entries.get(id)?.kind === k).length
  const parts: [number, string, string][] = [
    [n('http'), 'route', 'routes'],
    [n('job'), 'job', 'jobs'],
    [n('page'), 'page', 'pages'],
    [n('command'), 'command', 'commands'],
  ]
  return parts
    .filter(([c]) => c > 0)
    .map(([c, one, many]) => `${c} ${c === 1 ? one : many}`)
    .join(', ')
}

/** An early end's short name, from its code: the message it answers with, else the error's kind. */
export function failLabel(what: string): string {
  const said = what.match(/\(\s*(['"`])((?:(?!\1).)+)\1/)
  if (said) return said[2].replace(/\$\{[^}]*\}/g, '…')
  const kind = what.match(/^(?:new\s+)?([A-Z][A-Za-z]*?)(?:Exception|Error)\b/)
  if (kind) return kind[1].replace(/([a-z])([A-Z])/g, '$1 $2').toLowerCase()
  return what.length > 48 ? `${what.slice(0, 46)}…` : what
}
