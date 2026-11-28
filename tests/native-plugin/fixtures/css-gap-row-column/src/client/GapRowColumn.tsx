import css from './GapRowColumn.module.css'

/** Renders three boxes whose row and column gaps differ. */
export function GapRowColumn({ t }: { t: (key: string) => string }) {
  return (
    <div className={css.wrap}>
      <span className={css.override}>{t('override')}</span>
      <span className={css.single}>{t('single')}</span>
    </div>
  )
}
