// A repository's lines on the website (decisions, 23 Oct): what a read reads — its default branch,
// another branch, a tag, or one commit — each a history of its own, at an address made the way its
// host's own links are, the host's link without its scheme:
//   GitHub     /{owner}/{name}, …/tree/{branch or tag}, …/commit/{hash} — GitHub's alone without its host;
//   GitLab     /gitlab.com/{group}/{sub…}/{name}, …/-/tree/{branch or tag}, …/-/commit/{hash};
//   Bitbucket  /bitbucket.org/{workspace}/{name}, …/src/{branch or tag}, …/commits/{hash}.
// A repository's owner is written as its address has it: "immich-app", "gitlab.com/group/sub",
// "bitbucket.org/workspace". No GitHub owner holds a dot, so none is taken for a host.
// A line is stored as '' (the default branch), 'heads/<branch>', 'tags/<tag>' or 'commit/<hash>'.

import type { At } from '../source'

export type LineKind = 'branch' | 'tag' | 'commit'

export const lineKind = (ref = ''): LineKind => (ref.startsWith('commit/') ? 'commit' : ref.startsWith('tags/') ? 'tag' : 'branch')

/** The line as people name it: the branch or tag, a commit's first seven characters; the default branch by its name when it is known. */
export function lineLabel(ref = '', defaultBranch?: string): string {
  if (ref === '') return defaultBranch || 'default branch'
  if (ref.startsWith('commit/')) return ref.slice('commit/'.length, 'commit/'.length + 7)
  return ref.slice(ref.indexOf('/') + 1)
}

/** What an address asks for, from a stored line. */
export function atOf(ref = ''): At | undefined {
  if (ref === '') return undefined
  if (ref.startsWith('commit/')) return { commit: ref.slice('commit/'.length) }
  return { tree: ref.slice(ref.indexOf('/') + 1) }
}

export type Host = 'github.com' | 'gitlab.com' | 'bitbucket.org'

/** The host a repository's owner, as its address writes it, is on. */
export function hostOf(owner: string): Host {
  const h = owner.split('/')[0]
  return h === 'gitlab.com' || h === 'bitbucket.org' ? h : 'github.com'
}

/** The host as people name it. */
export const hostName = (host: Host): string => ({ 'github.com': 'GitHub', 'gitlab.com': 'GitLab', 'bitbucket.org': 'Bitbucket' })[host]

/** The website's address of a repository at a line, or at what an address asked for. */
export function address(owner: string, name: string, at?: At): string {
  const base = `/${owner}/${name}`
  const host = hostOf(owner)
  const tree = at?.tree?.split('/').map(encodeURIComponent).join('/')
  if (at?.commit) return `${base}${{ 'github.com': '/commit/', 'gitlab.com': '/-/commit/', 'bitbucket.org': '/commits/' }[host]}${at.commit}`
  if (tree) return `${base}${{ 'github.com': '/tree/', 'gitlab.com': '/-/tree/', 'bitbucket.org': '/src/' }[host]}${tree}`
  return base
}

/** The host's own link to what an address shows: pasted, it reads the same line. */
export function link(owner: string, name: string, at?: At): string {
  const a = address(owner, name, at)
  return hostOf(owner) === 'github.com' ? `https://github.com${a}` : `https:/${a}`
}

/** A repository at a line, as an address names it. */
export interface RepositoryAt {
  owner: string
  name: string
  at?: At
}

// First segments that are the website's own, never a GitHub owner's — its accounts' pages among them,
// and /o/, where an organisation's private projects are, so no organisation takes a public
// repository's address.
const reserved = new Set(['new', 'runs', 'api', 'assets', 'o', 'signin', 'account', 'invite', 'trust'])

const segment = /^[A-Za-z0-9_.][A-Za-z0-9_.-]*$/
const hash = /^[0-9a-f]{40}$/

/** What the line part of an address after the repository names: nothing, a tree, or a commit; null for anything else. */
function lineAt(rest: string[], tree: string, commit: string): At | undefined | null {
  if (rest.length === 0) return undefined
  if (rest[0] === tree && rest.length > 1 && rest.slice(1).every(Boolean)) return { tree: rest.slice(1).map(decodeURIComponent).join('/') }
  if (rest[0] === commit && rest.length === 2 && hash.test(rest[1])) return { commit: rest[1] }
  return null
}

/** The repository and line a website path names, or undefined when it names none. */
export function repositoryAt(path: string): RepositoryAt | undefined {
  const parts = path.replace(/^\/+|\/+$/g, '').split('/')
  const [first] = parts
  if (first === 'gitlab.com') {
    // GitLab's "-" ends the project's path, since a group holds any depth of subgroups.
    const dash = parts.indexOf('-')
    const project = parts.slice(1, dash < 0 ? undefined : dash)
    const at = lineAt(dash < 0 ? [] : parts.slice(dash + 1), 'tree', 'commit')
    if (project.length < 2 || !project.every((s) => segment.test(s)) || at === null) return undefined
    return { owner: `gitlab.com/${project.slice(0, -1).join('/')}`, name: project[project.length - 1], at }
  }
  if (first === 'bitbucket.org') {
    const [, workspace, name] = parts
    const at = lineAt(parts.slice(3), 'src', 'commits')
    if (!workspace || !name || !/^[A-Za-z0-9_-]+$/.test(workspace) || !segment.test(name) || at === null) return undefined
    return { owner: `bitbucket.org/${workspace}`, name, at }
  }
  const [owner, name] = parts
  if (!owner || !name || reserved.has(owner) || !/^[A-Za-z0-9-]+$/.test(owner) || !/^[A-Za-z0-9._-]+$/.test(name)) return undefined
  const at = lineAt(parts.slice(2), 'tree', 'commit')
  return at === null ? undefined : { owner, name, at }
}

/** The host a pasted link is on, when it is one of the three. */
export function linkHost(link: string): Host | undefined {
  const m = link.trim().match(/^(?:https?:\/\/)?(?:www\.)?(github\.com|gitlab\.com|bitbucket\.org)\//i)
  return m ? (m[1].toLowerCase() as Host) : undefined
}

/** A link to a repository itself — not to a branch, a tag or a commit, which name what to read. */
export function bareRepository(link: string): boolean {
  const l = link.trim().replace(/^(?:https?:\/\/)?(?:www\.)?/i, '').replace(/(\.git)?\/?$/i, '')
  const parts = l.split('/')
  const host = parts[0].toLowerCase()
  if (host === 'github.com') return parts.length === 3 && /^[A-Za-z0-9-]+$/.test(parts[1]) && /^[A-Za-z0-9._-]+$/.test(parts[2])
  if (host === 'gitlab.com') return parts.length >= 3 && parts.slice(1).every((s) => segment.test(s))
  if (host === 'bitbucket.org') return parts.length === 3 && /^[A-Za-z0-9_-]+$/.test(parts[1]) && segment.test(parts[2])
  return false
}
