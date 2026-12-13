// Where the app's data comes from, and what the place it runs in can do (platform-plan step 2).
//
// One app runs in three places: on this machine through `archdoc`, as a published site of
// static files, and on the archdoc website. The app never asks which; it asks its Source. Each place
// gives one — an adapter — and the app reads every value through it, by the paths of archdoc
// serve's API ('/api/model?v=3'), which every adapter answers in its own way.

import { createContext, useContext } from 'react'
import type { FolderListing, HomePlace, HomeResponse, Removable, StartedOver, SystemResponse, Version } from './api'

/** What a place can do. A feature appears only where its capability is true (platform-surface §4.5). */
export interface Capabilities {
  /** Which place this is: the app on this machine, a published site, or the archdoc website. */
  place: 'local' | 'published' | 'hosted'
  /** There are versions to pick from. A published site shows one, built from the committed record. */
  history: boolean
  /** Things can be saved from the app: views and arrangement. */
  edit: boolean
  /** Each network run's requests, exactly as they were sent — which stay on the machine that sent them. */
  runDetails: boolean
  /** Where a citation opens: in an editor on this machine, or on the repository's host. */
  links: 'editor' | 'host'
  /** A model can be asked, on the person's own key: Ask, and Did it build what I asked? (§6.3, §6.5). */
  ask: boolean
  /**
   * The app can update the repository's documentation (§4.3, the status menu's Update, and Update
   * with AI): on this machine only (platform decisions, 23 Oct). On the platform it waits for the
   * security analysis of 22 Oct; a published site never updates.
   */
  update: boolean
  /**
   * A private project on the archdoc website, published by its own CI: its documentation names files,
   * never lines — archdoc never had the code to open — its bar says Private, and there is no Share,
   * since a private project has no share links (platform decisions, 18 Nov).
   */
  private: boolean
}

/** Where a citation is resolved against: the repository on disk, or its remote at a commit. */
export interface Place {
  root: string
  remote?: string
  commit?: string
}

export interface Source {
  capabilities: Capabilities
  /**
   * Reads an API path. Rejects with the server's message when the answer is not OK, and with fetch's
   * TypeError when nothing answers — which the app tells apart (connection.ts).
   */
  get(path: string): Promise<Response>
  /** Runs or writes something. Rejects in a place that cannot — check capabilities first. */
  act<T>(path: string, body?: unknown): Promise<T>
  /** The address a browser loads an API path from — for links and images in a page. */
  url(path: string): string
  /** Where a file and line open, or nothing where no honest link exists (surface-spec S-3). */
  link(place: Place, file: string, line?: number): string | undefined
  /**
   * Where a repository is read on request: the archdoc website. Given, the app opens on Start and
   * follows a read to its documentation (platform-surface §5.1–5.2); absent, it shows one repository.
   */
  runs?: Runs
  /**
   * Several repositories read together: on this machine, a folder of them (platform-surface §4.6).
   * Given, the app opens on the system's map, and each repository's pages under its name; absent, it
   * shows one repository.
   */
  system?: Systems
  /**
   * The places this machine remembers (platform-surface §5.3). Given, the app opens on Home, and
   * each place — a repository, or a system — under it.
   */
  home?: Homes
  /**
   * Who is signed in, where the place has accounts: the archdoc website. Given, the bar shows Sign in,
   * or the person and their menu; absent — on this machine, on a published site — nothing of it.
   */
  account?: Account
}

/** Signing in, where a place has accounts. The place decides what its menu holds. */
export interface Account {
  /** Who is signed in, or null. */
  me(): Promise<SignedIn | null>
  /** Where signing in starts, coming back to `back` — a path of this place. */
  signIn(back: string): string
  /**
   * Ends this session. Resolves to where to go next, when the page open now needs an account — a
   * place's own pages — or to nothing, to stay: the page is shown again, signed out.
   */
  signOut(): Promise<string | void>
}

export interface SignedIn {
  name: string
  email: string
  /** Two letters, for the avatar when there is no picture. */
  initials: string
  avatar?: string
  /** The menu under the avatar, in order: Account settings, the person's organisations… */
  links: { label: string; href: string; note?: string }[]
  /** What Start offers beside its link box, once signed in: the place's own — its spaces, and making a project. */
  start?: StartOffer
}

/** A section of Start for someone signed in: what they have, and making something new. */
export interface StartOffer {
  heading: string
  items: { label: string; href: string; note?: string }[]
  /** Making something new, where they may: one place goes straight there; several are offered to choose from. */
  create?: { label: string; choices: { label: string; href: string }[] }
}

