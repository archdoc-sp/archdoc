import type { Session, Summary } from '../api'
import { when } from '../api'
import { useCapabilities } from '../source'
import type { Route } from '../route'

/**
 * About these docs (platform-surface §4.4): the whole report behind What archdoc knows — which commit
 * and version this is, every count, what the checks found, what reading the code cannot tell, and,
 * on this machine, what left it. One step from What archdoc knows; not a menu entry.
 */
export function About(props: { summary: Summary; session?: Session; go: (r: Partial<Route>) => void }) {
  const { summary: s, session, go } = props
  const can = useCapabilities()
  const commit = session?.commit ?? s.commit
  const version = session?.version ?? s.latest_version

  return (
    <div className="reading wide">
      <section className="about-head">
        <div className="page-q">Can I trust these docs?</div>
        <h1 className="page-title">About these docs</h1>
        <p className="about-facts">
          Version {version}
          {commit && (
            <>
              {' '}
              from commit <code>{commit.slice(0, 7)}</code>
            </>
          )}
          {session?.generated_at && <>, generated {when(session.generated_at)}</>}
          {s.source && (
            <>
              , read from <code>{s.source}</code>
            </>
          )}
          .
        </p>
        <p className="about-links">
          {can.runDetails && (
            <button className="link-btn" onClick={() => go({ screen: 'runs' })}>
              What was sent to AI{s.runs ? ` · ${s.runs} ${s.runs === 1 ? 'time' : 'times'}` : ' · nothing yet'}
            </button>
          )}
          {/* Where there is no Settings — a published site, a visitor — the corrections in force are listed here (§4.4). */}
          {can.place !== 'local' && (
            <button className="link-btn" onClick={() => go({ screen: 'settings' })}>
              Corrections in force
            </button>
          )}
          <button className="link-btn" onClick={() => go({ screen: 'unread' })}>
            What archdoc couldn’t read →
          </button>
        </p>
      </section>
    </div>
  )
}
