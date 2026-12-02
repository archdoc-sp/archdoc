/**
 * The documentation as the lockup's ruler (docs/brand.md): a rule with a tick for each of arc42's
 * chapters and the appendix, and the head — the tick that crosses the rule, in the accent — at the one
 * being read. A chapter that is written stands full height; one not written yet is short and faint. So
 * every chapter's page says where it is in the whole, and how much of the whole exists, in archdoc's
 * own drawing.
 */

export interface Tick {
  /** "1" … "12", or "A" for the appendix. */
  label: string
  written: boolean
  title: string
}

export function PaperRuler({ ticks, at, labelled = true }: { ticks: Tick[]; at?: string; labelled?: boolean }) {
  const last = Math.max(1, ticks.length - 1)
  const here = ticks.find((t) => t.label === at)
  return (
    <div
      className={`pruler${labelled ? ' labelled' : ''}`}
      role="img"
      aria-label={here ? `Chapter ${here.label} of ${ticks.length}: ${here.title}` : `${ticks.filter((t) => t.written).length} of ${ticks.length} written`}
    >
      <span className="pruler-rule" />
      {ticks.map((t, i) => {
        const left = `calc((100% - 1.5px) * ${i} / ${last})`
        const on = t.label === at
        return (
          <span key={t.label}>
            <span className={`pruler-tick${on ? ' head' : t.written ? '' : ' open'}`} style={{ left }} />
            {labelled && (
              <span className={`pruler-label${on ? ' on' : ''}${i === 0 ? ' first' : i === last ? ' last' : ''}`} style={{ left }}>
                {t.label}
              </span>
            )}
          </span>
        )
      })}
    </div>
  )
}
