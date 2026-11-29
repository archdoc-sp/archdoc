/**
 * archdoc's mark — two boxes and the arrow between them, on ink: the favicon's drawing. On what leaves
 * the app with archdoc's name on it, beside the wordmark (decisions, 28 Nov).
 */
export function BrandMark({ size = 16 }: { size?: number }) {
  return (
    <svg className="brand-glyph" width={size} height={size} viewBox="0 0 16 16" aria-hidden="true">
      <rect width="16" height="16" rx="3" fill="#15201e" />
      <path d="M4 4h3.5v3.5H4z M8.5 8.5H12V12H8.5z M5.75 7.5v3h2.75" fill="none" stroke="#fbfcfc" strokeWidth="1.2" />
    </svg>
  )
}

/** A running line in CSS `content`: quotes and backslashes taken out, so a name cannot end the string. */
export const cssText = (s: string) => s.replace(/["\\\n\r]/g, '')
