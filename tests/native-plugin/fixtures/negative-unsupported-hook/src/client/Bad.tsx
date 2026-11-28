import { useTransition } from 'react'

/** useTransition has no IR v0 lowering: must fail with file:line:column. */
export function Bad({ t }: { t: (key: string) => string }) {
  useTransition()
  return <div>{t('title')}</div>
}
