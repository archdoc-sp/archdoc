// The parts map's layout: who uses the system at the left, then what they call, then what that keeps and
// calls out to; a part reached by nothing drawn still has its place, and a cycle does not run on.

import { test } from 'node:test'
import assert from 'node:assert/strict'
import type { Model } from '../src/api.ts'
import { arrange } from '../src/ui/partsLayout.ts'

const node = (id: string, kind: string, name = id) => ({ id, name, kind, evidence: 'declared' as const })
const edge = (from: string, to: string) => ({ from, to, provenance: null })

// A ticket shop: a buyer uses the web app, which calls the api; the api keeps a database and calls Stripe.
const shop = {
  nodes: [node('actor:user', 'actor', 'User'), node('svc:web', 'application', 'web'), node('svc:api', 'application', 'api'), node('svc:db', 'datastore', 'db'), node('ext:stripe', 'external', 'Stripe')],
  edges: [edge('actor:user', 'svc:web'), edge('svc:web', 'svc:api'), edge('svc:api', 'svc:db'), edge('svc:api', 'ext:stripe')],
} as unknown as Pick<Model, 'nodes' | 'edges'>

const col = (l: ReturnType<typeof arrange>, id: string) => l.boxes.find((b) => b.id === id)!.x

test('the people at the left, then each part a column further from them than what calls it', () => {
  const l = arrange(shop)
  assert.ok(col(l, 'actor:user') < col(l, 'svc:web'))
  assert.ok(col(l, 'svc:web') < col(l, 'svc:api'))
  assert.ok(col(l, 'svc:api') < col(l, 'svc:db'))
  assert.equal(col(l, 'svc:db') + l.boxes.find((b) => b.id === 'svc:db')!.w / 2, col(l, 'ext:stripe') + l.boxes.find((b) => b.id === 'ext:stripe')!.w / 2)
  assert.equal(l.edges.length, 4)
})

test('every part has a place, inside the picture; components inside a part are not drawn', () => {
  const m = {
    nodes: [...shop.nodes!, node('ext:smtp', 'external', 'Email server (SMTP)'), { ...node('cmp:orders', 'component', 'orders'), parent: 'svc:api' }],
    edges: shop.edges,
  } as unknown as Pick<Model, 'nodes' | 'edges'>
  const l = arrange(m)
  assert.deepEqual(l.boxes.map((b) => b.id).sort(), ['actor:user', 'ext:smtp', 'ext:stripe', 'svc:api', 'svc:db', 'svc:web'])
  for (const b of l.boxes) {
    assert.ok(b.x >= 0 && b.x + b.w <= l.width, b.id)
    assert.ok(b.y >= 0 && b.y <= l.height, b.id)
  }
  // Reached by nothing drawn, an outside service still goes to the right, with the others.
  assert.ok(col(l, 'ext:smtp') > col(l, 'svc:api'))
})

test('a cycle between two parts ends, and both are drawn', () => {
  const m = { nodes: [node('svc:a', 'application', 'a'), node('svc:b', 'application', 'b')], edges: [edge('svc:a', 'svc:b'), edge('svc:b', 'svc:a')] } as unknown as Pick<Model, 'nodes' | 'edges'>
  const l = arrange(m)
  assert.equal(l.boxes.length, 2)
})
