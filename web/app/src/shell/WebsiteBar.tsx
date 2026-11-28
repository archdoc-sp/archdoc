import type { ReactNode } from 'react'
import { ThemeButton } from './ThemeButton'
import { AccountButton } from './AccountButton'

/** Where archdoc runs on a machine of your own: the engine, which is public. */
export const engineHome = 'https://github.com/cruzambrociogl/archdoc'

/**
 * The top bar before there is a repository to show — Start, and a read on its way (App.dc.html,
 * "Landing" and "Generating"): the wordmark, what is being read, the theme, and — where the place has
 * accounts — who is signed in. No search, no share and no menu, because none of the pages exist yet.
 */
export function WebsiteBar(props: { onStart: () => void; children?: ReactNode }) {
  return (
    <header className="topbar">
      <button className="brand-mark" onClick={props.onStart}>
        archdoc
      </button>
      {props.children}
      <div className="topbar-spacer" />
      <ThemeButton />
      <AccountButton />
    </header>
  )
}
