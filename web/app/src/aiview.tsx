// Show the AI's work, or the documentation as read from the code alone — a view, not a change: the
// AI's descriptions, what each part does, the whole system explained, its features and scenarios are
// kept; hidden, every screen reads as if they were not there, and showing them again is instant and
// free. Kept per project in this browser. Remove the AI's work, which throws them away, is apart.
//
// It works where the app reads: every page is given a Source that leaves the AI's words out, so no
// screen can show them by mistake. What the Enhance with AI button reads about the AI — its record, and
// for the box itself the model and the explanation — goes past it (useRawSource).

import type { ReactNode } from 'react'
import { createContext, useContext, useEffect, useMemo, useState } from 'react'
import type { Source } from './source'
import { SourceProvider, useSource } from './source'
import { withoutAI } from './aiwork'

const KEY = 'archdoc.ai.hidden'

/** Where the switch is, and the Source as it is, unfiltered. */
interface AIViewState {
  shown: boolean
  setShown: (shown: boolean) => void
  raw: Source | null
}

const AIViewContext = createContext<AIViewState>({ shown: true, setShown: () => undefined, raw: null })

/** Whether the AI's work is shown, and the switch. */
export const useAIView = () => useContext(AIViewContext)

/** The Source as it is, the AI's work in it even while hidden: for Enhance with AI's box alone. */
export function useRawSource(): Source {
  const fromView = useContext(AIViewContext).raw
  const source = useSource()
  return fromView ?? source
}

function hiddenFor(): string[] {
  try {
    const v = JSON.parse(localStorage.getItem(KEY) ?? '[]')
    return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string') : []
  } catch {
    return []
  }
}

/** The project's pages, each read through a Source that leaves the AI's words out while it is hidden. */
export function AIView({ children }: { children: ReactNode }) {
  const source = useSource()
  const [project, setProject] = useState('')
  // The project is known by its root, as its summary gives it: a folder here, a repository hosted.
  useEffect(() => {
    let live = true
    source
      .get('/api/summary')
      .then((r) => r.json())
      .then(
        (s: { root?: string; name?: string }) => live && setProject(s.root || s.name || ''),
        () => undefined,
      )
    return () => {
      live = false
    }
  }, [source])
  const [hidden, setHidden] = useState(false)
  useEffect(() => setHidden(project !== '' && hiddenFor().includes(project)), [project])
  const view = useMemo(() => (hidden ? withoutAI(source) : source), [hidden, source])
  const state = useMemo<AIViewState>(
    () => ({
      shown: !hidden,
      raw: source,
      setShown: (shown) => {
        setHidden(!shown)
        if (!project) return
        try {
          const list = hiddenFor().filter((p) => p !== project)
          localStorage.setItem(KEY, JSON.stringify(shown ? list : [...list, project].slice(-200)))
        } catch {
          /* storage off: hidden for this page only */
        }
      },
    }),
    [hidden, source, project],
  )
  return (
    <AIViewContext.Provider value={state}>
      <SourceProvider value={view}>{children}</SourceProvider>
    </AIViewContext.Provider>
  )
}
