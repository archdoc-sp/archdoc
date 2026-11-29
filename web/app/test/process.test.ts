// A process as the app draws it: one flow on a rail — what starts it, its steps with their conditions and
// data, where it ends early, its background in lanes — and the chains named before AI names them.

import { test } from 'node:test'
import assert from 'node:assert/strict'
import type { Model, Process, Scenario } from '../src/api.ts'
import { chainName, chainSlugs, failLabel, kindsLine, mainEntry, pathOn, railOf, saysOn, startsOf } from '../src/process.ts'

const at = (file: string, line: number) => ({ file, line })

// A shop: placing an order writes it, ships it in the background — the shipping job queues a receipt —
// and fails when the cart is empty; the cart page and the mobile app call it; a nightly job restocks.
const model = {
  nodes: [
    { id: 'svc:api', name: 'api', kind: 'application' },
    { id: 'app:web', name: 'web', kind: 'application' },
    { id: 'app:mobile', name: 'mobile', kind: 'application' },
  ],
  edges: [],
  entries: [
    {
      id: 'route:api POST /orders', kind: 'http', method: 'POST', path: '/orders', handler: 'OrderController.place', container: 'svc:api',
      callers: [{ container: 'app:mobile', call: 'placeOrder', provenance: at('mobile/lib/orders.dart', 12) }], provenance: at('api/orders.ts', 4),
    },
    { id: 'route:api GET /orders', kind: 'http', method: 'GET', path: '/orders', handler: 'OrderController.list', container: 'svc:api', provenance: at('api/orders.ts', 20) },
    { id: 'page:web /cart', kind: 'page', method: '', path: '/cart', handler: '', container: 'app:web', provenance: at('web/cart/+page.svelte', 1) },
    { id: 'job:api ship', kind: 'job', method: '', path: 'ship', handler: 'Shipper.ship', container: 'svc:api', provenance: at('api/ship.ts', 3) },
    { id: 'job:api receipt', kind: 'job', method: '', path: 'receipt', handler: 'Mailer.receipt', container: 'svc:api', provenance: at('api/mail.ts', 3) },
    { id: 'job:api restock', kind: 'job', method: '', path: 'restock', handler: 'Stock.restock', container: 'svc:api', schedule: 'every 24 hours', schedule_provenance: at('api/jobs.ts', 9), provenance: at('api/stock.ts', 2) },
  ],
  flows: [
    {
      entry: 'route:api POST /orders',
      participants: [
        { id: 'C', name: 'OrderController', kind: 'class', component: 'cmp:api/orders' },
        { id: 'S', name: 'OrderService', kind: 'class', component: 'cmp:api/orders' },
        { id: 'V', name: 'Validator', kind: 'class' },
        { id: 't', name: 'orders', kind: 'table', element: 'table:orders' },
        { id: 'j', name: 'ship', kind: 'job', element: 'job:api ship' },
      ],
      steps: [
        { from: 'C', to: 'S', call: 'place', depth: 0, provenance: at('api/orders.ts', 6) },
        { from: 'S', to: 'V', call: 'normalise', depth: 1, provenance: at('api/order.service.ts', 10) },
        { from: 'V', to: 'V', call: 'trim', depth: 2, provenance: at('api/validator.ts', 3) },
        { from: 'S', to: 't', call: 'writes', depth: 1, provenance: at('api/order.service.ts', 14) },
        { from: 'S', to: 'j', call: 'queues', depth: 1, when: 'order.paid', provenance: at('api/order.service.ts', 16) },
      ],
      exits: [{ before: 1, at: 'S', depth: 1, fails: true, when: 'cart.empty', what: "BadRequestException('empty')", provenance: at('api/order.service.ts', 9) }],
    },
    {
      entry: 'job:api ship',
      participants: [
        { id: 'H', name: 'Shipper', kind: 'class' },
        { id: 's', name: 'shipments', kind: 'table', element: 'table:shipments' },
        { id: 'r', name: 'receipt', kind: 'job', element: 'job:api receipt' },
      ],
      steps: [
        { from: 'H', to: 's', call: 'writes', depth: 0, provenance: at('api/ship.ts', 5) },
        { from: 'H', to: 'r', call: 'queues', depth: 0, provenance: at('api/ship.ts', 6) },
      ],
      exits: [{ before: 0, at: 'H', depth: 0, fails: true, what: "Error('no address')", provenance: at('api/ship.ts', 4) }],
    },
    {
      entry: 'page:web /cart',
      participants: [
        { id: 'P', name: 'cart', kind: 'module' },
        { id: 'R', name: 'POST /orders', kind: 'route', element: 'route:api POST /orders' },
      ],
      steps: [{ from: 'P', to: 'R', call: 'POST', depth: 0, provenance: at('web/cart/+page.svelte', 30) }],
    },
  ],
  chains: [
    { id: 'chain:route:api POST /orders', main: 'route:api POST /orders', members: ['route:api POST /orders', 'job:api ship', 'page:web /cart', 'route:api GET /orders'], why: ['writes orders'], last: 'receipt' },
    { id: 'chain:job:api restock', main: 'job:api restock', members: ['job:api restock'] },
    { id: 'chain:job:api receipt', main: 'job:api receipt', members: ['job:api receipt'] },
  ],
} as unknown as Model

