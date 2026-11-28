import { test } from 'node:test'
import assert from 'node:assert/strict'
import { hiddenWhy, stripAI, withoutAI } from '../src/aiwork.ts'
import type { Source } from '../src/source.ts'

// Show the AI's work, off: what a model wrote goes from every answer, and what the code says stays.
test('a model’s words go; the code’s stay', () => {
  const model = {
    nodes: [
      { id: 'api', name: 'api', description: 'Serves the orders', description_provenance: { origin: 'model', file: '', line: 0 } },
      { id: 'db', name: 'db', description: 'Postgres 16', description_provenance: { origin: 'compose', file: 'compose.yaml', line: 4 }, technology: 'postgres' },
    ],
    edges: [{ from: 'api', to: 'db', label: 'Reads orders', label_provenance: { origin: 'model', file: '', line: 0 } }],
    explanations: [{ element: 'api', claims: [{ text: 'Takes orders', facts: [], cites: [] }], fingerprint: 'x', provenance: { origin: 'model', file: '', line: 0 } }],
  }
  assert.deepEqual(stripAI(model), {
    nodes: [
      { id: 'api', name: 'api' },
      { id: 'db', name: 'db', description: 'Postgres 16', description_provenance: { origin: 'compose', file: 'compose.yaml', line: 4 }, technology: 'postgres' },
    ],
    edges: [{ from: 'api', to: 'db' }],
    explanations: [],
  })
})

test('an element’s own explanations, listed alone, go too', () => {
  const list = [
    { element: 'api', claims: [], fingerprint: 'x', provenance: { origin: 'model', file: '', line: 0 } },
    { element: 'db', name: 'db' },
  ]
  assert.deepEqual(stripAI(list), [{ element: 'db', name: 'db' }])
})

const answering = (body: unknown): Source =>
  ({
    capabilities: { place: 'local' },
    get: async () => new Response(JSON.stringify(body), { headers: { 'Content-Type': 'application/json' } }),
  }) as unknown as Source

test('hidden, the whole system explained answers as not there; the AI’s record still reads', async () => {
  const s = withoutAI(answering({ description: 'x', description_provenance: { origin: 'model' } }))
  await assert.rejects(s.get('/api/interpretation?version=3'), { message: hiddenWhy })
  assert.deepEqual(await (await s.get('/api/model')).json(), {})
  assert.deepEqual(await (await s.get('/api/ai/enhanced')).json(), { description: 'x', description_provenance: { origin: 'model' } })
})
