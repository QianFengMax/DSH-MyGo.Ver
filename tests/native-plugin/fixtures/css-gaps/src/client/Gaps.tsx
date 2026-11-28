/** Synthetic settings row covering the CSS gaps: box-sizing, currentColor, em/rem/ch, two-value gap and useCallback. */
import { useCallback, useState } from 'react'
import { Button } from '@deepseek-ai/dsh-client-ui-primitives'
import css from './Gaps.module.css'

/** Props the settings page owner passes. */
export interface GapsProps {
  readonly t: (key: 'title' | 'child' | 'boxed' | 'content' | 'toggle') => string
}

/**
 * One card: a button whose handler is a `useCallback` value, a child that
 * inherits `currentColor` from its parent's class, and the size conversions.
 * @param props - locale reader.
 * @returns the card.
 */
export function Gaps({ t }: GapsProps) {
  const [open, setOpen] = useState(false)
  const toggle = useCallback(() => {
    setOpen(!open)
  }, [open])
  return (
    <div className={css.root}>
      <span className={css.title}>{t('title')}</span>
      <div className={css.owner}>
        <span className={css.child}>{t('child')}</span>
      </div>
      <span className={css.tint}>{t('title')}</span>
      <span className={css.boxed}>{t('boxed')}</span>
      <span className={css.content}>{t('content')}</span>
      <Button className={css.action} variant="primary" onClick={toggle}>{t('toggle')}</Button>
    </div>
  )
}