/** Home's places, each one's own Source, and remembering that one was opened. */
export interface Homes {
  get(): Promise<HomeResponse>
  open(place: HomePlace): Source
  opened(id: string): Promise<void>
  /** Takes a place off the list — the list only: what archdoc wrote in its folder stays. */
  forget(id: string): Promise<void>
  /** What Start over would take from a place: archdoc's own files, and apart from them a person's. */
  removable(id: string): Promise<Removable>
  /** Moves them to the Trash — a person's too, when yours — and reads the place again, as on its first day. */
  startOver(id: string, yours: boolean): Promise<StartedOver>
  /** Opens a place's folder in the system's file manager. */
  reveal(id: string): Promise<void>
  /** The folders in path — the home folder when none is given — for Add a project. */
  folders(path?: string): Promise<FolderListing>
  /** Documents the folder at path, as archdoc <path> does, and puts it on the list; resolves to its id. */
  add(path: string): Promise<string>
}

/** A system's repositories, and each one's own Source. */
export interface Systems {
  get(): Promise<SystemResponse>
  open(repo: string): Source
}

/** Reading repositories on request — the website's runs. */
export interface Runs {
  /** Asks for a repository by its link; the run's number. Rejects with a Refusal. */
  request(link: string): Promise<number>
  /** A run as it stands. */
  get(id: number): Promise<HostedRun>
  /**
   * A repository the website has been asked for, by its address, at a line — its default branch
   * unless at names a branch, a tag or a commit; undefined when that was never read.
   */
  repository(owner: string, name: string, at?: At): Promise<HostedRepository | undefined>
  /** The Source of a repository's documentation: its latest version, and every one before it. */
  openRepository(repo: HostedRepository): Source
  /** A repository's branches, by its link — to choose which to read. Rejects with a Refusal. */
  branches(link: string): Promise<Branches>
  /**
   * The commit a line of a public repository is at now, where the place can ask its host: so a page can
   * say the branch moved on since the version it shows (local-version §15.8). Undefined when unknown.
   */
  head?(owner: string, name: string, at?: At): Promise<string | undefined>
}

/** A repository's branches as its host lists them: its default first, then the rest by name; more when there were too many to list. */
export interface Branches {
  /** As the website addresses it — on GitLab and Bitbucket after the host (shell/line.ts). */
  owner: string
  name: string
  default: string
  branches: string[]
  more: boolean
}

/** Which line of a repository: a branch or tag by name — perhaps with a path after it, as the hosts' links have — or one commit. */
export interface At {
  tree?: string
  commit?: string
}

/**
 * A repository as the website addresses it, /{owner}/{name}, at one line: its versions, newest first,
 * and its latest run — and every line it has a version of (shell/line.ts). Its owner is written as
 * the address has it: "immich-app" on GitHub, "gitlab.com/group/sub" and "bitbucket.org/workspace"
 * on the others.
 */
export interface HostedRepository {
  owner: string
  name: string
  url: string
  /** The line shown: '' the default branch, 'heads/<branch>', 'tags/<tag>', 'commit/<hash>'. */
  ref?: string
  default_branch?: string
  lines?: { ref: string; versions: number; latest: string }[]
  versions: Version[]
  /** The most recent read, whatever became of it: one on its way, or one that found nothing changed. */
  latest_run?: HostedRun
}

/** A request turned down before anything ran, with why as a kind and in plain words. */
export class Refusal extends Error {
  readonly kind: 'unsupported' | 'not_found' | 'no_ref' | 'unavailable'
  constructor(message: string, kind: Refusal['kind']) {
    super(message)
    this.kind = kind
  }
}

/** One read of one repository, as the website reports it. */
export interface HostedRun {
  id: number
  /** The repository's link, its owner and name. */
  repository: string
  /** The line it reads: '' the default branch, 'heads/<branch>', 'tags/<tag>', 'commit/<hash>'. */
  ref?: string
  owner: string
  name: string
  status: 'queued' | 'running' | 'done' | 'unchanged' | 'failed'
  /** What a running read is doing. */
  phase: 'resolving' | 'cloning' | 'generating' | 'storing' | null
  /** While it reads the code: what the engine says it is doing, and what it has found so far. */
  progress?: { doing: string; found?: string[] } | null
  /** Which of the designed failures a failed read is (§5.2): missing or private, too big, out of time, interrupted, nothing archdoc reads, other. */
  failure: 'not_found' | 'too_big' | 'timed_out' | 'stopped' | 'nothing' | 'failed' | null
  error: string | null
  commit: string | null
  queued_at: string
  started_at: string | null
  finished_at: string | null
  /** The version its documentation is: its own, or, unchanged, the one before it — and that version's commit and time. */
  version: number | null
  version_commit?: string | null
  version_finished_at?: string | null
}

const SourceContext = createContext<Source | null>(null)

export const SourceProvider = SourceContext.Provider

/** The Source of the place the app runs in. */
export function useSource(): Source {
  const s = useContext(SourceContext)
  if (!s) throw new Error('the app was started without a Source — its host must provide one')
  return s
}

/** What the place the app runs in can do. */
export const useCapabilities = () => useSource().capabilities
