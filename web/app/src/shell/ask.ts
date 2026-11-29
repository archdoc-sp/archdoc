// Asking from a page (Nav F, Home's "Or ask it something"): the question opens in the rail, as the search
// box's Ask does, with what it costs shown before anything is sent.

const EVENT = 'archdoc:ask'

/** Opens the rail on this question, where the place can ask. */
export function askIt(question: string) {
  window.dispatchEvent(new CustomEvent<string>(EVENT, { detail: question }))
}

/** Calls back with each question a page asks. */
export function onAsk(f: (question: string) => void): () => void {
  const on = (e: Event) => f((e as CustomEvent<string>).detail)
  window.addEventListener(EVENT, on)
  return () => window.removeEventListener(EVENT, on)
}
