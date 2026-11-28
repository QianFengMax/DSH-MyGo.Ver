# css-gaps — synthetic fixture (not an upstream package)

Purpose: pin the CSS gaps this round added under strict mode, with a golden that
shows the exact IR values.

| input | expected lowering |
|---|---|
| `box-sizing: border-box` | no-op (mygo ui lays out border boxes) |
| `box-sizing: content-box` + `width/height/padding/border` | `width 124`, `height 64` (content box → border box) |
| `background-color: currentColor` in a block that sets `color` | that block's color |
| `border-color: currentColor` in the `:hover` patch | the block's base color |
| `background: currentColor` on a child of a class that sets `color` | the ancestor's color (IR tree inheritance) |
| `font-size: 0.875rem`, `padding: 1em`, `width: 10ch`, `gap: 2.5em`, `line-height: 1.25em`, `min-width: calc(2rem + 4px)` | 14 / 16 / 80 / 40 / 20 / 36 px at the 16px root |
| `gap: 8px 8px` | `gap: 8` |
| `const toggle = useCallback(() => setOpen(!open), [open])` + `onClick={toggle}` | plain local function: no hook slot, one `onClick` handler |

Sources are written for this fixture; there is no upstream package with exactly
this shape (see `compiler.md` §10 for the upstream support counts this mirrors).
