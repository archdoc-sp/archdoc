// The documents as the page shows them: raw HTML is text, but for the four bare tags archdoc writes
// itself — its Mermaid folded under a diagram, where a value was found, who interpreted a passage.

import { test } from 'node:test'
import assert from 'node:assert/strict'
import { markdownHtml } from '../src/ui/markdownHtml.ts'

test('a diagram’s Mermaid is folded under it, as the engine writes it', () => {
  // internal/render/markdown.go, figure()
  const md =
    '![Context](context.svg)\n\n<details>\n<summary>Diagram as text (Mermaid)</summary>\n\n' +
    '```mermaid\nflowchart TB\n    a["<b>User</b><br/>[Person]"]\n```\n\n</details>\n\nAfter.'
  const out = markdownHtml(md)
  assert.ok(out.includes('<details>') && out.includes('</details>'))
  assert.ok(out.includes('<summary>Diagram as text (Mermaid)</summary>'))
  assert.ok(!out.includes('&lt;details') && !out.includes('&lt;summary') && !out.includes('&lt;/details'))
  assert.ok(out.includes('&lt;b&gt;User&lt;/b&gt;&lt;br/&gt;'), 'the Mermaid inside stays code')
  assert.ok(out.indexOf('</details>') < out.indexOf('After.'))
})

test('where a value was found is set small, and who interpreted a passage under it', () => {
  const md =
    '| Element | Description |\n|---|---|\n| User | *An end user.* <sup>`model: gpt-oss:20b`</sup> |\n\n' +
    '<sub>Interpreted by gpt-oss:20b from the facts below.</sub>\n'
  const out = markdownHtml(md)
  assert.ok(out.includes('<em>An end user.</em> <sup><code>model: gpt-oss:20b</code></sup>'))
  assert.ok(out.includes('<sub>Interpreted by gpt-oss:20b from the facts below.</sub>'))
})

test('any other HTML, or one of the four with anything inside its brackets, is shown as text', () => {
  for (const [md, shown] of [
    ['<script>alert(1)</script>', '&lt;script&gt;alert(1)&lt;/script&gt;'],
    ['a <img src=x onerror=alert(1)> b', '&lt;img src=x onerror=alert(1)&gt;'],
    ['a <sup onclick="x">b</sup> c', '&lt;sup onclick="x"&gt;b'],
    ['<details open>\n<summary class="x">s</summary>\n', '&lt;details open&gt;\n&lt;summary class="x"&gt;s'],
    ['A name: `<sup>`', '<code>&lt;sup&gt;</code>'],
  ]) {
    const out = markdownHtml(md)
    assert.ok(out.includes(shown), `${md} → ${out}`)
  }
})
