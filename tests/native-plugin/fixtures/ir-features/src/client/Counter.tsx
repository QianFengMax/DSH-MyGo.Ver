/** Synthetic settings row covering state, effects, conditionals, lists, svgUse and events. */
import { useEffect, useState } from 'react'
import { Button } from '@deepseek-ai/dsh-client-ui-primitives'
import css from './Counter.module.css'

/** Labels rendered as list items. */
const LABELS = ['alpha', 'beta']

/** Props the settings page owner passes. */
export interface CounterProps {
  readonly view: 'summary' | 'form'
  readonly t: (key: 'title' | 'detail' | 'toggle' | 'empty') => string
}

/**
 * One settings card.
 * @param props - view mode and locale reader.
 * @returns the card, or a one-line summary.
 */
export function Counter({ view, t }: CounterProps) {
  const [count, setCount] = useState(0)
  const [open, setOpen] = useState(false)
  const summary = view === 'summary'
  useEffect(() => {
    setCount(1)
  }, [])
  if (summary) return t('empty')
  return (
    <div className={css.root} data-count={count}>
      <span className={css.title}>{t('title')}</span>
      {open && <span className={css.detail}>{t('detail')}</span>}
      <Button variant="primary" onClick={() => { setOpen(!open); setCount(count + 1) }}>
        {t('toggle')}
      </Button>
      <ul>
        {LABELS.map((label, index) => <li key={label} className={css.item}>{label + index}</li>)}
      </ul>
      <svg className={css.icon} viewBox="0 0 16 16" fill="none">
        <use href="#chevron-down" />
      </svg>
    </div>
  )
}
