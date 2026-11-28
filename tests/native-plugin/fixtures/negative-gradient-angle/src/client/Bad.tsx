import css from './Bad.module.css'

/** Renders a class the compiler must reject. */
export function Bad({ t }: { t: (key: string) => string }) {
  return <div className={css.card}>{t('title')}</div>
}
