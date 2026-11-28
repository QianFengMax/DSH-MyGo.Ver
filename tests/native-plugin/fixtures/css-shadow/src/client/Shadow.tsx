import css from './Shadow.module.css'

/** Renders the shadow classes. */
export function Shadow({ t }: { t: (key: string) => string }) {
  return (
    <div className={css.root}>
      <span className={css.card}>{t('card')}</span>
      <span className={css.inset}>{t('inset')}</span>
      <span className={css.none}>{t('none')}</span>
      <span className={css.defaultColor}>{t('defaultColor')}</span>
      <span className={css.layers}>{t('layers')}</span>
    </div>
  )
}
