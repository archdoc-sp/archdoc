// The parts map's layout (ui/PartsMap.tsx): who uses the system at the left, then what they call, then
// what that keeps and calls out to — a column by how far each part is from the people, a row by its callers.

import type { Model } from '../api'

const KINDS = new Set(['actor', 'person', 'application', 'datastore', 'queue', 'external'])
export const H = 40
const GAP_X = 56
const GAP_Y = 22
const PAD = 16

export interface Box {
  id: string
  name: string
  kind: string
  x: number
  y: number
  w: number
}

export const isPerson = (k: string) => k === 'actor' || k === 'person'

/** Where each part goes: a column by how far it is from the people who use the system, a row by its callers. */
/** Compact, for a narrow frame: the columns closer, each box as narrow as its name allows. */
export function arrange(model: Pick<Model, 'nodes' | 'edges'>, compact = false) {
  const gapX = compact ? 28 : GAP_X
  const nodes = (model.nodes ?? []).filter((n) => KINDS.has(n.kind) && !n.parent)
  const ids = new Set(nodes.map((n) => n.id))
  const edges = (model.edges ?? []).filter((e) => e.from !== e.to && ids.has(e.from) && ids.has(e.to))
  const rank = new Map<string, number>()
  for (const n of nodes) rank.set(n.id, isPerson(n.kind) ? 0 : 1)
  // The longest way in from the people, a pass per part at most, so a cycle cannot run on.
  for (let pass = 0; pass < nodes.length; pass++) {
    let moved = false
    for (const e of edges) {
      const from = nodes.find((n) => n.id === e.from)!
      const to = nodes.find((n) => n.id === e.to)!
      if (isPerson(to.kind)) continue
      const r = rank.get(from.id)! + 1
      if (r > rank.get(to.id)! && r < nodes.length + 1) {
        rank.set(to.id, r)
        moved = true
      }
    }
    if (!moved) break
  }
  const last = Math.max(1, ...rank.values())
  // What is only kept or called out to, and is reached by nothing drawn, goes to the right, with the others.
  for (const n of nodes) if ((n.kind === 'datastore' || n.kind === 'external' || n.kind === 'queue') && !edges.some((e) => e.to === n.id)) rank.set(n.id, last)
  const cols: string[][] = []
  for (const n of nodes) (cols[rank.get(n.id)!] ??= []).push(n.id)
  const columns = cols.filter((c) => c?.length)
  // Each column ordered by where its callers sit, so the arrows cross as little as they can.
  const row = new Map<string, number>()
  columns.forEach((col, ci) => {
    if (ci > 0) {
      const at = (id: string) => {
        const from = edges.filter((e) => e.to === id).map((e) => row.get(e.from)).filter((x): x is number => x !== undefined)
        return from.length ? from.reduce((a, b) => a + b, 0) / from.length : 1e6
      }
      col.sort((a, b) => at(a) - at(b))
    }
    col.forEach((id, i) => row.set(id, i))
  })
  const name = new Map(nodes.map((n) => [n.id, n]))
  const width = (id: string) => {
    const n = name.get(id)!
    if (compact) return Math.max(isPerson(n.kind) ? 56 : 64, n.name.length * 7.4 + 16)
    return isPerson(n.kind) ? Math.max(76, n.name.length * 7.4 + 22) : Math.max(96, n.name.length * 7.6 + 28)
  }
  const tallest = Math.max(...columns.map((c) => c.length))
  const boxes: Box[] = []
  let x = PAD
  for (const col of columns) {
    const w = Math.max(...col.map(width))
    const top = PAD + ((tallest - col.length) * (H + GAP_Y)) / 2
    col.forEach((id, i) => {
      const n = name.get(id)!
      boxes.push({ id, name: n.name, kind: n.kind, x: x + (w - width(id)) / 2, y: top + i * (H + GAP_Y), w: width(id) })
    })
    x += w + gapX
  }
  return { boxes, edges, width: x - gapX + PAD, height: PAD * 2 + tallest * H + (tallest - 1) * GAP_Y }
}
