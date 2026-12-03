// The tables' lines: each end drawn as the engine read it from the keys, not as an arrowhead.

import { test } from 'node:test'
import assert from 'node:assert/strict'
import { toFlow } from '../src/screens/explorer/scene.ts'
import type { RouteData } from '../src/screens/explorer/scene.ts'
import type { SceneResponse } from '../src/api.ts'

const at = { file: 'db.sql', line: 1 }
const table = (id: string) => ({ id, name: id, kind: 'table', provenance: at })
const box = (id: string, y: number) => ({ id, rect: { x: 0, y, w: 252, h: 80 } })

function scene(relations?: SceneResponse['relations']): SceneResponse {
  return {
    version: 1,
    view: 'data:api',
    model: {
      name: 'shop',
      nodes: [table('orders'), table('events'), table('tags')],
      edges: [
        { from: 'orders', to: 'events', label: 'event_id', provenance: [at] },
        { from: 'tags', to: 'events', provenance: [at] },
      ],
    },
    layout: {
      boxes: [box('events', 0), box('orders', 160), box('tags', 320)],
      paths: [
        { from: 'orders', to: 'events', label: 'event_id', curve: [{ x: 10, y: 80 }, { x: 10, y: 120 }, { x: 10, y: 140 }, { x: 10, y: 160 }] },
        { from: 'tags', to: 'events', curve: [{ x: 20, y: 80 }, { x: 20, y: 200 }, { x: 20, y: 300 }, { x: 20, y: 320 }] },
      ],
    },
    components: [],
    data: [],
    relations,
  } as unknown as SceneResponse
}

const flow = (sc: SceneResponse) =>
  toFlow(sc, sc.layout, { selected: null, focus: false, find: '', placed: new Set(), isNew: new Set() })
    .edges.map((e) => [e.source + '>' + e.target, (e.data as RouteData).erd] as const)

test('a line between tables starts at the table pointed at, and each end says its kind', () => {
  const got = new Map(flow(scene([
    { from: 'orders', to: 'events', columns: ['event_id'], from_end: 'zero-many', to_end: 'one' },
    { from: 'tags', to: 'events' },
  ])))
  assert.deepEqual(got.get('orders>events'), { start: 'one', end: 'zero-many' })
  // A relation without a column: a plain line, no kind and no arrowhead.
  assert.deepEqual(got.get('tags>events'), { start: undefined, end: undefined })
})

test('a view with no relations keeps its arrows', () => {
  for (const [, erd] of flow(scene())) assert.equal(erd, undefined)
})
