import type { ComponentType } from 'react'
import { useEffect, useMemo, useState } from 'react'
import type { HomePlace, HomeResponse } from '../api'
import type { Homes } from '../source'
import { SourceProvider } from '../source'
import { Projects } from '../screens/Projects'
import { Loading } from '../ui/marks'
import { reached, unanswered, unreachable, useConnection } from '../connection'
import { Band, downNotice } from './Notice'
import { ParentContext } from './parent'
import { goTo, replaceWith, usePath } from './path'
import { SystemSite } from './SystemSite'

/**
 * This machine's projects (platform-surface §5.3, Home there; the library until 23 Nov 2026): the
 * list at `/`, and each place this machine remembers at `/at/{id}` — a repository's pages after `#`,
 * a system's map and repositories under it — with Projects first in the breadcrumb. It is there with
 * one place too: this machine's one archdoc serves every project, and the list is where the next one
 * appears
 * (decisions, 18 Nov 2026).
 */
export function HomeSite({ home, Repository }: { home: Homes; Repository: ComponentType }) {
  const path = usePath()
  const id = path.match(/^\/at\/([^/]+)/)?.[1]
  const [data, setData] = useState<HomeResponse>()
  const [error, setError] = useState<Error>()

  // Read again on coming back to Home: what was just opened is no longer "changed".
  const need = !id || !data
  useEffect(() => {
    if (need) home.get().then(setData, (e: Error) => setError(e))
  }, [home, need])

  // While the list is on screen it is read again every few seconds: a project documented in a
  // terminal appears, and archdoc stopping is noticed (the band below) — and, when it is back, gone.
  const { down } = useConnection()
  useEffect(() => {
    if (id) return
    const look = () => {
      if (document.hidden) return
      home.get().then(
        (d) => {
          reached()
          setData(d)
          setError(undefined)
        },
        (e: Error) => (unanswered(e) ? unreachable() : setError(e)),
      )
    }
    const t = setInterval(look, 5000)
    document.addEventListener('visibilitychange', look)
    return () => {
      clearInterval(t)
      document.removeEventListener('visibilitychange', look)
    }
  }, [home, id])
  const forget = useMemo(
    () => async (p: HomePlace) => {
      await home.forget(p.id)
      setData((d) => d && { ...d, places: d.places.filter((x) => x.id !== p.id) })
    },
    [home],
  )


  const place = data?.places.find((p) => p.id === id)
  const source = useMemo(() => (place && place.kind !== 'missing' ? home.open(place) : undefined), [home, place])
  const open = useMemo(
    () => (p: HomePlace, replace = false) => {
      home.opened(p.id).catch(() => {}) // remembering is a convenience; opening goes on without it
      ;(replace ? replaceWith : goTo)(`/at/${p.id}`)
    },
    [home],
  )
  // A project just added: the list read again, so it is there to open, then opened.
  const added = useMemo(
    () => (newID: string) =>
      home.get().then((d) => {
        setData(d)
        const p = d.places.find((x) => x.id === newID)
        if (p) open(p)
      }),
    [home, open],
  )

  const above = useMemo(() => [{ label: 'Projects', open: () => goTo('/') }], [])

  if (!data && !error) {
    return (
      <main className="boot">
        <Loading what="the places this machine remembers" />
      </main>
    )
  }
  if (place && source) {
    return (
      <SourceProvider value={source}>
        {place.kind === 'system' && source.system ? (
          <SystemSite system={source.system} Repository={Repository} base={`/at/${place.id}`} above={above} />
        ) : (
          <ParentContext.Provider value={{ crumbs: above, repo: place.name }}>
            <Repository key={place.id} />
          </ParentContext.Provider>
        )}
      </SourceProvider>
    )
  }
  return (
    <Projects
      data={data}
      error={down ? undefined : error}
      missing={!!id}
      band={down ? <Band n={downNotice(down, 'local')} /> : undefined}
      home={home}
      onOpen={(p) => open(p)}
      onAdded={added}
      onForget={forget}
      // Start over stays on Projects (Projects on this machine): the list read anew, the project marked
      // opened, and the card says where its files went.
      onStartOver={(p, yours) =>
        home.startOver(p.id, yours).then(async (r) => {
          await home.opened(r.id ?? p.id).catch(() => {})
          setData(await home.get())
          return r
        })
      }
      onHome={() => goTo('/')}
    />
  )
}
