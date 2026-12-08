// Who answered, and where, in the words the app uses (the platform's docs/local-version.md §18): online
// with Claude, OpenAI or Gemini, on the person's key, or a model on this machine. The engine records
// who answered on each enhancement and each run; a model none of them names is told by its name,
// and only where the name cannot be a local model's — gpt-oss:20b, the local model archdoc
// recommends, starts like OpenAI's.

import type { Enhancement } from './api'

/** The providers by id: the name the app gives the choice, and whose API it is. */
const providers: Record<string, { name: string; company: string }> = {
  anthropic: { name: 'Claude', company: 'Anthropic' },
  openai: { name: 'OpenAI', company: 'OpenAI' },
  gemini: { name: 'Gemini', company: 'Google' },
}

/** The choice's name: "Claude", "OpenAI", "Gemini". No provider is Claude, as before there were others. */
export const providerName = (id?: string): string => providers[id || 'anthropic']?.name ?? id ?? 'Claude'

/** Whose API it is: "Anthropic", "OpenAI", "Google". */
export const companyOf = (id?: string): string => providers[id || 'anthropic']?.company ?? id ?? 'Anthropic'

/** The provider a model is told by when no record says who answered: Claude's and Gemini's by their prefix, OpenAI's but for gpt-oss, which runs locally. */
export function providerOfModel(m?: string): string | undefined {
  if (!m) return undefined
  if (m.startsWith('claude-')) return 'anthropic'
  if (m.startsWith('gemini-')) return 'gemini'
  if (/^gpt-\d/.test(m)) return 'openai'
  return undefined
}

/** Online, in the button's words: "online" for Claude, as it always was; "online with OpenAI" for another provider. */
export const online = (provider?: string): string => (!provider || provider === 'anthropic' ? 'online' : `online with ${providerName(provider)}`)

/** Where a model ran: "online", "online with Gemini", or "on this machine" — from the enhancement that names it, else by its name. */
export function whereOf(model?: string, history?: Enhancement[]): string {
  const e = model ? history?.find((h) => h.models.includes(model)) : undefined
  if (e) return e.where === 'local' ? 'on this machine' : online(e.provider)
  const p = providerOfModel(model)
  return p ? online(p) : 'on this machine'
}

/** Where a run in the log went: "on this machine", "online with OpenAI"; empty for a run logged before it was kept. */
export function whereRan(provider?: string): string {
  if (!provider) return ''
  return provider === 'local' ? 'on this machine' : online(provider)
}

/** A key the provider refused, from the engine's words: whose, and the variable to check. Anthropic's SDK says "no valid Anthropic credentials". */
export function keyRefused(error: string): { company: string; keyVar: string } | undefined {
  const m = /(Anthropic|OpenAI|Google) refused the key — check ([A-Z_]+)/.exec(error)
  if (m) return { company: m[1], keyVar: m[2] }
  if (/credentials|401|x-api-key/i.test(error)) return { company: 'Anthropic', keyVar: 'ANTHROPIC_API_KEY' }
  return undefined
}
