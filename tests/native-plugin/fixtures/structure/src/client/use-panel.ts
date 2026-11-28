/** Component-defined hook inlined into its caller (hook graph). */
import { useId, useLayoutEffect, useRef, useState } from 'react'

export interface PanelState {
  open: { value: boolean }
  count: number
  id: string
  mounted: { current: boolean }
}

/**
 * Panel state: a lazy `useState` initializer (initExpr), `useId`, a `useRef`
 * with a member write from a layout effect, and an array destructure.
 */
export function usePanel(initial: boolean): PanelState {
  const [open, setOpen] = useState(() => ({ value: initial }))
  const [count, setCount] = useState(0)
  const id = useId()
  const mounted = useRef(false)
  useLayoutEffect(() => {
    mounted.current = true
    setOpen({ value: initial })
    setCount(0)
    return () => {
      mounted.current = false
    }
  }, [initial])
  return { open, count, id, mounted }
}
