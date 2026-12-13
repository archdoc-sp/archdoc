import type { CoverageResponse } from '../api'
import type { Route } from '../route'

/**
 * Reference (platform-surface §4.4): where the complete detail is — every entry point, and what it
 * relies on. Not the components or the tables: Architecture and Data already show every one. Not the
 * documentation: it has its own entry in the menu. A door appears only when there is evidence behind
 * it (surface-spec §2, rule 3); it is never shown empty.
 */
export function Reference(props: { coverage?: CoverageResponse; go: (r: Partial<Route>) => void }) {
  const { coverage: cov, go } = props
  const entries = (cov?.routes ?? 0) + (cov?.pages ?? 0) + (cov?.commands ?? 0) + (cov?.jobs ?? 0)

  const doors: { title: string; what: string; count?: string; on: () => void }[] = [
    ...(entries
      ? [{ title: 'Every entry point', what: 'Every route, page, command and job, each with what it sets off', count: String(entries), on: () => go({ screen: 'entries' }) }]
      : []),
    ...(cov?.dependencies
      ? [{ title: 'What it relies on', what: 'Other people’s code, package by package, and where it is used', count: String(cov.dependencies), on: () => go({ screen: 'deps' }) }]
      : []),
  ]

  return (
    <article className="reference reading wide">
      <div className="page-q">Where is the complete detail?</div>
      <h1 className="page-title">Reference</h1>
      <div className="doors">
        {doors.map((d) => (
          <button key={d.title} className="door" onClick={d.on}>
            <span className="door-title">{d.title}</span>
            {d.count && <span className="door-count">{d.count}</span>}
            <span className="door-what">{d.what}</span>
          </button>
        ))}
      </div>
    </article>
  )
}
