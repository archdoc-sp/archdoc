/** The lens a search or filter box starts with (UI consistency, 7); a form field has its label instead. */
export function Lens() {
  return (
    <svg className="lens" width="12" height="12" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.6" aria-hidden="true">
      <path d="M7 12A5 5 0 1 0 7 2a5 5 0 0 0 0 10z M10.5 10.5L14 14" />
    </svg>
  )
}

/** The arrow a Download button starts with (Nav F). */
export function DownGlyph() {
  return (
    <svg width="12" height="12" viewBox="0 0 14 14" fill="none" stroke="currentColor" strokeWidth="1.5" aria-hidden="true">
      <path d="M7 1.5v8M3.5 6.5L7 10l3.5-3.5M2 12.5h10" />
    </svg>
  )
}
