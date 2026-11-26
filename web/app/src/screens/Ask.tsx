import { useEffect, useRef, useState } from 'react'
import type { AskAnswer, AskEarlier, AskPreview, Claim, Estimate, Provenance } from '../api'
import { anthropic, shortModel, useApi } from '../api'
import { keyRefused } from '../ai'
import type { Route } from '../route'
import { useSource } from '../source'
import { Cite } from '../ui/Cite'
import { Failure, TruthMark } from '../ui/marks'

/**
 * Why a paid request failed, in words that say what to do (platform-surface §4.8): a refused key
 * is the person's to fix, where archdoc serve was started; anything else, as the API said it.
 */
export function aiFailure(error: string, what: string): string {
  const refused = keyRefused(error)
  if (refused) {
    return `${what} couldn’t be written: ${refused.company} refused the key. Check ${refused.keyVar}, run archdoc restart in the terminal where it is set, then try again. This try cost nothing.`
  }
  if (/credit|billing|402/i.test(error) && !/OpenAI|Google/.test(error))
    return `${what} couldn’t be written: the Anthropic account has no credit left. Add credit in the Anthropic console, then try again.`
  return `${what} couldn’t be written: ${error.replace(/\.$/, '')}. Everything proven is still here; try again.`
}

/** A cost, roughly: "about $0.003", or "under a cent" said plainly when it is. */
export function dollars(e?: Pick<Estimate, 'usd' | 'known'>): string {
  if (!e?.known) return 'a cost archdoc can’t estimate for this model'
  if (e.usd < 0.001) return 'about a tenth of a cent'
  return `about $${e.usd < 0.01 ? e.usd.toFixed(3) : e.usd.toFixed(2)}`
}

/** How much of a conversation a follow-up carries: the last few questions with an answer. */
const carried = 3

/** An answer in plain words, as a follow-up carries it: its sentences, else what the facts didn't settle. */
const said = (a: AskAnswer) => (a.claims ?? []).map((c) => c.text).join(' ') || (a.not_found ? `The facts don’t settle it: ${a.not_found}` : '')

interface Turn {
  id: number
  q: string
  /** The conversation before this question, as it stood when it was asked. */
  before: AskEarlier[]
  /** What was answered, once it was; null when nothing could be (nothing to cite). */
  answer?: AskAnswer | null
}

/**
 * Ask (platform-surface §6.5): questions answered only from what archdoc read, in the right rail, as
 * a conversation. The first comes from the search box; a follow-up is typed at the bottom, and is
 * read in the light of the questions before it. Every question says what it would send and roughly
 * what that costs, and sends only when asked to (rule 19). A question nothing matches is answered at
 * once, for nothing; an answer asked before comes back from memory. Every sentence is written by AI
 * and marked so, and cites the facts it rests on.
 */
export function Ask(props: { question: string; go: (r: Partial<Route>) => void }) {
  const [turns, setTurns] = useState<Turn[]>([{ id: 0, q: props.question, before: [] }])
  const [draft, setDraft] = useState('')
  const box = useRef<HTMLTextAreaElement>(null)
  const last = turns[turns.length - 1]
  const open = !last || last.answer !== undefined

  const settle = (id: number, answer: AskAnswer | null) => setTurns((ts) => ts.map((t) => (t.id === id && t.answer === undefined ? { ...t, answer } : t)))
  const cancel = (id: number) => {
    const t = turns.find((x) => x.id === id)
    setTurns((ts) => ts.filter((x) => x.id !== id))
    if (t) setDraft(t.q)
    requestAnimationFrame(() => box.current?.focus())
  }
  const send = () => {
    const q = draft.trim()
    if (!q || !open) return
    const before = turns
      .filter((t) => t.answer && said(t.answer))
      .map((t) => ({ q: t.q, a: said(t.answer!) }))
      .slice(-carried)
    setTurns((ts) => [...ts, { id: (ts[ts.length - 1]?.id ?? 0) + 1, q, before }])
    setDraft('')
  }

  return (
    <div className="ask">
      <div className="ask-thread" aria-live="polite">
        {turns.map((t) => (
          <AskTurn key={t.id} turn={t} go={props.go} onSettled={(a) => settle(t.id, a)} onCancel={() => cancel(t.id)} />
        ))}
      </div>
      <form
        className="ask-composer"
        onSubmit={(e) => {
          e.preventDefault()
          send()
        }}
      >
        <textarea
          ref={box}
          className="ask-box"
          rows={1}
          value={draft}
          disabled={!open}
          aria-label={turns.length ? 'Ask a follow-up' : 'Ask a question'}
          placeholder={!open ? 'Ask or cancel the question above first' : turns.length ? 'Ask a follow-up…' : 'Ask a question in plain words…'}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
              e.preventDefault()
              send()
            }
          }}
        />
        <button className="btn btn-ink ask-send" type="submit" disabled={!open || !draft.trim()} aria-label="Send the question">
          ↑
        </button>
      </form>
    </div>
  )
}

