// The website's addresses of a repository at a line (shell/line.ts): each host's own link without
// its scheme, read back to the same repository and line, and pasted as the host's link.

import { test } from 'node:test'
import assert from 'node:assert/strict'
import { address, bareRepository, hostOf, link, linkHost, repositoryAt } from '../src/shell/line.ts'

const sha = '0123456789abcdef0123456789abcdef01234567'

test('each host’s address is its own link without the scheme, and reads back', () => {
  const cases: [string, string, { tree?: string; commit?: string } | undefined, string][] = [
    ['immich-app', 'immich', undefined, '/immich-app/immich'],
    ['immich-app', 'immich', { tree: 'feature/login' }, '/immich-app/immich/tree/feature/login'],
    ['immich-app', 'immich', { commit: sha }, `/immich-app/immich/commit/${sha}`],
    ['gitlab.com/gitlab-org/project-templates', 'express', undefined, '/gitlab.com/gitlab-org/project-templates/express'],
    ['gitlab.com/acme', 'shop', { tree: 'feature/login' }, '/gitlab.com/acme/shop/-/tree/feature/login'],
    ['gitlab.com/acme/tools', 'shop', { commit: sha }, `/gitlab.com/acme/tools/shop/-/commit/${sha}`],
    ['bitbucket.org/acme', 'shop', undefined, '/bitbucket.org/acme/shop'],
    ['bitbucket.org/acme', 'shop', { tree: 'v1.2' }, '/bitbucket.org/acme/shop/src/v1.2'],
    ['bitbucket.org/acme', 'shop', { commit: sha }, `/bitbucket.org/acme/shop/commits/${sha}`],
  ]
  for (const [owner, name, at, want] of cases) {
    assert.equal(address(owner, name, at), want)
    assert.deepEqual(repositoryAt(want), { owner, name, at }, want)
    assert.deepEqual(repositoryAt(want + '/'), { owner, name, at }, want + '/')
  }
})

test('the link is the host’s own, so pasting it reads the same line', () => {
  assert.equal(link('immich-app', 'immich', { tree: 'main' }), 'https://github.com/immich-app/immich/tree/main')
  assert.equal(link('gitlab.com/acme/tools', 'shop'), 'https://gitlab.com/acme/tools/shop')
  assert.equal(link('gitlab.com/acme', 'shop', { tree: 'dev' }), 'https://gitlab.com/acme/shop/-/tree/dev')
  assert.equal(link('bitbucket.org/acme', 'shop', { commit: sha }), `https://bitbucket.org/acme/shop/commits/${sha}`)
  assert.equal(hostOf('gitlab.com/acme'), 'gitlab.com')
  assert.equal(hostOf('acme'), 'github.com')
})

test('a branch’s name with characters an address escapes comes back as it was', () => {
  const a = address('gitlab.com/acme', 'shop', { tree: 'fix/50% off' })
  assert.equal(a, '/gitlab.com/acme/shop/-/tree/fix/50%25%20off')
  assert.deepEqual(repositoryAt(a)?.at, { tree: 'fix/50% off' })
})

test('the website’s own pages, and what is not a repository, name none', () => {
  for (const p of ['/', '/runs/4', '/o/acme', '/account/x', '/new', '/acme', '/gitlab.com/acme', '/gitlab.com/acme/shop/-/issues/4',
    '/bitbucket.org/acme', '/bitbucket.org/acme/shop/pull-requests/2', '/acme/shop/issues/4', `/acme/shop/commit/0123abc`, '/codeberg.org/acme/shop']) {
    assert.equal(repositoryAt(p), undefined, p)
  }
})

test('a pasted link’s host, and whether it names the repository alone', () => {
  assert.equal(linkHost('https://www.GitLab.com/acme/shop'), 'gitlab.com')
  assert.equal(linkHost('bitbucket.org/acme/shop'), 'bitbucket.org')
  assert.equal(linkHost('https://codeberg.org/acme/shop'), undefined)
  for (const l of ['github.com/immich-app/immich', 'https://gitlab.com/acme/tools/shop.git', 'bitbucket.org/acme/shop/']) assert.ok(bareRepository(l), l)
  for (const l of ['github.com/immich-app/immich/tree/main', 'gitlab.com/acme', 'gitlab.com/acme/shop/-/tree/main', 'bitbucket.org/acme/shop/src/main', 'codeberg.org/a/b'])
    assert.ok(!bareRepository(l), l)
})
