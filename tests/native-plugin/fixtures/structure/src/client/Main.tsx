/** Structural render surface: custom hook, inject hook string selector, refs, inline helpers, tag aliases, slot nodes. */
import { useEffect, useLayoutEffect, useRef } from 'react'
import type { ReactNode } from 'react'
import { IconCopyOutlineRegular } from '@deepseek-ai/dsh-client-ui-primitives'
import css from './Main.module.css'
import { usePanel } from './use-panel.ts'

type RenderSlot = (name: string, props?: unknown) => ReactNode
type Translate = (key: string) => string

export interface MainProps {
  t: Translate
  /** Inject-face selector hook (`useProjection('plan')`). */
  useProjection: (selector?: unknown) => { rows?: string[]; mode?: string } | undefined
  /** Owner renderer for named slot content. */
  renderSlot: RenderSlot
  /** Owner action bag: destructured methods become host calls. */
  actions: { setTab: (tab: string) => void; clear: () => void }
  /** Destructured prop with a default. */
  title?: string
  /** Rest props travel to child components. */
  rest?: unknown
}

/** A class lowered to ES5: parameter property, private field, method. */
class Counter {
  #base: number

  constructor(readonly start: number) {
    this.#base = start
  }

  next(): number {
    return this.#base + 1
  }
}

/** A derived class: super() and super.method(). */
class Stepper extends Counter {
  constructor(start: number) {
    super(start)
  }

  next(): number {
    return super.next() + 1
  }
}

/** A switch in a component body: every branch returns JSX. */
function SwitchRow({ mode, t }: { mode: string; t: Translate }): ReactNode {
  switch (mode) {
    case 'list':
      return <span className={css.chip}>{t('list')}</span>
    default:
      return <span className={css.chip}>{t('other')}</span>
  }
}

/** A component whose owner content is a named slot, including a conditional slot. */
function SlotHost({ renderSlot, t, mode }: { renderSlot: RenderSlot; t: Translate; mode: string }): ReactNode {
  return (
    <div className={css.row}>
      {renderSlot('structure.slot', { label: t('slot') })}
      {mode === 'list' ? renderSlot('structure.alt', {}) : null}
    </div>
  )
}

/** A component with an inline JSX prop (`{node: rN}` in IR). */
function Badge({ t }: { t: Translate; icon?: ReactNode }): ReactNode {
  return <span className={css.chip}>{t('badge')}</span>
}

/** A component with a branch-local binding and an early return. */
function Guarded({ show, t }: { show: boolean; t: Translate }): ReactNode {
  if (show) {
    const text = t('guarded')
    return <span className={css.chip}>{text}</span>
  }
  return null
}

/**
 * Main surface.
 * @param props - translator, inject-face projection hook, slot renderer, title, rest.
 * @returns the panel tree.
 */
export function Main({ t, useProjection, renderSlot, actions, title = 'fallback', ...rest }: MainProps): ReactNode {
  const plan = useProjection('plan')
  const { open, count, id, mounted } = usePanel(true)
  const { setTab } = actions
  const localRef = useRef(false)
  let label: string
  if (count > 0) label = t('positive')
  else label = t('zero')
  useLayoutEffect(() => {
    localRef.current = true
  }, [])
  useEffect(() => {
    setTab('installed')
  }, [setTab])
  const renderRow = (row: string) => <li key={row} className={css.row}>{row}</li>
  const chip = (text: string) => <span className={css.chip}>{text}</span>
  const rows = plan?.rows ?? []
  let tick = 0
  tick += 1
  if (plan === undefined) return null
  return (
    <section className={css.root} title={title}>
      <strong>{t('heading')}</strong>
      <SwitchRow mode={plan.mode ?? 'other'} t={t} />
      {mounted.current ? <em>{t('mounted')}</em> : null}
      {renderRow(t('first'))}
      <ul>{rows.map((row) => <li key={row}>{row}</li>)}</ul>
      {chip(t('chip'))}
      <SlotHost renderSlot={renderSlot} t={t} mode={plan.mode ?? 'other'} />
      <Guarded show={count > 0} t={t} />
      <span>{label}</span>
      <span>{tick}</span>
      <Badge t={t} icon={<IconCopyOutlineRegular />} />
      <button id={id} className={css.button} onClick={() => { localRef.current = !localRef.current }}>
        {t('toggle')}
      </button>
      <span>{count}</span>
      <span>{new Intl.NumberFormat('en-US').format(count)}</span>
      <span>{new Stepper(count).next()}</span>
      <span>{new URLSearchParams('a=1&b=2').get('b')}</span>
      <span>{Temporal.Instant.fromEpochMilliseconds(0).toZonedDateTimeISO('UTC').toPlainDateTime().year}</span>
      <span>{open.value ? t('open') : t('closed')}</span>
      <span>{rest}</span>
    </section>
  )
}
