# css-gradient — synthetic fixture

Was `negative-gradient` while IR v0 had no gradient field; runtime §13 added
`backgroundImage` (`kind:"linear"`, CSS degrees, stops), so the shape is now a
golden.

| input | expected IR |
|---|---|
| `linear-gradient(90deg, red, blue)` | `{kind:"linear", angle:90, stops:[{pos:0,color:"#ff0000"},{pos:1,color:"#0000ff"}]}` |
| `linear-gradient(to bottom, red, blue)` | same but `angle:180` |
| `linear-gradient(45deg, red 0%, green 50%, blue 100%)` | three stops at 0 / 0.5 / 1 |
| `background: linear-gradient(180deg, …), var(--color)` | `background` = the color, `backgroundImage` = the gradient |
