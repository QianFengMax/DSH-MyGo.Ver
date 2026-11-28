// Hand-written logic module for the runtime's own fixture. It is deliberately
// ES5 and defines globalThis.__np like a compiled logic.js does: the compiler
// emits the same shape from the plugin's TSX handlers and expressions.
(function () {
  var root = (typeof globalThis !== 'undefined') ? globalThis : this;
  root.__np = {
    // Expressions: read the component's hook slot state.
    e1: function (ctx) { return ctx.state(0); },
    e2: function (ctx) { return (ctx.state(0) % 2) === 0; },
    e3: function (ctx) { return ctx.item + ' / ' + ctx.index; },
    e4: function (ctx) { return 'notes'; },
    // Lists: one row per count.
    l1: function (ctx) {
      var count = ctx.state(0);
      var rows = [];
      for (var i = 0; i < count; i++) { rows.push('项 ' + (i + 1)); }
      return rows;
    },
    // Handlers. Compiled handlers take (ctx, eventName, event); the first line
    // keeps the two-argument form working.
    h1: function (ctx) { ctx.log('clicked ' + ctx.state(0)); ctx.setState(0, ctx.state(0) + 1); },
    h2: function (ctx, ev) { if (typeof ev === 'string') { ev = arguments[2] || {}; } ctx.log('changed ' + ev.value); },
    h4: function (ctx) { ctx.setStyle('r0', { background: '#123456' }); },
    h5: function (ctx, ev) { if (typeof ev === 'string') { ev = arguments[2] || {}; } ctx.log('key ' + ev.key); },
    h6: function (ctx) { ctx.log('focus'); },
    h7: function (ctx) { ctx.log('blur'); }
  };
})();
