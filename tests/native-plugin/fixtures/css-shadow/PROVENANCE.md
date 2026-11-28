# css-shadow — synthetic fixture

IR v0 used to have no `boxShadow` field; runtime §13 added one layer
(`{x,y,blur,spread,color,inset?}`), so the CSS form is now a golden.

| input | expected IR |
|---|---|
| `box-shadow: 0 1px 3px 0.5px #0000001f` | `{x:0,y:1,blur:3,spread:0.5,color:"#0000001f"}` |
| `box-shadow: inset 0 0 0 1px rgba(0,0,0,0.2)` | `{x:0,y:0,blur:0,spread:1,color:"#00000033",inset:true}` |
| `box-shadow: none` | no `boxShadow` key |
| `box-shadow: 0 0 2px` (no color) | color = `currentColor` = the block's `color` |

Multi-layer lists are rejected (`negative-shadow-layers`): MyGo paints one
outer and one inner shadow per element.