test('what starts it: the pages that call it, its callers in other apps, its schedule, what queues it', () => {
  assert.deepEqual(
    startsOf('route:api POST /orders', model).map((s) => `${s.kind}: ${s.text}${s.call ? ` (${s.call})` : ''}`),
    ['person: A person, on /cart in web', 'person: A person, in mobile (placeOrder)'],
  )
  assert.deepEqual(startsOf('job:api restock', model).map((s) => `${s.kind}: ${s.text}`), ['schedule: every 24 hours'])
  assert.deepEqual(startsOf('job:api ship', model).map((s) => `${s.kind}: ${s.text}`), ['after: After POST /orders'])
  assert.deepEqual(startsOf('route:api GET /orders', model).map((s) => `${s.kind}: ${s.text}`), ['request: A request to GET /orders'], 'a start archdoc cannot link is a request')
})

test('the rail: steps numbered, a call deep inside that touches nothing folded, an early end where the code has it, the background in rows', () => {
  const r = railOf('route:api POST /orders', model)
  const items = r.items.map((x) => {
    if (x.k === 'step') return `${x.n}. ${x.from} → ${x.to}.${x.call}${x.when ? ` if ${x.when}` : ''}${x.data.length ? ` [${x.data.map((d) => `${d.op} ${d.what}`).join(', ')}]` : ''}${x.folded ? ` (+${x.folded} folded)` : ''}`
    if (x.k === 'exit') return `✕ ${x.when}: ${x.what}`
    return `background: ${x.rows.map((row) => row.map((l) => `${l.name} [${l.data.map((d) => `${d.op} ${d.what}`).join(', ')}]${l.fails.length ? ' ✕' : ''}`).join(' | ')).join(' / ')}`
  })
  assert.deepEqual(items, [
    '1. OrderController → OrderService.place',
    '✕ cart.empty: BadRequestException(\'empty\')',
    '2. OrderService → Validator.normalise',
    '3. OrderService → orders.writes [writes orders] (+1 folded)',
    '4. OrderService → ship.queues if order.paid [queues ship]',
    'background: ship [writes shipments, queues receipt] ✕ / receipt []',
  ])
  assert.equal(r.steps, 4)
  assert.equal(r.jobs, 2)
  assert.equal(r.fails.length, 1)
  assert.deepEqual([r.writes, r.queues], [['orders', 'shipments'], ['ship']])
  assert.equal(r.straight, false)
  assert.equal(railOf('route:api GET /orders', model).items.length, 0, 'an entry archdoc did not follow has nothing on its rail')
})

