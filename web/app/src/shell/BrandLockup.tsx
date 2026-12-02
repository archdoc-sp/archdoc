/**
 * archdoc's lockup (docs/brand.md): the wordmark in mono, a rule the width of its letters, and the
 * head — the tick that crosses the rule, at the sixth of eight places. Text and CSS, never an image,
 * so it follows the page's theme: the letters and the rule take --ink, the head --accent.
 *
 * Two sizes. The header lockup, top-left of every bar: 17px type and the head alone. The large one,
 * where the name stands alone (the PDF's cover): 24px type and up, all eight ticks.
 */
export function Lockup({ large = false }: { large?: boolean }) {
  return (
    <span className={`brand-lockup${large ? ' large' : ''}`} aria-hidden="true">
      <span className="brand-word">archdoc</span>
      <span className="brand-rule" />
      {large && [0, 1, 2, 3, 4, 6, 7].map((k) => <span key={k} className={`brand-tick t${k}`} />)}
      <span className="brand-head" />
    </span>
  )
}

/**
 * The header lockup as each bar has it: it goes home — a button in the app and on the website, a link
 * on the platform's account pages — and is named "archdoc"; the drawing inside is hidden from screen
 * readers.
 */
export function BrandLockup(props: { onClick?: () => void; href?: string; className?: string; title?: string }) {
  const cls = `brand-mark${props.className ? ` ${props.className}` : ''}`
  if (props.href !== undefined)
    return (
      <a className={cls} href={props.href} aria-label="archdoc" title={props.title}>
        <Lockup />
      </a>
    )
  return (
    <button type="button" className={cls} onClick={props.onClick} aria-label="archdoc" title={props.title}>
      <Lockup />
    </button>
  )
}
