/** One surface exercising every layout field the runtime now accepts. */
import type { ReactNode } from 'react'
import styles from './Layout.module.css'

function Header(): ReactNode {
  return (
    <>
      <span className={styles.title}>title</span>
      <span className={styles.subtitle}>subtitle</span>
    </>
  )
}

export function Main(): ReactNode {
  return (
    <div className={styles.wrap}>
      <div className={styles.badge}>badge</div>
      <div className={styles.fluid}>fluid</div>
      <div className={styles.box}>box</div>
      <div className={styles.contents}><span className={styles.inner}>inner</span></div>
      <Header />
    </div>
  )
}
