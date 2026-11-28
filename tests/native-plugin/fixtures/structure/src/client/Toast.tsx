/** Shell overlay toast: the owner passes a React context provider in as a prop. */
import type { ReactNode } from 'react'
import css from './Main.module.css'

export interface ToastProps {
  /** PascalCase prop used as a JSX element: a provider the owner supplies. */
  Provider: (props: { children?: ReactNode }) => ReactNode
  t: (key: string) => string
}

/** @returns the provider wrapping the toast row. */
export function Toast({ Provider, t }: ToastProps): ReactNode {
  return (
    <Provider>
      <div className={css.chip}>{t('toast')}</div>
    </Provider>
  )
}

/** A component whose entire render surface is owner-provided slot content. */
export function SlotRoot({ renderSlot }: { renderSlot: (name: string, props?: unknown, options?: unknown) => ReactNode }): ReactNode {
  return renderSlot('structure.root', {}, { entryKey: 'root', fallback: null })
}
