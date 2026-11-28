// The app on this machine, served by archdoc: it reads the API, can save, and opens
// citations in the editor.

import type { Source } from '@archdoc/app'
import { read } from './read'

// Anything that runs or writes is a POST carrying this session's token, which the server checks
// together with the Origin (internal/serve/guard.go, surface-spec §11.5). The token is fetched once
// per page from /api/session, which answers same-origin pages only. In a system, each repository's
// server has its own session, under its own prefix.
const sessions = new Map<string, Promise<string>>()

function token(prefix: string): Promise<string> {
  let session = sessions.get(prefix)
  if (!session) {
    session = read(`${prefix}/api/session`)
      .then((r) => r.json())
      .then((s: { token: string }) => s.token)
      .catch((e) => {
        sessions.delete(prefix)
        throw e
      })
    sessions.set(prefix, session)
  }
  return session
}

/** The app for one repository served by `archdoc serve`, its API under prefix — "" alone, "/repos/{name}" in a system. */
export function localAt(prefix: string): Source {
  return {
    // What is designed and not built shows only while developing the app (platform-surface §4.4):
    // the product a user runs never carries placeholders.
    capabilities: { place: 'local', history: true, edit: true, runDetails: true, links: 'editor', ask: true, update: true, private: false },
    get: (path) => read(prefix + path),
    url: (path) => prefix + path,
    async act<T>(path: string, body?: unknown): Promise<T> {
      const post = async () =>
        fetch(prefix + path, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json', 'X-Archdoc-Token': await token(prefix) },
          body: body === undefined ? undefined : JSON.stringify(body),
        })
      let r = await post()
      // After archdoc restart the server has a new session: the page asks for it once, and tries again.
      if (r.status === 403) {
        sessions.delete(prefix)
        r = await post()
      }
      const text = await r.text()
      let data: unknown = undefined
      try {
        data = text ? JSON.parse(text) : undefined
      } catch {
        /* not JSON */
      }
      if (!r.ok) throw new Error((data as { error?: string } | undefined)?.error ?? r.statusText)
      return data as T
    },
    link(place, file, line) {
      const path = file.startsWith('/') ? file : `${place.root}/${file}`
      return `vscode://file${path}${line ? `:${line}` : ''}`
    },
  }
}

export const local = localAt('')

/** A folder of repositories served as one system, at prefix: its map, and each repository under its name. */
function systemAt(prefix: string): Source {
  return {
    ...localAt(prefix),
    system: {
      get: () => read(`${prefix}/api/system`).then((r) => r.json()),
      open: (repo) => localAt(`${prefix}/repos/${encodeURIComponent(repo)}`),
    },
  }
}

export const system = systemAt('')

/** The projects — this machine's one archdoc: every place it remembers, each under /at/{id}. */
export const home: Source = {
  ...local,
  home: {
    get: () => read('/api/home').then((r) => r.json()),
    open: (place) => (place.kind === 'system' ? systemAt : localAt)(`/at/${place.id}`),
    // What each answers is the server's own; these promise nothing, and give nothing (a card shows what it gets).
    opened: (id) => local.act('/api/home/open', { id }).then(() => undefined),
    forget: (id) => local.act('/api/home/forget', { id }).then(() => undefined),
    removable: (id) => local.act('/api/home/removable', { id }),
    startOver: (id, yours) => local.act('/api/home/start-over', { id, yours }),
    reveal: (id) => local.act('/api/home/reveal', { id }).then(() => undefined),
    folders: (path) => local.act('/api/home/folders', { path: path ?? '' }),
    add: (path) => local.act<{ id: string }>('/api/home/add', { path }).then((r) => r.id),
  },
}
