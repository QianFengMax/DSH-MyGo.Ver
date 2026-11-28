/**
 * Hero frame layer, reduced to the slot contract.
 *
 * Official `ui-brand-official/src/client/home-whale/PixelWhale.tsx:61-72`: the
 * layer is a `hoc` occupant of `conversation.hero.frame` and receives the
 * owner's content as the framework-injected `children` prop
 * (`HocShare.children`, ui-slots/src/index.ts:377-378).
 */
import css from './PixelFrame.module.css'

/** Frame owner state and the wrapped content. */
export interface PixelFrameProps {
  /** Whether the blank home is showing (hero owner prop). */
  readonly hero: boolean
  /** The next inner layer, or the owner content at the innermost layer. */
  readonly children: unknown
}

/**
 * Wrap the Conversation scroll body.
 * @param props - the home state and the wrapped scroll body.
 * @returns the frame around the children.
 */
export function PixelFrame({ hero, children }: PixelFrameProps) {
  return (
    <div className={css.layer}>
      {hero && <span className={css.decoration} aria-hidden="true" />}
      {children}
    </div>
  )
}
