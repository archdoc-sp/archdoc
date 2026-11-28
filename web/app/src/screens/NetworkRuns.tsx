import type { Exchange, Run } from '../api'
import { companyOf, whereRan } from '../ai'
import { bytes, useApi, when } from '../api'
import { useCapabilities } from '../source'
import type { Route } from '../route'
import { Eyebrow, Failure, Loading } from '../ui/marks'

/**
 * What was sent to AI (surface-spec §5.14; named "What left this machine" until 25 Nov). Every time
 * archdoc asked a model — Enhance with AI, a question — and each request exactly as it was sent:
 * unformatted on purpose, because a prettier version would no longer be the thing that was sent.
 * Online, that is what went to the provider — Anthropic, OpenAI or Google; on this machine, to the local
 * model, and nothing left it.
 * The empty state is a feature, and says so.
 */
export function NetworkRuns(props: { route: Route; go: (r: Partial<Route>, o?: { replace?: boolean }) => void }) {
  const can = useCapabilities()
  const runs = useApi<Run[]>('/api/runs')
  if (runs.error) return <Failure error={runs.error} />
  if (!runs.data) return <Loading what="what was sent to AI" />
  const list = runs.data

  if (!list.length) {
    return (
      <div className="reading">
        <div className="page-q">What was sent to AI?</div>
        <p className="statement">archdoc hasn’t asked AI anything about this project yet.</p>
        <p className="lede-quiet">
          Everything here so far came from reading the code, on this machine. AI is used only when you ask for it — Enhance with AI,
          or a question — and then each request appears here word for word, with the model it went to and what it cost, including
          the ones that failed.
        </p>
      </div>
    )
  }

  const sent = list.reduce((s, r) => s + r.bytes_sent, 0)
  const cost = list.reduce((s, r) => s + (r.cost_known ? r.cost_usd : 0), 0)
  const open = props.route.run ?? list[0].id

  return (
    <div className="reading wide">
      <div className="page-q">What was sent to AI?</div>
      <h1 className="page-title small">
        AI was asked {list.length} {list.length === 1 ? 'time' : 'times'} · {bytes(sent)} sent
      </h1>
      <p className="lede-quiet">
        Each time archdoc asked a model — Enhance with AI, or a question — with the model, where it ran and what it cost: $
        {cost.toFixed(4)} in all, where the model’s price is known. Open one to read each request word for word, as the model
        received it. Online, that is what went to the provider each run names; with a model on this machine, nothing left it.
      </p>

      <div className="runs-table">
        <div className="runs-row runs-head">
          <span>When</span>
          <span>Model</span>
          <span>What it sends</span>
          <span>Requests</span>
          <span>Bytes</span>
          <span>Tokens in / out</span>
          <span>Cost</span>
          <span>Status</span>
        </div>
        {list.map((r) => (
          <button key={r.id} className={`runs-row ${r.id === open ? 'on' : ''}`} onClick={() => props.go({ screen: 'runs', run: r.id }, { replace: true })}>
            <span>{when(r.started_at)}</span>
            <span>
              {r.model || '—'}
              {whereRan(r.provider) && <span className="enh-muted"> · {whereRan(r.provider)}</span>}
            </span>
            <span>{r.egress_mode}</span>
            <span>{r.requests}</span>
            <span>{bytes(r.bytes_sent)}</span>
            <span>
              {r.tokens_in.toLocaleString()} / {r.tokens_out.toLocaleString()}
            </span>
            <span>{r.cost_known ? `$${r.cost_usd.toFixed(4)}` : 'unknown'}</span>
            <span className={r.status === 'ok' ? '' : 'strong'}>{r.status}</span>
          </button>
        ))}
      </div>

      {!can.runDetails ? (
        <p className="lede-quiet">
          This published site carries only the summary above. Each request, exactly as it was sent, stays on the machine that
          made it, in archdoc there.
        </p>
      ) : (
        <RunDetail id={open} go={props.go} />
      )}
    </div>
  )
}

// What each egress mode sends; one archdoc does not know yet is shown by its name.
const modes: Record<string, string> = {
  'structure-only': 'names, kinds and relationships only — no file contents, literals or comments',
  'structure-and-summaries':
    "names, paths, counts, routes and table columns, plus each route's own one-line summary as the code states it — no code, no other text from a file, no line numbers",
  'structure-summaries-and-excerpts':
    "what structure-and-summaries sends, and short excerpts, each cited at its line — a flow's conditions and where it stops, as the code writes them; the README's paragraphs and the documents' openings; tests' names; the words pages show; doc comments. Never a file whole, never a function's body",
  'structure-and-your-question':
    'the names, routes and tables archdoc read that the question is about, and the question as typed — with a follow-up, the questions before it and their answers too; no code',
}

function RunDetail({ id, go }: { id: number; go: (r: Partial<Route>) => void }) {
  const run = useApi<Run & { exchanges: Exchange[] | null }>(`/api/runs/${id}`)
  if (run.error) return <Failure error={run.error} />
  if (!run.data) return <Loading what="the run’s requests" />
  const r = run.data
  const ex = r.exchanges ?? []

  return (
    <div className="run-detail">
      <div className="run-plain">
        <Eyebrow>In plain words · run of {when(r.started_at)}</Eyebrow>
        <p className="run-plain-text">
          {r.requests} {r.requests === 1 ? 'request' : 'requests'} to {r.model || 'the model'}
          {r.provider === 'local' ? ', on this machine' : r.provider ? ` at ${companyOf(r.provider)}` : ''}, {bytes(r.bytes_sent)} in all:{' '}
          {modes[r.egress_mode] ?? r.egress_mode}. {r.status === 'ok' ? 'It completed.' : `It ended ${r.status}.`}
        </p>
      </div>
      {ex.map((x, i) => (
        <div key={i} className="exchange">
          <div className="exchange-head">
            <Eyebrow>
              Request {i + 1} · exactly as sent · {bytes(x.body.length)}
            </Eyebrow>
            <span className="mono small muted">
              {x.method} {x.url} → {x.status || 'no response'}
            </span>
          </div>
          <pre className="payload">{x.body}</pre>
          {x.response && (
            <details className="files">
              <summary>
                <Eyebrow>What came back · {bytes(x.response.length)} · kept on this machine</Eyebrow>
              </summary>
              <pre className="payload">{x.response}</pre>
            </details>
          )}
        </div>
      ))}
      <p className="lede-quiet">Shown unformatted on purpose: a prettier version would no longer be the thing that was sent. The API key is never stored.</p>
    </div>
  )
}
