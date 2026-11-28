# Fixture: ir-features (synthetic)

Not an official package: a hand-written input plugin that exercises every IR v0
node kind and lowering rule the compiler supports (state, effect, conditional,
list, plugin/primitive components, svgUse, styles with a hover state, events).

It is the minimal fixture np-runtime can mount to render one native screen
without any Cordis service: `expected/plugin.ir.json` + `expected/logic.js`.