/** One question of the conversation: the person's words, then what archdoc says to it. */
function AskTurn(props: { turn: Turn; go: (r: Partial<Route>) => void; onSettled: (a: AskAnswer | null) => void; onCancel: () => void }) {
  const source = useSource()
  const { q, before } = props.turn
  const path = `/api/ask?q=${encodeURIComponent(q)}${before.length ? `&before=${encodeURIComponent(JSON.stringify(before))}` : ''}`
  const preview = useApi<AskPreview>(path)
  const [state, setState] = useState<{ asking?: boolean; answer?: AskAnswer; sent?: boolean; usd?: number; error?: string }>({})
  const here = useRef<HTMLDivElement>(null)

  const ask = async () => {
    setState({ asking: true })
    try {
      const r = await source.act<{ answer: AskAnswer; sent: boolean; usd?: number }>('/api/ask/send', { q, before })
      setState({ answer: r.answer, sent: r.sent, usd: r.usd })
    } catch (e) {
      setState({ error: e instanceof Error ? e.message : String(e) })
    }
  }

  const p = preview.data
  const answer = state.answer ?? p?.remembered
  const nothing = !!p && p.facts === 0
  const { onSettled } = props
  useEffect(() => {
    if (answer) onSettled(answer)
    else if (nothing || preview.error) onSettled(null)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [answer, nothing, preview.error])
  // Each new question, and what it comes to, is brought into view.
  // In braces: scrollIntoView returns a promise in newer browsers, and an effect may return only its cleanup.
  useEffect(() => {
    here.current?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
  }, [p, answer, state.asking])

  const local = !!p?.local
  const by = `${shortModel(p?.model)}${local ? ' on this machine' : ' online'}`
  return (
    <div className="ask-turn" ref={here}>
      <p className="ask-question">{q}</p>
      <div className="ask-reply">
        {preview.error ? (
          <Failure error={preview.error} />
        ) : !p ? (
          <p className="state-line" role="status">
            Looking at what archdoc read about it…
          </p>
        ) : nothing ? (
          <Nothing />
        ) : answer ? (
          <Answered
            a={answer}
            note={
              state.sent
                ? `Answered by ${by}, from ${p.facts} facts${before.length ? ' and the conversation before it' : ''} · ${local ? 'free' : `$${(state.usd ?? 0).toFixed(4)}`}`
                : 'Answered before — nothing was sent this time'
            }
          />
        ) : state.asking ? (
          <Writing facts={p.facts} by={by} />
        ) : (
          <div className="ask-confirm">
            <p>
              Asking sends {p.facts} {p.facts === 1 ? 'fact' : 'facts'} archdoc read — names, routes and tables, no code —
              {p.earlier ? ` the ${p.earlier === 1 ? 'question' : `${p.earlier} questions`} before it with ${p.earlier === 1 ? 'its answer' : 'their answers'},` : ''} and
              your question to {p.to ?? anthropic}. {local ? 'Nothing leaves this machine, and it’s free.' : `It costs ${dollars(p.estimate)}.`}
            </p>
            <div className="ask-confirm-acts">
              <button className="btn btn-ink" onClick={ask}>
                {state.error ? 'Try again' : 'Ask'}
              </button>
              <button className="link-btn" onClick={props.onCancel}>
                Cancel
              </button>
            </div>
            {state.error && (
              <p className="ask-error" role="alert">
                {aiFailure(state.error, 'The answer')}
              </p>
            )}
          </div>
        )}
      </div>
    </div>
  )
}

/** While an answer is written: what archdoc chose, what it is doing now and for how long, and a bar that moves. */
function Writing(props: { facts: number; by: string }) {
  const [start] = useState(Date.now())
  const [now, setNow] = useState(start)
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(t)
  }, [])
  const s = Math.round((now - start) / 1000)
  return (
    <div className="ask-writing" role="status">
      <ol className="ask-steps">
        <li>
          Chose {props.facts} {props.facts === 1 ? 'fact' : 'facts'} archdoc read about it
        </li>
        <li className="now">
          <span className="gen-dot" aria-hidden="true" /> Writing the answer with {props.by} · {s < 60 ? `${s} s` : `${Math.floor(s / 60)} min ${s % 60} s`}
        </li>
      </ol>
      <span className="enh-progress" aria-hidden="true">
        <span className="enh-ind" style={{ width: '30%' }} />
      </span>
    </div>
  )
}

/** The designed answer when nothing archdoc read shares a word with the question. Free. */
function Nothing() {
  return (
    <div className="ask-nothing">
      <p>archdoc found nothing it can cite for this question.</p>
      <p className="muted">
        It answers only from what it read — the parts, routes, tables, jobs and the calls between them. Naming one of them usually
        helps. Nothing was sent.
      </p>
    </div>
  )
}

function Answered({ a, note }: { a: AskAnswer; note: string }) {
  const claims = a.claims ?? []
  const cites = numbered(claims)
  return (
    <div className="ask-answer">
      {claims.length > 0 ? (
        <>
          <div className="ask-ai">
            <TruthMark state="interpreted" /> Written by AI from these facts
          </div>
          <p className="ask-text interp-sentence">
            {claims.map((c, i) => (
              <span key={i}>
                {c.text}
                {(c.cites ?? []).map((p) => (
                  <sup key={key(p)} className="ask-ref">
                    {cites.indexOf(key(p)) + 1}
                  </sup>
                ))}{' '}
              </span>
            ))}
          </p>
        </>
      ) : (
        <p>The facts archdoc read don’t answer this.</p>
      )}
      {a.not_found && (
        <p className="ask-unresolved">
          <TruthMark state="unresolved" /> <strong>Couldn’t be resolved:</strong> {a.not_found}
        </p>
      )}
      {cites.length > 0 && (
        <ol className="ask-cites">
          {claims
            .flatMap((c) => c.cites ?? [])
            .filter((p, i, all) => all.findIndex((x) => key(x) === key(p)) === i)
            .map((p) => (
              <li key={key(p)}>
                <Cite p={p} />
              </li>
            ))}
        </ol>
      )}
      <p className="ask-note muted small">{note}</p>
    </div>
  )
}

const key = (p: Provenance) => `${p.file}:${p.line}`

/** The answer's citations, numbered once each in the order they first appear. */
function numbered(claims: Claim[]): string[] {
  const out: string[] = []
  for (const c of claims) for (const p of c.cites ?? []) if (!out.includes(key(p))) out.push(key(p))
  return out
}
