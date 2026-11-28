# css-gap-row-column — synthetic fixture

Was `negative-gap-row-column` while IR v0 carried one `gap` number; runtime §13
added `rowGap`/`columnGap`, so the same shape is now a golden.

| input | expected IR |
|---|---|
| `gap: 4px 8px` | `rowGap: 4`, `columnGap: 8` |
| `gap: 8px; row-gap: 12px` | `gap: 8`, `rowGap: 12` (runtime applies gap, then the axis override) |
| `column-gap: 7px` | `columnGap: 7` |
