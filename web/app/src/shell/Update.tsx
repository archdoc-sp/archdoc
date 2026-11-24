import { useState } from 'react'
import { useSource } from '../source'
import { lookNow } from './updating'

const message = (e: unknown) => (e instanceof Error ? e.message : String(e))

/**
 * Update (platform-surface §4.3): read the repository again and regenerate its documentation — free,
 * offline, one click, as archdoc generate does. The run is followed in the notice band.
 */
export function UpdateButton(props: { busy: boolean }) {
  const source = useSource()
  const [state, setState] = useState<{ asking?: boolean; error?: string }>({})
  return (
    <>
      <button
        className="btn btn-ink"
        disabled={state.asking || props.busy}
        onClick={async () => {
          setState({ asking: true })
          try {
            await source.act('/api/update')
            lookNow(source)
            setState({})
          } catch (e) {
            setState({ error: message(e) })
          }
        }}
      >
        {props.busy ? 'Updating…' : 'Update'}
      </button>
      {state.error && (
        <p className="pop-note" role="alert">
          {state.error}
        </p>
      )}
    </>
  )
}
