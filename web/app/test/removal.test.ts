import { test } from 'node:test'
import assert from 'node:assert/strict'
import { oursSays, yoursSays } from '../src/removal.ts'

// What Remove archdoc's files says it would take: .archdoc/ named for what it holds, and the files in
// docs/architecture/ counted — nothing to say when there is nothing.
test('archdoc’s own files, in a phrase', () => {
  assert.equal(
    oursSays(['.archdoc', 'docs/architecture/context.svg', 'docs/architecture/index.generated.md']),
    '.archdoc/ — its version history, the model and any AI explanations, and two files archdoc wrote in docs/architecture/',
  )
  assert.equal(oursSays(['.archdoc/history.db', '.archdoc/model.json']), '.archdoc/ — its version history, the model and any AI explanations')
  assert.equal(oursSays(['docs/architecture/context.svg']), 'one file archdoc wrote in docs/architecture/')
  assert.equal(oursSays([]), '')
})

// A person's files are named for what they are, so ticking the box is a choice made knowingly.
test('a person’s files, named for what they are', () => {
  assert.equal(yoursSays('.archdoc/rules.yaml'), 'rules.yaml, your corrections')
  assert.equal(yoursSays('.archdoc/layout.yaml'), 'layout.yaml, the layout you saved')
  assert.equal(yoursSays('docs/architecture/01-introduction-and-goals.md'), '01-introduction-and-goals.md, which you wrote in')
})
