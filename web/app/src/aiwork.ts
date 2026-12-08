// The AI's work left out of what the app reads: the filter behind Show the AI's work (aiview.tsx), apart
// so its test runs without React.

import type { Source } from './source'

/** What a hidden explanation answers, wherever the app asks for one. */
export const hiddenWhy = 'The AI’s work is hidden here — Enhance with AI, at the top, shows it again.'

/** The paths whose answers are the AI's record, read by the button: never filtered. */
const passes = (p: string) => p.startsWith('/api/ai/') || p.startsWith('/api/runs') || p.startsWith('/api/updating') || p.startsWith('/api/session')

/**
 * source, leaving the AI's work out: no explanation of the whole system, no explanation of a part, and
 * no description, technology or arrow's words a model wrote — every value marked as the model's goes.
 */
export function withoutAI(source: Source): Source {
  return {
    ...source,
    async get(path: string) {
      const p = path.replace(/#.*$/, '')
      if (p === '/api/interpretation' || p.startsWith('/api/interpretation?')) throw new Error(hiddenWhy)
      const res = await source.get(path)
      if (passes(p) || !(res.headers.get('Content-Type') ?? 'application/json').includes('json')) return res
      let body: unknown
      try {
        body = await res.clone().json()
      } catch {
        return res
      }
      return new Response(JSON.stringify(stripAI(body)), { status: res.status, headers: { 'Content-Type': 'application/json' } })
    },
  }
}

const byModel = (p: unknown) => typeof p === 'object' && p !== null && (p as { origin?: string }).origin === 'model'

/** A value without what a model wrote in it: what the stripped Source returns. Exported for its test. */
export function stripAI(v: unknown): unknown {
  if (Array.isArray(v)) {
    // An explanation of a part: its sentences, marked as the model's.
    return v.filter((x) => !(typeof x === 'object' && x !== null && 'claims' in x && byModel((x as { provenance?: unknown }).provenance))).map(stripAI)
  }
  if (typeof v !== 'object' || v === null) return v
  const o: Record<string, unknown> = {}
  for (const [k, x] of Object.entries(v)) o[k] = stripAI(x)
  for (const [field, prov] of [
    ['description', 'description_provenance'],
    ['technology', 'technology_provenance'],
    ['label', 'label_provenance'],
  ] as const) {
    if (byModel(o[prov])) {
      delete o[field]
      delete o[prov]
    }
  }
  if (Array.isArray(o.explanations)) o.explanations = []
  return o
}
