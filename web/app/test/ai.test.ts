// Who answered, and where, as the app says it: from the engine's records first, by a model's name only
// where the name cannot be a local model's; a refused key in its provider's name.

import { test } from 'node:test'
import assert from 'node:assert/strict'
import type { Enhancement } from '../src/api.ts'
import { companyOf, keyRefused, online, providerName, providerOfModel, whereOf, whereRan } from '../src/ai.ts'

const entry = (where: 'online' | 'local', models: string[], provider?: string): Enhancement => ({ at: '2026-11-26T10:00:00Z', where, provider, models, cost: 0, cost_known: true })

test('a model ran where its enhancement says', () => {
  const history = [entry('online', ['gpt-5.4-mini'], 'openai'), entry('local', ['gpt-oss:20b']), entry('online', ['claude-haiku-5-5'])]
  assert.equal(whereOf('gpt-5.4-mini', history), 'online with OpenAI')
  assert.equal(whereOf('gpt-oss:20b', history), 'on this machine')
  // An entry from before there were providers is Claude's, which is just "online", as it always was.
  assert.equal(whereOf('claude-haiku-5-5', history), 'online')
})

test('with no record, a model is told by its name — never a local model as OpenAI', () => {
  assert.equal(whereOf('gemini-3.8-flash'), 'online with Gemini')
  assert.equal(whereOf('gpt-6.1-terra'), 'online with OpenAI')
  assert.equal(whereOf('claude-sonnet-5-5'), 'online')
  for (const local of ['gpt-oss:20b', 'openai/gpt-oss-20b', 'gpt-oss-20b', 'qwen3:14b']) {
    assert.equal(providerOfModel(local), undefined, local)
    assert.equal(whereOf(local), 'on this machine', local)
  }
})

test('providers by their names, and runs by who answered', () => {
  assert.equal(providerName(), 'Claude')
  assert.equal(providerName('gemini'), 'Gemini')
  assert.equal(companyOf('gemini'), 'Google')
  assert.equal(online('anthropic'), 'online')
  assert.equal(whereRan('openai'), 'online with OpenAI')
  assert.equal(whereRan('local'), 'on this machine')
  assert.equal(whereRan(''), '')
})

test('a refused key is said in its provider’s name, with the variable to check', () => {
  assert.deepEqual(keyRefused('OpenAI refused the key — check OPENAI_API_KEY, then run archdoc restart in the terminal where it is set. This try cost nothing'), {
    company: 'OpenAI',
    keyVar: 'OPENAI_API_KEY',
  })
  assert.deepEqual(keyRefused('explaining failed, nothing written: Google refused the key — check GEMINI_API_KEY, then run archdoc restart'), { company: 'Google', keyVar: 'GEMINI_API_KEY' })
  assert.deepEqual(keyRefused('no valid Anthropic credentials — set ANTHROPIC_API_KEY'), { company: 'Anthropic', keyVar: 'ANTHROPIC_API_KEY' })
  assert.equal(keyRefused('rate limited by Google, or this key is out of quota — try again shortly'), undefined)
})