test('a walk lights the steps its own steps stand for and the jobs its later steps cross', () => {
  const r = railOf('route:api POST /orders', model)
  const s = {
    title: 'Ana places an order', flow: 'route:api POST /orders', mark: 'written-by-ai',
    steps: [
      { text: 'Ana pays.', from: 1, to: 4 },
      { text: 'It ships.', from: 6, to: 6, background: true, crosses: ['job:api ship'] },
    ],
  } as Scenario
  const lit = pathOn(r, s)
  const steps = r.items.filter((x) => x.k === 'step' && lit.has(x)).map((x) => (x.k === 'step' ? x.n : 0))
  assert.deepEqual(steps, [1, 2, 3], 'the flow\'s steps 1–4, the folded one among them; the fifth, under its condition, not')
  const bg = r.items.find((x) => x.k === 'background')
  assert.ok(bg && bg.k === 'background' && lit.has(bg.rows[0][0]) && !lit.has(bg.rows[1][0]), 'ship, which a later step crosses; not the receipt')
  assert.equal(pathOn(r, { ...s, flow: 'job:api ship' }).size, 0, 'a walk of another flow lights nothing here')
})

test('before AI, a chain is named by its entry point and how many more of each kind; its address is that name', () => {
  assert.equal(chainName(model.chains![0], model), 'POST /orders, and 1 route, 1 page and 1 job')
  assert.equal(chainName(model.chains![1], model), 'restock')
  assert.deepEqual(chainSlugs(model), ['post-orders', 'restock', 'receipt'])
  assert.equal(mainEntry({ name: 'Ordering', says: '', members: ['page:web /cart'], chains: ['chain:route:api POST /orders'], mark: 'written-by-ai' }, model), 'route:api POST /orders')
  assert.equal(mainEntry({ name: 'Old', says: '', members: ['route:api GET /orders'], mark: 'written-by-ai' }, model), 'route:api GET /orders', 'an explanation made before chains: its first member')
  assert.equal(kindsLine(model.entries!.map((e) => e.id), model), '2 routes, 3 jobs, 1 page')
})

test('a process as AI told it: each sentence on the first step drawn in its run, a folded run on the next drawn, the background apart', () => {
  const r = railOf('route:api POST /orders', model)
  const p = {
    flow: 'route:api POST /orders',
    overview: { text: 'Placing an order keeps it and ships it later.', cites: [], mark: 'written-by-ai' },
    steps: [
      { text: 'The order arrives.', from: 1, to: 2 },
      { text: 'It is tidied.', from: 3, to: 3 },
      { text: 'It is kept.', from: 4, to: 5 },
      { text: 'It ships later.', from: 6, to: 6, background: true },
    ],
    background: { text: 'Shipping, then a receipt.', cites: [], mark: 'written-by-ai' },
  } as Process
  const says = saysOn(r, p)
  assert.deepEqual([...says.steps], [[1, 'The order arrives.'], [3, 'It is tidied. It is kept.']])
  assert.deepEqual(says.later, ['Shipping, then a receipt.', 'It ships later.'])
  assert.equal(saysOn(railOf('job:api ship', model), p).steps.size, 0, 'told along another flow: nothing on this rail')
  assert.equal(mainEntry({ name: 'Ordering', says: '', members: ['page:web /cart'], chains: ['chain:route:api POST /orders'], process: { ...p, flow: 'page:web /cart' }, mark: 'written-by-ai' }, model), 'page:web /cart', 'the flow its process was told along')
})

test('an early end is named by the message its code answers with, else by the kind of error', () => {
  assert.equal(failLabel("ConflictException('Sold out')"), 'Sold out')
  assert.equal(failLabel('BadRequestException(`An order is for 1 to ${MAX} tickets`)'), 'An order is for 1 to … tickets')
  assert.equal(failLabel('new NotFoundException()'), 'not found')
  assert.equal(failLabel('ServiceUnavailableError'), 'service unavailable')
  assert.equal(failLabel('return null'), 'return null')
})
