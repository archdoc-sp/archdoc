// Dark comes two ways — from the system (prefers-color-scheme) and from the theme button
// ([data-theme='dark']) — and tokens.css writes each out in full. A token one of them leaves out falls
// back to its light value in that way alone: the status strip stayed light under the button's dark.

import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const css = readFileSync(new URL('../src/styles/tokens.css', import.meta.url), 'utf8')
const between = (from: string, to?: string) => css.slice(css.indexOf(from), to ? css.indexOf(to) : undefined)
const names = (block: string) => new Set([...block.matchAll(/(--[a-z0-9-]+)\s*:/g)].map((m) => m[1]))

const light = names(between(':root {', '@media (prefers-color-scheme: dark)'))
const system = names(between('@media (prefers-color-scheme: dark)', ":root[data-theme='dark']"))
const button = names(between(":root[data-theme='dark']"))

test('the two ways to dark set the same tokens', () => {
  assert.deepEqual([...system].filter((n) => !button.has(n)), [], "set by the system's dark, not the button's")
  assert.deepEqual([...button].filter((n) => !system.has(n)), [], "set by the button's dark, not the system's")
})

test('every token dark sets is one light sets', () => {
  assert.deepEqual([...system].filter((n) => !light.has(n)), [])
})
