import { test } from 'node:test'
import assert from 'node:assert/strict'
import { staticName } from '../src/staticName.ts'

// The mirror of serve.StaticName in Go: the same API path names the same file in both, or a
// published site serves the app a file it does not have (serve/export_test.go, TestStaticNames).
test('an API path names the same exported file as in Go', () => {
  const cases: Record<string, string> = {
    '/api/summary': 'data/summary.json',
    '/api/scene?view=container&version=3': 'data/scene@version=3,view=container.json',
    '/api/scene?version=3&view=container': 'data/scene@version=3,view=container.json',
    '/api/svg?view=context': 'data/svg@view=context.svg',
    '/api/overview': 'data/overview.json',
    '/api/overview?format=svg': 'data/overview@format=svg.svg',
    '/api/export?view=container&format=mermaid': 'data/export@format=mermaid,view=container.json',
    '/api/docs/index.generated.md': 'data/docs/index.generated.md',
    '/api/scene?view=component%3Aapp%3Apackages%2Fcli': 'data/scene@view=component~app~packages_cli.json',
  }
  for (const [path, want] of Object.entries(cases)) assert.equal(staticName(path), want, path)
})
