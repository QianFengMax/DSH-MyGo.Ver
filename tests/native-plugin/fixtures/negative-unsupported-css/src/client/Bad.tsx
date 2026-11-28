import css from './Bad.module.css'

/** Renders a class whose rule uses box-shadow (no IR v0 style field). */
export function Bad({ t }: { t: (key: string) => string }) {
  return <div className={css.card}>{t('title')}</div>
}
