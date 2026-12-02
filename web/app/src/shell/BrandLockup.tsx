/**
 * archdoc's header lockup, top-left of every bar (docs/brand.md): the wordmark in mono, a rule the
 * width of its letters, and the head — the one tick that crosses the rule, at the sixth of eight
 * places. Text and CSS, never an image, so it follows the page's theme: the letters and the rule take
 * --ink, the head --accent. It goes home — a button in the app and on the website, a link on the
 * platform's account pages — and is named "archdoc"; the drawing inside is hidden from screen readers.
 */
export function BrandLockup(props: { onClick?: () => void; href?: string; className?: string; title?: string }) {
  const cls = `brand-mark${props.className ? ` ${props.className}` : ''}`
  const drawing = (
    <span className="brand-lockup" aria-hidden="true">
      <span className="brand-word">archdoc</span>
      <span className="brand-rule" />
      <span className="brand-head" />
    </span>
  )
  if (props.href !== undefined)
    return (
      <a className={cls} href={props.href} aria-label="archdoc" title={props.title}>
        {drawing}
      </a>
    )
  return (
    <button type="button" className={cls} onClick={props.onClick} aria-label="archdoc" title={props.title}>
      {drawing}
    </button>
  )
}
