package nativeplugin

import "github.com/dop251/goja"

// nativeLoggerFactoryJS uses Cordis's built-in formatters and Error handling.
// Severity stays visible in the native owner's string-only plugin_log records.
const nativeLoggerFactoryJS = `(function(emit) {
  var formatters = {
    s: String,
    d: function(value) { return Math.trunc(Number(value)); },
    i: function(value) { return Math.trunc(Number(value)); },
    f: Number,
    o: JSON.stringify,
    O: JSON.stringify,
    c: function() { return ''; },
    C: String
  };
  function format(args) {
    args = args.slice();
    if (args[0] instanceof Error) {
      args[0] = args[0].stack || args[0].message;
      args.unshift('%s');
    } else if (typeof args[0] !== 'string') {
      args.unshift('%o');
    }
    var text = args.shift().replace(/%([a-zA-Z%])/g, function(match, char) {
      if (match === '%%') return '%';
      var formatter = formatters[char];
      return typeof formatter === 'function' ? formatter(args.shift()) : match;
    });
    args.forEach(function(arg) {
      if (typeof arg === 'object' && arg) arg = JSON.stringify(arg);
      text += ' ' + arg;
    });
    return text.split(/\r?\n/g).map(function(line) {
      return line.slice(0, 10240) + (line.length > 10240 ? '...' : '');
    }).join('\n');
  }
  var logger = {};
  ['error', 'warn', 'info', 'debug'].forEach(function(type) {
    logger[type] = function() {
      var args = Array.prototype.slice.call(arguments);
      if (args.length === 1 && args[0] instanceof Error) {
        if (args[0].cause) logger[type](args[0].cause);
        else if (Array.isArray(args[0].errors) && args[0].errors.length) {
          args[0].errors.forEach(function(error) { logger[type](error); });
          return;
        }
      }
      emit('[' + type + '] ' + format(args));
    };
  });
  return logger;
})`

// loggerFace owns no sink or asynchronous work; calls remain on the engine's VM
// lane and forward to the same Runtime.Log owner as ctx.log and console.
func (r *Runtime) loggerFace(vm *goja.Runtime) goja.Value {
	factory, err := vm.RunString(nativeLoggerFactoryJS)
	if err != nil {
		panic(vm.NewGoError(err))
	}
	makeFace, _ := goja.AssertFunction(factory)
	host, _ := r.logic.(*gojaHost)
	face, err := makeFace(goja.Undefined(), vm.ToValue(func(message string) {
		// Apply-effect cleanup runs before the host closes its VM. A retained
		// method cannot send another message once that VM has been unloaded.
		if host != nil && (host.closed || host.vm != vm) {
			panic(vm.NewTypeError("logger belongs to a closed runtime"))
		}
		r.Log(message)
	}))
	if err != nil {
		panic(vm.NewGoError(err))
	}
	return face
}
