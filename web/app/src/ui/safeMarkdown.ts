// Markdown from a repository, made safe to put in the page. The documents archdoc writes carry
// strings from someone else's code — names, route summaries, a manifest's description — and the
// app renders the same documents in every place, the hosted website among them, where a script in
// a repository must never run (decisions, 22 Oct: the app renders hosted repositories itself).
// Two layers: raw HTML in the Markdown is shown as text, never interpreted, but for the four bare
// tags archdoc writes itself (ui/markdownHtml); and what Marked builds is then sanitised by
// DOMPurify — no scripts, no event handlers, no javascript: links, no forms or frames — which also
// covers what the first cannot, a link's target. A link that leaves the app is then given one of
// ours: a new tab, with no way back into this page (noopener).

import DOMPurify from 'dompurify'
import { markdownHtml } from './markdownHtml'

const forbid = ['style', 'form', 'input', 'button', 'textarea', 'select', 'iframe', 'object', 'embed', 'base', 'meta', 'link']

DOMPurify.addHook('afterSanitizeAttributes', (node) => {
  if (node.tagName === 'A' && /^https?:/i.test(node.getAttribute('href') ?? '')) {
    node.setAttribute('target', '_blank')
    node.setAttribute('rel', 'noopener noreferrer')
  }
})

/** Sanitises HTML that was built from a repository's text. data-* attributes the app adds survive. */
export function safeHtml(html: string): string {
  return DOMPurify.sanitize(html, { FORBID_TAGS: forbid, FORBID_ATTR: ['style'], ALLOW_DATA_ATTR: true })
}

/** Markdown to HTML, then sanitised. `rewrite` adjusts links before sanitising, never after. */
export function safeMarkdown(markdown: string, rewrite?: (html: string) => string): string {
  const html = markdownHtml(markdown)
  return safeHtml(rewrite ? rewrite(html) : html)
}
