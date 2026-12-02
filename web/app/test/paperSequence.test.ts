// The PDF draws a chapter's sequence diagrams instead of printing their Mermaid: read back as the
// engine writes them (FlowMermaid), and left as code when they say anything the drawing would not.

import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readSequence, splitSequences } from '../src/paperSequence.ts'

// As the Runtime View writes a flow: a step under a condition in an opt box, a note where it stops.
const flow = `sequenceDiagram
    participant p0 as RefundsController
    participant p1 as RefundsService
    participant p2 as orders (table)
    participant p3 as send-refund-confirmation (queued job)
    participant p4 as address computed at run time
    p0->>p1: refund
    p1->>p2: reads
    opt !order
    Note over p1: ✕ NotFoundException('No order has this id')
    end
    opt order.status === 'paid' || order.status === 'refunded'
    Note over p1: ↩ return
    end
    p1->>p2: updates
    p1->>p3: queues
    p1->>p4: fetch
`

test('a flow is read back: its lanes, its steps in order, the boxes and where it stops', () => {
  const s = readSequence(flow)!
  assert.ok(s)
  assert.deepEqual(
    s.lanes.map((l) => [l.name, l.kind]),
    [
      ['RefundsController', 'code'],
      ['RefundsService', 'code'],
      ['orders', 'table'],
      ['send-refund-confirmation', 'job'],
      ['an address computed at run time', 'unresolved'],
    ],
  )
  assert.equal(s.steps, 5)
  assert.deepEqual(
    s.blocks.map((b) => b.type),
    ['rows', 'opt', 'opt', 'rows'],
  )
  const [first, fails, returns, last] = s.blocks
  assert.deepEqual(
    first.rows.map((r) => (r.type === 'step' ? `${r.n} ${r.from}>${r.to} ${r.call}` : '')),
    ['1 p0>p1 refund', '2 p1>p2 reads'],
  )
  assert.equal(fails.type === 'opt' && fails.when, '!order')
  assert.deepEqual(fails.rows[0], { type: 'stop', at: 'p1', fails: true, what: "NotFoundException('No order has this id')" })
  assert.deepEqual(returns.rows[0], { type: 'stop', at: 'p1', fails: false, what: 'return' })
  assert.equal(last.rows.length, 3, 'the steps after the boxes number on: 3, 4, 5')
  assert.equal(last.rows[2].type === 'step' && last.rows[2].n, 5)
})

test('what the drawing does not show stays code', () => {
  assert.equal(readSequence('graph TD\n A-->B'), undefined, 'not a sequence')
  assert.equal(readSequence('sequenceDiagram\n participant A\n loop every minute\n A->>A: tick\n end'), undefined, 'a loop')
  assert.equal(readSequence('sequenceDiagram\n A->>B: x\n opt a\n opt b\n A->>B: y\n end\n end'), undefined, 'boxes inside boxes')
  assert.equal(readSequence('sequenceDiagram\n participant A'), undefined, 'nothing happens')
  const reply = readSequence('sequenceDiagram\n A->>B: ask\n B-->>A: answer')!
  assert.equal(reply.blocks[0].rows[1].type === 'step' && reply.blocks[0].rows[1].reply, true, 'a reply is drawn as one')
})

test('a chapter is cut around its sequences, and only those', () => {
  const md = `Before.\n\n\`\`\`mermaid\n${flow}\`\`\`\n\nBetween.\n\n\`\`\`mermaid\ngraph TD\n A-->B\n\`\`\`\n\nAfter.\n`
  const pieces = splitSequences(md)
  assert.equal(pieces.length, 3)
  assert.ok('markdown' in pieces[0] && pieces[0].markdown.includes('Before.'))
  assert.ok('sequence' in pieces[1] && pieces[1].sequence.steps === 5)
  assert.ok('markdown' in pieces[2] && pieces[2].markdown.includes('graph TD'), 'a flowchart stays in the text, as code')
  assert.deepEqual(splitSequences('No diagrams.'), [{ markdown: 'No diagrams.' }])
})
