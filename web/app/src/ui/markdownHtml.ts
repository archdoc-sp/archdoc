// Markdown to HTML, before it is sanitised (ui/safeMarkdown). Raw HTML in the Markdown is shown as
// text, never interpreted: the documents carry strings from someone else's code. The exception is
// the four plain tags archdoc itself writes, which GitHub shows as tags too: a diagram's Mermaid
// folded under it (<details>, <summary>), where a value was found set small (<sup>), and who
// interpreted a passage (<sub>). Only bare — with no attribute, nothing can ride on them — and every
// other tag, or one of these four with anything inside its brackets, stays text.

import { marked } from 'marked'

const escape = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
const ours = /&lt;(\/?)(details|summary|sup|sub)&gt;/g

/** Raw HTML from the Markdown as the page shows it: text, but for archdoc's own four bare tags. */
export const rawHtml = (text: string) => escape(text).replace(ours, '<$1$2>')

marked.use({ renderer: { html: (token) => rawHtml(token.text) } })

/** Markdown to HTML. Not yet safe to put in the page: `safeMarkdown` sanitises it. */
export function markdownHtml(markdown: string): string {
  return marked.parse(markdown, { async: false }) as string
}
