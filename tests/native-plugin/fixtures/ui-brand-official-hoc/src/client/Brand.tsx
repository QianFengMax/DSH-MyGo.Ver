/**
 * The two official sidebar brand seats, reduced to their slot contract.
 * Official `ui-brand-official/src/client/Brand.tsx:9-20`.
 */
import css from './Brand.module.css'

/** The official mark, sized by its host surface. */
export function OfficialBrandMark() {
  return <div className={css.mark} />
}

/** The official name wordmark, without its independently slotted mark. */
export function OfficialBrandName() {
  return <span className={css.name}>MyGo</span>
}
