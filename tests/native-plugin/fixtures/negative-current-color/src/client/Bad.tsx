import css from './Bad.module.css'

/** Renders one class that inherits `currentColor` from two different ancestors. */
export function Bad({ t }: { t: (key: string) => string }) {
  return (
    <div>
      <div className={css.primary}><span className={css.shared}>{t('a')}</span></div>
      <div className={css.secondary}><span className={css.shared}>{t('b')}</span></div>
    </div>
  )
}
