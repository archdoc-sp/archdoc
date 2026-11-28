import { useTheme } from '../theme'
import { themeGlyph, themeLabel } from './TopBar'

/** Light, dark or the system's: the one theme button every top bar ends with, a place's own pages too. */
export function ThemeButton() {
  const [theme, nextTheme] = useTheme()
  return (
    <button className="icon-btn" onClick={nextTheme} title={themeLabel[theme]} aria-label={themeLabel[theme]}>
      {themeGlyph[theme]}
    </button>
  )
}
