// Remove archdoc's files, on a project's card (Projects): what would go, in words.

import { number } from './sentence'

const isState = (p: string) => p === '.archdoc' || p.startsWith('.archdoc/')
const inDocs = (p: string) => p.startsWith('docs/architecture/')

/** archdoc's own files, in a phrase: .archdoc/ and how many files in docs/architecture/; "" for none. */
export function oursSays(ours: string[]): string {
  const parts: string[] = []
  if (ours.some(isState)) parts.push('.archdoc/ — its version history, the model and any AI explanations')
  const docs = ours.filter(inDocs).length
  if (docs) parts.push(`${docs === 1 ? 'one file' : `${number(docs)} files`} archdoc wrote in docs/architecture/`)
  return parts.join(', and ')
}

/** One of a person's files, as the panel names it. */
export function yoursSays(path: string): string {
  const name = path.slice(path.lastIndexOf('/') + 1)
  switch (path) {
    case '.archdoc/rules.yaml':
      return `${name}, your corrections`
    case '.archdoc/layout.yaml':
      return `${name}, the layout you saved`
    case '.archdoc/views.yaml':
      return `${name}, the views you saved`
    case '.archdoc/plans.json':
      return `${name}, the plans you named`
  }
  return inDocs(path) ? `${name}, which you wrote in` : name
}
