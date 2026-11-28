import css from './Gradient.module.css'

/** Renders the four gradient classes. */
export function Gradient({ t }: { t: (key: string) => string }) {
  return (
    <div className={css.root}>
      <span className={css.horizontal}>{t('horizontal')}</span>
      <span className={css.vertical}>{t('vertical')}</span>
      <span className={css.stops}>{t('stops')}</span>
      <span className={css.overlay}>{t('overlay')}</span>
    </div>
  )
}
