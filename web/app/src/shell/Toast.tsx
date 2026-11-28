// A toast (Enhance with AI): one line, at the bottom of the page, for a moment, after something was
// done whose result is not on the page itself — the AI's work removed, hidden or shown again.

import { useEffect, useState } from 'react'

const EVENT = 'archdoc:toast'

/** Says it at the bottom of the page for a moment. */
export function toast(text: string) {
  window.dispatchEvent(new CustomEvent<string>(EVENT, { detail: text }))
}

/** Where toasts show: once, in the shell. */
export function Toaster() {
  const [text, setText] = useState('')
  useEffect(() => {
    let t: ReturnType<typeof setTimeout> | undefined
    const on = (e: Event) => {
      setText((e as CustomEvent<string>).detail)
      clearTimeout(t)
      t = setTimeout(() => setText(''), 2400)
    }
    window.addEventListener(EVENT, on)
    return () => {
      window.removeEventListener(EVENT, on)
      clearTimeout(t)
    }
  }, [])
  return text ? (
    <div className="toast" role="status">
      {text}
    </div>
  ) : null
}
