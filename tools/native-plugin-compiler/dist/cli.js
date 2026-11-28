#!/usr/bin/env node
var __create = Object.create;
var __defProp = Object.defineProperty;
var __getOwnPropDesc = Object.getOwnPropertyDescriptor;
var __getOwnPropNames = Object.getOwnPropertyNames;
var __getProtoOf = Object.getPrototypeOf;
var __hasOwnProp = Object.prototype.hasOwnProperty;
var __commonJS = (cb, mod) => function __require() {
  return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;
};
var __copyProps = (to, from, except, desc) => {
  if (from && typeof from === "object" || typeof from === "function") {
    for (let key of __getOwnPropNames(from))
      if (!__hasOwnProp.call(to, key) && key !== except)
        __defProp(to, key, { get: () => from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });
  }
  return to;
};
var __toESM = (mod, isNodeMode, target) => (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(
  // If the importer is in node compatibility mode or this is not an ESM
  // file that has been converted to a CommonJS file using a Babel-
  // compatible transform (i.e. "__esModule" has not been set), then set
  // "default" to the CommonJS "module.exports" for node compatibility.
  isNodeMode || !mod || !mod.__esModule ? __defProp(target, "default", { value: mod, enumerable: true }) : target,
  mod
));

// tools/native-plugin-compiler/node_modules/.pnpm/picocolors@1.1.1/node_modules/picocolors/picocolors.js
var require_picocolors = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/picocolors@1.1.1/node_modules/picocolors/picocolors.js"(exports2, module2) {
    var p = process || {};
    var argv = p.argv || [];
    var env = p.env || {};
    var isColorSupported = !(!!env.NO_COLOR || argv.includes("--no-color")) && (!!env.FORCE_COLOR || argv.includes("--color") || p.platform === "win32" || (p.stdout || {}).isTTY && env.TERM !== "dumb" || !!env.CI);
    var formatter = (open, close, replace = open) => (input) => {
      let string = "" + input, index = string.indexOf(close, open.length);
      return ~index ? open + replaceClose(string, close, replace, index) + close : open + string + close;
    };
    var replaceClose = (string, close, replace, index) => {
      let result = "", cursor = 0;
      do {
        result += string.substring(cursor, index) + replace;
        cursor = index + close.length;
        index = string.indexOf(close, cursor);
      } while (~index);
      return result + string.substring(cursor);
    };
    var createColors = (enabled = isColorSupported) => {
      let f = enabled ? formatter : () => String;
      return {
        isColorSupported: enabled,
        reset: f("\x1B[0m", "\x1B[0m"),
        bold: f("\x1B[1m", "\x1B[22m", "\x1B[22m\x1B[1m"),
        dim: f("\x1B[2m", "\x1B[22m", "\x1B[22m\x1B[2m"),
        italic: f("\x1B[3m", "\x1B[23m"),
        underline: f("\x1B[4m", "\x1B[24m"),
        inverse: f("\x1B[7m", "\x1B[27m"),
        hidden: f("\x1B[8m", "\x1B[28m"),
        strikethrough: f("\x1B[9m", "\x1B[29m"),
        black: f("\x1B[30m", "\x1B[39m"),
        red: f("\x1B[31m", "\x1B[39m"),
        green: f("\x1B[32m", "\x1B[39m"),
        yellow: f("\x1B[33m", "\x1B[39m"),
        blue: f("\x1B[34m", "\x1B[39m"),
        magenta: f("\x1B[35m", "\x1B[39m"),
        cyan: f("\x1B[36m", "\x1B[39m"),
        white: f("\x1B[37m", "\x1B[39m"),
        gray: f("\x1B[90m", "\x1B[39m"),
        bgBlack: f("\x1B[40m", "\x1B[49m"),
        bgRed: f("\x1B[41m", "\x1B[49m"),
        bgGreen: f("\x1B[42m", "\x1B[49m"),
        bgYellow: f("\x1B[43m", "\x1B[49m"),
        bgBlue: f("\x1B[44m", "\x1B[49m"),
        bgMagenta: f("\x1B[45m", "\x1B[49m"),
        bgCyan: f("\x1B[46m", "\x1B[49m"),
        bgWhite: f("\x1B[47m", "\x1B[49m"),
        blackBright: f("\x1B[90m", "\x1B[39m"),
        redBright: f("\x1B[91m", "\x1B[39m"),
        greenBright: f("\x1B[92m", "\x1B[39m"),
        yellowBright: f("\x1B[93m", "\x1B[39m"),
        blueBright: f("\x1B[94m", "\x1B[39m"),
        magentaBright: f("\x1B[95m", "\x1B[39m"),
        cyanBright: f("\x1B[96m", "\x1B[39m"),
        whiteBright: f("\x1B[97m", "\x1B[39m"),
        bgBlackBright: f("\x1B[100m", "\x1B[49m"),
        bgRedBright: f("\x1B[101m", "\x1B[49m"),
        bgGreenBright: f("\x1B[102m", "\x1B[49m"),
        bgYellowBright: f("\x1B[103m", "\x1B[49m"),
        bgBlueBright: f("\x1B[104m", "\x1B[49m"),
        bgMagentaBright: f("\x1B[105m", "\x1B[49m"),
        bgCyanBright: f("\x1B[106m", "\x1B[49m"),
        bgWhiteBright: f("\x1B[107m", "\x1B[49m")
      };
    };
    module2.exports = createColors();
    module2.exports.createColors = createColors;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/tokenize.js
var require_tokenize = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/tokenize.js"(exports2, module2) {
    "use strict";
    var SINGLE_QUOTE = "'".charCodeAt(0);
    var DOUBLE_QUOTE = '"'.charCodeAt(0);
    var BACKSLASH = "\\".charCodeAt(0);
    var SLASH = "/".charCodeAt(0);
    var NEWLINE = "\n".charCodeAt(0);
    var SPACE = " ".charCodeAt(0);
    var FEED = "\f".charCodeAt(0);
    var TAB = "	".charCodeAt(0);
    var CR = "\r".charCodeAt(0);
    var OPEN_SQUARE = "[".charCodeAt(0);
    var CLOSE_SQUARE = "]".charCodeAt(0);
    var OPEN_PARENTHESES = "(".charCodeAt(0);
    var CLOSE_PARENTHESES = ")".charCodeAt(0);
    var OPEN_CURLY = "{".charCodeAt(0);
    var CLOSE_CURLY = "}".charCodeAt(0);
    var SEMICOLON = ";".charCodeAt(0);
    var ASTERISK = "*".charCodeAt(0);
    var COLON = ":".charCodeAt(0);
    var AT = "@".charCodeAt(0);
    var RE_AT_END = /[\t\n\f\r "#'()/;[\\\]{}]/g;
    var RE_WORD_END = /[\t\n\f\r !"#'():;@[\\\]{}]|\/(?=\*)/g;
    var RE_BAD_BRACKET = /.[\r\n"'(/\\]/;
    var RE_HEX_ESCAPE = /[\da-f]/i;
    module2.exports = function tokenizer(input, options = {}) {
      let css = input.css.valueOf();
      let ignore = options.ignoreErrors;
      let code, content, escape, next, quote;
      let currentToken, escaped, escapePos, n, prev;
      let length = css.length;
      let pos = 0;
      let buffer = [];
      let returned = [];
      function position() {
        return pos;
      }
      function unclosed(what) {
        throw input.error("Unclosed " + what, pos);
      }
      function endOfFile() {
        return returned.length === 0 && pos >= length;
      }
      function nextToken(opts) {
        if (returned.length) return returned.pop();
        if (pos >= length) return;
        let ignoreUnclosed = opts ? opts.ignoreUnclosed : false;
        code = css.charCodeAt(pos);
        switch (code) {
          case NEWLINE:
          case SPACE:
          case TAB:
          case CR:
          case FEED: {
            next = pos;
            do {
              next += 1;
              code = css.charCodeAt(next);
            } while (code === SPACE || code === NEWLINE || code === TAB || code === CR || code === FEED);
            currentToken = ["space", css.slice(pos, next)];
            pos = next - 1;
            break;
          }
          case OPEN_SQUARE:
          case CLOSE_SQUARE:
          case OPEN_CURLY:
          case CLOSE_CURLY:
          case COLON:
          case SEMICOLON:
          case CLOSE_PARENTHESES: {
            let controlChar = String.fromCharCode(code);
            currentToken = [controlChar, controlChar, pos];
            break;
          }
          case OPEN_PARENTHESES: {
            prev = buffer.length ? buffer.pop()[1] : "";
            n = css.charCodeAt(pos + 1);
            if (prev === "url" && n !== SINGLE_QUOTE && n !== DOUBLE_QUOTE && n !== SPACE && n !== NEWLINE && n !== TAB && n !== FEED && n !== CR) {
              next = pos;
              do {
                escaped = false;
                next = css.indexOf(")", next + 1);
                if (next === -1) {
                  if (ignore || ignoreUnclosed) {
                    next = pos;
                    break;
                  } else {
                    unclosed("bracket");
                  }
                }
                escapePos = next;
                while (css.charCodeAt(escapePos - 1) === BACKSLASH) {
                  escapePos -= 1;
                  escaped = !escaped;
                }
              } while (escaped);
              currentToken = ["brackets", css.slice(pos, next + 1), pos, next];
              pos = next;
            } else {
              next = css.indexOf(")", pos + 1);
              content = css.slice(pos, next + 1);
              if (next === -1 || RE_BAD_BRACKET.test(content)) {
                currentToken = ["(", "(", pos];
              } else {
                currentToken = ["brackets", content, pos, next];
                pos = next;
              }
            }
            break;
          }
          case SINGLE_QUOTE:
          case DOUBLE_QUOTE: {
            quote = code === SINGLE_QUOTE ? "'" : '"';
            next = pos;
            do {
              escaped = false;
              next = css.indexOf(quote, next + 1);
              if (next === -1) {
                if (ignore || ignoreUnclosed) {
                  next = pos + 1;
                  break;
                } else {
                  unclosed("string");
                }
              }
              escapePos = next;
              while (css.charCodeAt(escapePos - 1) === BACKSLASH) {
                escapePos -= 1;
                escaped = !escaped;
              }
            } while (escaped);
            currentToken = ["string", css.slice(pos, next + 1), pos, next];
            pos = next;
            break;
          }
          case AT: {
            RE_AT_END.lastIndex = pos + 1;
            RE_AT_END.test(css);
            if (RE_AT_END.lastIndex === 0) {
              next = css.length - 1;
            } else {
              next = RE_AT_END.lastIndex - 2;
            }
            currentToken = ["at-word", css.slice(pos, next + 1), pos, next];
            pos = next;
            break;
          }
          case BACKSLASH: {
            next = pos;
            escape = true;
            while (css.charCodeAt(next + 1) === BACKSLASH) {
              next += 1;
              escape = !escape;
            }
            code = css.charCodeAt(next + 1);
            if (escape && code !== SLASH && code !== SPACE && code !== NEWLINE && code !== TAB && code !== CR && code !== FEED) {
              next += 1;
              if (RE_HEX_ESCAPE.test(css.charAt(next))) {
                while (RE_HEX_ESCAPE.test(css.charAt(next + 1))) {
                  next += 1;
                }
                if (css.charCodeAt(next + 1) === SPACE) {
                  next += 1;
                }
              }
            }
            currentToken = ["word", css.slice(pos, next + 1), pos, next];
            pos = next;
            break;
          }
          default: {
            if (code === SLASH && css.charCodeAt(pos + 1) === ASTERISK) {
              next = css.indexOf("*/", pos + 2) + 1;
              if (next === 0) {
                if (ignore || ignoreUnclosed) {
                  next = css.length;
                } else {
                  unclosed("comment");
                }
              }
              currentToken = ["comment", css.slice(pos, next + 1), pos, next];
              pos = next;
            } else {
              RE_WORD_END.lastIndex = pos + 1;
              RE_WORD_END.test(css);
              if (RE_WORD_END.lastIndex === 0) {
                next = css.length - 1;
              } else {
                next = RE_WORD_END.lastIndex - 2;
              }
              currentToken = ["word", css.slice(pos, next + 1), pos, next];
              buffer.push(currentToken);
              pos = next;
            }
            break;
          }
        }
        pos++;
        return currentToken;
      }
      function back(token) {
        returned.push(token);
      }
      return {
        back,
        endOfFile,
        nextToken,
        position
      };
    };
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/terminal-highlight.js
var require_terminal_highlight = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/terminal-highlight.js"(exports2, module2) {
    "use strict";
    var pico = require_picocolors();
    var tokenizer = require_tokenize();
    var Input2;
    function registerInput(dependant) {
      Input2 = dependant;
    }
    var HIGHLIGHT_THEME = {
      ";": pico.yellow,
      ":": pico.yellow,
      "(": pico.cyan,
      ")": pico.cyan,
      "[": pico.yellow,
      "]": pico.yellow,
      "{": pico.yellow,
      "}": pico.yellow,
      "at-word": pico.cyan,
      "brackets": pico.cyan,
      "call": pico.cyan,
      "class": pico.yellow,
      "comment": pico.gray,
      "hash": pico.magenta,
      "string": pico.green
    };
    function getTokenType([type, value], processor) {
      if (type === "word") {
        if (value[0] === ".") {
          return "class";
        }
        if (value[0] === "#") {
          return "hash";
        }
      }
      if (!processor.endOfFile()) {
        let next = processor.nextToken();
        processor.back(next);
        if (next[0] === "brackets" || next[0] === "(") return "call";
      }
      return type;
    }
    function terminalHighlight(css) {
      let processor = tokenizer(new Input2(css), { ignoreErrors: true });
      let result = "";
      while (!processor.endOfFile()) {
        let token = processor.nextToken();
        let color = HIGHLIGHT_THEME[getTokenType(token, processor)];
        if (color) {
          result += token[1].split(/\r?\n/).map((i) => color(i)).join("\n");
        } else {
          result += token[1];
        }
      }
      return result;
    }
    terminalHighlight.registerInput = registerInput;
    module2.exports = terminalHighlight;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/css-syntax-error.js
var require_css_syntax_error = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/css-syntax-error.js"(exports2, module2) {
    "use strict";
    var pico = require_picocolors();
    var terminalHighlight = require_terminal_highlight();
    var CssSyntaxError2 = class _CssSyntaxError extends Error {
      constructor(message, line, column, source, file, plugin2) {
        super(message);
        this.name = "CssSyntaxError";
        this.reason = message;
        if (file) {
          this.file = file;
        }
        if (source) {
          this.source = source;
        }
        if (plugin2) {
          this.plugin = plugin2;
        }
        if (typeof line !== "undefined" && typeof column !== "undefined") {
          if (typeof line === "number") {
            this.line = line;
            this.column = column;
          } else {
            this.line = line.line;
            this.column = line.column;
            this.endLine = column.line;
            this.endColumn = column.column;
          }
        }
        this.setMessage();
        if (Error.captureStackTrace) {
          Error.captureStackTrace(this, _CssSyntaxError);
        }
      }
      setMessage() {
        this.message = this.plugin ? this.plugin + ": " : "";
        this.message += this.file ? this.file : "<css input>";
        if (typeof this.line !== "undefined") {
          this.message += ":" + this.line + ":" + this.column;
        }
        this.message += ": " + this.reason;
      }
      showSourceCode(color) {
        if (!this.source) return "";
        let css = this.source;
        if (color == null) color = pico.isColorSupported;
        let aside = (text) => text;
        let mark = (text) => text;
        let highlight = (text) => text;
        if (color) {
          let { bold, gray, red } = pico.createColors(true);
          mark = (text) => bold(red(text));
          aside = (text) => gray(text);
          if (terminalHighlight) {
            highlight = (text) => terminalHighlight(text);
          }
        }
        let lines = css.split(/\r?\n/);
        let start = Math.max(this.line - 3, 0);
        let end = Math.min(this.line + 2, lines.length);
        let maxWidth = String(end).length;
        return lines.slice(start, end).map((line, index) => {
          let number = start + 1 + index;
          let gutter = " " + (" " + number).slice(-maxWidth) + " | ";
          if (number === this.line) {
            if (line.length > 160) {
              let padding = 20;
              let subLineStart = Math.max(0, this.column - padding);
              let subLineEnd = Math.max(
                this.column + padding,
                this.endColumn + padding
              );
              let subLine = line.slice(subLineStart, subLineEnd);
              let spacing2 = aside(gutter.replace(/\d/g, " ")) + line.slice(0, Math.min(this.column - 1, padding - 1)).replace(/[^\t]/g, " ");
              return mark(">") + aside(gutter) + highlight(subLine) + "\n " + spacing2 + mark("^");
            }
            let spacing = aside(gutter.replace(/\d/g, " ")) + line.slice(0, this.column - 1).replace(/[^\t]/g, " ");
            return mark(">") + aside(gutter) + highlight(line) + "\n " + spacing + mark("^");
          }
          return " " + aside(gutter) + highlight(line);
        }).join("\n");
      }
      toString() {
        let code = this.showSourceCode();
        if (code) {
          code = "\n\n" + code + "\n";
        }
        return this.name + ": " + this.message + code;
      }
    };
    module2.exports = CssSyntaxError2;
    CssSyntaxError2.default = CssSyntaxError2;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/stringifier.js
var require_stringifier = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/stringifier.js"(exports2, module2) {
    "use strict";
    var DEFAULT_RAW = {
      after: "\n",
      beforeClose: "\n",
      beforeComment: "\n",
      beforeDecl: "\n",
      beforeOpen: " ",
      beforeRule: "\n",
      colon: ": ",
      commentLeft: " ",
      commentRight: " ",
      emptyBody: "",
      indent: "    ",
      semicolon: false
    };
    function capitalize(str) {
      return str[0].toUpperCase() + str.slice(1);
    }
    var Stringifier = class {
      constructor(builder) {
        this.builder = builder;
      }
      atrule(node, semicolon) {
        let name = "@" + node.name;
        let params = node.params ? this.rawValue(node, "params") : "";
        if (typeof node.raws.afterName !== "undefined") {
          name += node.raws.afterName;
        } else if (params) {
          name += " ";
        }
        if (node.nodes) {
          this.block(node, name + params);
        } else {
          let end = (node.raws.between || "") + (semicolon ? ";" : "");
          this.builder(name + params + end, node);
        }
      }
      beforeAfter(node, detect) {
        let value;
        if (node.type === "decl") {
          value = this.raw(node, null, "beforeDecl");
        } else if (node.type === "comment") {
          value = this.raw(node, null, "beforeComment");
        } else if (detect === "before") {
          value = this.raw(node, null, "beforeRule");
        } else {
          value = this.raw(node, null, "beforeClose");
        }
        let buf = node.parent;
        let depth = 0;
        while (buf && buf.type !== "root") {
          depth += 1;
          buf = buf.parent;
        }
        if (value.includes("\n")) {
          let indent2 = this.raw(node, null, "indent");
          if (indent2.length) {
            for (let step = 0; step < depth; step++) value += indent2;
          }
        }
        return value;
      }
      block(node, start) {
        let between = this.raw(node, "between", "beforeOpen");
        this.builder(start + between + "{", node, "start");
        let after;
        if (node.nodes && node.nodes.length) {
          this.body(node);
          after = this.raw(node, "after");
        } else {
          after = this.raw(node, "after", "emptyBody");
        }
        if (after) this.builder(after);
        this.builder("}", node, "end");
      }
      body(node) {
        let last = node.nodes.length - 1;
        while (last > 0) {
          if (node.nodes[last].type !== "comment") break;
          last -= 1;
        }
        let semicolon = this.raw(node, "semicolon");
        for (let i = 0; i < node.nodes.length; i++) {
          let child = node.nodes[i];
          let before = this.raw(child, "before");
          if (before) this.builder(before);
          this.stringify(child, last !== i || semicolon);
        }
      }
      comment(node) {
        let left = this.raw(node, "left", "commentLeft");
        let right = this.raw(node, "right", "commentRight");
        this.builder("/*" + left + node.text + right + "*/", node);
      }
      decl(node, semicolon) {
        let between = this.raw(node, "between", "colon");
        let string = node.prop + between + this.rawValue(node, "value");
        if (node.important) {
          string += node.raws.important || " !important";
        }
        if (semicolon) string += ";";
        this.builder(string, node);
      }
      document(node) {
        this.body(node);
      }
      raw(node, own, detect) {
        let value;
        if (!detect) detect = own;
        if (own) {
          value = node.raws[own];
          if (typeof value !== "undefined") return value;
        }
        let parent = node.parent;
        if (detect === "before") {
          if (!parent || parent.type === "root" && parent.first === node) {
            return "";
          }
          if (parent && parent.type === "document") {
            return "";
          }
        }
        if (!parent) return DEFAULT_RAW[detect];
        let root2 = node.root();
        if (!root2.rawCache) root2.rawCache = {};
        if (typeof root2.rawCache[detect] !== "undefined") {
          return root2.rawCache[detect];
        }
        if (detect === "before" || detect === "after") {
          return this.beforeAfter(node, detect);
        } else {
          let method = "raw" + capitalize(detect);
          if (this[method]) {
            value = this[method](root2, node);
          } else {
            root2.walk((i) => {
              value = i.raws[own];
              if (typeof value !== "undefined") return false;
            });
          }
        }
        if (typeof value === "undefined") value = DEFAULT_RAW[detect];
        root2.rawCache[detect] = value;
        return value;
      }
      rawBeforeClose(root2) {
        let value;
        root2.walk((i) => {
          if (i.nodes && i.nodes.length > 0) {
            if (typeof i.raws.after !== "undefined") {
              value = i.raws.after;
              if (value.includes("\n")) {
                value = value.replace(/[^\n]+$/, "");
              }
              return false;
            }
          }
        });
        if (value) value = value.replace(/\S/g, "");
        return value;
      }
      rawBeforeComment(root2, node) {
        let value;
        root2.walkComments((i) => {
          if (typeof i.raws.before !== "undefined") {
            value = i.raws.before;
            if (value.includes("\n")) {
              value = value.replace(/[^\n]+$/, "");
            }
            return false;
          }
        });
        if (typeof value === "undefined") {
          value = this.raw(node, null, "beforeDecl");
        } else if (value) {
          value = value.replace(/\S/g, "");
        }
        return value;
      }
      rawBeforeDecl(root2, node) {
        let value;
        root2.walkDecls((i) => {
          if (typeof i.raws.before !== "undefined") {
            value = i.raws.before;
            if (value.includes("\n")) {
              value = value.replace(/[^\n]+$/, "");
            }
            return false;
          }
        });
        if (typeof value === "undefined") {
          value = this.raw(node, null, "beforeRule");
        } else if (value) {
          value = value.replace(/\S/g, "");
        }
        return value;
      }
      rawBeforeOpen(root2) {
        let value;
        root2.walk((i) => {
          if (i.type !== "decl") {
            value = i.raws.between;
            if (typeof value !== "undefined") return false;
          }
        });
        return value;
      }
      rawBeforeRule(root2) {
        let value;
        root2.walk((i) => {
          if (i.nodes && (i.parent !== root2 || root2.first !== i)) {
            if (typeof i.raws.before !== "undefined") {
              value = i.raws.before;
              if (value.includes("\n")) {
                value = value.replace(/[^\n]+$/, "");
              }
              return false;
            }
          }
        });
        if (value) value = value.replace(/\S/g, "");
        return value;
      }
      rawColon(root2) {
        let value;
        root2.walkDecls((i) => {
          if (typeof i.raws.between !== "undefined") {
            value = i.raws.between.replace(/[^\s:]/g, "");
            return false;
          }
        });
        return value;
      }
      rawEmptyBody(root2) {
        let value;
        root2.walk((i) => {
          if (i.nodes && i.nodes.length === 0) {
            value = i.raws.after;
            if (typeof value !== "undefined") return false;
          }
        });
        return value;
      }
      rawIndent(root2) {
        if (root2.raws.indent) return root2.raws.indent;
        let value;
        root2.walk((i) => {
          let p = i.parent;
          if (p && p !== root2 && p.parent && p.parent === root2) {
            if (typeof i.raws.before !== "undefined") {
              let parts = i.raws.before.split("\n");
              value = parts[parts.length - 1];
              value = value.replace(/\S/g, "");
              return false;
            }
          }
        });
        return value;
      }
      rawSemicolon(root2) {
        let value;
        root2.walk((i) => {
          if (i.nodes && i.nodes.length && i.last.type === "decl") {
            value = i.raws.semicolon;
            if (typeof value !== "undefined") return false;
          }
        });
        return value;
      }
      rawValue(node, prop) {
        let value = node[prop];
        let raw = node.raws[prop];
        if (raw && raw.value === value) {
          return raw.raw;
        }
        return value;
      }
      root(node) {
        this.body(node);
        if (node.raws.after) this.builder(node.raws.after);
      }
      rule(node) {
        this.block(node, this.rawValue(node, "selector"));
        if (node.raws.ownSemicolon) {
          this.builder(node.raws.ownSemicolon, node, "end");
        }
      }
      stringify(node, semicolon) {
        if (!this[node.type]) {
          throw new Error(
            "Unknown AST node type " + node.type + ". Maybe you need to change PostCSS stringifier."
          );
        }
        this[node.type](node, semicolon);
      }
    };
    module2.exports = Stringifier;
    Stringifier.default = Stringifier;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/stringify.js
var require_stringify = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/stringify.js"(exports2, module2) {
    "use strict";
    var Stringifier = require_stringifier();
    function stringify2(node, builder) {
      let str = new Stringifier(builder);
      str.stringify(node);
    }
    module2.exports = stringify2;
    stringify2.default = stringify2;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/symbols.js
var require_symbols = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/symbols.js"(exports2, module2) {
    "use strict";
    module2.exports.isClean = Symbol("isClean");
    module2.exports.my = Symbol("my");
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/node.js
var require_node = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/node.js"(exports2, module2) {
    "use strict";
    var CssSyntaxError2 = require_css_syntax_error();
    var Stringifier = require_stringifier();
    var stringify2 = require_stringify();
    var { isClean, my } = require_symbols();
    function cloneNode(obj, parent) {
      let cloned = new obj.constructor();
      for (let i in obj) {
        if (!Object.prototype.hasOwnProperty.call(obj, i)) {
          continue;
        }
        if (i === "proxyCache") continue;
        let value = obj[i];
        let type = typeof value;
        if (i === "parent" && type === "object") {
          if (parent) cloned[i] = parent;
        } else if (i === "source") {
          cloned[i] = value;
        } else if (Array.isArray(value)) {
          cloned[i] = value.map((j) => cloneNode(j, cloned));
        } else {
          if (type === "object" && value !== null) value = cloneNode(value);
          cloned[i] = value;
        }
      }
      return cloned;
    }
    function sourceOffset(inputCSS, position) {
      if (position && typeof position.offset !== "undefined") {
        return position.offset;
      }
      let column = 1;
      let line = 1;
      let offset = 0;
      for (let i = 0; i < inputCSS.length; i++) {
        if (line === position.line && column === position.column) {
          offset = i;
          break;
        }
        if (inputCSS[i] === "\n") {
          column = 1;
          line += 1;
        } else {
          column += 1;
        }
      }
      return offset;
    }
    var Node2 = class {
      get proxyOf() {
        return this;
      }
      constructor(defaults = {}) {
        this.raws = {};
        this[isClean] = false;
        this[my] = true;
        for (let name in defaults) {
          if (name === "nodes") {
            this.nodes = [];
            for (let node of defaults[name]) {
              if (typeof node.clone === "function") {
                this.append(node.clone());
              } else {
                this.append(node);
              }
            }
          } else {
            this[name] = defaults[name];
          }
        }
      }
      addToError(error) {
        error.postcssNode = this;
        if (error.stack && this.source && /\n\s{4}at /.test(error.stack)) {
          let s = this.source;
          error.stack = error.stack.replace(
            /\n\s{4}at /,
            `$&${s.input.from}:${s.start.line}:${s.start.column}$&`
          );
        }
        return error;
      }
      after(add) {
        this.parent.insertAfter(this, add);
        return this;
      }
      assign(overrides = {}) {
        for (let name in overrides) {
          this[name] = overrides[name];
        }
        return this;
      }
      before(add) {
        this.parent.insertBefore(this, add);
        return this;
      }
      cleanRaws(keepBetween) {
        delete this.raws.before;
        delete this.raws.after;
        if (!keepBetween) delete this.raws.between;
      }
      clone(overrides = {}) {
        let cloned = cloneNode(this);
        for (let name in overrides) {
          cloned[name] = overrides[name];
        }
        return cloned;
      }
      cloneAfter(overrides = {}) {
        let cloned = this.clone(overrides);
        this.parent.insertAfter(this, cloned);
        return cloned;
      }
      cloneBefore(overrides = {}) {
        let cloned = this.clone(overrides);
        this.parent.insertBefore(this, cloned);
        return cloned;
      }
      error(message, opts = {}) {
        if (this.source) {
          let { end, start } = this.rangeBy(opts);
          return this.source.input.error(
            message,
            { column: start.column, line: start.line },
            { column: end.column, line: end.line },
            opts
          );
        }
        return new CssSyntaxError2(message);
      }
      getProxyProcessor() {
        return {
          get(node, prop) {
            if (prop === "proxyOf") {
              return node;
            } else if (prop === "root") {
              return () => node.root().toProxy();
            } else {
              return node[prop];
            }
          },
          set(node, prop, value) {
            if (node[prop] === value) return true;
            node[prop] = value;
            if (prop === "prop" || prop === "value" || prop === "name" || prop === "params" || prop === "important" || /* c8 ignore next */
            prop === "text") {
              node.markDirty();
            }
            return true;
          }
        };
      }
      /* c8 ignore next 3 */
      markClean() {
        this[isClean] = true;
      }
      markDirty() {
        if (this[isClean]) {
          this[isClean] = false;
          let next = this;
          while (next = next.parent) {
            next[isClean] = false;
          }
        }
      }
      next() {
        if (!this.parent) return void 0;
        let index = this.parent.index(this);
        return this.parent.nodes[index + 1];
      }
      positionBy(opts = {}) {
        let pos = this.source.start;
        if (opts.index) {
          pos = this.positionInside(opts.index);
        } else if (opts.word) {
          let inputString = "document" in this.source.input ? this.source.input.document : this.source.input.css;
          let stringRepresentation = inputString.slice(
            sourceOffset(inputString, this.source.start),
            sourceOffset(inputString, this.source.end)
          );
          let index = stringRepresentation.indexOf(opts.word);
          if (index !== -1) pos = this.positionInside(index);
        }
        return pos;
      }
      positionInside(index) {
        let column = this.source.start.column;
        let line = this.source.start.line;
        let inputString = "document" in this.source.input ? this.source.input.document : this.source.input.css;
        let offset = sourceOffset(inputString, this.source.start);
        let end = offset + index;
        for (let i = offset; i < end; i++) {
          if (inputString[i] === "\n") {
            column = 1;
            line += 1;
          } else {
            column += 1;
          }
        }
        return { column, line, offset: end };
      }
      prev() {
        if (!this.parent) return void 0;
        let index = this.parent.index(this);
        return this.parent.nodes[index - 1];
      }
      rangeBy(opts = {}) {
        let inputString = "document" in this.source.input ? this.source.input.document : this.source.input.css;
        let start = {
          column: this.source.start.column,
          line: this.source.start.line,
          offset: sourceOffset(inputString, this.source.start)
        };
        let end = this.source.end ? {
          column: this.source.end.column + 1,
          line: this.source.end.line,
          offset: typeof this.source.end.offset === "number" ? (
            // `source.end.offset` is exclusive, so we don't need to add 1
            this.source.end.offset
          ) : (
            // Since line/column in this.source.end is inclusive,
            // the `sourceOffset(... , this.source.end)` returns an inclusive offset.
            // So, we add 1 to convert it to exclusive.
            sourceOffset(inputString, this.source.end) + 1
          )
        } : {
          column: start.column + 1,
          line: start.line,
          offset: start.offset + 1
        };
        if (opts.word) {
          let stringRepresentation = inputString.slice(
            sourceOffset(inputString, this.source.start),
            sourceOffset(inputString, this.source.end)
          );
          let index = stringRepresentation.indexOf(opts.word);
          if (index !== -1) {
            start = this.positionInside(index);
            end = this.positionInside(index + opts.word.length);
          }
        } else {
          if (opts.start) {
            start = {
              column: opts.start.column,
              line: opts.start.line,
              offset: sourceOffset(inputString, opts.start)
            };
          } else if (opts.index) {
            start = this.positionInside(opts.index);
          }
          if (opts.end) {
            end = {
              column: opts.end.column,
              line: opts.end.line,
              offset: sourceOffset(inputString, opts.end)
            };
          } else if (typeof opts.endIndex === "number") {
            end = this.positionInside(opts.endIndex);
          } else if (opts.index) {
            end = this.positionInside(opts.index + 1);
          }
        }
        if (end.line < start.line || end.line === start.line && end.column <= start.column) {
          end = {
            column: start.column + 1,
            line: start.line,
            offset: start.offset + 1
          };
        }
        return { end, start };
      }
      raw(prop, defaultType) {
        let str = new Stringifier();
        return str.raw(this, prop, defaultType);
      }
      remove() {
        if (this.parent) {
          this.parent.removeChild(this);
        }
        this.parent = void 0;
        return this;
      }
      replaceWith(...nodes) {
        if (this.parent) {
          let bookmark = this;
          let foundSelf = false;
          for (let node of nodes) {
            if (node === this) {
              foundSelf = true;
            } else if (foundSelf) {
              this.parent.insertAfter(bookmark, node);
              bookmark = node;
            } else {
              this.parent.insertBefore(bookmark, node);
            }
          }
          if (!foundSelf) {
            this.remove();
          }
        }
        return this;
      }
      root() {
        let result = this;
        while (result.parent && result.parent.type !== "document") {
          result = result.parent;
        }
        return result;
      }
      toJSON(_, inputs) {
        let fixed = {};
        let emitInputs = inputs == null;
        inputs = inputs || /* @__PURE__ */ new Map();
        let inputsNextIndex = 0;
        for (let name in this) {
          if (!Object.prototype.hasOwnProperty.call(this, name)) {
            continue;
          }
          if (name === "parent" || name === "proxyCache") continue;
          let value = this[name];
          if (Array.isArray(value)) {
            fixed[name] = value.map((i) => {
              if (typeof i === "object" && i.toJSON) {
                return i.toJSON(null, inputs);
              } else {
                return i;
              }
            });
          } else if (typeof value === "object" && value.toJSON) {
            fixed[name] = value.toJSON(null, inputs);
          } else if (name === "source") {
            if (value == null) continue;
            let inputId = inputs.get(value.input);
            if (inputId == null) {
              inputId = inputsNextIndex;
              inputs.set(value.input, inputsNextIndex);
              inputsNextIndex++;
            }
            fixed[name] = {
              end: value.end,
              inputId,
              start: value.start
            };
          } else {
            fixed[name] = value;
          }
        }
        if (emitInputs) {
          fixed.inputs = [...inputs.keys()].map((input) => input.toJSON());
        }
        return fixed;
      }
      toProxy() {
        if (!this.proxyCache) {
          this.proxyCache = new Proxy(this, this.getProxyProcessor());
        }
        return this.proxyCache;
      }
      toString(stringifier = stringify2) {
        if (stringifier.stringify) stringifier = stringifier.stringify;
        let result = "";
        stringifier(this, (i) => {
          result += i;
        });
        return result;
      }
      warn(result, text, opts = {}) {
        let data = { node: this };
        for (let i in opts) data[i] = opts[i];
        return result.warn(text, data);
      }
    };
    module2.exports = Node2;
    Node2.default = Node2;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/comment.js
var require_comment = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/comment.js"(exports2, module2) {
    "use strict";
    var Node2 = require_node();
    var Comment2 = class extends Node2 {
      constructor(defaults) {
        super(defaults);
        this.type = "comment";
      }
    };
    module2.exports = Comment2;
    Comment2.default = Comment2;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/declaration.js
var require_declaration = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/declaration.js"(exports2, module2) {
    "use strict";
    var Node2 = require_node();
    var Declaration2 = class extends Node2 {
      get variable() {
        return this.prop.startsWith("--") || this.prop[0] === "$";
      }
      constructor(defaults) {
        if (defaults && typeof defaults.value !== "undefined" && typeof defaults.value !== "string") {
          defaults = { ...defaults, value: String(defaults.value) };
        }
        super(defaults);
        this.type = "decl";
      }
    };
    module2.exports = Declaration2;
    Declaration2.default = Declaration2;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/container.js
var require_container = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/container.js"(exports2, module2) {
    "use strict";
    var Comment2 = require_comment();
    var Declaration2 = require_declaration();
    var Node2 = require_node();
    var { isClean, my } = require_symbols();
    var AtRule2;
    var parse2;
    var Root2;
    var Rule2;
    function cleanSource(nodes) {
      return nodes.map((i) => {
        if (i.nodes) i.nodes = cleanSource(i.nodes);
        delete i.source;
        return i;
      });
    }
    function markTreeDirty(node) {
      node[isClean] = false;
      if (node.proxyOf.nodes) {
        for (let i of node.proxyOf.nodes) {
          markTreeDirty(i);
        }
      }
    }
    var Container2 = class _Container extends Node2 {
      get first() {
        if (!this.proxyOf.nodes) return void 0;
        return this.proxyOf.nodes[0];
      }
      get last() {
        if (!this.proxyOf.nodes) return void 0;
        return this.proxyOf.nodes[this.proxyOf.nodes.length - 1];
      }
      append(...children) {
        for (let child of children) {
          let nodes = this.normalize(child, this.last);
          for (let node of nodes) this.proxyOf.nodes.push(node);
        }
        this.markDirty();
        return this;
      }
      cleanRaws(keepBetween) {
        super.cleanRaws(keepBetween);
        if (this.nodes) {
          for (let node of this.nodes) node.cleanRaws(keepBetween);
        }
      }
      each(callback) {
        if (!this.proxyOf.nodes) return void 0;
        let iterator = this.getIterator();
        let index, result;
        while (this.indexes[iterator] < this.proxyOf.nodes.length) {
          index = this.indexes[iterator];
          result = callback(this.proxyOf.nodes[index], index);
          if (result === false) break;
          this.indexes[iterator] += 1;
        }
        delete this.indexes[iterator];
        return result;
      }
      every(condition) {
        return this.nodes.every(condition);
      }
      getIterator() {
        if (!this.lastEach) this.lastEach = 0;
        if (!this.indexes) this.indexes = {};
        this.lastEach += 1;
        let iterator = this.lastEach;
        this.indexes[iterator] = 0;
        return iterator;
      }
      getProxyProcessor() {
        return {
          get(node, prop) {
            if (prop === "proxyOf") {
              return node;
            } else if (!node[prop]) {
              return node[prop];
            } else if (prop === "each" || typeof prop === "string" && prop.startsWith("walk")) {
              return (...args) => {
                return node[prop](
                  ...args.map((i) => {
                    if (typeof i === "function") {
                      return (child, index) => i(child.toProxy(), index);
                    } else {
                      return i;
                    }
                  })
                );
              };
            } else if (prop === "every" || prop === "some") {
              return (cb) => {
                return node[prop](
                  (child, ...other) => cb(child.toProxy(), ...other)
                );
              };
            } else if (prop === "root") {
              return () => node.root().toProxy();
            } else if (prop === "nodes") {
              return node.nodes.map((i) => i.toProxy());
            } else if (prop === "first" || prop === "last") {
              return node[prop].toProxy();
            } else {
              return node[prop];
            }
          },
          set(node, prop, value) {
            if (node[prop] === value) return true;
            node[prop] = value;
            if (prop === "name" || prop === "params" || prop === "selector") {
              node.markDirty();
            }
            return true;
          }
        };
      }
      index(child) {
        if (typeof child === "number") return child;
        if (child.proxyOf) child = child.proxyOf;
        return this.proxyOf.nodes.indexOf(child);
      }
      insertAfter(exist, add) {
        let existIndex = this.index(exist);
        let nodes = this.normalize(add, this.proxyOf.nodes[existIndex]).reverse();
        existIndex = this.index(exist);
        for (let node of nodes) this.proxyOf.nodes.splice(existIndex + 1, 0, node);
        let index;
        for (let id in this.indexes) {
          index = this.indexes[id];
          if (existIndex < index) {
            this.indexes[id] = index + nodes.length;
          }
        }
        this.markDirty();
        return this;
      }
      insertBefore(exist, add) {
        let existIndex = this.index(exist);
        let type = existIndex === 0 ? "prepend" : false;
        let nodes = this.normalize(
          add,
          this.proxyOf.nodes[existIndex],
          type
        ).reverse();
        existIndex = this.index(exist);
        for (let node of nodes) this.proxyOf.nodes.splice(existIndex, 0, node);
        let index;
        for (let id in this.indexes) {
          index = this.indexes[id];
          if (existIndex <= index) {
            this.indexes[id] = index + nodes.length;
          }
        }
        this.markDirty();
        return this;
      }
      normalize(nodes, sample) {
        if (typeof nodes === "string") {
          nodes = cleanSource(parse2(nodes).nodes);
        } else if (typeof nodes === "undefined") {
          nodes = [];
        } else if (Array.isArray(nodes)) {
          nodes = nodes.slice(0);
          for (let i of nodes) {
            if (i.parent) i.parent.removeChild(i, "ignore");
          }
        } else if (nodes.type === "root" && this.type !== "document") {
          nodes = nodes.nodes.slice(0);
          for (let i of nodes) {
            if (i.parent) i.parent.removeChild(i, "ignore");
          }
        } else if (nodes.type) {
          nodes = [nodes];
        } else if (nodes.prop) {
          if (typeof nodes.value === "undefined") {
            throw new Error("Value field is missed in node creation");
          } else if (typeof nodes.value !== "string") {
            nodes.value = String(nodes.value);
          }
          nodes = [new Declaration2(nodes)];
        } else if (nodes.selector || nodes.selectors) {
          nodes = [new Rule2(nodes)];
        } else if (nodes.name) {
          nodes = [new AtRule2(nodes)];
        } else if (nodes.text) {
          nodes = [new Comment2(nodes)];
        } else {
          throw new Error("Unknown node type in node creation");
        }
        let processed = nodes.map((i) => {
          if (!i[my]) _Container.rebuild(i);
          i = i.proxyOf;
          if (i.parent) i.parent.removeChild(i);
          if (i[isClean]) markTreeDirty(i);
          if (!i.raws) i.raws = {};
          if (typeof i.raws.before === "undefined") {
            if (sample && typeof sample.raws.before !== "undefined") {
              i.raws.before = sample.raws.before.replace(/\S/g, "");
            }
          }
          i.parent = this.proxyOf;
          return i;
        });
        return processed;
      }
      prepend(...children) {
        children = children.reverse();
        for (let child of children) {
          let nodes = this.normalize(child, this.first, "prepend").reverse();
          for (let node of nodes) this.proxyOf.nodes.unshift(node);
          for (let id in this.indexes) {
            this.indexes[id] = this.indexes[id] + nodes.length;
          }
        }
        this.markDirty();
        return this;
      }
      push(child) {
        child.parent = this;
        this.proxyOf.nodes.push(child);
        return this;
      }
      removeAll() {
        for (let node of this.proxyOf.nodes) node.parent = void 0;
        this.proxyOf.nodes = [];
        this.markDirty();
        return this;
      }
      removeChild(child) {
        child = this.index(child);
        this.proxyOf.nodes[child].parent = void 0;
        this.proxyOf.nodes.splice(child, 1);
        let index;
        for (let id in this.indexes) {
          index = this.indexes[id];
          if (index >= child) {
            this.indexes[id] = index - 1;
          }
        }
        this.markDirty();
        return this;
      }
      replaceValues(pattern, opts, callback) {
        if (!callback) {
          callback = opts;
          opts = {};
        }
        this.walkDecls((decl2) => {
          if (opts.props && !opts.props.includes(decl2.prop)) return;
          if (opts.fast && !decl2.value.includes(opts.fast)) return;
          decl2.value = decl2.value.replace(pattern, callback);
        });
        this.markDirty();
        return this;
      }
      some(condition) {
        return this.nodes.some(condition);
      }
      walk(callback) {
        return this.each((child, i) => {
          let result;
          try {
            result = callback(child, i);
          } catch (e) {
            throw child.addToError(e);
          }
          if (result !== false && child.walk) {
            result = child.walk(callback);
          }
          return result;
        });
      }
      walkAtRules(name, callback) {
        if (!callback) {
          callback = name;
          return this.walk((child, i) => {
            if (child.type === "atrule") {
              return callback(child, i);
            }
          });
        }
        if (name instanceof RegExp) {
          return this.walk((child, i) => {
            if (child.type === "atrule" && name.test(child.name)) {
              return callback(child, i);
            }
          });
        }
        return this.walk((child, i) => {
          if (child.type === "atrule" && child.name === name) {
            return callback(child, i);
          }
        });
      }
      walkComments(callback) {
        return this.walk((child, i) => {
          if (child.type === "comment") {
            return callback(child, i);
          }
        });
      }
      walkDecls(prop, callback) {
        if (!callback) {
          callback = prop;
          return this.walk((child, i) => {
            if (child.type === "decl") {
              return callback(child, i);
            }
          });
        }
        if (prop instanceof RegExp) {
          return this.walk((child, i) => {
            if (child.type === "decl" && prop.test(child.prop)) {
              return callback(child, i);
            }
          });
        }
        return this.walk((child, i) => {
          if (child.type === "decl" && child.prop === prop) {
            return callback(child, i);
          }
        });
      }
      walkRules(selector, callback) {
        if (!callback) {
          callback = selector;
          return this.walk((child, i) => {
            if (child.type === "rule") {
              return callback(child, i);
            }
          });
        }
        if (selector instanceof RegExp) {
          return this.walk((child, i) => {
            if (child.type === "rule" && selector.test(child.selector)) {
              return callback(child, i);
            }
          });
        }
        return this.walk((child, i) => {
          if (child.type === "rule" && child.selector === selector) {
            return callback(child, i);
          }
        });
      }
    };
    Container2.registerParse = (dependant) => {
      parse2 = dependant;
    };
    Container2.registerRule = (dependant) => {
      Rule2 = dependant;
    };
    Container2.registerAtRule = (dependant) => {
      AtRule2 = dependant;
    };
    Container2.registerRoot = (dependant) => {
      Root2 = dependant;
    };
    module2.exports = Container2;
    Container2.default = Container2;
    Container2.rebuild = (node) => {
      if (node.type === "atrule") {
        Object.setPrototypeOf(node, AtRule2.prototype);
      } else if (node.type === "rule") {
        Object.setPrototypeOf(node, Rule2.prototype);
      } else if (node.type === "decl") {
        Object.setPrototypeOf(node, Declaration2.prototype);
      } else if (node.type === "comment") {
        Object.setPrototypeOf(node, Comment2.prototype);
      } else if (node.type === "root") {
        Object.setPrototypeOf(node, Root2.prototype);
      }
      node[my] = true;
      if (node.nodes) {
        node.nodes.forEach((child) => {
          Container2.rebuild(child);
        });
      }
    };
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/at-rule.js
var require_at_rule = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/at-rule.js"(exports2, module2) {
    "use strict";
    var Container2 = require_container();
    var AtRule2 = class extends Container2 {
      constructor(defaults) {
        super(defaults);
        this.type = "atrule";
      }
      append(...children) {
        if (!this.proxyOf.nodes) this.nodes = [];
        return super.append(...children);
      }
      prepend(...children) {
        if (!this.proxyOf.nodes) this.nodes = [];
        return super.prepend(...children);
      }
    };
    module2.exports = AtRule2;
    AtRule2.default = AtRule2;
    Container2.registerAtRule(AtRule2);
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/document.js
var require_document = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/document.js"(exports2, module2) {
    "use strict";
    var Container2 = require_container();
    var LazyResult;
    var Processor2;
    var Document2 = class extends Container2 {
      constructor(defaults) {
        super({ type: "document", ...defaults });
        if (!this.nodes) {
          this.nodes = [];
        }
      }
      toResult(opts = {}) {
        let lazy = new LazyResult(new Processor2(), this, opts);
        return lazy.stringify();
      }
    };
    Document2.registerLazyResult = (dependant) => {
      LazyResult = dependant;
    };
    Document2.registerProcessor = (dependant) => {
      Processor2 = dependant;
    };
    module2.exports = Document2;
    Document2.default = Document2;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/nanoid@3.3.20/node_modules/nanoid/non-secure/index.cjs
var require_non_secure = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/nanoid@3.3.20/node_modules/nanoid/non-secure/index.cjs"(exports2, module2) {
    var urlAlphabet = "useandom-26T198340PX75pxJACKVERYMINDBUSHWOLF_GQZbfghjklqvwyzrict";
    var customAlphabet = (alphabet, defaultSize = 21) => {
      return (size = defaultSize) => {
        let id = "";
        let i = size | 0;
        while (i-- > 0) {
          id += alphabet[Math.random() * alphabet.length | 0];
        }
        return id;
      };
    };
    var nanoid = (size = 21) => {
      let id = "";
      let i = size | 0;
      while (i-- > 0) {
        id += urlAlphabet[Math.random() * 64 | 0];
      }
      return id;
    };
    module2.exports = { nanoid, customAlphabet };
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/base64.js
var require_base64 = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/base64.js"(exports2) {
    var intToCharMap = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/".split("");
    exports2.encode = function(number) {
      if (0 <= number && number < intToCharMap.length) {
        return intToCharMap[number];
      }
      throw new TypeError("Must be between 0 and 63: " + number);
    };
    exports2.decode = function(charCode) {
      var bigA = 65;
      var bigZ = 90;
      var littleA = 97;
      var littleZ = 122;
      var zero = 48;
      var nine = 57;
      var plus = 43;
      var slash = 47;
      var littleOffset = 26;
      var numberOffset = 52;
      if (bigA <= charCode && charCode <= bigZ) {
        return charCode - bigA;
      }
      if (littleA <= charCode && charCode <= littleZ) {
        return charCode - littleA + littleOffset;
      }
      if (zero <= charCode && charCode <= nine) {
        return charCode - zero + numberOffset;
      }
      if (charCode == plus) {
        return 62;
      }
      if (charCode == slash) {
        return 63;
      }
      return -1;
    };
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/base64-vlq.js
var require_base64_vlq = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/base64-vlq.js"(exports2) {
    var base64 = require_base64();
    var VLQ_BASE_SHIFT = 5;
    var VLQ_BASE = 1 << VLQ_BASE_SHIFT;
    var VLQ_BASE_MASK = VLQ_BASE - 1;
    var VLQ_CONTINUATION_BIT = VLQ_BASE;
    function toVLQSigned(aValue) {
      return aValue < 0 ? (-aValue << 1) + 1 : (aValue << 1) + 0;
    }
    function fromVLQSigned(aValue) {
      var isNegative = (aValue & 1) === 1;
      var shifted = aValue >> 1;
      return isNegative ? -shifted : shifted;
    }
    exports2.encode = function base64VLQ_encode(aValue) {
      var encoded = "";
      var digit;
      var vlq = toVLQSigned(aValue);
      do {
        digit = vlq & VLQ_BASE_MASK;
        vlq >>>= VLQ_BASE_SHIFT;
        if (vlq > 0) {
          digit |= VLQ_CONTINUATION_BIT;
        }
        encoded += base64.encode(digit);
      } while (vlq > 0);
      return encoded;
    };
    exports2.decode = function base64VLQ_decode(aStr, aIndex, aOutParam) {
      var strLen = aStr.length;
      var result = 0;
      var shift = 0;
      var continuation, digit;
      do {
        if (aIndex >= strLen) {
          throw new Error("Expected more digits in base 64 VLQ value.");
        }
        digit = base64.decode(aStr.charCodeAt(aIndex++));
        if (digit === -1) {
          throw new Error("Invalid base64 digit: " + aStr.charAt(aIndex - 1));
        }
        continuation = !!(digit & VLQ_CONTINUATION_BIT);
        digit &= VLQ_BASE_MASK;
        result = result + (digit << shift);
        shift += VLQ_BASE_SHIFT;
      } while (continuation);
      aOutParam.value = fromVLQSigned(result);
      aOutParam.rest = aIndex;
    };
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/util.js
var require_util = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/util.js"(exports2) {
    function getArg(aArgs, aName, aDefaultValue) {
      if (aName in aArgs) {
        return aArgs[aName];
      } else if (arguments.length === 3) {
        return aDefaultValue;
      } else {
        throw new Error('"' + aName + '" is a required argument.');
      }
    }
    exports2.getArg = getArg;
    var urlRegexp = /^(?:([\w+\-.]+):)?\/\/(?:(\w+:\w+)@)?([\w.-]*)(?::(\d+))?(.*)$/;
    var dataUrlRegexp = /^data:.+\,.+$/;
    function urlParse(aUrl) {
      var match = aUrl.match(urlRegexp);
      if (!match) {
        return null;
      }
      return {
        scheme: match[1],
        auth: match[2],
        host: match[3],
        port: match[4],
        path: match[5]
      };
    }
    exports2.urlParse = urlParse;
    function urlGenerate(aParsedUrl) {
      var url = "";
      if (aParsedUrl.scheme) {
        url += aParsedUrl.scheme + ":";
      }
      url += "//";
      if (aParsedUrl.auth) {
        url += aParsedUrl.auth + "@";
      }
      if (aParsedUrl.host) {
        url += aParsedUrl.host;
      }
      if (aParsedUrl.port) {
        url += ":" + aParsedUrl.port;
      }
      if (aParsedUrl.path) {
        url += aParsedUrl.path;
      }
      return url;
    }
    exports2.urlGenerate = urlGenerate;
    var MAX_CACHED_INPUTS = 32;
    function lruMemoize(f) {
      var cache = [];
      return function(input) {
        for (var i = 0; i < cache.length; i++) {
          if (cache[i].input === input) {
            var temp = cache[0];
            cache[0] = cache[i];
            cache[i] = temp;
            return cache[0].result;
          }
        }
        var result = f(input);
        cache.unshift({
          input,
          result
        });
        if (cache.length > MAX_CACHED_INPUTS) {
          cache.pop();
        }
        return result;
      };
    }
    var normalize = lruMemoize(function normalize2(aPath) {
      var path5 = aPath;
      var url = urlParse(aPath);
      if (url) {
        if (!url.path) {
          return aPath;
        }
        path5 = url.path;
      }
      var isAbsolute = exports2.isAbsolute(path5);
      var parts = [];
      var start = 0;
      var i = 0;
      while (true) {
        start = i;
        i = path5.indexOf("/", start);
        if (i === -1) {
          parts.push(path5.slice(start));
          break;
        } else {
          parts.push(path5.slice(start, i));
          while (i < path5.length && path5[i] === "/") {
            i++;
          }
        }
      }
      for (var part, up = 0, i = parts.length - 1; i >= 0; i--) {
        part = parts[i];
        if (part === ".") {
          parts.splice(i, 1);
        } else if (part === "..") {
          up++;
        } else if (up > 0) {
          if (part === "") {
            parts.splice(i + 1, up);
            up = 0;
          } else {
            parts.splice(i, 2);
            up--;
          }
        }
      }
      path5 = parts.join("/");
      if (path5 === "") {
        path5 = isAbsolute ? "/" : ".";
      }
      if (url) {
        url.path = path5;
        return urlGenerate(url);
      }
      return path5;
    });
    exports2.normalize = normalize;
    function join(aRoot, aPath) {
      if (aRoot === "") {
        aRoot = ".";
      }
      if (aPath === "") {
        aPath = ".";
      }
      var aPathUrl = urlParse(aPath);
      var aRootUrl = urlParse(aRoot);
      if (aRootUrl) {
        aRoot = aRootUrl.path || "/";
      }
      if (aPathUrl && !aPathUrl.scheme) {
        if (aRootUrl) {
          aPathUrl.scheme = aRootUrl.scheme;
        }
        return urlGenerate(aPathUrl);
      }
      if (aPathUrl || aPath.match(dataUrlRegexp)) {
        return aPath;
      }
      if (aRootUrl && !aRootUrl.host && !aRootUrl.path) {
        aRootUrl.host = aPath;
        return urlGenerate(aRootUrl);
      }
      var joined = aPath.charAt(0) === "/" ? aPath : normalize(aRoot.replace(/\/+$/, "") + "/" + aPath);
      if (aRootUrl) {
        aRootUrl.path = joined;
        return urlGenerate(aRootUrl);
      }
      return joined;
    }
    exports2.join = join;
    exports2.isAbsolute = function(aPath) {
      return aPath.charAt(0) === "/" || urlRegexp.test(aPath);
    };
    function relative(aRoot, aPath) {
      if (aRoot === "") {
        aRoot = ".";
      }
      aRoot = aRoot.replace(/\/$/, "");
      var level = 0;
      while (aPath.indexOf(aRoot + "/") !== 0) {
        var index = aRoot.lastIndexOf("/");
        if (index < 0) {
          return aPath;
        }
        aRoot = aRoot.slice(0, index);
        if (aRoot.match(/^([^\/]+:\/)?\/*$/)) {
          return aPath;
        }
        ++level;
      }
      return Array(level + 1).join("../") + aPath.substr(aRoot.length + 1);
    }
    exports2.relative = relative;
    var supportsNullProto = (function() {
      var obj = /* @__PURE__ */ Object.create(null);
      return !("__proto__" in obj);
    })();
    function identity(s) {
      return s;
    }
    function toSetString(aStr) {
      if (isProtoString(aStr)) {
        return "$" + aStr;
      }
      return aStr;
    }
    exports2.toSetString = supportsNullProto ? identity : toSetString;
    function fromSetString(aStr) {
      if (isProtoString(aStr)) {
        return aStr.slice(1);
      }
      return aStr;
    }
    exports2.fromSetString = supportsNullProto ? identity : fromSetString;
    function isProtoString(s) {
      if (!s) {
        return false;
      }
      var length = s.length;
      if (length < 9) {
        return false;
      }
      if (s.charCodeAt(length - 1) !== 95 || s.charCodeAt(length - 2) !== 95 || s.charCodeAt(length - 3) !== 111 || s.charCodeAt(length - 4) !== 116 || s.charCodeAt(length - 5) !== 111 || s.charCodeAt(length - 6) !== 114 || s.charCodeAt(length - 7) !== 112 || s.charCodeAt(length - 8) !== 95 || s.charCodeAt(length - 9) !== 95) {
        return false;
      }
      for (var i = length - 10; i >= 0; i--) {
        if (s.charCodeAt(i) !== 36) {
          return false;
        }
      }
      return true;
    }
    function compareByOriginalPositions(mappingA, mappingB, onlyCompareOriginal) {
      var cmp = strcmp(mappingA.source, mappingB.source);
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.originalLine - mappingB.originalLine;
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.originalColumn - mappingB.originalColumn;
      if (cmp !== 0 || onlyCompareOriginal) {
        return cmp;
      }
      cmp = mappingA.generatedColumn - mappingB.generatedColumn;
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.generatedLine - mappingB.generatedLine;
      if (cmp !== 0) {
        return cmp;
      }
      return strcmp(mappingA.name, mappingB.name);
    }
    exports2.compareByOriginalPositions = compareByOriginalPositions;
    function compareByOriginalPositionsNoSource(mappingA, mappingB, onlyCompareOriginal) {
      var cmp;
      cmp = mappingA.originalLine - mappingB.originalLine;
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.originalColumn - mappingB.originalColumn;
      if (cmp !== 0 || onlyCompareOriginal) {
        return cmp;
      }
      cmp = mappingA.generatedColumn - mappingB.generatedColumn;
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.generatedLine - mappingB.generatedLine;
      if (cmp !== 0) {
        return cmp;
      }
      return strcmp(mappingA.name, mappingB.name);
    }
    exports2.compareByOriginalPositionsNoSource = compareByOriginalPositionsNoSource;
    function compareByGeneratedPositionsDeflated(mappingA, mappingB, onlyCompareGenerated) {
      var cmp = mappingA.generatedLine - mappingB.generatedLine;
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.generatedColumn - mappingB.generatedColumn;
      if (cmp !== 0 || onlyCompareGenerated) {
        return cmp;
      }
      cmp = strcmp(mappingA.source, mappingB.source);
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.originalLine - mappingB.originalLine;
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.originalColumn - mappingB.originalColumn;
      if (cmp !== 0) {
        return cmp;
      }
      return strcmp(mappingA.name, mappingB.name);
    }
    exports2.compareByGeneratedPositionsDeflated = compareByGeneratedPositionsDeflated;
    function compareByGeneratedPositionsDeflatedNoLine(mappingA, mappingB, onlyCompareGenerated) {
      var cmp = mappingA.generatedColumn - mappingB.generatedColumn;
      if (cmp !== 0 || onlyCompareGenerated) {
        return cmp;
      }
      cmp = strcmp(mappingA.source, mappingB.source);
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.originalLine - mappingB.originalLine;
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.originalColumn - mappingB.originalColumn;
      if (cmp !== 0) {
        return cmp;
      }
      return strcmp(mappingA.name, mappingB.name);
    }
    exports2.compareByGeneratedPositionsDeflatedNoLine = compareByGeneratedPositionsDeflatedNoLine;
    function strcmp(aStr1, aStr2) {
      if (aStr1 === aStr2) {
        return 0;
      }
      if (aStr1 === null) {
        return 1;
      }
      if (aStr2 === null) {
        return -1;
      }
      if (aStr1 > aStr2) {
        return 1;
      }
      return -1;
    }
    function compareByGeneratedPositionsInflated(mappingA, mappingB) {
      var cmp = mappingA.generatedLine - mappingB.generatedLine;
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.generatedColumn - mappingB.generatedColumn;
      if (cmp !== 0) {
        return cmp;
      }
      cmp = strcmp(mappingA.source, mappingB.source);
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.originalLine - mappingB.originalLine;
      if (cmp !== 0) {
        return cmp;
      }
      cmp = mappingA.originalColumn - mappingB.originalColumn;
      if (cmp !== 0) {
        return cmp;
      }
      return strcmp(mappingA.name, mappingB.name);
    }
    exports2.compareByGeneratedPositionsInflated = compareByGeneratedPositionsInflated;
    function parseSourceMapInput(str) {
      return JSON.parse(str.replace(/^\)]}'[^\n]*\n/, ""));
    }
    exports2.parseSourceMapInput = parseSourceMapInput;
    function computeSourceURL(sourceRoot, sourceURL, sourceMapURL) {
      sourceURL = sourceURL || "";
      if (sourceRoot) {
        if (sourceRoot[sourceRoot.length - 1] !== "/" && sourceURL[0] !== "/") {
          sourceRoot += "/";
        }
        sourceURL = sourceRoot + sourceURL;
      }
      if (sourceMapURL) {
        var parsed = urlParse(sourceMapURL);
        if (!parsed) {
          throw new Error("sourceMapURL could not be parsed");
        }
        if (parsed.path) {
          var index = parsed.path.lastIndexOf("/");
          if (index >= 0) {
            parsed.path = parsed.path.substring(0, index + 1);
          }
        }
        sourceURL = join(urlGenerate(parsed), sourceURL);
      }
      return normalize(sourceURL);
    }
    exports2.computeSourceURL = computeSourceURL;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/array-set.js
var require_array_set = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/array-set.js"(exports2) {
    var util = require_util();
    var has = Object.prototype.hasOwnProperty;
    var hasNativeMap = typeof Map !== "undefined";
    function ArraySet() {
      this._array = [];
      this._set = hasNativeMap ? /* @__PURE__ */ new Map() : /* @__PURE__ */ Object.create(null);
    }
    ArraySet.fromArray = function ArraySet_fromArray(aArray, aAllowDuplicates) {
      var set = new ArraySet();
      for (var i = 0, len = aArray.length; i < len; i++) {
        set.add(aArray[i], aAllowDuplicates);
      }
      return set;
    };
    ArraySet.prototype.size = function ArraySet_size() {
      return hasNativeMap ? this._set.size : Object.getOwnPropertyNames(this._set).length;
    };
    ArraySet.prototype.add = function ArraySet_add(aStr, aAllowDuplicates) {
      var sStr = hasNativeMap ? aStr : util.toSetString(aStr);
      var isDuplicate = hasNativeMap ? this.has(aStr) : has.call(this._set, sStr);
      var idx = this._array.length;
      if (!isDuplicate || aAllowDuplicates) {
        this._array.push(aStr);
      }
      if (!isDuplicate) {
        if (hasNativeMap) {
          this._set.set(aStr, idx);
        } else {
          this._set[sStr] = idx;
        }
      }
    };
    ArraySet.prototype.has = function ArraySet_has(aStr) {
      if (hasNativeMap) {
        return this._set.has(aStr);
      } else {
        var sStr = util.toSetString(aStr);
        return has.call(this._set, sStr);
      }
    };
    ArraySet.prototype.indexOf = function ArraySet_indexOf(aStr) {
      if (hasNativeMap) {
        var idx = this._set.get(aStr);
        if (idx >= 0) {
          return idx;
        }
      } else {
        var sStr = util.toSetString(aStr);
        if (has.call(this._set, sStr)) {
          return this._set[sStr];
        }
      }
      throw new Error('"' + aStr + '" is not in the set.');
    };
    ArraySet.prototype.at = function ArraySet_at(aIdx) {
      if (aIdx >= 0 && aIdx < this._array.length) {
        return this._array[aIdx];
      }
      throw new Error("No element indexed by " + aIdx);
    };
    ArraySet.prototype.toArray = function ArraySet_toArray() {
      return this._array.slice();
    };
    exports2.ArraySet = ArraySet;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/mapping-list.js
var require_mapping_list = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/mapping-list.js"(exports2) {
    var util = require_util();
    function generatedPositionAfter(mappingA, mappingB) {
      var lineA = mappingA.generatedLine;
      var lineB = mappingB.generatedLine;
      var columnA = mappingA.generatedColumn;
      var columnB = mappingB.generatedColumn;
      return lineB > lineA || lineB == lineA && columnB >= columnA || util.compareByGeneratedPositionsInflated(mappingA, mappingB) <= 0;
    }
    function MappingList() {
      this._array = [];
      this._sorted = true;
      this._last = { generatedLine: -1, generatedColumn: 0 };
    }
    MappingList.prototype.unsortedForEach = function MappingList_forEach(aCallback, aThisArg) {
      this._array.forEach(aCallback, aThisArg);
    };
    MappingList.prototype.add = function MappingList_add(aMapping) {
      if (generatedPositionAfter(this._last, aMapping)) {
        this._last = aMapping;
        this._array.push(aMapping);
      } else {
        this._sorted = false;
        this._array.push(aMapping);
      }
    };
    MappingList.prototype.toArray = function MappingList_toArray() {
      if (!this._sorted) {
        this._array.sort(util.compareByGeneratedPositionsInflated);
        this._sorted = true;
      }
      return this._array;
    };
    exports2.MappingList = MappingList;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/source-map-generator.js
var require_source_map_generator = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/source-map-generator.js"(exports2) {
    var base64VLQ = require_base64_vlq();
    var util = require_util();
    var ArraySet = require_array_set().ArraySet;
    var MappingList = require_mapping_list().MappingList;
    function SourceMapGenerator(aArgs) {
      if (!aArgs) {
        aArgs = {};
      }
      this._file = util.getArg(aArgs, "file", null);
      this._sourceRoot = util.getArg(aArgs, "sourceRoot", null);
      this._skipValidation = util.getArg(aArgs, "skipValidation", false);
      this._ignoreInvalidMapping = util.getArg(
        aArgs,
        "ignoreInvalidMapping",
        false
      );
      this._sources = new ArraySet();
      this._names = new ArraySet();
      this._mappings = new MappingList();
      this._sourcesContents = null;
    }
    SourceMapGenerator.prototype._version = 3;
    SourceMapGenerator.fromSourceMap = function SourceMapGenerator_fromSourceMap(aSourceMapConsumer, generatorOps) {
      var sourceRoot = aSourceMapConsumer.sourceRoot;
      var generator = new SourceMapGenerator(
        Object.assign(generatorOps || {}, {
          file: aSourceMapConsumer.file,
          sourceRoot
        })
      );
      aSourceMapConsumer.eachMapping(function(mapping) {
        var newMapping = {
          generated: {
            line: mapping.generatedLine,
            column: mapping.generatedColumn
          }
        };
        if (mapping.source != null) {
          newMapping.source = mapping.source;
          if (sourceRoot != null) {
            newMapping.source = util.relative(sourceRoot, newMapping.source);
          }
          newMapping.original = {
            line: mapping.originalLine,
            column: mapping.originalColumn
          };
          if (mapping.name != null) {
            newMapping.name = mapping.name;
          }
        }
        generator.addMapping(newMapping);
      });
      aSourceMapConsumer.sources.forEach(function(sourceFile) {
        var sourceRelative = sourceFile;
        if (sourceRoot !== null) {
          sourceRelative = util.relative(sourceRoot, sourceFile);
        }
        if (!generator._sources.has(sourceRelative)) {
          generator._sources.add(sourceRelative);
        }
        var content = aSourceMapConsumer.sourceContentFor(sourceFile);
        if (content != null) {
          generator.setSourceContent(sourceFile, content);
        }
      });
      return generator;
    };
    SourceMapGenerator.prototype.addMapping = function SourceMapGenerator_addMapping(aArgs) {
      var generated = util.getArg(aArgs, "generated");
      var original = util.getArg(aArgs, "original", null);
      var source = util.getArg(aArgs, "source", null);
      var name = util.getArg(aArgs, "name", null);
      if (!this._skipValidation) {
        if (this._validateMapping(generated, original, source, name) === false) {
          return;
        }
      }
      if (source != null) {
        source = String(source);
        if (!this._sources.has(source)) {
          this._sources.add(source);
        }
      }
      if (name != null) {
        name = String(name);
        if (!this._names.has(name)) {
          this._names.add(name);
        }
      }
      this._mappings.add({
        generatedLine: generated.line,
        generatedColumn: generated.column,
        originalLine: original != null && original.line,
        originalColumn: original != null && original.column,
        source,
        name
      });
    };
    SourceMapGenerator.prototype.setSourceContent = function SourceMapGenerator_setSourceContent(aSourceFile, aSourceContent) {
      var source = aSourceFile;
      if (this._sourceRoot != null) {
        source = util.relative(this._sourceRoot, source);
      }
      if (aSourceContent != null) {
        if (!this._sourcesContents) {
          this._sourcesContents = /* @__PURE__ */ Object.create(null);
        }
        this._sourcesContents[util.toSetString(source)] = aSourceContent;
      } else if (this._sourcesContents) {
        delete this._sourcesContents[util.toSetString(source)];
        if (Object.keys(this._sourcesContents).length === 0) {
          this._sourcesContents = null;
        }
      }
    };
    SourceMapGenerator.prototype.applySourceMap = function SourceMapGenerator_applySourceMap(aSourceMapConsumer, aSourceFile, aSourceMapPath) {
      var sourceFile = aSourceFile;
      if (aSourceFile == null) {
        if (aSourceMapConsumer.file == null) {
          throw new Error(
            `SourceMapGenerator.prototype.applySourceMap requires either an explicit source file, or the source map's "file" property. Both were omitted.`
          );
        }
        sourceFile = aSourceMapConsumer.file;
      }
      var sourceRoot = this._sourceRoot;
      if (sourceRoot != null) {
        sourceFile = util.relative(sourceRoot, sourceFile);
      }
      var newSources = new ArraySet();
      var newNames = new ArraySet();
      this._mappings.unsortedForEach(function(mapping) {
        if (mapping.source === sourceFile && mapping.originalLine != null) {
          var original = aSourceMapConsumer.originalPositionFor({
            line: mapping.originalLine,
            column: mapping.originalColumn
          });
          if (original.source != null) {
            mapping.source = original.source;
            if (aSourceMapPath != null) {
              mapping.source = util.join(aSourceMapPath, mapping.source);
            }
            if (sourceRoot != null) {
              mapping.source = util.relative(sourceRoot, mapping.source);
            }
            mapping.originalLine = original.line;
            mapping.originalColumn = original.column;
            if (original.name != null) {
              mapping.name = original.name;
            }
          }
        }
        var source = mapping.source;
        if (source != null && !newSources.has(source)) {
          newSources.add(source);
        }
        var name = mapping.name;
        if (name != null && !newNames.has(name)) {
          newNames.add(name);
        }
      }, this);
      this._sources = newSources;
      this._names = newNames;
      aSourceMapConsumer.sources.forEach(function(sourceFile2) {
        var content = aSourceMapConsumer.sourceContentFor(sourceFile2);
        if (content != null) {
          if (aSourceMapPath != null) {
            sourceFile2 = util.join(aSourceMapPath, sourceFile2);
          }
          if (sourceRoot != null) {
            sourceFile2 = util.relative(sourceRoot, sourceFile2);
          }
          this.setSourceContent(sourceFile2, content);
        }
      }, this);
    };
    SourceMapGenerator.prototype._validateMapping = function SourceMapGenerator_validateMapping(aGenerated, aOriginal, aSource, aName) {
      if (aOriginal && typeof aOriginal.line !== "number" && typeof aOriginal.column !== "number") {
        var message = "original.line and original.column are not numbers -- you probably meant to omit the original mapping entirely and only map the generated position. If so, pass null for the original mapping instead of an object with empty or null values.";
        if (this._ignoreInvalidMapping) {
          if (typeof console !== "undefined" && console.warn) {
            console.warn(message);
          }
          return false;
        } else {
          throw new Error(message);
        }
      }
      if (aGenerated && "line" in aGenerated && "column" in aGenerated && aGenerated.line > 0 && aGenerated.column >= 0 && !aOriginal && !aSource && !aName) {
        return;
      } else if (aGenerated && "line" in aGenerated && "column" in aGenerated && aOriginal && "line" in aOriginal && "column" in aOriginal && aGenerated.line > 0 && aGenerated.column >= 0 && aOriginal.line > 0 && aOriginal.column >= 0 && aSource) {
        return;
      } else {
        var message = "Invalid mapping: " + JSON.stringify({
          generated: aGenerated,
          source: aSource,
          original: aOriginal,
          name: aName
        });
        if (this._ignoreInvalidMapping) {
          if (typeof console !== "undefined" && console.warn) {
            console.warn(message);
          }
          return false;
        } else {
          throw new Error(message);
        }
      }
    };
    SourceMapGenerator.prototype._serializeMappings = function SourceMapGenerator_serializeMappings() {
      var previousGeneratedColumn = 0;
      var previousGeneratedLine = 1;
      var previousOriginalColumn = 0;
      var previousOriginalLine = 0;
      var previousName = 0;
      var previousSource = 0;
      var result = "";
      var next;
      var mapping;
      var nameIdx;
      var sourceIdx;
      var mappings = this._mappings.toArray();
      for (var i = 0, len = mappings.length; i < len; i++) {
        mapping = mappings[i];
        next = "";
        if (mapping.generatedLine !== previousGeneratedLine) {
          previousGeneratedColumn = 0;
          var lineDelta = mapping.generatedLine - previousGeneratedLine;
          next += lineDelta === 1 ? ";" : ";".repeat(lineDelta);
          previousGeneratedLine = mapping.generatedLine;
        } else {
          if (i > 0) {
            if (!util.compareByGeneratedPositionsInflated(mapping, mappings[i - 1])) {
              continue;
            }
            next += ",";
          }
        }
        next += base64VLQ.encode(
          mapping.generatedColumn - previousGeneratedColumn
        );
        previousGeneratedColumn = mapping.generatedColumn;
        if (mapping.source != null) {
          sourceIdx = this._sources.indexOf(mapping.source);
          next += base64VLQ.encode(sourceIdx - previousSource);
          previousSource = sourceIdx;
          next += base64VLQ.encode(
            mapping.originalLine - 1 - previousOriginalLine
          );
          previousOriginalLine = mapping.originalLine - 1;
          next += base64VLQ.encode(
            mapping.originalColumn - previousOriginalColumn
          );
          previousOriginalColumn = mapping.originalColumn;
          if (mapping.name != null) {
            nameIdx = this._names.indexOf(mapping.name);
            next += base64VLQ.encode(nameIdx - previousName);
            previousName = nameIdx;
          }
        }
        result += next;
      }
      return result;
    };
    SourceMapGenerator.prototype._generateSourcesContent = function SourceMapGenerator_generateSourcesContent(aSources, aSourceRoot) {
      return aSources.map(function(source) {
        if (!this._sourcesContents) {
          return null;
        }
        if (aSourceRoot != null) {
          source = util.relative(aSourceRoot, source);
        }
        var key = util.toSetString(source);
        return Object.prototype.hasOwnProperty.call(this._sourcesContents, key) ? this._sourcesContents[key] : null;
      }, this);
    };
    SourceMapGenerator.prototype.toJSON = function SourceMapGenerator_toJSON() {
      var map = {
        version: this._version,
        sources: this._sources.toArray(),
        names: this._names.toArray(),
        mappings: this._serializeMappings()
      };
      if (this._file != null) {
        map.file = this._file;
      }
      if (this._sourceRoot != null) {
        map.sourceRoot = this._sourceRoot;
      }
      if (this._sourcesContents) {
        map.sourcesContent = this._generateSourcesContent(
          map.sources,
          map.sourceRoot
        );
      }
      return map;
    };
    SourceMapGenerator.prototype.toString = function SourceMapGenerator_toString() {
      return JSON.stringify(this.toJSON());
    };
    exports2.SourceMapGenerator = SourceMapGenerator;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/binary-search.js
var require_binary_search = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/binary-search.js"(exports2) {
    exports2.GREATEST_LOWER_BOUND = 1;
    exports2.LEAST_UPPER_BOUND = 2;
    function recursiveSearch(aLow, aHigh, aNeedle, aHaystack, aCompare, aBias) {
      var mid = Math.floor((aHigh - aLow) / 2) + aLow;
      var cmp = aCompare(aNeedle, aHaystack[mid], true);
      if (cmp === 0) {
        return mid;
      } else if (cmp > 0) {
        if (aHigh - mid > 1) {
          return recursiveSearch(mid, aHigh, aNeedle, aHaystack, aCompare, aBias);
        }
        if (aBias == exports2.LEAST_UPPER_BOUND) {
          return aHigh < aHaystack.length ? aHigh : -1;
        } else {
          return mid;
        }
      } else {
        if (mid - aLow > 1) {
          return recursiveSearch(aLow, mid, aNeedle, aHaystack, aCompare, aBias);
        }
        if (aBias == exports2.LEAST_UPPER_BOUND) {
          return mid;
        } else {
          return aLow < 0 ? -1 : aLow;
        }
      }
    }
    exports2.search = function search(aNeedle, aHaystack, aCompare, aBias) {
      if (aHaystack.length === 0) {
        return -1;
      }
      var index = recursiveSearch(
        -1,
        aHaystack.length,
        aNeedle,
        aHaystack,
        aCompare,
        aBias || exports2.GREATEST_LOWER_BOUND
      );
      if (index < 0) {
        return -1;
      }
      while (index - 1 >= 0) {
        if (aCompare(aHaystack[index], aHaystack[index - 1], true) !== 0) {
          break;
        }
        --index;
      }
      return index;
    };
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/quick-sort.js
var require_quick_sort = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/quick-sort.js"(exports2) {
    function swap(ary, x, y) {
      var temp = ary[x];
      ary[x] = ary[y];
      ary[y] = temp;
    }
    function randomIntInRange(low, high) {
      return Math.round(low + Math.random() * (high - low));
    }
    function doQuickSort0(ary, comparator, p, r) {
      if (p < r) {
        var pivotIndex = randomIntInRange(p, r);
        var i = p - 1;
        swap(ary, pivotIndex, r);
        var pivot = ary[r];
        for (var j = p; j < r; j++) {
          if (comparator(ary[j], pivot, false) <= 0) {
            i += 1;
            swap(ary, i, j);
          }
        }
        swap(ary, i + 1, j);
        var q = i + 1;
        doQuickSort0(ary, comparator, p, q - 1);
        doQuickSort0(ary, comparator, q + 1, r);
      }
    }
    function doQuickSort1(ary, comparator, p, r) {
      if (p < r) {
        var pivotIndex = randomIntInRange(p, r);
        var i = p - 1;
        swap(ary, pivotIndex, r);
        var pivot = ary[r];
        for (var j = p; j < r; j++) {
          if (comparator(ary[j], pivot, false) <= 0) {
            i += 1;
            swap(ary, i, j);
          }
        }
        swap(ary, i + 1, j);
        var q = i + 1;
        doQuickSort1(ary, comparator, p, q - 1);
        doQuickSort1(ary, comparator, q + 1, r);
      }
    }
    function doQuickSort2(ary, comparator, p, r) {
      if (p < r) {
        var pivotIndex = randomIntInRange(p, r);
        var i = p - 1;
        swap(ary, pivotIndex, r);
        var pivot = ary[r];
        for (var j = p; j < r; j++) {
          if (comparator(ary[j], pivot, false) <= 0) {
            i += 1;
            swap(ary, i, j);
          }
        }
        swap(ary, i + 1, j);
        var q = i + 1;
        doQuickSort2(ary, comparator, p, q - 1);
        doQuickSort2(ary, comparator, q + 1, r);
      }
    }
    function doQuickSort3(ary, comparator, p, r) {
      if (p < r) {
        var pivotIndex = randomIntInRange(p, r);
        var i = p - 1;
        swap(ary, pivotIndex, r);
        var pivot = ary[r];
        for (var j = p; j < r; j++) {
          if (comparator(ary[j], pivot, false) <= 0) {
            i += 1;
            swap(ary, i, j);
          }
        }
        swap(ary, i + 1, j);
        var q = i + 1;
        doQuickSort3(ary, comparator, p, q - 1);
        doQuickSort3(ary, comparator, q + 1, r);
      }
    }
    var sortCopies = [doQuickSort0, doQuickSort1, doQuickSort2, doQuickSort3];
    var nextSortCopy = 0;
    var sortCache = /* @__PURE__ */ new WeakMap();
    exports2.quickSort = function(ary, comparator, start = 0) {
      var doQuickSort = sortCache.get(comparator);
      if (doQuickSort === void 0) {
        doQuickSort = sortCopies[Math.min(nextSortCopy++, sortCopies.length - 1)];
        sortCache.set(comparator, doQuickSort);
      }
      doQuickSort(ary, comparator, start, ary.length - 1);
    };
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/source-map-consumer.js
var require_source_map_consumer = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/source-map-consumer.js"(exports2) {
    var util = require_util();
    var binarySearch = require_binary_search();
    var ArraySet = require_array_set().ArraySet;
    var base64VLQ = require_base64_vlq();
    var quickSort = require_quick_sort().quickSort;
    var MAX_SECTION_OFFSET_LINE = 1e7;
    function SourceMapConsumer(aSourceMap, aSourceMapURL) {
      var sourceMap = aSourceMap;
      if (typeof aSourceMap === "string") {
        sourceMap = util.parseSourceMapInput(aSourceMap);
      }
      return sourceMap.sections != null ? new IndexedSourceMapConsumer(sourceMap, aSourceMapURL) : new BasicSourceMapConsumer(sourceMap, aSourceMapURL);
    }
    SourceMapConsumer.fromSourceMap = function(aSourceMap, aSourceMapURL) {
      return BasicSourceMapConsumer.fromSourceMap(aSourceMap, aSourceMapURL);
    };
    SourceMapConsumer.prototype._version = 3;
    SourceMapConsumer.prototype.__generatedMappings = null;
    Object.defineProperty(SourceMapConsumer.prototype, "_generatedMappings", {
      configurable: true,
      enumerable: true,
      get: function() {
        if (!this.__generatedMappings) {
          this._parseMappings(this._mappings, this.sourceRoot);
        }
        return this.__generatedMappings;
      }
    });
    SourceMapConsumer.prototype.__originalMappings = null;
    Object.defineProperty(SourceMapConsumer.prototype, "_originalMappings", {
      configurable: true,
      enumerable: true,
      get: function() {
        if (!this.__originalMappings) {
          this._parseMappings(this._mappings, this.sourceRoot);
        }
        return this.__originalMappings;
      }
    });
    SourceMapConsumer.prototype._charIsMappingSeparator = function SourceMapConsumer_charIsMappingSeparator(aStr, index) {
      var c = aStr.charAt(index);
      return c === ";" || c === ",";
    };
    SourceMapConsumer.prototype._parseMappings = function SourceMapConsumer_parseMappings(aStr, aSourceRoot) {
      throw new Error("Subclasses must implement _parseMappings");
    };
    SourceMapConsumer.GENERATED_ORDER = 1;
    SourceMapConsumer.ORIGINAL_ORDER = 2;
    SourceMapConsumer.GREATEST_LOWER_BOUND = 1;
    SourceMapConsumer.LEAST_UPPER_BOUND = 2;
    SourceMapConsumer.prototype.eachMapping = function SourceMapConsumer_eachMapping(aCallback, aContext, aOrder) {
      var context = aContext || null;
      var order = aOrder || SourceMapConsumer.GENERATED_ORDER;
      var mappings;
      switch (order) {
        case SourceMapConsumer.GENERATED_ORDER:
          mappings = this._generatedMappings;
          break;
        case SourceMapConsumer.ORIGINAL_ORDER:
          mappings = this._originalMappings;
          break;
        default:
          throw new Error("Unknown order of iteration.");
      }
      var sourceRoot = this.sourceRoot;
      var boundCallback = aCallback.bind(context);
      var names = this._names;
      var sources = this._sources;
      var sourceMapURL = this._sourceMapURL;
      for (var i = 0, n = mappings.length; i < n; i++) {
        var mapping = mappings[i];
        var source = mapping.source === null ? null : sources.at(mapping.source);
        if (source !== null) {
          source = util.computeSourceURL(sourceRoot, source, sourceMapURL);
        }
        boundCallback({
          source,
          generatedLine: mapping.generatedLine,
          generatedColumn: mapping.generatedColumn,
          originalLine: mapping.originalLine,
          originalColumn: mapping.originalColumn,
          name: mapping.name === null ? null : names.at(mapping.name)
        });
      }
    };
    SourceMapConsumer.prototype.allGeneratedPositionsFor = function SourceMapConsumer_allGeneratedPositionsFor(aArgs) {
      var line = util.getArg(aArgs, "line");
      var needle = {
        source: util.getArg(aArgs, "source"),
        originalLine: line,
        originalColumn: util.getArg(aArgs, "column", 0)
      };
      needle.source = this._findSourceIndex(needle.source);
      if (needle.source < 0) {
        return [];
      }
      var mappings = [];
      var index = this._findMapping(
        needle,
        this._originalMappings,
        "originalLine",
        "originalColumn",
        util.compareByOriginalPositions,
        binarySearch.LEAST_UPPER_BOUND
      );
      if (index >= 0) {
        var mapping = this._originalMappings[index];
        if (aArgs.column === void 0) {
          var originalLine = mapping.originalLine;
          while (mapping && mapping.source === needle.source && mapping.originalLine === originalLine) {
            mappings.push({
              line: util.getArg(mapping, "generatedLine", null),
              column: util.getArg(mapping, "generatedColumn", null),
              lastColumn: util.getArg(mapping, "lastGeneratedColumn", null)
            });
            mapping = this._originalMappings[++index];
          }
        } else {
          var originalColumn = mapping.originalColumn;
          while (mapping && mapping.source === needle.source && mapping.originalLine === line && mapping.originalColumn == originalColumn) {
            mappings.push({
              line: util.getArg(mapping, "generatedLine", null),
              column: util.getArg(mapping, "generatedColumn", null),
              lastColumn: util.getArg(mapping, "lastGeneratedColumn", null)
            });
            mapping = this._originalMappings[++index];
          }
        }
      }
      return mappings;
    };
    exports2.SourceMapConsumer = SourceMapConsumer;
    function BasicSourceMapConsumer(aSourceMap, aSourceMapURL) {
      var sourceMap = aSourceMap;
      if (typeof aSourceMap === "string") {
        sourceMap = util.parseSourceMapInput(aSourceMap);
      }
      var version = util.getArg(sourceMap, "version");
      var sources = util.getArg(sourceMap, "sources");
      var names = util.getArg(sourceMap, "names", []);
      var sourceRoot = util.getArg(sourceMap, "sourceRoot", null);
      var sourcesContent = util.getArg(sourceMap, "sourcesContent", null);
      var mappings = util.getArg(sourceMap, "mappings");
      var file = util.getArg(sourceMap, "file", null);
      if (version != this._version) {
        throw new Error("Unsupported version: " + version);
      }
      if (sourceRoot) {
        sourceRoot = util.normalize(sourceRoot);
      }
      sources = sources.map(String).map(util.normalize).map(function(source) {
        return sourceRoot && util.isAbsolute(sourceRoot) && util.isAbsolute(source) ? util.relative(sourceRoot, source) : source;
      });
      this._names = ArraySet.fromArray(names.map(String), true);
      this._sources = ArraySet.fromArray(sources, true);
      this._absoluteSources = this._sources.toArray().map(function(s) {
        return util.computeSourceURL(sourceRoot, s, aSourceMapURL);
      });
      this.sourceRoot = sourceRoot;
      this.sourcesContent = sourcesContent;
      this._mappings = mappings;
      this._sourceMapURL = aSourceMapURL;
      this.file = file;
    }
    BasicSourceMapConsumer.prototype = Object.create(SourceMapConsumer.prototype);
    BasicSourceMapConsumer.prototype.consumer = SourceMapConsumer;
    BasicSourceMapConsumer.prototype._findSourceIndex = function(aSource) {
      var relativeSource = aSource;
      if (this.sourceRoot != null) {
        relativeSource = util.relative(this.sourceRoot, relativeSource);
      }
      if (this._sources.has(relativeSource)) {
        return this._sources.indexOf(relativeSource);
      }
      var i;
      for (i = 0; i < this._absoluteSources.length; ++i) {
        if (this._absoluteSources[i] == aSource) {
          return i;
        }
      }
      return -1;
    };
    BasicSourceMapConsumer.fromSourceMap = function SourceMapConsumer_fromSourceMap(aSourceMap, aSourceMapURL) {
      var smc = Object.create(BasicSourceMapConsumer.prototype);
      var names = smc._names = ArraySet.fromArray(
        aSourceMap._names.toArray(),
        true
      );
      var sources = smc._sources = ArraySet.fromArray(
        aSourceMap._sources.toArray(),
        true
      );
      smc.sourceRoot = aSourceMap._sourceRoot;
      smc.sourcesContent = aSourceMap._generateSourcesContent(
        smc._sources.toArray(),
        smc.sourceRoot
      );
      smc.file = aSourceMap._file;
      smc._sourceMapURL = aSourceMapURL;
      smc._absoluteSources = smc._sources.toArray().map(function(s) {
        return util.computeSourceURL(smc.sourceRoot, s, aSourceMapURL);
      });
      var generatedMappings = aSourceMap._mappings.toArray().slice();
      var destGeneratedMappings = smc.__generatedMappings = [];
      var destOriginalMappings = smc.__originalMappings = [];
      for (var i = 0, length = generatedMappings.length; i < length; i++) {
        var srcMapping = generatedMappings[i];
        var destMapping = new Mapping();
        destMapping.generatedLine = srcMapping.generatedLine;
        destMapping.generatedColumn = srcMapping.generatedColumn;
        if (srcMapping.source) {
          destMapping.source = sources.indexOf(srcMapping.source);
          destMapping.originalLine = srcMapping.originalLine;
          destMapping.originalColumn = srcMapping.originalColumn;
          if (srcMapping.name) {
            destMapping.name = names.indexOf(srcMapping.name);
          }
          destOriginalMappings.push(destMapping);
        }
        destGeneratedMappings.push(destMapping);
      }
      quickSort(smc.__originalMappings, util.compareByOriginalPositions);
      return smc;
    };
    BasicSourceMapConsumer.prototype._version = 3;
    Object.defineProperty(BasicSourceMapConsumer.prototype, "sources", {
      get: function() {
        return this._absoluteSources.slice();
      }
    });
    function Mapping() {
      this.generatedLine = 0;
      this.generatedColumn = 0;
      this.source = null;
      this.originalLine = null;
      this.originalColumn = null;
      this.name = null;
    }
    var compareGenerated = util.compareByGeneratedPositionsDeflatedNoLine;
    function sortGenerated(array, start) {
      let l = array.length;
      let n = array.length - start;
      if (n <= 1) {
        return;
      } else if (n == 2) {
        let a = array[start];
        let b = array[start + 1];
        if (compareGenerated(a, b) > 0) {
          array[start] = b;
          array[start + 1] = a;
        }
      } else if (n < 20) {
        for (let i = start; i < l; i++) {
          for (let j = i; j > start; j--) {
            let a = array[j - 1];
            let b = array[j];
            if (compareGenerated(a, b) <= 0) {
              break;
            }
            array[j - 1] = b;
            array[j] = a;
          }
        }
      } else {
        quickSort(array, compareGenerated, start);
      }
    }
    BasicSourceMapConsumer.prototype._parseMappings = function SourceMapConsumer_parseMappings(aStr, aSourceRoot) {
      var generatedLine = 1;
      var previousGeneratedColumn = 0;
      var previousOriginalLine = 0;
      var previousOriginalColumn = 0;
      var previousSource = 0;
      var previousName = 0;
      var length = aStr.length;
      var index = 0;
      var cachedSegments = {};
      var temp = {};
      var originalMappings = [];
      var generatedMappings = [];
      var mapping, str, segment, end, value;
      let subarrayStart = 0;
      while (index < length) {
        if (aStr.charAt(index) === ";") {
          generatedLine++;
          index++;
          previousGeneratedColumn = 0;
          sortGenerated(generatedMappings, subarrayStart);
          subarrayStart = generatedMappings.length;
        } else if (aStr.charAt(index) === ",") {
          index++;
        } else {
          mapping = new Mapping();
          mapping.generatedLine = generatedLine;
          for (end = index; end < length; end++) {
            if (this._charIsMappingSeparator(aStr, end)) {
              break;
            }
          }
          str = aStr.slice(index, end);
          segment = [];
          while (index < end) {
            base64VLQ.decode(aStr, index, temp);
            value = temp.value;
            index = temp.rest;
            segment.push(value);
          }
          if (segment.length === 2) {
            throw new Error("Found a source, but no line and column");
          }
          if (segment.length === 3) {
            throw new Error("Found a source and line, but no column");
          }
          mapping.generatedColumn = previousGeneratedColumn + segment[0];
          previousGeneratedColumn = mapping.generatedColumn;
          if (segment.length > 1) {
            mapping.source = previousSource + segment[1];
            previousSource += segment[1];
            mapping.originalLine = previousOriginalLine + segment[2];
            previousOriginalLine = mapping.originalLine;
            mapping.originalLine += 1;
            mapping.originalColumn = previousOriginalColumn + segment[3];
            previousOriginalColumn = mapping.originalColumn;
            if (segment.length > 4) {
              mapping.name = previousName + segment[4];
              previousName += segment[4];
            }
          }
          generatedMappings.push(mapping);
          if (typeof mapping.originalLine === "number") {
            let currentSource = mapping.source;
            while (originalMappings.length <= currentSource) {
              originalMappings.push(null);
            }
            if (originalMappings[currentSource] === null) {
              originalMappings[currentSource] = [];
            }
            originalMappings[currentSource].push(mapping);
          }
        }
      }
      sortGenerated(generatedMappings, subarrayStart);
      this.__generatedMappings = generatedMappings;
      var sourceBuckets = [];
      for (var i = 0; i < originalMappings.length; i++) {
        if (originalMappings[i] != null) {
          quickSort(originalMappings[i], util.compareByOriginalPositionsNoSource);
          sourceBuckets.push(originalMappings[i]);
        }
      }
      var sortedOriginalMappings = [];
      for (var b = 0; b < sourceBuckets.length; b += 4096) {
        sortedOriginalMappings = sortedOriginalMappings.concat(
          ...sourceBuckets.slice(b, b + 4096)
        );
      }
      this.__originalMappings = sortedOriginalMappings;
    };
    BasicSourceMapConsumer.prototype._findMapping = function SourceMapConsumer_findMapping(aNeedle, aMappings, aLineName, aColumnName, aComparator, aBias) {
      if (aNeedle[aLineName] <= 0) {
        throw new TypeError(
          "Line must be greater than or equal to 1, got " + aNeedle[aLineName]
        );
      }
      if (aNeedle[aColumnName] < 0) {
        throw new TypeError(
          "Column must be greater than or equal to 0, got " + aNeedle[aColumnName]
        );
      }
      return binarySearch.search(aNeedle, aMappings, aComparator, aBias);
    };
    BasicSourceMapConsumer.prototype.computeColumnSpans = function SourceMapConsumer_computeColumnSpans() {
      for (var index = 0; index < this._generatedMappings.length; ++index) {
        var mapping = this._generatedMappings[index];
        if (index + 1 < this._generatedMappings.length) {
          var nextMapping = this._generatedMappings[index + 1];
          if (mapping.generatedLine === nextMapping.generatedLine) {
            mapping.lastGeneratedColumn = nextMapping.generatedColumn - 1;
            continue;
          }
        }
        mapping.lastGeneratedColumn = Infinity;
      }
    };
    BasicSourceMapConsumer.prototype.originalPositionFor = function SourceMapConsumer_originalPositionFor(aArgs) {
      var needle = {
        generatedLine: util.getArg(aArgs, "line"),
        generatedColumn: util.getArg(aArgs, "column")
      };
      var index = this._findMapping(
        needle,
        this._generatedMappings,
        "generatedLine",
        "generatedColumn",
        util.compareByGeneratedPositionsDeflated,
        util.getArg(aArgs, "bias", SourceMapConsumer.GREATEST_LOWER_BOUND)
      );
      if (index >= 0) {
        var mapping = this._generatedMappings[index];
        if (mapping.generatedLine === needle.generatedLine) {
          var source = util.getArg(mapping, "source", null);
          if (source !== null) {
            source = this._sources.at(source);
            source = util.computeSourceURL(
              this.sourceRoot,
              source,
              this._sourceMapURL
            );
          }
          var name = util.getArg(mapping, "name", null);
          if (name !== null) {
            name = this._names.at(name);
          }
          return {
            source,
            line: util.getArg(mapping, "originalLine", null),
            column: util.getArg(mapping, "originalColumn", null),
            name
          };
        }
      }
      return {
        source: null,
        line: null,
        column: null,
        name: null
      };
    };
    BasicSourceMapConsumer.prototype.hasContentsOfAllSources = function BasicSourceMapConsumer_hasContentsOfAllSources() {
      if (!this.sourcesContent) {
        return false;
      }
      return this.sourcesContent.length >= this._sources.size() && !this.sourcesContent.some(function(sc) {
        return sc == null;
      });
    };
    BasicSourceMapConsumer.prototype.sourceContentFor = function SourceMapConsumer_sourceContentFor(aSource, nullOnMissing) {
      if (!this.sourcesContent) {
        return null;
      }
      var index = this._findSourceIndex(aSource);
      if (index >= 0) {
        return this.sourcesContent[index];
      }
      var relativeSource = aSource;
      if (this.sourceRoot != null) {
        relativeSource = util.relative(this.sourceRoot, relativeSource);
      }
      var url;
      if (this.sourceRoot != null && (url = util.urlParse(this.sourceRoot))) {
        var fileUriAbsPath = relativeSource.replace(/^file:\/\//, "");
        if (url.scheme == "file" && this._sources.has(fileUriAbsPath)) {
          return this.sourcesContent[this._sources.indexOf(fileUriAbsPath)];
        }
        if ((!url.path || url.path == "/") && this._sources.has("/" + relativeSource)) {
          return this.sourcesContent[this._sources.indexOf("/" + relativeSource)];
        }
      }
      if (nullOnMissing) {
        return null;
      } else {
        throw new Error('"' + relativeSource + '" is not in the SourceMap.');
      }
    };
    BasicSourceMapConsumer.prototype.generatedPositionFor = function SourceMapConsumer_generatedPositionFor(aArgs) {
      var source = util.getArg(aArgs, "source");
      source = this._findSourceIndex(source);
      if (source < 0) {
        return {
          line: null,
          column: null,
          lastColumn: null
        };
      }
      var needle = {
        source,
        originalLine: util.getArg(aArgs, "line"),
        originalColumn: util.getArg(aArgs, "column")
      };
      var index = this._findMapping(
        needle,
        this._originalMappings,
        "originalLine",
        "originalColumn",
        util.compareByOriginalPositions,
        util.getArg(aArgs, "bias", SourceMapConsumer.GREATEST_LOWER_BOUND)
      );
      if (index >= 0) {
        var mapping = this._originalMappings[index];
        if (mapping.source === needle.source) {
          return {
            line: util.getArg(mapping, "generatedLine", null),
            column: util.getArg(mapping, "generatedColumn", null),
            lastColumn: util.getArg(mapping, "lastGeneratedColumn", null)
          };
        }
      }
      return {
        line: null,
        column: null,
        lastColumn: null
      };
    };
    exports2.BasicSourceMapConsumer = BasicSourceMapConsumer;
    function IndexedSourceMapConsumer(aSourceMap, aSourceMapURL) {
      var sourceMap = aSourceMap;
      if (typeof aSourceMap === "string") {
        sourceMap = util.parseSourceMapInput(aSourceMap);
      }
      var version = util.getArg(sourceMap, "version");
      var sections = util.getArg(sourceMap, "sections");
      if (version != this._version) {
        throw new Error("Unsupported version: " + version);
      }
      this._sources = new ArraySet();
      this._names = new ArraySet();
      var lastOffset = {
        line: -1,
        column: 0
      };
      var maxOffsetLine = 0;
      this._sections = sections.map(function(s) {
        if (s.url) {
          throw new Error("Support for url field in sections not implemented.");
        }
        var offset = util.getArg(s, "offset");
        var offsetLine = util.getArg(offset, "line");
        var offsetColumn = util.getArg(offset, "column");
        if (!isValidOffset(offsetLine) || !isValidOffset(offsetColumn)) {
          throw new Error(
            "Section offset line and column must be non-negative integers."
          );
        }
        if (offsetLine > MAX_SECTION_OFFSET_LINE) {
          throw new Error(
            "Section offset line must not exceed " + MAX_SECTION_OFFSET_LINE + "."
          );
        }
        if (offsetLine < lastOffset.line || offsetLine === lastOffset.line && offsetColumn < lastOffset.column) {
          throw new Error("Section offsets must be ordered and non-overlapping.");
        }
        lastOffset = offset;
        var consumer = new SourceMapConsumer(util.getArg(s, "map"), aSourceMapURL);
        var totalOffsetLine = offsetLine + (consumer._maxOffsetLine || 0);
        if (totalOffsetLine > MAX_SECTION_OFFSET_LINE) {
          throw new Error(
            "Section offset line must not exceed " + MAX_SECTION_OFFSET_LINE + ", including offsets of nested sections."
          );
        }
        if (totalOffsetLine > maxOffsetLine) {
          maxOffsetLine = totalOffsetLine;
        }
        return {
          generatedOffset: {
            // The offset fields are 0-based, but we use 1-based indices when
            // encoding/decoding from VLQ.
            generatedLine: offsetLine + 1,
            generatedColumn: offsetColumn + 1
          },
          consumer
        };
      });
      this._maxOffsetLine = maxOffsetLine;
    }
    function isValidOffset(aValue) {
      return typeof aValue === "number" && aValue >= 0 && aValue <= 9007199254740991 && // Number.MAX_SAFE_INTEGER
      Math.floor(aValue) === aValue;
    }
    IndexedSourceMapConsumer.prototype = Object.create(SourceMapConsumer.prototype);
    IndexedSourceMapConsumer.prototype.constructor = SourceMapConsumer;
    IndexedSourceMapConsumer.prototype._version = 3;
    Object.defineProperty(IndexedSourceMapConsumer.prototype, "sources", {
      get: function() {
        var sources = [];
        for (var i = 0; i < this._sections.length; i++) {
          var sectionSources = this._sections[i].consumer.sources;
          for (var j = 0; j < sectionSources.length; j++) {
            sources.push(sectionSources[j]);
          }
        }
        return sources;
      }
    });
    IndexedSourceMapConsumer.prototype.originalPositionFor = function IndexedSourceMapConsumer_originalPositionFor(aArgs) {
      var needle = {
        generatedLine: util.getArg(aArgs, "line"),
        generatedColumn: util.getArg(aArgs, "column")
      };
      var sectionIndex = binarySearch.search(
        needle,
        this._sections,
        function(needle2, section2) {
          var cmp = needle2.generatedLine - section2.generatedOffset.generatedLine;
          if (cmp) {
            return cmp;
          }
          return needle2.generatedColumn - (section2.generatedOffset.generatedColumn - 1);
        }
      );
      var section = this._sections[sectionIndex];
      if (!section) {
        return {
          source: null,
          line: null,
          column: null,
          name: null
        };
      }
      return section.consumer.originalPositionFor({
        line: needle.generatedLine - (section.generatedOffset.generatedLine - 1),
        column: needle.generatedColumn - (section.generatedOffset.generatedLine === needle.generatedLine ? section.generatedOffset.generatedColumn - 1 : 0),
        bias: aArgs.bias
      });
    };
    IndexedSourceMapConsumer.prototype.hasContentsOfAllSources = function IndexedSourceMapConsumer_hasContentsOfAllSources() {
      return this._sections.every(function(s) {
        return s.consumer.hasContentsOfAllSources();
      });
    };
    IndexedSourceMapConsumer.prototype.sourceContentFor = function IndexedSourceMapConsumer_sourceContentFor(aSource, nullOnMissing) {
      for (var i = 0; i < this._sections.length; i++) {
        var section = this._sections[i];
        var content = section.consumer.sourceContentFor(aSource, true);
        if (content || content === "") {
          return content;
        }
      }
      if (nullOnMissing) {
        return null;
      } else {
        throw new Error('"' + aSource + '" is not in the SourceMap.');
      }
    };
    IndexedSourceMapConsumer.prototype._findSourceIndex = function(aSource) {
      this._generatedMappings;
      for (var i = 0; i < this._sections.length; i++) {
        var consumer = this._sections[i].consumer;
        var index = consumer._findSourceIndex(aSource);
        if (index === -1) {
          continue;
        }
        var url = util.computeSourceURL(
          consumer.sourceRoot,
          consumer._sources.at(index),
          this._sourceMapURL
        );
        if (this._sources.has(url)) {
          return this._sources.indexOf(url);
        }
      }
      return -1;
    };
    IndexedSourceMapConsumer.prototype._findMapping = BasicSourceMapConsumer.prototype._findMapping;
    IndexedSourceMapConsumer.prototype.generatedPositionFor = BasicSourceMapConsumer.prototype.generatedPositionFor;
    IndexedSourceMapConsumer.prototype.computeColumnSpans = BasicSourceMapConsumer.prototype.computeColumnSpans;
    IndexedSourceMapConsumer.prototype._parseMappings = function IndexedSourceMapConsumer_parseMappings(aStr, aSourceRoot) {
      this.__generatedMappings = [];
      this.__originalMappings = [];
      for (var i = 0; i < this._sections.length; i++) {
        var section = this._sections[i];
        var sectionMappings = section.consumer._generatedMappings;
        for (var j = 0; j < sectionMappings.length; j++) {
          var mapping = sectionMappings[j];
          var source = section.consumer._sources.at(mapping.source);
          if (source !== null) {
            source = util.computeSourceURL(
              section.consumer.sourceRoot,
              source,
              this._sourceMapURL
            );
          }
          this._sources.add(source);
          source = this._sources.indexOf(source);
          var name = null;
          if (mapping.name) {
            name = section.consumer._names.at(mapping.name);
            this._names.add(name);
            name = this._names.indexOf(name);
          }
          var adjustedMapping = {
            source,
            generatedLine: mapping.generatedLine + (section.generatedOffset.generatedLine - 1),
            generatedColumn: mapping.generatedColumn + (mapping.generatedLine === 1 ? section.generatedOffset.generatedColumn - 1 : 0),
            originalLine: mapping.originalLine,
            originalColumn: mapping.originalColumn,
            name
          };
          this.__generatedMappings.push(adjustedMapping);
          if (typeof adjustedMapping.originalLine === "number") {
            this.__originalMappings.push(adjustedMapping);
          }
        }
      }
      quickSort(
        this.__generatedMappings,
        util.compareByGeneratedPositionsDeflated
      );
      quickSort(this.__originalMappings, util.compareByOriginalPositions);
    };
    exports2.IndexedSourceMapConsumer = IndexedSourceMapConsumer;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/source-node.js
var require_source_node = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/lib/source-node.js"(exports2) {
    var SourceMapGenerator = require_source_map_generator().SourceMapGenerator;
    var util = require_util();
    var REGEX_NEWLINE = /(\r?\n)/;
    var NEWLINE_CODE = 10;
    var isSourceNode = "$$$isSourceNode$$$";
    function SourceNode(aLine, aColumn, aSource, aChunks, aName) {
      this.children = [];
      this.sourceContents = {};
      this.line = aLine == null ? null : aLine;
      this.column = aColumn == null ? null : aColumn;
      this.source = aSource == null ? null : aSource;
      this.name = aName == null ? null : aName;
      this[isSourceNode] = true;
      if (aChunks != null) this.add(aChunks);
    }
    SourceNode.fromStringWithSourceMap = function SourceNode_fromStringWithSourceMap(aGeneratedCode, aSourceMapConsumer, aRelativePath) {
      var node = new SourceNode();
      var remainingLines = aGeneratedCode.split(REGEX_NEWLINE);
      var remainingLinesIndex = 0;
      var shiftNextLine = function() {
        var lineContents = getNextLine();
        var newLine = getNextLine() || "";
        return lineContents + newLine;
        function getNextLine() {
          return remainingLinesIndex < remainingLines.length ? remainingLines[remainingLinesIndex++] : void 0;
        }
      };
      var lastGeneratedLine = 1, lastGeneratedColumn = 0;
      var lastMapping = null;
      aSourceMapConsumer.eachMapping(function(mapping) {
        if (lastMapping !== null) {
          if (lastGeneratedLine < mapping.generatedLine) {
            addMappingWithCode(lastMapping, shiftNextLine());
            lastGeneratedLine++;
            lastGeneratedColumn = 0;
          } else {
            var nextLine = remainingLines[remainingLinesIndex] || "";
            var code = nextLine.substr(
              0,
              mapping.generatedColumn - lastGeneratedColumn
            );
            remainingLines[remainingLinesIndex] = nextLine.substr(
              mapping.generatedColumn - lastGeneratedColumn
            );
            lastGeneratedColumn = mapping.generatedColumn;
            addMappingWithCode(lastMapping, code);
            lastMapping = mapping;
            return;
          }
        }
        while (lastGeneratedLine < mapping.generatedLine) {
          if (remainingLinesIndex >= remainingLines.length) {
            lastGeneratedLine = mapping.generatedLine;
            break;
          }
          node.add(shiftNextLine());
          lastGeneratedLine++;
        }
        if (lastGeneratedColumn < mapping.generatedColumn) {
          var nextLine = remainingLines[remainingLinesIndex] || "";
          node.add(nextLine.substr(0, mapping.generatedColumn));
          remainingLines[remainingLinesIndex] = nextLine.substr(
            mapping.generatedColumn
          );
          lastGeneratedColumn = mapping.generatedColumn;
        }
        lastMapping = mapping;
      }, this);
      if (remainingLinesIndex < remainingLines.length) {
        if (lastMapping) {
          addMappingWithCode(lastMapping, shiftNextLine());
        }
        node.add(remainingLines.splice(remainingLinesIndex).join(""));
      }
      aSourceMapConsumer.sources.forEach(function(sourceFile) {
        var content = aSourceMapConsumer.sourceContentFor(sourceFile);
        if (content != null) {
          if (aRelativePath != null) {
            sourceFile = util.join(aRelativePath, sourceFile);
          }
          node.setSourceContent(sourceFile, content);
        }
      });
      return node;
      function addMappingWithCode(mapping, code) {
        if (mapping === null || mapping.source === void 0) {
          node.add(code);
        } else {
          var source = aRelativePath ? util.join(aRelativePath, mapping.source) : mapping.source;
          node.add(
            new SourceNode(
              mapping.originalLine,
              mapping.originalColumn,
              source,
              code,
              mapping.name
            )
          );
        }
      }
    };
    SourceNode.prototype.add = function SourceNode_add(aChunk) {
      if (Array.isArray(aChunk)) {
        aChunk.forEach(function(chunk) {
          this.add(chunk);
        }, this);
      } else if (aChunk[isSourceNode] || typeof aChunk === "string") {
        if (aChunk) {
          this.children.push(aChunk);
        }
      } else {
        throw new TypeError(
          "Expected a SourceNode, string, or an array of SourceNodes and strings. Got " + aChunk
        );
      }
      return this;
    };
    SourceNode.prototype.prepend = function SourceNode_prepend(aChunk) {
      if (Array.isArray(aChunk)) {
        for (var i = aChunk.length - 1; i >= 0; i--) {
          this.prepend(aChunk[i]);
        }
      } else if (aChunk[isSourceNode] || typeof aChunk === "string") {
        this.children.unshift(aChunk);
      } else {
        throw new TypeError(
          "Expected a SourceNode, string, or an array of SourceNodes and strings. Got " + aChunk
        );
      }
      return this;
    };
    SourceNode.prototype.walk = function SourceNode_walk(aFn) {
      var chunk;
      for (var i = 0, len = this.children.length; i < len; i++) {
        chunk = this.children[i];
        if (chunk[isSourceNode]) {
          chunk.walk(aFn);
        } else {
          if (chunk !== "") {
            aFn(chunk, {
              source: this.source,
              line: this.line,
              column: this.column,
              name: this.name
            });
          }
        }
      }
    };
    SourceNode.prototype.join = function SourceNode_join(aSep) {
      var newChildren;
      var i;
      var len = this.children.length;
      if (len > 0) {
        newChildren = [];
        for (i = 0; i < len - 1; i++) {
          newChildren.push(this.children[i]);
          newChildren.push(aSep);
        }
        newChildren.push(this.children[i]);
        this.children = newChildren;
      }
      return this;
    };
    SourceNode.prototype.replaceRight = function SourceNode_replaceRight(aPattern, aReplacement) {
      var lastChild = this.children[this.children.length - 1];
      if (lastChild && lastChild[isSourceNode]) {
        lastChild.replaceRight(aPattern, aReplacement);
      } else if (typeof lastChild === "string") {
        this.children[this.children.length - 1] = lastChild.replace(
          aPattern,
          aReplacement
        );
      } else {
        this.children.push("".replace(aPattern, aReplacement));
      }
      return this;
    };
    SourceNode.prototype.setSourceContent = function SourceNode_setSourceContent(aSourceFile, aSourceContent) {
      this.sourceContents[util.toSetString(aSourceFile)] = aSourceContent;
    };
    SourceNode.prototype.walkSourceContents = function SourceNode_walkSourceContents(aFn) {
      for (var i = 0, len = this.children.length; i < len; i++) {
        if (this.children[i][isSourceNode]) {
          this.children[i].walkSourceContents(aFn);
        }
      }
      var sources = Object.keys(this.sourceContents);
      for (var i = 0, len = sources.length; i < len; i++) {
        aFn(util.fromSetString(sources[i]), this.sourceContents[sources[i]]);
      }
    };
    SourceNode.prototype.toString = function SourceNode_toString() {
      var str = "";
      this.walk(function(chunk) {
        str += chunk;
      });
      return str;
    };
    SourceNode.prototype.toStringWithSourceMap = function SourceNode_toStringWithSourceMap(aArgs) {
      var generated = {
        code: "",
        line: 1,
        column: 0
      };
      var map = new SourceMapGenerator(aArgs);
      var sourceMappingActive = false;
      var lastOriginalSource = null;
      var lastOriginalLine = null;
      var lastOriginalColumn = null;
      var lastOriginalName = null;
      this.walk(function(chunk, original) {
        generated.code += chunk;
        if (original.source !== null && original.line !== null && original.column !== null) {
          if (lastOriginalSource !== original.source || lastOriginalLine !== original.line || lastOriginalColumn !== original.column || lastOriginalName !== original.name) {
            map.addMapping({
              source: original.source,
              original: {
                line: original.line,
                column: original.column
              },
              generated: {
                line: generated.line,
                column: generated.column
              },
              name: original.name
            });
          }
          lastOriginalSource = original.source;
          lastOriginalLine = original.line;
          lastOriginalColumn = original.column;
          lastOriginalName = original.name;
          sourceMappingActive = true;
        } else if (sourceMappingActive) {
          map.addMapping({
            generated: {
              line: generated.line,
              column: generated.column
            }
          });
          lastOriginalSource = null;
          sourceMappingActive = false;
        }
        for (var idx = 0, length = chunk.length; idx < length; idx++) {
          if (chunk.charCodeAt(idx) === NEWLINE_CODE) {
            generated.line++;
            generated.column = 0;
            if (idx + 1 === length) {
              lastOriginalSource = null;
              sourceMappingActive = false;
            } else if (sourceMappingActive) {
              map.addMapping({
                source: original.source,
                original: {
                  line: original.line,
                  column: original.column
                },
                generated: {
                  line: generated.line,
                  column: generated.column
                },
                name: original.name
              });
            }
          } else {
            generated.column++;
          }
        }
      });
      this.walkSourceContents(function(sourceFile, sourceContent) {
        map.setSourceContent(sourceFile, sourceContent);
      });
      return { code: generated.code, map };
    };
    exports2.SourceNode = SourceNode;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/source-map.js
var require_source_map = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/source-map-js@1.2.4/node_modules/source-map-js/source-map.js"(exports2) {
    exports2.SourceMapGenerator = require_source_map_generator().SourceMapGenerator;
    exports2.SourceMapConsumer = require_source_map_consumer().SourceMapConsumer;
    exports2.SourceNode = require_source_node().SourceNode;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/previous-map.js
var require_previous_map = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/previous-map.js"(exports2, module2) {
    "use strict";
    var { existsSync, readFileSync } = require("fs");
    var { dirname, join } = require("path");
    var { SourceMapConsumer, SourceMapGenerator } = require_source_map();
    function fromBase64(str) {
      if (Buffer) {
        return Buffer.from(str, "base64").toString();
      } else {
        return window.atob(str);
      }
    }
    var PreviousMap = class {
      constructor(css, opts) {
        if (opts.map === false) return;
        this.loadAnnotation(css);
        this.inline = this.startWith(this.annotation, "data:");
        let prev = opts.map ? opts.map.prev : void 0;
        let text = this.loadMap(opts.from, prev);
        if (!this.mapFile && opts.from) {
          this.mapFile = opts.from;
        }
        if (this.mapFile) this.root = dirname(this.mapFile);
        if (text) this.text = text;
      }
      consumer() {
        if (!this.consumerCache) {
          this.consumerCache = new SourceMapConsumer(this.text);
        }
        return this.consumerCache;
      }
      decodeInline(text) {
        let baseCharsetUri = /^data:application\/json;charset=utf-?8;base64,/;
        let baseUri = /^data:application\/json;base64,/;
        let charsetUri = /^data:application\/json;charset=utf-?8,/;
        let uri = /^data:application\/json,/;
        let uriMatch = text.match(charsetUri) || text.match(uri);
        if (uriMatch) {
          return decodeURIComponent(text.substr(uriMatch[0].length));
        }
        let baseUriMatch = text.match(baseCharsetUri) || text.match(baseUri);
        if (baseUriMatch) {
          return fromBase64(text.substr(baseUriMatch[0].length));
        }
        let encoding = text.match(/data:application\/json;([^,]+),/)[1];
        throw new Error("Unsupported source map encoding " + encoding);
      }
      getAnnotationURL(sourceMapString) {
        return sourceMapString.replace(/^\/\*\s*# sourceMappingURL=/, "").trim();
      }
      isMap(map) {
        if (typeof map !== "object") return false;
        return typeof map.mappings === "string" || typeof map._mappings === "string" || Array.isArray(map.sections);
      }
      loadAnnotation(css) {
        let comments = css.match(/\/\*\s*# sourceMappingURL=/g);
        if (!comments) return;
        let start = css.lastIndexOf(comments.pop());
        let end = css.indexOf("*/", start);
        if (start > -1 && end > -1) {
          this.annotation = this.getAnnotationURL(css.substring(start, end));
        }
      }
      loadFile(path5) {
        this.root = dirname(path5);
        if (existsSync(path5)) {
          this.mapFile = path5;
          return readFileSync(path5, "utf-8").toString().trim();
        }
      }
      loadMap(file, prev) {
        if (prev === false) return false;
        if (prev) {
          if (typeof prev === "string") {
            return prev;
          } else if (typeof prev === "function") {
            let prevPath = prev(file);
            if (prevPath) {
              let map = this.loadFile(prevPath);
              if (!map) {
                throw new Error(
                  "Unable to load previous source map: " + prevPath.toString()
                );
              }
              return map;
            }
          } else if (prev instanceof SourceMapConsumer) {
            return SourceMapGenerator.fromSourceMap(prev).toString();
          } else if (prev instanceof SourceMapGenerator) {
            return prev.toString();
          } else if (this.isMap(prev)) {
            return JSON.stringify(prev);
          } else {
            throw new Error(
              "Unsupported previous source map format: " + prev.toString()
            );
          }
        } else if (this.inline) {
          return this.decodeInline(this.annotation);
        } else if (this.annotation) {
          let map = this.annotation;
          if (file) map = join(dirname(file), map);
          return this.loadFile(map);
        }
      }
      startWith(string, start) {
        if (!string) return false;
        return string.substr(0, start.length) === start;
      }
      withContent() {
        return !!(this.consumer().sourcesContent && this.consumer().sourcesContent.length > 0);
      }
    };
    module2.exports = PreviousMap;
    PreviousMap.default = PreviousMap;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/input.js
var require_input = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/input.js"(exports2, module2) {
    "use strict";
    var { nanoid } = require_non_secure();
    var { isAbsolute, resolve } = require("path");
    var { SourceMapConsumer, SourceMapGenerator } = require_source_map();
    var { fileURLToPath, pathToFileURL } = require("url");
    var CssSyntaxError2 = require_css_syntax_error();
    var PreviousMap = require_previous_map();
    var terminalHighlight = require_terminal_highlight();
    var lineToIndexCache = Symbol("lineToIndexCache");
    var sourceMapAvailable = Boolean(SourceMapConsumer && SourceMapGenerator);
    var pathAvailable = Boolean(resolve && isAbsolute);
    function getLineToIndex(input) {
      if (input[lineToIndexCache]) return input[lineToIndexCache];
      let lines = input.css.split("\n");
      let lineToIndex = new Array(lines.length);
      let prevIndex = 0;
      for (let i = 0, l = lines.length; i < l; i++) {
        lineToIndex[i] = prevIndex;
        prevIndex += lines[i].length + 1;
      }
      input[lineToIndexCache] = lineToIndex;
      return lineToIndex;
    }
    var Input2 = class {
      get from() {
        return this.file || this.id;
      }
      constructor(css, opts = {}) {
        if (css === null || typeof css === "undefined" || typeof css === "object" && !css.toString) {
          throw new Error(`PostCSS received ${css} instead of CSS string`);
        }
        this.css = css.toString();
        if (this.css[0] === "\uFEFF" || this.css[0] === "￾") {
          this.hasBOM = true;
          this.css = this.css.slice(1);
        } else {
          this.hasBOM = false;
        }
        this.document = this.css;
        if (opts.document) this.document = opts.document.toString();
        if (opts.from) {
          if (!pathAvailable || /^\w+:\/\//.test(opts.from) || isAbsolute(opts.from)) {
            this.file = opts.from;
          } else {
            this.file = resolve(opts.from);
          }
        }
        if (pathAvailable && sourceMapAvailable) {
          let map = new PreviousMap(this.css, opts);
          if (map.text) {
            this.map = map;
            let file = map.consumer().file;
            if (!this.file && file) this.file = this.mapResolve(file);
          }
        }
        if (!this.file) {
          this.id = "<input css " + nanoid(6) + ">";
        }
        if (this.map) this.map.file = this.from;
      }
      error(message, line, column, opts = {}) {
        let endColumn, endLine, endOffset, offset, result;
        if (line && typeof line === "object") {
          let start = line;
          let end = column;
          if (typeof start.offset === "number") {
            offset = start.offset;
            let pos = this.fromOffset(offset);
            line = pos.line;
            column = pos.col;
          } else {
            line = start.line;
            column = start.column;
            offset = this.fromLineAndColumn(line, column);
          }
          if (typeof end.offset === "number") {
            endOffset = end.offset;
            let pos = this.fromOffset(endOffset);
            endLine = pos.line;
            endColumn = pos.col;
          } else {
            endLine = end.line;
            endColumn = end.column;
            endOffset = this.fromLineAndColumn(end.line, end.column);
          }
        } else if (!column) {
          offset = line;
          let pos = this.fromOffset(offset);
          line = pos.line;
          column = pos.col;
        } else {
          offset = this.fromLineAndColumn(line, column);
        }
        let origin = this.origin(line, column, endLine, endColumn);
        if (origin) {
          result = new CssSyntaxError2(
            message,
            origin.endLine === void 0 ? origin.line : { column: origin.column, line: origin.line },
            origin.endLine === void 0 ? origin.column : { column: origin.endColumn, line: origin.endLine },
            origin.source,
            origin.file,
            opts.plugin
          );
        } else {
          result = new CssSyntaxError2(
            message,
            endLine === void 0 ? line : { column, line },
            endLine === void 0 ? column : { column: endColumn, line: endLine },
            this.css,
            this.file,
            opts.plugin
          );
        }
        result.input = { column, endColumn, endLine, endOffset, line, offset, source: this.css };
        if (this.file) {
          if (pathToFileURL) {
            result.input.url = pathToFileURL(this.file).toString();
          }
          result.input.file = this.file;
        }
        return result;
      }
      fromLineAndColumn(line, column) {
        let lineToIndex = getLineToIndex(this);
        let index = lineToIndex[line - 1];
        return index + column - 1;
      }
      fromOffset(offset) {
        let lineToIndex = getLineToIndex(this);
        let lastLine = lineToIndex[lineToIndex.length - 1];
        let min = 0;
        if (offset >= lastLine) {
          min = lineToIndex.length - 1;
        } else {
          let max = lineToIndex.length - 2;
          let mid;
          while (min < max) {
            mid = min + (max - min >> 1);
            if (offset < lineToIndex[mid]) {
              max = mid - 1;
            } else if (offset >= lineToIndex[mid + 1]) {
              min = mid + 1;
            } else {
              min = mid;
              break;
            }
          }
        }
        return {
          col: offset - lineToIndex[min] + 1,
          line: min + 1
        };
      }
      mapResolve(file) {
        if (/^\w+:\/\//.test(file)) {
          return file;
        }
        return resolve(this.map.consumer().sourceRoot || this.map.root || ".", file);
      }
      origin(line, column, endLine, endColumn) {
        if (!this.map) return false;
        let consumer = this.map.consumer();
        let from = consumer.originalPositionFor({ column, line });
        if (!from.source) return false;
        let to;
        if (typeof endLine === "number") {
          to = consumer.originalPositionFor({ column: endColumn, line: endLine });
        }
        let fromUrl;
        if (isAbsolute(from.source)) {
          fromUrl = pathToFileURL(from.source);
        } else {
          fromUrl = new URL(
            from.source,
            this.map.consumer().sourceRoot || pathToFileURL(this.map.mapFile)
          );
        }
        let result = {
          column: from.column,
          endColumn: to && to.column,
          endLine: to && to.line,
          line: from.line,
          url: fromUrl.toString()
        };
        if (fromUrl.protocol === "file:") {
          if (fileURLToPath) {
            result.file = fileURLToPath(fromUrl);
          } else {
            throw new Error(`file: protocol is not available in this PostCSS build`);
          }
        }
        let source = consumer.sourceContentFor(from.source);
        if (source) result.source = source;
        return result;
      }
      toJSON() {
        let json = {};
        for (let name of ["hasBOM", "css", "file", "id"]) {
          if (this[name] != null) {
            json[name] = this[name];
          }
        }
        if (this.map) {
          json.map = { ...this.map };
          if (json.map.consumerCache) {
            json.map.consumerCache = void 0;
          }
        }
        return json;
      }
    };
    module2.exports = Input2;
    Input2.default = Input2;
    if (terminalHighlight && terminalHighlight.registerInput) {
      terminalHighlight.registerInput(Input2);
    }
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/root.js
var require_root = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/root.js"(exports2, module2) {
    "use strict";
    var Container2 = require_container();
    var LazyResult;
    var Processor2;
    var Root2 = class extends Container2 {
      constructor(defaults) {
        super(defaults);
        this.type = "root";
        if (!this.nodes) this.nodes = [];
      }
      normalize(child, sample, type) {
        let nodes = super.normalize(child);
        if (sample) {
          if (type === "prepend") {
            if (this.nodes.length > 1) {
              sample.raws.before = this.nodes[1].raws.before;
            } else {
              delete sample.raws.before;
            }
          } else if (this.first !== sample) {
            for (let node of nodes) {
              node.raws.before = sample.raws.before;
            }
          }
        }
        return nodes;
      }
      removeChild(child, ignore) {
        let index = this.index(child);
        if (!ignore && index === 0 && this.nodes.length > 1) {
          this.nodes[1].raws.before = this.nodes[index].raws.before;
        }
        return super.removeChild(child);
      }
      toResult(opts = {}) {
        let lazy = new LazyResult(new Processor2(), this, opts);
        return lazy.stringify();
      }
    };
    Root2.registerLazyResult = (dependant) => {
      LazyResult = dependant;
    };
    Root2.registerProcessor = (dependant) => {
      Processor2 = dependant;
    };
    module2.exports = Root2;
    Root2.default = Root2;
    Container2.registerRoot(Root2);
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/list.js
var require_list = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/list.js"(exports2, module2) {
    "use strict";
    var list2 = {
      comma(string) {
        return list2.split(string, [","], true);
      },
      space(string) {
        let spaces = [" ", "\n", "	"];
        return list2.split(string, spaces);
      },
      split(string, separators, last) {
        let array = [];
        let current = "";
        let split = false;
        let func = 0;
        let inQuote = false;
        let prevQuote = "";
        let escape = false;
        for (let letter of string) {
          if (escape) {
            escape = false;
          } else if (letter === "\\") {
            escape = true;
          } else if (inQuote) {
            if (letter === prevQuote) {
              inQuote = false;
            }
          } else if (letter === '"' || letter === "'") {
            inQuote = true;
            prevQuote = letter;
          } else if (letter === "(") {
            func += 1;
          } else if (letter === ")") {
            if (func > 0) func -= 1;
          } else if (func === 0) {
            if (separators.includes(letter)) split = true;
          }
          if (split) {
            if (current !== "") array.push(current.trim());
            current = "";
            split = false;
          } else {
            current += letter;
          }
        }
        if (last || current !== "") array.push(current.trim());
        return array;
      }
    };
    module2.exports = list2;
    list2.default = list2;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/rule.js
var require_rule = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/rule.js"(exports2, module2) {
    "use strict";
    var Container2 = require_container();
    var list2 = require_list();
    var Rule2 = class extends Container2 {
      get selectors() {
        return list2.comma(this.selector);
      }
      set selectors(values) {
        let match = this.selector ? this.selector.match(/,\s*/) : null;
        let sep = match ? match[0] : "," + this.raw("between", "beforeOpen");
        this.selector = values.join(sep);
      }
      constructor(defaults) {
        super(defaults);
        this.type = "rule";
        if (!this.nodes) this.nodes = [];
      }
    };
    module2.exports = Rule2;
    Rule2.default = Rule2;
    Container2.registerRule(Rule2);
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/fromJSON.js
var require_fromJSON = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/fromJSON.js"(exports2, module2) {
    "use strict";
    var AtRule2 = require_at_rule();
    var Comment2 = require_comment();
    var Declaration2 = require_declaration();
    var Input2 = require_input();
    var PreviousMap = require_previous_map();
    var Root2 = require_root();
    var Rule2 = require_rule();
    function fromJSON2(json, inputs) {
      if (Array.isArray(json)) return json.map((n) => fromJSON2(n));
      let { inputs: ownInputs, ...defaults } = json;
      if (ownInputs) {
        inputs = [];
        for (let input of ownInputs) {
          let inputHydrated = { ...input, __proto__: Input2.prototype };
          if (inputHydrated.map) {
            inputHydrated.map = {
              ...inputHydrated.map,
              __proto__: PreviousMap.prototype
            };
          }
          inputs.push(inputHydrated);
        }
      }
      if (defaults.nodes) {
        defaults.nodes = json.nodes.map((n) => fromJSON2(n, inputs));
      }
      if (defaults.source) {
        let { inputId, ...source } = defaults.source;
        defaults.source = source;
        if (inputId != null) {
          defaults.source.input = inputs[inputId];
        }
      }
      if (defaults.type === "root") {
        return new Root2(defaults);
      } else if (defaults.type === "decl") {
        return new Declaration2(defaults);
      } else if (defaults.type === "rule") {
        return new Rule2(defaults);
      } else if (defaults.type === "comment") {
        return new Comment2(defaults);
      } else if (defaults.type === "atrule") {
        return new AtRule2(defaults);
      } else {
        throw new Error("Unknown node type: " + json.type);
      }
    }
    module2.exports = fromJSON2;
    fromJSON2.default = fromJSON2;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/map-generator.js
var require_map_generator = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/map-generator.js"(exports2, module2) {
    "use strict";
    var { dirname, relative, resolve, sep } = require("path");
    var { SourceMapConsumer, SourceMapGenerator } = require_source_map();
    var { pathToFileURL } = require("url");
    var Input2 = require_input();
    var sourceMapAvailable = Boolean(SourceMapConsumer && SourceMapGenerator);
    var pathAvailable = Boolean(dirname && resolve && relative && sep);
    var MapGenerator = class {
      constructor(stringify2, root2, opts, cssString) {
        this.stringify = stringify2;
        this.mapOpts = opts.map || {};
        this.root = root2;
        this.opts = opts;
        this.css = cssString;
        this.originalCSS = cssString;
        this.usesFileUrls = !this.mapOpts.from && this.mapOpts.absolute;
        this.memoizedFileURLs = /* @__PURE__ */ new Map();
        this.memoizedPaths = /* @__PURE__ */ new Map();
        this.memoizedURLs = /* @__PURE__ */ new Map();
      }
      addAnnotation() {
        let content;
        if (this.isInline()) {
          content = "data:application/json;base64," + this.toBase64(this.map.toString());
        } else if (typeof this.mapOpts.annotation === "string") {
          content = this.mapOpts.annotation;
        } else if (typeof this.mapOpts.annotation === "function") {
          content = this.mapOpts.annotation(this.opts.to, this.root);
        } else {
          content = this.outputFile() + ".map";
        }
        let eol = "\n";
        if (this.css.includes("\r\n")) eol = "\r\n";
        this.css += eol + "/*# sourceMappingURL=" + content + " */";
      }
      applyPrevMaps() {
        for (let prev of this.previous()) {
          let from = this.toUrl(this.path(prev.file));
          let root2 = prev.root || dirname(prev.file);
          let map;
          if (this.mapOpts.sourcesContent === false) {
            map = new SourceMapConsumer(prev.text);
            if (map.sourcesContent) {
              map.sourcesContent = null;
            }
          } else {
            map = prev.consumer();
          }
          this.map.applySourceMap(map, from, this.toUrl(this.path(root2)));
        }
      }
      clearAnnotation() {
        if (this.mapOpts.annotation === false) return;
        if (this.root) {
          let node;
          for (let i = this.root.nodes.length - 1; i >= 0; i--) {
            node = this.root.nodes[i];
            if (node.type !== "comment") continue;
            if (node.text.startsWith("# sourceMappingURL=")) {
              this.root.removeChild(i);
            }
          }
        } else if (this.css) {
          this.css = this.css.replace(/\n*\/\*#[\S\s]*?\*\/$/gm, "");
        }
      }
      generate() {
        this.clearAnnotation();
        if (pathAvailable && sourceMapAvailable && this.isMap()) {
          return this.generateMap();
        } else {
          let result = "";
          this.stringify(this.root, (i) => {
            result += i;
          });
          return [result];
        }
      }
      generateMap() {
        if (this.root) {
          this.generateString();
        } else if (this.previous().length === 1) {
          let prev = this.previous()[0].consumer();
          prev.file = this.outputFile();
          this.map = SourceMapGenerator.fromSourceMap(prev, {
            ignoreInvalidMapping: true
          });
        } else {
          this.map = new SourceMapGenerator({
            file: this.outputFile(),
            ignoreInvalidMapping: true
          });
          this.map.addMapping({
            generated: { column: 0, line: 1 },
            original: { column: 0, line: 1 },
            source: this.opts.from ? this.toUrl(this.path(this.opts.from)) : "<no source>"
          });
        }
        if (this.isSourcesContent()) this.setSourcesContent();
        if (this.root && this.previous().length > 0) this.applyPrevMaps();
        if (this.isAnnotation()) this.addAnnotation();
        if (this.isInline()) {
          return [this.css];
        } else {
          return [this.css, this.map];
        }
      }
      generateString() {
        this.css = "";
        this.map = new SourceMapGenerator({
          file: this.outputFile(),
          ignoreInvalidMapping: true
        });
        let line = 1;
        let column = 1;
        let noSource = "<no source>";
        let mapping = {
          generated: { column: 0, line: 0 },
          original: { column: 0, line: 0 },
          source: ""
        };
        let last, lines;
        this.stringify(this.root, (str, node, type) => {
          this.css += str;
          if (node && type !== "end") {
            mapping.generated.line = line;
            mapping.generated.column = column - 1;
            if (node.source && node.source.start) {
              mapping.source = this.sourcePath(node);
              mapping.original.line = node.source.start.line;
              mapping.original.column = node.source.start.column - 1;
              this.map.addMapping(mapping);
            } else {
              mapping.source = noSource;
              mapping.original.line = 1;
              mapping.original.column = 0;
              this.map.addMapping(mapping);
            }
          }
          lines = str.match(/\n/g);
          if (lines) {
            line += lines.length;
            last = str.lastIndexOf("\n");
            column = str.length - last;
          } else {
            column += str.length;
          }
          if (node && type !== "start") {
            let p = node.parent || { raws: {} };
            let childless = node.type === "decl" || node.type === "atrule" && !node.nodes;
            if (!childless || node !== p.last || p.raws.semicolon) {
              if (node.source && node.source.end) {
                mapping.source = this.sourcePath(node);
                mapping.original.line = node.source.end.line;
                mapping.original.column = node.source.end.column - 1;
                mapping.generated.line = line;
                mapping.generated.column = column - 2;
                this.map.addMapping(mapping);
              } else {
                mapping.source = noSource;
                mapping.original.line = 1;
                mapping.original.column = 0;
                mapping.generated.line = line;
                mapping.generated.column = column - 1;
                this.map.addMapping(mapping);
              }
            }
          }
        });
      }
      isAnnotation() {
        if (this.isInline()) {
          return true;
        }
        if (typeof this.mapOpts.annotation !== "undefined") {
          return this.mapOpts.annotation;
        }
        if (this.previous().length) {
          return this.previous().some((i) => i.annotation);
        }
        return true;
      }
      isInline() {
        if (typeof this.mapOpts.inline !== "undefined") {
          return this.mapOpts.inline;
        }
        let annotation = this.mapOpts.annotation;
        if (typeof annotation !== "undefined" && annotation !== true) {
          return false;
        }
        if (this.previous().length) {
          return this.previous().some((i) => i.inline);
        }
        return true;
      }
      isMap() {
        if (typeof this.opts.map !== "undefined") {
          return !!this.opts.map;
        }
        return this.previous().length > 0;
      }
      isSourcesContent() {
        if (typeof this.mapOpts.sourcesContent !== "undefined") {
          return this.mapOpts.sourcesContent;
        }
        if (this.previous().length) {
          return this.previous().some((i) => i.withContent());
        }
        return true;
      }
      outputFile() {
        if (this.opts.to) {
          return this.path(this.opts.to);
        } else if (this.opts.from) {
          return this.path(this.opts.from);
        } else {
          return "to.css";
        }
      }
      path(file) {
        if (this.mapOpts.absolute) return file;
        if (file.charCodeAt(0) === 60) return file;
        if (/^\w+:\/\//.test(file)) return file;
        let cached = this.memoizedPaths.get(file);
        if (cached) return cached;
        let from = this.opts.to ? dirname(this.opts.to) : ".";
        if (typeof this.mapOpts.annotation === "string") {
          from = dirname(resolve(from, this.mapOpts.annotation));
        }
        let path5 = relative(from, file);
        this.memoizedPaths.set(file, path5);
        return path5;
      }
      previous() {
        if (!this.previousMaps) {
          this.previousMaps = [];
          if (this.root) {
            this.root.walk((node) => {
              if (node.source && node.source.input.map) {
                let map = node.source.input.map;
                if (!this.previousMaps.includes(map)) {
                  this.previousMaps.push(map);
                }
              }
            });
          } else {
            let input = new Input2(this.originalCSS, this.opts);
            if (input.map) this.previousMaps.push(input.map);
          }
        }
        return this.previousMaps;
      }
      setSourcesContent() {
        let already = {};
        if (this.root) {
          this.root.walk((node) => {
            if (node.source) {
              let from = node.source.input.from;
              if (from && !already[from]) {
                already[from] = true;
                let fromUrl = this.usesFileUrls ? this.toFileUrl(from) : this.toUrl(this.path(from));
                this.map.setSourceContent(fromUrl, node.source.input.css);
              }
            }
          });
        } else if (this.css) {
          let from = this.opts.from ? this.toUrl(this.path(this.opts.from)) : "<no source>";
          this.map.setSourceContent(from, this.css);
        }
      }
      sourcePath(node) {
        if (this.mapOpts.from) {
          return this.toUrl(this.mapOpts.from);
        } else if (this.usesFileUrls) {
          return this.toFileUrl(node.source.input.from);
        } else {
          return this.toUrl(this.path(node.source.input.from));
        }
      }
      toBase64(str) {
        if (Buffer) {
          return Buffer.from(str).toString("base64");
        } else {
          return window.btoa(unescape(encodeURIComponent(str)));
        }
      }
      toFileUrl(path5) {
        let cached = this.memoizedFileURLs.get(path5);
        if (cached) return cached;
        if (pathToFileURL) {
          let fileURL = pathToFileURL(path5).toString();
          this.memoizedFileURLs.set(path5, fileURL);
          return fileURL;
        } else {
          throw new Error(
            "`map.absolute` option is not available in this PostCSS build"
          );
        }
      }
      toUrl(path5) {
        let cached = this.memoizedURLs.get(path5);
        if (cached) return cached;
        if (sep === "\\") {
          path5 = path5.replace(/\\/g, "/");
        }
        let url = encodeURI(path5).replace(/[#?]/g, encodeURIComponent);
        this.memoizedURLs.set(path5, url);
        return url;
      }
    };
    module2.exports = MapGenerator;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/parser.js
var require_parser = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/parser.js"(exports2, module2) {
    "use strict";
    var AtRule2 = require_at_rule();
    var Comment2 = require_comment();
    var Declaration2 = require_declaration();
    var Root2 = require_root();
    var Rule2 = require_rule();
    var tokenizer = require_tokenize();
    var SAFE_COMMENT_NEIGHBOR = {
      empty: true,
      space: true
    };
    function findLastWithPosition(tokens) {
      for (let i = tokens.length - 1; i >= 0; i--) {
        let token = tokens[i];
        let pos = token[3] || token[2];
        if (pos) return pos;
      }
    }
    var Parser = class {
      constructor(input) {
        this.input = input;
        this.root = new Root2();
        this.current = this.root;
        this.spaces = "";
        this.semicolon = false;
        this.createTokenizer();
        this.root.source = { input, start: { column: 1, line: 1, offset: 0 } };
      }
      atrule(token) {
        let node = new AtRule2();
        node.name = token[1].slice(1);
        if (node.name === "") {
          this.unnamedAtrule(node, token);
        }
        this.init(node, token[2]);
        let type;
        let prev;
        let shift;
        let last = false;
        let open = false;
        let params = [];
        let brackets = [];
        while (!this.tokenizer.endOfFile()) {
          token = this.tokenizer.nextToken();
          type = token[0];
          if (type === "(" || type === "[") {
            brackets.push(type === "(" ? ")" : "]");
          } else if (type === "{" && brackets.length > 0) {
            brackets.push("}");
          } else if (type === brackets[brackets.length - 1]) {
            brackets.pop();
          }
          if (brackets.length === 0) {
            if (type === ";") {
              node.source.end = this.getPosition(token[2]);
              node.source.end.offset++;
              this.semicolon = true;
              break;
            } else if (type === "{") {
              open = true;
              break;
            } else if (type === "}") {
              if (params.length > 0) {
                shift = params.length - 1;
                prev = params[shift];
                while (prev && prev[0] === "space") {
                  prev = params[--shift];
                }
                if (prev) {
                  node.source.end = this.getPosition(prev[3] || prev[2]);
                  node.source.end.offset++;
                }
              }
              this.end(token);
              break;
            } else {
              params.push(token);
            }
          } else {
            params.push(token);
          }
          if (this.tokenizer.endOfFile()) {
            last = true;
            break;
          }
        }
        node.raws.between = this.spacesAndCommentsFromEnd(params);
        if (params.length) {
          node.raws.afterName = this.spacesAndCommentsFromStart(params);
          this.raw(node, "params", params);
          if (last) {
            token = params[params.length - 1];
            node.source.end = this.getPosition(token[3] || token[2]);
            node.source.end.offset++;
            this.spaces = node.raws.between;
            node.raws.between = "";
          }
        } else {
          node.raws.afterName = "";
          node.params = "";
        }
        if (open) {
          node.nodes = [];
          this.current = node;
        }
      }
      checkMissedSemicolon(tokens) {
        let colon = this.colon(tokens);
        if (colon === false) return;
        let founded = 0;
        let token;
        for (let j = colon - 1; j >= 0; j--) {
          token = tokens[j];
          if (token[0] !== "space") {
            founded += 1;
            if (founded === 2) break;
          }
        }
        throw this.input.error(
          "Missed semicolon",
          token[0] === "word" ? token[3] + 1 : token[2]
        );
      }
      colon(tokens) {
        let brackets = 0;
        let prev, token, type;
        for (let [i, element] of tokens.entries()) {
          token = element;
          type = token[0];
          if (type === "(") {
            brackets += 1;
          }
          if (type === ")") {
            brackets -= 1;
          }
          if (brackets === 0 && type === ":") {
            if (!prev) {
              this.doubleColon(token);
            } else if (prev[0] === "word" && prev[1] === "progid") {
              continue;
            } else {
              return i;
            }
          }
          prev = token;
        }
        return false;
      }
      comment(token) {
        let node = new Comment2();
        this.init(node, token[2]);
        node.source.end = this.getPosition(token[3] || token[2]);
        node.source.end.offset++;
        let text = token[1].slice(2, -2);
        if (/^\s*$/.test(text)) {
          node.text = "";
          node.raws.left = text;
          node.raws.right = "";
        } else {
          let match = text.match(/^(\s*)([^]*\S)(\s*)$/);
          node.text = match[2];
          node.raws.left = match[1];
          node.raws.right = match[3];
        }
      }
      createTokenizer() {
        this.tokenizer = tokenizer(this.input);
      }
      decl(tokens, customProperty) {
        let node = new Declaration2();
        this.init(node, tokens[0][2]);
        let last = tokens[tokens.length - 1];
        if (last[0] === ";") {
          this.semicolon = true;
          tokens.pop();
        }
        node.source.end = this.getPosition(
          last[3] || last[2] || findLastWithPosition(tokens)
        );
        node.source.end.offset++;
        while (tokens[0][0] !== "word") {
          if (tokens.length === 1) this.unknownWord(tokens);
          node.raws.before += tokens.shift()[1];
        }
        node.source.start = this.getPosition(tokens[0][2]);
        node.prop = "";
        while (tokens.length) {
          let type = tokens[0][0];
          if (type === ":" || type === "space" || type === "comment") {
            break;
          }
          node.prop += tokens.shift()[1];
        }
        node.raws.between = "";
        let token;
        while (tokens.length) {
          token = tokens.shift();
          if (token[0] === ":") {
            node.raws.between += token[1];
            break;
          } else {
            if (token[0] === "word" && /\w/.test(token[1])) {
              this.unknownWord([token]);
            }
            node.raws.between += token[1];
          }
        }
        if (node.prop[0] === "_" || node.prop[0] === "*") {
          node.raws.before += node.prop[0];
          node.prop = node.prop.slice(1);
        }
        let firstSpaces = [];
        let next;
        while (tokens.length) {
          next = tokens[0][0];
          if (next !== "space" && next !== "comment") break;
          firstSpaces.push(tokens.shift());
        }
        this.precheckMissedSemicolon(tokens);
        for (let i = tokens.length - 1; i >= 0; i--) {
          token = tokens[i];
          if (token[1].toLowerCase() === "!important") {
            node.important = true;
            let string = this.stringFrom(tokens, i);
            string = this.spacesFromEnd(tokens) + string;
            if (string !== " !important") node.raws.important = string;
            break;
          } else if (token[1].toLowerCase() === "important") {
            let cache = tokens.slice(0);
            let str = "";
            for (let j = i; j > 0; j--) {
              let type = cache[j][0];
              if (str.trim().startsWith("!") && type !== "space") {
                break;
              }
              str = cache.pop()[1] + str;
            }
            if (str.trim().startsWith("!")) {
              node.important = true;
              node.raws.important = str;
              tokens = cache;
            }
          }
          if (token[0] !== "space" && token[0] !== "comment") {
            break;
          }
        }
        let hasWord = tokens.some((i) => i[0] !== "space" && i[0] !== "comment");
        if (hasWord) {
          node.raws.between += firstSpaces.map((i) => i[1]).join("");
          firstSpaces = [];
        }
        this.raw(node, "value", firstSpaces.concat(tokens), customProperty);
        if (node.value.includes(":") && !customProperty) {
          this.checkMissedSemicolon(tokens);
        }
      }
      doubleColon(token) {
        throw this.input.error(
          "Double colon",
          { offset: token[2] },
          { offset: token[2] + token[1].length }
        );
      }
      emptyRule(token) {
        let node = new Rule2();
        this.init(node, token[2]);
        node.selector = "";
        node.raws.between = "";
        this.current = node;
      }
      end(token) {
        if (this.current.nodes && this.current.nodes.length) {
          this.current.raws.semicolon = this.semicolon;
        }
        this.semicolon = false;
        this.current.raws.after = (this.current.raws.after || "") + this.spaces;
        this.spaces = "";
        if (this.current.parent) {
          this.current.source.end = this.getPosition(token[2]);
          this.current.source.end.offset++;
          this.current = this.current.parent;
        } else {
          this.unexpectedClose(token);
        }
      }
      endFile() {
        if (this.current.parent) this.unclosedBlock();
        if (this.current.nodes && this.current.nodes.length) {
          this.current.raws.semicolon = this.semicolon;
        }
        this.current.raws.after = (this.current.raws.after || "") + this.spaces;
        this.root.source.end = this.getPosition(this.tokenizer.position());
      }
      freeSemicolon(token) {
        this.spaces += token[1];
        if (this.current.nodes) {
          let prev = this.current.nodes[this.current.nodes.length - 1];
          if (prev && prev.type === "rule" && !prev.raws.ownSemicolon) {
            prev.raws.ownSemicolon = this.spaces;
            this.spaces = "";
            prev.source.end = this.getPosition(token[2]);
            prev.source.end.offset += prev.raws.ownSemicolon.length;
          }
        }
      }
      // Helpers
      getPosition(offset) {
        let pos = this.input.fromOffset(offset);
        return {
          column: pos.col,
          line: pos.line,
          offset
        };
      }
      init(node, offset) {
        this.current.push(node);
        node.source = {
          input: this.input,
          start: this.getPosition(offset)
        };
        node.raws.before = this.spaces;
        this.spaces = "";
        if (node.type !== "comment") this.semicolon = false;
      }
      other(start) {
        let end = false;
        let type = null;
        let colon = false;
        let bracket = null;
        let brackets = [];
        let customProperty = start[1].startsWith("--");
        let tokens = [];
        let token = start;
        while (token) {
          type = token[0];
          tokens.push(token);
          if (type === "(" || type === "[") {
            if (!bracket) bracket = token;
            brackets.push(type === "(" ? ")" : "]");
          } else if (customProperty && colon && type === "{") {
            if (!bracket) bracket = token;
            brackets.push("}");
          } else if (brackets.length === 0) {
            if (type === ";") {
              if (colon) {
                this.decl(tokens, customProperty);
                return;
              } else {
                break;
              }
            } else if (type === "{") {
              this.rule(tokens);
              return;
            } else if (type === "}") {
              this.tokenizer.back(tokens.pop());
              end = true;
              break;
            } else if (type === ":") {
              colon = true;
            }
          } else if (type === brackets[brackets.length - 1]) {
            brackets.pop();
            if (brackets.length === 0) bracket = null;
          }
          token = this.tokenizer.nextToken();
        }
        if (this.tokenizer.endOfFile()) end = true;
        if (brackets.length > 0) this.unclosedBracket(bracket);
        if (end && colon) {
          if (!customProperty) {
            while (tokens.length) {
              token = tokens[tokens.length - 1][0];
              if (token !== "space" && token !== "comment") break;
              this.tokenizer.back(tokens.pop());
            }
          }
          this.decl(tokens, customProperty);
        } else {
          this.unknownWord(tokens);
        }
      }
      parse() {
        let token;
        while (!this.tokenizer.endOfFile()) {
          token = this.tokenizer.nextToken();
          switch (token[0]) {
            case "space":
              this.spaces += token[1];
              break;
            case ";":
              this.freeSemicolon(token);
              break;
            case "}":
              this.end(token);
              break;
            case "comment":
              this.comment(token);
              break;
            case "at-word":
              this.atrule(token);
              break;
            case "{":
              this.emptyRule(token);
              break;
            default:
              this.other(token);
              break;
          }
        }
        this.endFile();
      }
      precheckMissedSemicolon() {
      }
      raw(node, prop, tokens, customProperty) {
        let token, type;
        let length = tokens.length;
        let value = "";
        let clean = true;
        let next, prev;
        for (let i = 0; i < length; i += 1) {
          token = tokens[i];
          type = token[0];
          if (type === "space" && i === length - 1 && !customProperty) {
            clean = false;
          } else if (type === "comment") {
            prev = tokens[i - 1] ? tokens[i - 1][0] : "empty";
            next = tokens[i + 1] ? tokens[i + 1][0] : "empty";
            if (!SAFE_COMMENT_NEIGHBOR[prev] && !SAFE_COMMENT_NEIGHBOR[next]) {
              if (value.slice(-1) === ",") {
                clean = false;
              } else {
                value += token[1];
              }
            } else {
              clean = false;
            }
          } else {
            value += token[1];
          }
        }
        if (!clean) {
          let raw = tokens.reduce((all, i) => all + i[1], "");
          node.raws[prop] = { raw, value };
        }
        node[prop] = value;
      }
      rule(tokens) {
        tokens.pop();
        let node = new Rule2();
        this.init(node, tokens[0][2]);
        node.raws.between = this.spacesAndCommentsFromEnd(tokens);
        this.raw(node, "selector", tokens);
        this.current = node;
      }
      spacesAndCommentsFromEnd(tokens) {
        let lastTokenType;
        let spaces = "";
        while (tokens.length) {
          lastTokenType = tokens[tokens.length - 1][0];
          if (lastTokenType !== "space" && lastTokenType !== "comment") break;
          spaces = tokens.pop()[1] + spaces;
        }
        return spaces;
      }
      // Errors
      spacesAndCommentsFromStart(tokens) {
        let next;
        let spaces = "";
        while (tokens.length) {
          next = tokens[0][0];
          if (next !== "space" && next !== "comment") break;
          spaces += tokens.shift()[1];
        }
        return spaces;
      }
      spacesFromEnd(tokens) {
        let lastTokenType;
        let spaces = "";
        while (tokens.length) {
          lastTokenType = tokens[tokens.length - 1][0];
          if (lastTokenType !== "space") break;
          spaces = tokens.pop()[1] + spaces;
        }
        return spaces;
      }
      stringFrom(tokens, from) {
        let result = "";
        for (let i = from; i < tokens.length; i++) {
          result += tokens[i][1];
        }
        tokens.splice(from, tokens.length - from);
        return result;
      }
      unclosedBlock() {
        let pos = this.current.source.start;
        throw this.input.error("Unclosed block", pos.line, pos.column);
      }
      unclosedBracket(bracket) {
        throw this.input.error(
          "Unclosed bracket",
          { offset: bracket[2] },
          { offset: bracket[2] + 1 }
        );
      }
      unexpectedClose(token) {
        throw this.input.error(
          "Unexpected }",
          { offset: token[2] },
          { offset: token[2] + 1 }
        );
      }
      unknownWord(tokens) {
        throw this.input.error(
          "Unknown word " + tokens[0][1],
          { offset: tokens[0][2] },
          { offset: tokens[0][2] + tokens[0][1].length }
        );
      }
      unnamedAtrule(node, token) {
        throw this.input.error(
          "At-rule without name",
          { offset: token[2] },
          { offset: token[2] + token[1].length }
        );
      }
    };
    module2.exports = Parser;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/parse.js
var require_parse = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/parse.js"(exports2, module2) {
    "use strict";
    var Container2 = require_container();
    var Input2 = require_input();
    var Parser = require_parser();
    function parse2(css, opts) {
      let input = new Input2(css, opts);
      let parser = new Parser(input);
      try {
        parser.parse();
      } catch (e) {
        if (process.env.NODE_ENV !== "production") {
          if (e.name === "CssSyntaxError" && opts && opts.from) {
            if (/\.scss$/i.test(opts.from)) {
              e.message += "\nYou tried to parse SCSS with the standard CSS parser; try again with the postcss-scss parser";
            } else if (/\.sass/i.test(opts.from)) {
              e.message += "\nYou tried to parse Sass with the standard CSS parser; try again with the postcss-sass parser";
            } else if (/\.less$/i.test(opts.from)) {
              e.message += "\nYou tried to parse Less with the standard CSS parser; try again with the postcss-less parser";
            }
          }
        }
        throw e;
      }
      return parser.root;
    }
    module2.exports = parse2;
    parse2.default = parse2;
    Container2.registerParse(parse2);
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/warning.js
var require_warning = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/warning.js"(exports2, module2) {
    "use strict";
    var Warning2 = class {
      constructor(text, opts = {}) {
        this.type = "warning";
        this.text = text;
        if (opts.node && opts.node.source) {
          let range = opts.node.rangeBy(opts);
          this.line = range.start.line;
          this.column = range.start.column;
          this.endLine = range.end.line;
          this.endColumn = range.end.column;
        }
        for (let opt in opts) this[opt] = opts[opt];
      }
      toString() {
        if (this.node) {
          return this.node.error(this.text, {
            index: this.index,
            plugin: this.plugin,
            word: this.word
          }).message;
        }
        if (this.plugin) {
          return this.plugin + ": " + this.text;
        }
        return this.text;
      }
    };
    module2.exports = Warning2;
    Warning2.default = Warning2;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/result.js
var require_result = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/result.js"(exports2, module2) {
    "use strict";
    var Warning2 = require_warning();
    var Result2 = class {
      get content() {
        return this.css;
      }
      constructor(processor, root2, opts) {
        this.processor = processor;
        this.messages = [];
        this.root = root2;
        this.opts = opts;
        this.css = "";
        this.map = void 0;
      }
      toString() {
        return this.css;
      }
      warn(text, opts = {}) {
        if (!opts.plugin) {
          if (this.lastPlugin && this.lastPlugin.postcssPlugin) {
            opts.plugin = this.lastPlugin.postcssPlugin;
          }
        }
        let warning = new Warning2(text, opts);
        this.messages.push(warning);
        return warning;
      }
      warnings() {
        return this.messages.filter((i) => i.type === "warning");
      }
    };
    module2.exports = Result2;
    Result2.default = Result2;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/warn-once.js
var require_warn_once = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/warn-once.js"(exports2, module2) {
    "use strict";
    var printed = {};
    module2.exports = function warnOnce(message) {
      if (printed[message]) return;
      printed[message] = true;
      if (typeof console !== "undefined" && console.warn) {
        console.warn(message);
      }
    };
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/lazy-result.js
var require_lazy_result = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/lazy-result.js"(exports2, module2) {
    "use strict";
    var Container2 = require_container();
    var Document2 = require_document();
    var MapGenerator = require_map_generator();
    var parse2 = require_parse();
    var Result2 = require_result();
    var Root2 = require_root();
    var stringify2 = require_stringify();
    var { isClean, my } = require_symbols();
    var warnOnce = require_warn_once();
    var TYPE_TO_CLASS_NAME = {
      atrule: "AtRule",
      comment: "Comment",
      decl: "Declaration",
      document: "Document",
      root: "Root",
      rule: "Rule"
    };
    var PLUGIN_PROPS = {
      AtRule: true,
      AtRuleExit: true,
      Comment: true,
      CommentExit: true,
      Declaration: true,
      DeclarationExit: true,
      Document: true,
      DocumentExit: true,
      Once: true,
      OnceExit: true,
      postcssPlugin: true,
      prepare: true,
      Root: true,
      RootExit: true,
      Rule: true,
      RuleExit: true
    };
    var NOT_VISITORS = {
      Once: true,
      postcssPlugin: true,
      prepare: true
    };
    var CHILDREN = 0;
    function isPromise(obj) {
      return typeof obj === "object" && typeof obj.then === "function";
    }
    function getEvents(node) {
      let key = false;
      let type = TYPE_TO_CLASS_NAME[node.type];
      if (node.type === "decl") {
        key = node.prop.toLowerCase();
      } else if (node.type === "atrule") {
        key = node.name.toLowerCase();
      }
      if (key && node.append) {
        return [
          type,
          type + "-" + key,
          CHILDREN,
          type + "Exit",
          type + "Exit-" + key
        ];
      } else if (key) {
        return [type, type + "-" + key, type + "Exit", type + "Exit-" + key];
      } else if (node.append) {
        return [type, CHILDREN, type + "Exit"];
      } else {
        return [type, type + "Exit"];
      }
    }
    function toStack(node) {
      let events;
      if (node.type === "document") {
        events = ["Document", CHILDREN, "DocumentExit"];
      } else if (node.type === "root") {
        events = ["Root", CHILDREN, "RootExit"];
      } else {
        events = getEvents(node);
      }
      return {
        eventIndex: 0,
        events,
        iterator: 0,
        node,
        visitorIndex: 0,
        visitors: []
      };
    }
    function cleanMarks(node) {
      node[isClean] = false;
      if (node.nodes) node.nodes.forEach((i) => cleanMarks(i));
      return node;
    }
    var postcss2 = {};
    var LazyResult = class _LazyResult {
      get content() {
        return this.stringify().content;
      }
      get css() {
        return this.stringify().css;
      }
      get map() {
        return this.stringify().map;
      }
      get messages() {
        return this.sync().messages;
      }
      get opts() {
        return this.result.opts;
      }
      get processor() {
        return this.result.processor;
      }
      get root() {
        return this.sync().root;
      }
      get [Symbol.toStringTag]() {
        return "LazyResult";
      }
      constructor(processor, css, opts) {
        this.stringified = false;
        this.processed = false;
        let root2;
        if (typeof css === "object" && css !== null && (css.type === "root" || css.type === "document")) {
          root2 = cleanMarks(css);
        } else if (css instanceof _LazyResult || css instanceof Result2) {
          root2 = cleanMarks(css.root);
          if (css.map) {
            if (typeof opts.map === "undefined") opts.map = {};
            if (!opts.map.inline) opts.map.inline = false;
            opts.map.prev = css.map;
          }
        } else {
          let parser = parse2;
          if (opts.syntax) parser = opts.syntax.parse;
          if (opts.parser) parser = opts.parser;
          if (parser.parse) parser = parser.parse;
          try {
            root2 = parser(css, opts);
          } catch (error) {
            this.processed = true;
            this.error = error;
          }
          if (root2 && !root2[my]) {
            Container2.rebuild(root2);
          }
        }
        this.result = new Result2(processor, root2, opts);
        this.helpers = { ...postcss2, postcss: postcss2, result: this.result };
        this.plugins = this.processor.plugins.map((plugin2) => {
          if (typeof plugin2 === "object" && plugin2.prepare) {
            return { ...plugin2, ...plugin2.prepare(this.result) };
          } else {
            return plugin2;
          }
        });
      }
      async() {
        if (this.error) return Promise.reject(this.error);
        if (this.processed) return Promise.resolve(this.result);
        if (!this.processing) {
          this.processing = this.runAsync();
        }
        return this.processing;
      }
      catch(onRejected) {
        return this.async().catch(onRejected);
      }
      finally(onFinally) {
        return this.async().then(onFinally, onFinally);
      }
      getAsyncError() {
        throw new Error("Use process(css).then(cb) to work with async plugins");
      }
      handleError(error, node) {
        let plugin2 = this.result.lastPlugin;
        try {
          if (node) node.addToError(error);
          this.error = error;
          if (error.name === "CssSyntaxError" && !error.plugin) {
            error.plugin = plugin2.postcssPlugin;
            error.setMessage();
          } else if (plugin2.postcssVersion) {
            if (process.env.NODE_ENV !== "production") {
              let pluginName = plugin2.postcssPlugin;
              let pluginVer = plugin2.postcssVersion;
              let runtimeVer = this.result.processor.version;
              let a = pluginVer.split(".");
              let b = runtimeVer.split(".");
              if (a[0] !== b[0] || parseInt(a[1]) > parseInt(b[1])) {
                console.error(
                  "Unknown error from PostCSS plugin. Your current PostCSS version is " + runtimeVer + ", but " + pluginName + " uses " + pluginVer + ". Perhaps this is the source of the error below."
                );
              }
            }
          }
        } catch (err) {
          if (console && console.error) console.error(err);
        }
        return error;
      }
      prepareVisitors() {
        this.listeners = {};
        let add = (plugin2, type, cb) => {
          if (!this.listeners[type]) this.listeners[type] = [];
          this.listeners[type].push([plugin2, cb]);
        };
        for (let plugin2 of this.plugins) {
          if (typeof plugin2 === "object") {
            for (let event in plugin2) {
              if (!PLUGIN_PROPS[event] && /^[A-Z]/.test(event)) {
                throw new Error(
                  `Unknown event ${event} in ${plugin2.postcssPlugin}. Try to update PostCSS (${this.processor.version} now).`
                );
              }
              if (!NOT_VISITORS[event]) {
                if (typeof plugin2[event] === "object") {
                  for (let filter in plugin2[event]) {
                    if (filter === "*") {
                      add(plugin2, event, plugin2[event][filter]);
                    } else {
                      add(
                        plugin2,
                        event + "-" + filter.toLowerCase(),
                        plugin2[event][filter]
                      );
                    }
                  }
                } else if (typeof plugin2[event] === "function") {
                  add(plugin2, event, plugin2[event]);
                }
              }
            }
          }
        }
        this.hasListener = Object.keys(this.listeners).length > 0;
      }
      async runAsync() {
        this.plugin = 0;
        for (let i = 0; i < this.plugins.length; i++) {
          let plugin2 = this.plugins[i];
          let promise = this.runOnRoot(plugin2);
          if (isPromise(promise)) {
            try {
              await promise;
            } catch (error) {
              throw this.handleError(error);
            }
          }
        }
        this.prepareVisitors();
        if (this.hasListener) {
          let root2 = this.result.root;
          while (!root2[isClean]) {
            root2[isClean] = true;
            let stack = [toStack(root2)];
            while (stack.length > 0) {
              let promise = this.visitTick(stack);
              if (isPromise(promise)) {
                try {
                  await promise;
                } catch (e) {
                  let node = stack[stack.length - 1].node;
                  throw this.handleError(e, node);
                }
              }
            }
          }
          if (this.listeners.OnceExit) {
            for (let [plugin2, visitor] of this.listeners.OnceExit) {
              this.result.lastPlugin = plugin2;
              try {
                if (root2.type === "document") {
                  let roots = root2.nodes.map(
                    (subRoot) => visitor(subRoot, this.helpers)
                  );
                  await Promise.all(roots);
                } else {
                  await visitor(root2, this.helpers);
                }
              } catch (e) {
                throw this.handleError(e);
              }
            }
          }
        }
        this.processed = true;
        return this.stringify();
      }
      runOnRoot(plugin2) {
        this.result.lastPlugin = plugin2;
        try {
          if (typeof plugin2 === "object" && plugin2.Once) {
            if (this.result.root.type === "document") {
              let roots = this.result.root.nodes.map(
                (root2) => plugin2.Once(root2, this.helpers)
              );
              if (isPromise(roots[0])) {
                return Promise.all(roots);
              }
              return roots;
            }
            return plugin2.Once(this.result.root, this.helpers);
          } else if (typeof plugin2 === "function") {
            return plugin2(this.result.root, this.result);
          }
        } catch (error) {
          throw this.handleError(error);
        }
      }
      stringify() {
        if (this.error) throw this.error;
        if (this.stringified) return this.result;
        this.stringified = true;
        this.sync();
        let opts = this.result.opts;
        let str = stringify2;
        if (opts.syntax) str = opts.syntax.stringify;
        if (opts.stringifier) str = opts.stringifier;
        if (str.stringify) str = str.stringify;
        let map = new MapGenerator(str, this.result.root, this.result.opts);
        let data = map.generate();
        this.result.css = data[0];
        this.result.map = data[1];
        return this.result;
      }
      sync() {
        if (this.error) throw this.error;
        if (this.processed) return this.result;
        this.processed = true;
        if (this.processing) {
          throw this.getAsyncError();
        }
        for (let plugin2 of this.plugins) {
          let promise = this.runOnRoot(plugin2);
          if (isPromise(promise)) {
            throw this.getAsyncError();
          }
        }
        this.prepareVisitors();
        if (this.hasListener) {
          let root2 = this.result.root;
          while (!root2[isClean]) {
            root2[isClean] = true;
            this.walkSync(root2);
          }
          if (this.listeners.OnceExit) {
            if (root2.type === "document") {
              for (let subRoot of root2.nodes) {
                this.visitSync(this.listeners.OnceExit, subRoot);
              }
            } else {
              this.visitSync(this.listeners.OnceExit, root2);
            }
          }
        }
        return this.result;
      }
      then(onFulfilled, onRejected) {
        if (process.env.NODE_ENV !== "production") {
          if (!("from" in this.opts)) {
            warnOnce(
              "Without `from` option PostCSS could generate wrong source map and will not find Browserslist config. Set it to CSS file path or to `undefined` to prevent this warning."
            );
          }
        }
        return this.async().then(onFulfilled, onRejected);
      }
      toString() {
        return this.css;
      }
      visitSync(visitors, node) {
        for (let [plugin2, visitor] of visitors) {
          this.result.lastPlugin = plugin2;
          let promise;
          try {
            promise = visitor(node, this.helpers);
          } catch (e) {
            throw this.handleError(e, node.proxyOf);
          }
          if (node.type !== "root" && node.type !== "document" && !node.parent) {
            return true;
          }
          if (isPromise(promise)) {
            throw this.getAsyncError();
          }
        }
      }
      visitTick(stack) {
        let visit = stack[stack.length - 1];
        let { node, visitors } = visit;
        if (node.type !== "root" && node.type !== "document" && !node.parent) {
          stack.pop();
          return;
        }
        if (visitors.length > 0 && visit.visitorIndex < visitors.length) {
          let [plugin2, visitor] = visitors[visit.visitorIndex];
          visit.visitorIndex += 1;
          if (visit.visitorIndex === visitors.length) {
            visit.visitors = [];
            visit.visitorIndex = 0;
          }
          this.result.lastPlugin = plugin2;
          try {
            return visitor(node.toProxy(), this.helpers);
          } catch (e) {
            throw this.handleError(e, node);
          }
        }
        if (visit.iterator !== 0) {
          let iterator = visit.iterator;
          let child;
          while (child = node.nodes[node.indexes[iterator]]) {
            node.indexes[iterator] += 1;
            if (!child[isClean]) {
              child[isClean] = true;
              stack.push(toStack(child));
              return;
            }
          }
          visit.iterator = 0;
          delete node.indexes[iterator];
        }
        let events = visit.events;
        while (visit.eventIndex < events.length) {
          let event = events[visit.eventIndex];
          visit.eventIndex += 1;
          if (event === CHILDREN) {
            if (node.nodes && node.nodes.length) {
              node[isClean] = true;
              visit.iterator = node.getIterator();
            }
            return;
          } else if (this.listeners[event]) {
            visit.visitors = this.listeners[event];
            return;
          }
        }
        stack.pop();
      }
      walkSync(node) {
        node[isClean] = true;
        let events = getEvents(node);
        for (let event of events) {
          if (event === CHILDREN) {
            if (node.nodes) {
              node.each((child) => {
                if (!child[isClean]) this.walkSync(child);
              });
            }
          } else {
            let visitors = this.listeners[event];
            if (visitors) {
              if (this.visitSync(visitors, node.toProxy())) return;
            }
          }
        }
      }
      warnings() {
        return this.sync().warnings();
      }
    };
    LazyResult.registerPostcss = (dependant) => {
      postcss2 = dependant;
    };
    module2.exports = LazyResult;
    LazyResult.default = LazyResult;
    Root2.registerLazyResult(LazyResult);
    Document2.registerLazyResult(LazyResult);
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/no-work-result.js
var require_no_work_result = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/no-work-result.js"(exports2, module2) {
    "use strict";
    var MapGenerator = require_map_generator();
    var parse2 = require_parse();
    var Result2 = require_result();
    var stringify2 = require_stringify();
    var warnOnce = require_warn_once();
    var NoWorkResult = class {
      get content() {
        return this.result.css;
      }
      get css() {
        return this.result.css;
      }
      get map() {
        return this.result.map;
      }
      get messages() {
        return [];
      }
      get opts() {
        return this.result.opts;
      }
      get processor() {
        return this.result.processor;
      }
      get root() {
        if (this._root) {
          return this._root;
        }
        let root2;
        let parser = parse2;
        try {
          root2 = parser(this._css, this._opts);
        } catch (error) {
          this.error = error;
        }
        if (this.error) {
          throw this.error;
        } else {
          this._root = root2;
          return root2;
        }
      }
      get [Symbol.toStringTag]() {
        return "NoWorkResult";
      }
      constructor(processor, css, opts) {
        css = css.toString();
        this.stringified = false;
        this._processor = processor;
        this._css = css;
        this._opts = opts;
        this._map = void 0;
        let root2;
        let str = stringify2;
        this.result = new Result2(this._processor, root2, this._opts);
        this.result.css = css;
        let self = this;
        Object.defineProperty(this.result, "root", {
          get() {
            return self.root;
          }
        });
        let map = new MapGenerator(str, root2, this._opts, css);
        if (map.isMap()) {
          let [generatedCSS, generatedMap] = map.generate();
          if (generatedCSS) {
            this.result.css = generatedCSS;
          }
          if (generatedMap) {
            this.result.map = generatedMap;
          }
        } else {
          map.clearAnnotation();
          this.result.css = map.css;
        }
      }
      async() {
        if (this.error) return Promise.reject(this.error);
        return Promise.resolve(this.result);
      }
      catch(onRejected) {
        return this.async().catch(onRejected);
      }
      finally(onFinally) {
        return this.async().then(onFinally, onFinally);
      }
      sync() {
        if (this.error) throw this.error;
        return this.result;
      }
      then(onFulfilled, onRejected) {
        if (process.env.NODE_ENV !== "production") {
          if (!("from" in this._opts)) {
            warnOnce(
              "Without `from` option PostCSS could generate wrong source map and will not find Browserslist config. Set it to CSS file path or to `undefined` to prevent this warning."
            );
          }
        }
        return this.async().then(onFulfilled, onRejected);
      }
      toString() {
        return this._css;
      }
      warnings() {
        return [];
      }
    };
    module2.exports = NoWorkResult;
    NoWorkResult.default = NoWorkResult;
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/processor.js
var require_processor = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/processor.js"(exports2, module2) {
    "use strict";
    var Document2 = require_document();
    var LazyResult = require_lazy_result();
    var NoWorkResult = require_no_work_result();
    var Root2 = require_root();
    var Processor2 = class {
      constructor(plugins = []) {
        this.version = "8.5.6";
        this.plugins = this.normalize(plugins);
      }
      normalize(plugins) {
        let normalized = [];
        for (let i of plugins) {
          if (i.postcss === true) {
            i = i();
          } else if (i.postcss) {
            i = i.postcss;
          }
          if (typeof i === "object" && Array.isArray(i.plugins)) {
            normalized = normalized.concat(i.plugins);
          } else if (typeof i === "object" && i.postcssPlugin) {
            normalized.push(i);
          } else if (typeof i === "function") {
            normalized.push(i);
          } else if (typeof i === "object" && (i.parse || i.stringify)) {
            if (process.env.NODE_ENV !== "production") {
              throw new Error(
                "PostCSS syntaxes cannot be used as plugins. Instead, please use one of the syntax/parser/stringifier options as outlined in your PostCSS runner documentation."
              );
            }
          } else {
            throw new Error(i + " is not a PostCSS plugin");
          }
        }
        return normalized;
      }
      process(css, opts = {}) {
        if (!this.plugins.length && !opts.parser && !opts.stringifier && !opts.syntax) {
          return new NoWorkResult(this, css, opts);
        } else {
          return new LazyResult(this, css, opts);
        }
      }
      use(plugin2) {
        this.plugins = this.plugins.concat(this.normalize([plugin2]));
        return this;
      }
    };
    module2.exports = Processor2;
    Processor2.default = Processor2;
    Root2.registerProcessor(Processor2);
    Document2.registerProcessor(Processor2);
  }
});

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/postcss.js
var require_postcss = __commonJS({
  "tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/postcss.js"(exports2, module2) {
    "use strict";
    var AtRule2 = require_at_rule();
    var Comment2 = require_comment();
    var Container2 = require_container();
    var CssSyntaxError2 = require_css_syntax_error();
    var Declaration2 = require_declaration();
    var Document2 = require_document();
    var fromJSON2 = require_fromJSON();
    var Input2 = require_input();
    var LazyResult = require_lazy_result();
    var list2 = require_list();
    var Node2 = require_node();
    var parse2 = require_parse();
    var Processor2 = require_processor();
    var Result2 = require_result();
    var Root2 = require_root();
    var Rule2 = require_rule();
    var stringify2 = require_stringify();
    var Warning2 = require_warning();
    function postcss2(...plugins) {
      if (plugins.length === 1 && Array.isArray(plugins[0])) {
        plugins = plugins[0];
      }
      return new Processor2(plugins);
    }
    postcss2.plugin = function plugin2(name, initializer) {
      let warningPrinted = false;
      function creator(...args) {
        if (console && console.warn && !warningPrinted) {
          warningPrinted = true;
          console.warn(
            name + ": postcss.plugin was deprecated. Migration guide:\nhttps://evilmartians.com/chronicles/postcss-8-plugin-migration"
          );
          if (process.env.LANG && process.env.LANG.startsWith("cn")) {
            console.warn(
              name + ": 里面 postcss.plugin 被弃用. 迁移指南:\nhttps://www.w3ctech.com/topic/2226"
            );
          }
        }
        let transformer = initializer(...args);
        transformer.postcssPlugin = name;
        transformer.postcssVersion = new Processor2().version;
        return transformer;
      }
      let cache;
      Object.defineProperty(creator, "postcss", {
        get() {
          if (!cache) cache = creator();
          return cache;
        }
      });
      creator.process = function(css, processOpts, pluginOpts) {
        return postcss2([creator(pluginOpts)]).process(css, processOpts);
      };
      return creator;
    };
    postcss2.stringify = stringify2;
    postcss2.parse = parse2;
    postcss2.fromJSON = fromJSON2;
    postcss2.list = list2;
    postcss2.comment = (defaults) => new Comment2(defaults);
    postcss2.atRule = (defaults) => new AtRule2(defaults);
    postcss2.decl = (defaults) => new Declaration2(defaults);
    postcss2.rule = (defaults) => new Rule2(defaults);
    postcss2.root = (defaults) => new Root2(defaults);
    postcss2.document = (defaults) => new Document2(defaults);
    postcss2.CssSyntaxError = CssSyntaxError2;
    postcss2.Declaration = Declaration2;
    postcss2.Container = Container2;
    postcss2.Processor = Processor2;
    postcss2.Document = Document2;
    postcss2.Comment = Comment2;
    postcss2.Warning = Warning2;
    postcss2.AtRule = AtRule2;
    postcss2.Result = Result2;
    postcss2.Input = Input2;
    postcss2.Rule = Rule2;
    postcss2.Root = Root2;
    postcss2.Node = Node2;
    LazyResult.registerPostcss(postcss2);
    module2.exports = postcss2;
    postcss2.default = postcss2;
  }
});

// tools/native-plugin-compiler/src/cli.ts
var import_node_fs4 = __toESM(require("node:fs"), 1);
var import_node_path4 = __toESM(require("node:path"), 1);

// tools/native-plugin-compiler/src/compile.ts
var import_node_fs3 = __toESM(require("node:fs"), 1);
var import_node_path3 = __toESM(require("node:path"), 1);
var import_core2 = require("@swc/core");

// tools/native-plugin-compiler/src/parse.ts
var import_node_fs = __toESM(require("node:fs"), 1);
var import_core = require("@swc/core");

// tools/native-plugin-compiler/src/ast.ts
function isNode(value) {
  return typeof value === "object" && value !== null && typeof value.type === "string" && typeof value.span === "object" && value.span !== null;
}
function walk(root2, visit) {
  const seen = /* @__PURE__ */ new Set();
  const stack = [root2];
  while (stack.length > 0) {
    const current = stack.pop();
    if (current === null || typeof current !== "object" || seen.has(current)) continue;
    seen.add(current);
    if (Array.isArray(current)) {
      for (const item of current) stack.push(item);
      continue;
    }
    if (!isNode(current)) {
      for (const [key, value] of Object.entries(current)) {
        if (key === "span") continue;
        stack.push(value);
      }
      continue;
    }
    visit(current);
    for (const [key, value] of Object.entries(current)) {
      if (key === "span") continue;
      stack.push(value);
    }
  }
}
function isFunctionNode(node) {
  return node.type === "FunctionDeclaration" || node.type === "FunctionExpression" || node.type === "ArrowFunctionExpression";
}
function functionParams(node) {
  const params = node.params;
  if (!Array.isArray(params)) return [];
  const result = [];
  for (const param of params) {
    if (!isNode(param)) continue;
    if (param.type === "Parameter") {
      const pat = param.pat;
      if (isNode(pat)) result.push(pat);
      continue;
    }
    result.push(param);
  }
  return result;
}
function functionExpressionBody(node) {
  const body = node.body;
  if (!isNode(body)) return null;
  if (body.type !== "BlockStatement") return body;
  const statements = body.stmts ?? [];
  if (statements.length === 1 && statements[0].type === "ReturnStatement") {
    const argument = statements[0].argument;
    return isNode(argument) ? argument : null;
  }
  return null;
}
function unwrapTs(node) {
  let current = node;
  for (; ; ) {
    switch (current.type) {
      case "TsAsExpression":
      case "TsSatisfiesExpression":
      case "TsNonNullExpression":
      case "TsTypeAssertion":
      case "TsConstAssertion":
      case "TsInstantiation":
      case "TsInstantiationExpression":
      case "ParenthesisExpression": {
        const expression = current.expression;
        if (!isNode(expression)) return current;
        current = expression;
        continue;
      }
      default:
        return current;
    }
  }
}
function propertyName(member) {
  const property = member.property;
  if (!isNode(property)) return void 0;
  if (property.type === "Identifier" && typeof property.value === "string") return property.value;
  if (property.type === "Computed" && isNode(property.expression)) return propertyName({ ...member, property: property.expression });
  return void 0;
}
function isIdentifier(node, name) {
  if (!isNode(node) || node.type !== "Identifier") return false;
  return name === void 0 || node.value === name;
}
function literalValue(node) {
  const value = unwrapTs(node);
  switch (value.type) {
    case "StringLiteral":
    case "NumericLiteral":
    case "BooleanLiteral":
      return value.value;
    case "NullLiteral":
      return null;
    default:
      throw new Error(`not a literal: ${value.type}`);
  }
}
function callArguments(node) {
  const args = node.arguments;
  if (!Array.isArray(args)) return [];
  const result = [];
  for (const argument of args) {
    if (isNode(argument)) result.push(argument);
    else if (argument !== null && typeof argument === "object" && isNode(argument.expression)) {
      result.push(argument.expression);
    }
  }
  return result;
}
function jsxSpreadExpression(node) {
  const spread = node.spread;
  if (isNode(spread)) return spread;
  const args = node.arguments;
  if (Array.isArray(args)) {
    for (const argument of args) if (isNode(argument)) return argument;
  }
  return isNode(args) ? args : void 0;
}
function arrayElements(node) {
  const elements = node.elements;
  if (!Array.isArray(elements)) return [];
  return elements.map((element) => {
    if (element === null || element === void 0) return void 0;
    if (isNode(element)) return element;
    const expression = element.expression;
    return isNode(expression) ? expression : void 0;
  });
}

// tools/native-plugin-compiler/src/diagnostics.ts
var import_node_path = __toESM(require("node:path"), 1);
var CompileError = class extends Error {
  locations;
  constructor(message, locations = []) {
    super(message);
    this.name = "CompileError";
    this.locations = locations;
  }
  /** `file:line:col: message`, one line per location; used on stderr. */
  format(cwd = process.cwd()) {
    if (this.locations.length === 0) return `error: ${this.message}`;
    return this.locations.map((location) => {
      const file = import_node_path.default.relative(cwd, location.file).replace(/\\/g, "/");
      return `${file}:${location.line}:${location.column}: error: ${this.message}`;
    }).join("\n");
  }
};
var SourceFile = class {
  file;
  code;
  /** swc spans are UTF-8 byte offsets, so slicing and line lookup work on bytes. */
  bytes;
  lineStarts;
  constructor(file, code) {
    this.file = file;
    this.code = code;
    this.bytes = Buffer.from(code, "utf8");
    this.lineStarts = [0];
    for (let i = 0; i < this.bytes.length; i += 1) {
      if (this.bytes[i] === 10) this.lineStarts.push(i + 1);
    }
  }
  /**
   * Convert a swc span offset (1-based UTF-8 byte offset into this file's
   * source) to a 1-based line/column pair.
   */
  location(start) {
    const offset = Math.max(0, Math.min(start - 1, this.bytes.length));
    let low = 0;
    let high = this.lineStarts.length - 1;
    while (low < high) {
      const mid = low + high + 1 >> 1;
      if (this.lineStarts[mid] <= offset) low = mid;
      else high = mid - 1;
    }
    const prefix = this.bytes.subarray(this.lineStarts[low], offset).toString("utf8");
    return { file: this.file, line: low + 1, column: prefix.length + 1 };
  }
  slice(start, end) {
    return this.bytes.subarray(Math.max(0, start - 1), Math.max(0, end - 1)).toString("utf8");
  }
  error(message, start) {
    return new CompileError(message, [this.location(start)]);
  }
};

// tools/native-plugin-compiler/src/parse.ts
var nextParseBase = 0;
function rebaseSpans(program, base) {
  if (base === 0) return;
  const seen = /* @__PURE__ */ new Set();
  const stack = [program];
  while (stack.length > 0) {
    const current = stack.pop();
    if (current === null || typeof current !== "object" || seen.has(current)) continue;
    seen.add(current);
    if (Array.isArray(current)) {
      for (const item of current) stack.push(item);
      continue;
    }
    const record = current;
    const span = record.span;
    if (typeof span === "object" && span !== null && typeof span.start === "number" && typeof span.end === "number") {
      span.start = Math.max(1, span.start - base);
      span.end = Math.max(1, span.end - base);
    }
    for (const [key, value] of Object.entries(current)) {
      if (key === "span") continue;
      stack.push(value);
    }
  }
}
function parseProgram(source) {
  const base = nextParseBase;
  try {
    const program = (0, import_core.parseSync)(source.code, {
      syntax: "typescript",
      tsx: true,
      target: "es2022",
      comments: false
      // swc keeps `import type` as `typeOnly` on the declaration.
    });
    const absoluteEnd = program.span.end;
    rebaseSpans(program, base);
    nextParseBase = absoluteEnd + 1;
    return program;
  } catch (error) {
    nextParseBase = base + Buffer.byteLength(source.code, "utf8") + 1;
    const message = error instanceof Error ? error.message : String(error);
    throw source.error(`cannot parse TypeScript/TSX: ${message}`, 1);
  }
}
function specifierBindings(node) {
  const specifiers = node.specifiers ?? [];
  const declarationTypeOnly = node.typeOnly === true;
  return specifiers.map((specifier) => {
    const localNode = specifier.local;
    const local = isNode(localNode) && typeof localNode.value === "string" ? localNode.value : "";
    let imported = "default";
    if (specifier.type === "ImportNamespaceSpecifier") imported = "*";
    else if (specifier.type === "ImportSpecifier") {
      const importedNode = specifier.imported;
      imported = isNode(importedNode) && typeof importedNode.value === "string" ? importedNode.value : local;
    }
    const specifierTypeOnly = specifier.typeOnly === true || declarationTypeOnly;
    return { local, imported, typeOnly: specifierTypeOnly };
  });
}
function variableNames(node) {
  const declarations = node.declarations ?? [];
  const names = [];
  const collect = (pattern) => {
    if (!isNode(pattern)) return;
    switch (pattern.type) {
      case "Identifier":
        if (typeof pattern.value === "string") names.push(pattern.value);
        break;
      case "ArrayPattern":
        for (const element of pattern.elements ?? []) if (isNode(element)) collect(element);
        break;
      case "ObjectPattern":
        for (const property of pattern.properties ?? []) {
          if (property.type === "KeyValuePatternProperty" && isNode(property.value)) collect(property.value);
          else if (property.type === "AssignmentPatternProperty" && isNode(property.key)) collect(property.key);
          else if (property.type === "RestElement" && isNode(property.argument)) collect(property.argument);
        }
        break;
      case "AssignmentPattern":
        if (isNode(pattern.left)) collect(pattern.left);
        break;
      default:
        break;
    }
  };
  for (const declaration of declarations) collect(declaration.id);
  return names;
}
function parseModule(file) {
  const source = new SourceFile(file, import_node_fs.default.readFileSync(file, "utf8"));
  const program = parseProgram(source);
  const imports = [];
  const exports2 = /* @__PURE__ */ new Map();
  const exportAll = [];
  const declarations = /* @__PURE__ */ new Map();
  for (const statement of program.body) {
    switch (statement.type) {
      case "ImportDeclaration": {
        const sourceNode = statement.source;
        if (!isNode(sourceNode) || typeof sourceNode.value !== "string") break;
        imports.push({
          specifier: sourceNode.value,
          bindings: specifierBindings(statement),
          typeOnly: statement.typeOnly === true,
          start: statement.span.start
        });
        break;
      }
      case "ExportDeclaration": {
        const declaration = statement.declaration;
        if (!isNode(declaration)) break;
        if (declaration.type === "FunctionDeclaration") {
          const nameNode = declaration.identifier;
          const name = isNode(nameNode) && typeof nameNode.value === "string" ? nameNode.value : "";
          if (name) {
            const entry = { kind: "function", node: declaration, exported: true };
            exports2.set(name, entry);
            declarations.set(name, entry);
          }
        } else if (declaration.type === "VariableDeclaration") {
          const declarationsList = declaration.declarations ?? [];
          for (const item of declarationsList) {
            const init = isNode(item.init) ? item.init : null;
            for (const name of variableNames({ ...declaration, declarations: [item] })) {
              const entry = { kind: "variable", node: item, init, exported: true, declarationKind: String(declaration.kind ?? "const") };
              exports2.set(name, entry);
              declarations.set(name, entry);
            }
          }
        } else if (declaration.type === "ClassDeclaration") {
          const nameNode = declaration.identifier;
          const name = isNode(nameNode) && typeof nameNode.value === "string" ? nameNode.value : "";
          if (name) {
            const entry = { kind: "class", node: declaration, exported: true };
            exports2.set(name, entry);
            declarations.set(name, entry);
          }
        }
        break;
      }
      case "ExportAllDeclaration": {
        const sourceNode = statement.source;
        if (isNode(sourceNode) && typeof sourceNode.value === "string" && statement.typeOnly !== true) {
          exportAll.push(sourceNode.value);
        }
        break;
      }
      case "ExportNamedDeclaration": {
        const sourceNode = statement.source;
        const from = isNode(sourceNode) && typeof sourceNode.value === "string" ? sourceNode.value : void 0;
        if (from !== void 0) {
          const statementTypeOnly = statement.typeOnly === true;
          for (const specifier of statement.specifiers ?? []) {
            const origNode = specifier.orig ?? specifier.local;
            const exportedNode = specifier.exported;
            const local = isNode(origNode) && typeof origNode.value === "string" ? origNode.value : "";
            const exportedName = isNode(exportedNode) && typeof exportedNode.value === "string" ? exportedNode.value : local;
            const typeOnly = statementTypeOnly || specifier.isTypeOnly === true;
            if (local && !typeOnly) exports2.set(exportedName, { kind: "re-export", from, imported: local, exported: true });
          }
        }
        break;
      }
      case "FunctionDeclaration": {
        const nameNode = statement.identifier;
        const name = isNode(nameNode) && typeof nameNode.value === "string" ? nameNode.value : "";
        if (name) declarations.set(name, { kind: "function", node: statement, exported: false });
        break;
      }
      case "ClassDeclaration": {
        const nameNode = statement.identifier;
        const name = isNode(nameNode) && typeof nameNode.value === "string" ? nameNode.value : "";
        if (name) declarations.set(name, { kind: "class", node: statement, exported: false });
        break;
      }
      case "VariableDeclaration": {
        for (const item of statement.declarations ?? []) {
          const init = isNode(item.init) ? item.init : null;
          for (const name of variableNames({ ...statement, declarations: [item] })) {
            declarations.set(name, { kind: "variable", node: item, init, exported: false, declarationKind: String(statement.kind ?? "const") });
          }
        }
        break;
      }
      default:
        break;
    }
  }
  return { file, source, program, imports, exports: exports2, exportAll, declarations };
}

// tools/native-plugin-compiler/src/css.ts
var import_node_fs2 = __toESM(require("node:fs"), 1);
var import_node_path2 = __toESM(require("node:path"), 1);

// tools/native-plugin-compiler/node_modules/.pnpm/postcss@8.5.6/node_modules/postcss/lib/postcss.mjs
var import_postcss = __toESM(require_postcss(), 1);
var postcss_default = import_postcss.default;
var stringify = import_postcss.default.stringify;
var fromJSON = import_postcss.default.fromJSON;
var plugin = import_postcss.default.plugin;
var parse = import_postcss.default.parse;
var list = import_postcss.default.list;
var document = import_postcss.default.document;
var comment = import_postcss.default.comment;
var atRule = import_postcss.default.atRule;
var rule = import_postcss.default.rule;
var decl = import_postcss.default.decl;
var root = import_postcss.default.root;
var CssSyntaxError = import_postcss.default.CssSyntaxError;
var Declaration = import_postcss.default.Declaration;
var Container = import_postcss.default.Container;
var Processor = import_postcss.default.Processor;
var Document = import_postcss.default.Document;
var Comment = import_postcss.default.Comment;
var Warning = import_postcss.default.Warning;
var AtRule = import_postcss.default.AtRule;
var Result = import_postcss.default.Result;
var Input = import_postcss.default.Input;
var Rule = import_postcss.default.Rule;
var Root = import_postcss.default.Root;
var Node = import_postcss.default.Node;

// tools/native-plugin-compiler/src/css.ts
function splitSelectorCompounds(selector) {
  const parts = [];
  let depth = 0;
  let start = 0;
  for (let index = 0; index < selector.length; index += 1) {
    const char = selector[index];
    if (char === "(" || char === "[") depth += 1;
    else if (char === ")" || char === "]") depth -= 1;
    else if (depth === 0 && (char === " " || char === ">" || char === "+" || char === "~" || char === "\n" || char === "	")) {
      const part = selector.slice(start, index).trim();
      if (part !== "") parts.push(part);
      start = index + 1;
    }
  }
  const tail = selector.slice(start).trim();
  if (tail !== "") parts.push(tail);
  return parts;
}
function subjectStateOf(selector) {
  const compounds = splitSelectorCompounds(selector);
  const subject = compounds[compounds.length - 1] ?? "";
  const tokens = subject.match(/:[a-z-]+/g) ?? [];
  for (const token of tokens) {
    const mapped = token === ":hover" ? "hover" : token === ":focus" ? "focus" : token === ":focus-visible" ? "focus-visible" : token === ":active" ? "active" : token === ":disabled" ? "disabled" : void 0;
    if (mapped !== void 0) return mapped;
  }
  return void 0;
}
var SIDE_TO_EDGE = { top: "top", right: "right", bottom: "bottom", left: "left" };
var LOGICAL_EDGES = {
  "padding-block": ["top", "bottom"],
  "padding-inline": ["left", "right"],
  "margin-block": ["top", "bottom"],
  "margin-inline": ["left", "right"]
};
var LOGICAL_SIDES = {
  "padding-block-start": { box: "padding", side: "top" },
  "padding-block-end": { box: "padding", side: "bottom" },
  "padding-inline-start": { box: "padding", side: "left" },
  "padding-inline-end": { box: "padding", side: "right" },
  "margin-block-start": { box: "margin", side: "top" },
  "margin-block-end": { box: "margin", side: "bottom" },
  "margin-inline-start": { box: "margin", side: "left" },
  "margin-inline-end": { box: "margin", side: "right" }
};
var STATE_PSEUDO = {
  ":hover": "hover",
  ":focus": "focus",
  ":focus-within": "focus",
  ":focus-visible": "focus-visible",
  ":active": "active",
  ":disabled": "disabled"
};
var SIMPLE_LENGTHS = ["width", "height", "min-width", "min-height", "max-width", "max-height", "border-radius", "flex-basis", "inline-size", "block-size", "min-inline-size", "max-inline-size", "min-block-size", "max-block-size"];
var SIMPLE_NUMBERS = ["font-size", "opacity", "letter-spacing"];
var SIMPLE_ENUMS = {
  display: ["flex", "inline-flex", "block", "inline", "none", "contents"],
  "flex-direction": ["row", "column", "row-reverse", "column-reverse"],
  "align-items": ["flex-start", "center", "flex-end", "stretch", "baseline"],
  "align-self": ["flex-start", "center", "flex-end", "stretch", "baseline"],
  "justify-content": ["flex-start", "center", "flex-end", "space-between", "space-around", "space-evenly"],
  "flex-wrap": ["wrap", "nowrap", "wrap-reverse"],
  overflow: ["visible", "hidden", "auto", "scroll"],
  "text-align": ["left", "center", "right", "justify", "start", "end"],
  "white-space": ["normal", "nowrap", "pre-wrap", "pre"],
  "text-overflow": ["ellipsis", "clip"]
};
var UNSUPPORTED_HINT = {};
var CURRENT_COLOR_PREFIX = "currentcolor@";
function currentColorMarker(at) {
  return `${CURRENT_COLOR_PREFIX}${at.file}#${at.line}#${at.column}`;
}
function isCurrentColorMarker(value) {
  return typeof value === "string" && value.startsWith(CURRENT_COLOR_PREFIX);
}
function parseCurrentColorMarker(value) {
  if (!isCurrentColorMarker(value)) return void 0;
  const match = /^currentcolor@([\s\S]*)#(\d+)#(\d+)$/.exec(value);
  if (match === null) return void 0;
  return { file: match[1], line: Number(match[2]), column: Number(match[3]) };
}
function colorValue(value, resolver, at) {
  const substituted = resolver.substitute(value, at).trim();
  if (/^currentcolor$/i.test(substituted)) return currentColorMarker(at);
  if (/^inherit$/i.test(substituted)) return currentColorMarker(at);
  return resolver.color(substituted, at);
}
var SHADOW_MAX_DIP = 1e6;
var ANGLE_KEYWORDS = {
  "to top": 0,
  "to right": 90,
  "to bottom": 180,
  "to left": 270
};
function gradientAngle(token, at) {
  const value = token.trim().toLowerCase();
  const keyword = ANGLE_KEYWORDS[value];
  if (keyword !== void 0) return keyword;
  if (/^to\s+/.test(value)) {
    throw new CompileError(
      `linear-gradient direction '${token}' is not supported: only the four axis keywords and degree angles are; a corner needs the box size to resolve`,
      [at]
    );
  }
  const degrees = /^(-?\d*\.?\d+)deg$/.exec(value);
  if (degrees !== null) return Number(degrees[1]);
  const turns = /^(-?\d*\.?\d+)turn$/.exec(value);
  if (turns !== null) return Number(turns[1]) * 360;
  if (/^-?\d*\.?\d+$/.test(value) && Number(value) === 0) return 0;
  return void 0;
}
function gradientStopPosition(token, resolver, at) {
  const value = token.trim();
  const percent = /^(-?\d*\.?\d+)%$/.exec(value);
  if (percent !== null) return Number(percent[1]) / 100;
  if (/^-?\d*\.?\d+$/.test(value)) return Number(value);
  if (/^-?\d*\.?\d+(?:px|em|rem|ch|vw|vh|vmin|vmax)$/i.test(value)) {
    throw new CompileError(
      `gradient stop position '${token}' is a length, but IR v0 carries 0..1 fractions: the rendered gradient length is unknown at compile time`,
      [at]
    );
  }
  if (!/^(?:calc|min|max|clamp)\(/i.test(value)) return void 0;
  const resolved = resolver.length(value, at);
  if (typeof resolved === "string" && /^-?\d*\.?\d+%$/.test(resolved)) return Number(resolved.slice(0, -1)) / 100;
  throw new CompileError(`gradient stop position '${token}' is not a percentage, so it needs the rendered gradient length`, [at]);
}
function parseGradientStops(args, resolver, at) {
  if (args.length < 2) throw new CompileError("linear-gradient needs at least two color stops", [at]);
  if (args.length > 32) throw new CompileError(`linear-gradient has ${args.length} color stops; the renderer carries at most 32`, [at]);
  const stops = args.map((arg) => {
    const tokens = splitValues(arg);
    let pos;
    if (tokens.length > 1) {
      pos = gradientStopPosition(tokens[tokens.length - 1], resolver, at);
      if (pos !== void 0) tokens.pop();
    }
    const color = colorValue(tokens.join(" "), resolver, at);
    return { color, pos };
  });
  const withPositions = stops.filter((stop) => stop.pos !== void 0).length;
  if (withPositions !== 0 && withPositions !== stops.length) {
    throw new CompileError("linear-gradient stops must either all carry a position or none of them", [at]);
  }
  const positioned = stops.map((stop, index) => ({
    color: stop.color,
    pos: stop.pos ?? index / (stops.length - 1)
  }));
  let previous = 0;
  for (const [index, stop] of positioned.entries()) {
    if (stop.pos < 0 || stop.pos > 1) {
      throw new CompileError(`gradient stop ${index} position ${stop.pos} is outside 0..1`, [at]);
    }
    if (index > 0 && stop.pos < previous) {
      throw new CompileError(`gradient stop positions must be non-decreasing, but ${stop.pos} comes after ${previous}`, [at]);
    }
    previous = stop.pos;
  }
  return positioned;
}
function parseLinearGradient(value, resolver, at) {
  const trimmed = value.trim();
  const radialOrConic = /^(repeating-)?(radial|conic)-gradient\(/i.exec(trimmed);
  if (radialOrConic !== null) {
    throw new CompileError(
      `${radialOrConic[2]} gradient is not supported: IR v0 carries a linear gradient (kind:"linear"); radial and conic would need a different IR field`,
      [at]
    );
  }
  const call = /^linear-gradient\(([\s\S]*)\)$/i.exec(trimmed);
  if (call === null) throw new CompileError(`'${value}' is not a supported background image`, [at]);
  const args = splitTopLevel(call[1], ",").map((part) => part.trim()).filter(Boolean);
  let angle = 180;
  if (args.length > 0) {
    const parsed = gradientAngle(args[0], at);
    if (parsed !== void 0) {
      angle = parsed;
      args.shift();
    }
  }
  return { kind: "linear", angle, stops: parseGradientStops(args, resolver, at) };
}
function parseBoxShadow(value, resolver, at) {
  const substituted = resolver.substitute(value, at).trim();
  if (/^none$/i.test(substituted)) return "none";
  const layers = splitTopLevel(substituted, ",").map((layer) => layer.trim()).filter(Boolean);
  if (layers.length === 0) throw new CompileError(`box-shadow: '${value}' is empty`, [at]);
  const parsed = layers.map((layer) => parseBoxShadowLayer(layer, value, resolver, at));
  return parsed.length === 1 ? parsed[0] : parsed;
}
function parseBoxShadowLayer(layer, value, resolver, at) {
  let inset = false;
  const lengths = [];
  let color;
  for (const token of splitValues(layer)) {
    if (token.toLowerCase() === "inset") {
      inset = true;
      continue;
    }
    let length;
    try {
      const resolved = resolver.length(token, at);
      length = typeof resolved === "number" ? resolved : void 0;
    } catch {
      length = void 0;
    }
    if (length !== void 0) {
      lengths.push(length);
      continue;
    }
    if (color !== void 0) throw new CompileError(`box-shadow '${value}' names two colors ('${color}', '${token}')`, [at]);
    color = colorValue(token, resolver, at);
  }
  if (lengths.length < 2) throw new CompileError(`box-shadow '${value}' needs an x and a y offset`, [at]);
  if (lengths.length > 4) throw new CompileError(`box-shadow '${value}' has more than the four lengths x y blur spread`, [at]);
  const [x, y, blur = 0, spread = 0] = lengths;
  if (blur < 0) throw new CompileError(`box-shadow blur ${blur}px is negative`, [at]);
  for (const [name, amount] of [["x", x], ["y", y], ["blur", blur], ["spread", spread]]) {
    if (!Number.isFinite(amount) || Math.abs(amount) > SHADOW_MAX_DIP) {
      throw new CompileError(
        `box-shadow ${name} ${amount}px is outside the ±${SHADOW_MAX_DIP} DIP range the layout carries`,
        [at]
      );
    }
  }
  return {
    x,
    y,
    blur,
    spread,
    color: color ?? colorValue("currentColor", resolver, at),
    ...inset ? { inset: true } : {}
  };
}
function parseGapLength(value, resolver, at) {
  const resolved = resolver.length(resolver.substitute(value, at), at);
  if (typeof resolved !== "number") throw new CompileError(`gap must resolve to a px number, got '${value}'`, [at]);
  if (resolved < 0) throw new CompileError(`gap must not be negative, got ${resolved}px`, [at]);
  return resolved;
}
function splitTopLevel(value, delimiter) {
  const parts = [];
  let depth = 0;
  let start = 0;
  for (let index = 0; index < value.length; index += 1) {
    const char = value[index];
    if (char === "(") depth += 1;
    else if (char === ")") depth -= 1;
    else if (char === delimiter && depth === 0) {
      parts.push(value.slice(start, index));
      start = index + 1;
    }
  }
  parts.push(value.slice(start));
  return parts;
}
function declarationLocation(source, decl2) {
  return source.location(decl2.source?.start?.offset !== void 0 ? decl2.source.start.offset + 1 : 1);
}
function ruleLocation(source, rule2) {
  return source.location(rule2.source?.start?.offset !== void 0 ? rule2.source.start.offset + 1 : 1);
}
function splitValues(value) {
  const parts = [];
  let depth = 0;
  let current = "";
  for (const char of value.trim()) {
    if (char === "(") depth += 1;
    if (char === ")") depth -= 1;
    if (/\s/.test(char) && depth === 0) {
      if (current !== "") {
        parts.push(current);
        current = "";
      }
      continue;
    }
    current += char;
  }
  if (current !== "") parts.push(current);
  return parts;
}
function fourSides(values) {
  if (values.length === 1) return [values[0], values[0], values[0], values[0]];
  if (values.length === 2) return [values[0], values[1], values[0], values[1]];
  if (values.length === 3) return [values[0], values[1], values[2], values[1]];
  if (values.length === 4) return values;
  throw new Error(`expected 1-4 values, got ${values.length}`);
}
function edgesFrom(shorthand, resolver, at) {
  const values = fourSides(splitValues(resolver.substitute(shorthand, at)));
  const [top, right, bottom, left] = values.map((value) => resolver.length(value, at));
  const edges = {};
  if (top !== void 0) edges.top = top;
  if (right !== void 0) edges.right = right;
  if (bottom !== void 0) edges.bottom = bottom;
  if (left !== void 0) edges.left = left;
  return edges;
}
function parseBorderShorthand(value, resolver, at, notes) {
  const substituted = resolver.substitute(value, at);
  if (/^none$/i.test(substituted.trim()) || substituted.trim() === "0") return "none";
  const parts = splitValues(substituted);
  let width;
  let style;
  let color;
  for (const part of parts) {
    const lower = part.toLowerCase();
    if (["solid", "none", "dashed", "dotted", "double", "groove", "ridge", "inset", "outset"].includes(lower)) {
      style = lower;
      continue;
    }
    if (/^-?[\d.]+(px|em|rem)?$/.test(lower)) {
      const length = resolver.length(lower, at);
      if (typeof length !== "number") throw new CompileError(`border width must be a px number, got '${part}'`, [at]);
      width = length;
      continue;
    }
    color = colorValue(part, resolver, at);
  }
  if (style !== void 0 && style !== "solid" && style !== "none") {
    notes?.push(`${at.file}:${at.line}: border style '${style}' lowered to solid (IR v0 carries one border style)`);
    style = "solid";
  }
  if (width === void 0) width = 1;
  if (style === "none") return "none";
  return { width, color: color ?? "#00000000" };
}
function parseBorderWidth(value, resolver, at) {
  const length = resolver.length(resolver.substitute(value, at), at);
  if (typeof length !== "number") throw new CompileError(`border width must be a px number, got '${value}'`, [at]);
  return length;
}
function capabilityOf(query) {
  const conditions = query.split(/\s+and\s+/i).map((part) => part.trim());
  let applies = false;
  for (const condition of conditions) {
    const match = /^\(\s*(hover|any-hover|pointer|any-pointer)\s*:\s*([a-z]+)\s*\)$/i.exec(condition);
    if (match === null) return "layout";
    const feature = match[1].toLowerCase();
    const value = match[2].toLowerCase();
    if (feature === "hover" || feature === "any-hover") {
      if (value === "none") return "never";
      if (value !== "hover") return "layout";
      applies = true;
      continue;
    }
    if (value === "coarse" || value === "none") return "never";
    if (value !== "fine") return "layout";
    applies = true;
  }
  return applies ? "applies" : "layout";
}
var VIEWPORT_TERM = /^(-?\d*\.?\d+)(vw|vh|vmin|vmax)$/i;
function parseLengthWithExpressions(value, resolver, at) {
  const substituted = resolver.substitute(value, at).trim();
  const normalized = substituted.replace(/(-?\d*\.?\d+)(cqh|cqw|cqmin|cqmax)\b/gi, (_match, number, unit) => {
    const mapped = unit.toLowerCase() === "cqh" ? "vh" : unit.toLowerCase() === "cqw" ? "vw" : unit.toLowerCase() === "cqmin" ? "vmin" : "vmax";
    return `${number}${mapped}`;
  }).replace(/(-?\d*\.?\d+)(dvh|svh|lvh|dvw|svw|lvw|dvi|dvb)\b/gi, (_match, number, unit) => {
    const lower = unit.toLowerCase();
    const mapped = lower.endsWith("h") || lower === "dvb" ? "vh" : "vw";
    return `${number}${mapped}`;
  }).replace(/(-?\d*\.?\d+)lh\b/gi, (_match, number) => `${Number(number) * 22}px`);
  if (!/(vw|vh|vmin|vmax)|anchor\(/i.test(normalized)) return resolver.length(normalized, at);
  return parseLengthTerm(normalized, resolver, at, false);
}
function parseLengthTerm(text, resolver, at, inside) {
  const value = text.trim();
  const anchor = /^anchor\(\s*(top|right|bottom|left)\s*\)$/i.exec(value);
  if (anchor !== null) return { kind: "anchor", side: anchor[1].toLowerCase() };
  if (/^anchor\(/i.test(value)) throw new CompileError(`unsupported anchor term '${value}' (one top/right/bottom/left side required)`, [at]);
  const viewport = VIEWPORT_TERM.exec(value);
  if (viewport !== null) return { kind: viewport[2].toLowerCase(), value: Number(viewport[1]) };
  if (value.endsWith("%")) {
    if (inside) throw new CompileError(`percentages are not allowed inside calc/min/max/clamp ('${value}')`, [at]);
    return value;
  }
  const call = /^(calc|min|max|clamp)\(([\s\S]*)\)$/i.exec(value);
  if (call !== null) {
    const name = call[1].toLowerCase();
    const inner = call[2].trim();
    if (name === "calc") {
      if (inner === "") throw new CompileError(`calc() is empty in '${value}'`, [at]);
      return buildCalcTree(inner, resolver, at);
    }
    if (name === "clamp") {
      const args = splitTopLevel(inner, ",").map((arg) => arg.trim()).filter(Boolean);
      if (args.length !== 3) throw new CompileError(`clamp() takes three arguments in '${value}'`, [at]);
      return {
        kind: "clamp",
        min: parseLengthTerm(args[0], resolver, at, true),
        value: parseLengthTerm(args[1], resolver, at, true),
        max: parseLengthTerm(args[2], resolver, at, true)
      };
    }
    const terms = splitTopLevel(inner, ",").map((arg) => arg.trim()).filter(Boolean);
    if (terms.length === 0) throw new CompileError(`${name}() has no arguments in '${value}'`, [at]);
    return { kind: name, terms: terms.map((term) => parseLengthTerm(term, resolver, at, true)) };
  }
  return resolver.length(value, at);
}
function parseWidthBreakpoints(query) {
  const stripped = query.trim().replace(/^(?:only\s+)?(?:screen|all)\s+and\s+/i, "").trim();
  const parts = splitTopLevel(stripped, ",").map((part) => part.trim()).filter(Boolean);
  const out = [];
  for (const part of parts) {
    const range = /^\(\s*width\s*(<=|<)\s*(-?\d*\.?\d+)px\s*\)$/i.exec(part);
    if (range !== null) {
      const raw = Number(range[2]);
      const width2 = range[1] === "<=" ? raw : raw - 0.02;
      if (!Number.isFinite(width2) || width2 <= 0) return void 0;
      out.push({ name: `w${String(width2).replace(/\./g, "_")}`, width: width2 });
      continue;
    }
    const match = /^\(\s*max-width\s*:\s*(-?\d*\.?\d+)px\s*\)$/i.exec(part);
    if (match === null) return void 0;
    const width = Number(match[1]);
    if (!Number.isFinite(width) || width <= 0) return void 0;
    out.push({ name: `w${String(width).replace(/\./g, "_")}`, width });
  }
  return out.length === 0 ? void 0 : out;
}
function splitTopOps(value, operators) {
  const terms = [];
  const ops = [];
  let depth = 0;
  let start = 0;
  for (let index = 0; index < value.length; index += 1) {
    const char = value[index];
    if (char === "(") depth += 1;
    else if (char === ")") depth -= 1;
    else if (depth === 0 && operators.includes(char)) {
      const before = value.slice(0, index).trimEnd();
      const previous = before[before.length - 1];
      if (before === "" || previous === void 0 || "+-*/(".includes(previous)) continue;
      terms.push(value.slice(start, index));
      ops.push(char);
      start = index + 1;
    }
  }
  terms.push(value.slice(start));
  return { terms: terms.map((term) => term.trim()).filter((term) => term !== ""), ops };
}
function buildCalcTree(text, resolver, at) {
  const low = splitTopOps(text, "+-");
  if (low.terms.length > 1) {
    let current = parseCalcProduct(low.terms[0], resolver, at);
    for (let index = 0; index < low.ops.length; index += 1) {
      const right = parseCalcProduct(low.terms[index + 1], resolver, at);
      current = { kind: "calc", op: low.ops[index] === "+" ? "add" : "sub", terms: [current, right] };
    }
    return current;
  }
  return parseCalcProduct(text, resolver, at);
}
function parseCalcProduct(text, resolver, at) {
  const high = splitTopOps(text, "*/");
  if (high.terms.length > 1) {
    let current = parseLengthTerm(high.terms[0], resolver, at, true);
    for (let index = 0; index < high.ops.length; index += 1) {
      const right = parseLengthTerm(high.terms[index + 1], resolver, at, true);
      current = { kind: "calc", op: high.ops[index] === "*" ? "mul" : "div", terms: [current, right] };
    }
    return current;
  }
  return parseLengthTerm(text, resolver, at, true);
}
function positionOf(target) {
  const existing = target.position;
  if (existing !== void 0) return existing;
  const created = { kind: "static" };
  target.position = created;
  return created;
}
function setStyleValue(target, key, value) {
  target[key] = value;
}
var DROPPED_PROPERTIES = /* @__PURE__ */ new Set([
  "overflow-wrap",
  "word-break",
  "hyphens",
  "text-wrap",
  "text-wrap-mode",
  "text-wrap-style",
  "container-type",
  "container-name",
  "container",
  "font-variant-numeric",
  "font-feature-settings",
  "font-variant",
  "list-style",
  "list-style-type",
  "list-style-position",
  "list-style-image",
  // Stacking/isolation and hit-testing hints have no IR field; the native panel
  // already isolates surfaces and keeps its own hit testing.
  "isolation",
  "pointer-events",
  "clip-path",
  "outline",
  "outline-offset",
  "filter",
  "backdrop-filter",
  "user-select",
  "-webkit-user-select",
  "corner-shape",
  "word-spacing",
  "overscroll-behavior",
  "overscroll-behavior-x",
  "overscroll-behavior-y",
  "text-transform",
  "box-decoration-break",
  "box-decoration-break-clone",
  "background-clip",
  "appearance",
  "-webkit-appearance",
  "clip",
  "resize",
  "text-decoration",
  "text-decoration-line",
  "caret-color",
  "accent-color",
  "aspect-ratio",
  "border-collapse",
  "border-spacing",
  "vertical-align",
  "anchor-scope",
  "position-area",
  "position-visibility",
  "justify-items",
  "align-content",
  "field-sizing",
  "touch-action",
  "background-repeat",
  "background-position",
  "background-size",
  "background-attachment",
  "tab-size",
  "scrollbar-gutter",
  "text-decoration-color",
  "text-decoration-style",
  "text-underline-offset",
  "text-decoration-thickness"
]);
function applyFontShorthand(target, value, resolver, at, notes) {
  const substituted = resolver.substitute(value, at).trim();
  const lower = substituted.toLowerCase();
  if (lower === "inherit" || lower === "unset" || lower === "initial") {
    notes.push(`${at.file}:${at.line}: 'font: ${substituted}' is the native default; dropped`);
    return;
  }
  if (lower === "caption" || lower === "icon" || lower === "menu" || lower === "message-box" || lower === "small-caption" || lower === "status-bar") {
    notes.push(`${at.file}:${at.line}: 'font: ${substituted}' system font is not representable; dropped`);
    return;
  }
  const parts = splitValues(substituted);
  let sizeIndex = -1;
  for (let index = 0; index < parts.length; index += 1) {
    if (/^(?:\d|\.)/.test(parts[index])) {
      sizeIndex = index;
      break;
    }
  }
  if (sizeIndex === -1) {
    throw new CompileError(`font shorthand '${substituted}' has no size token`, [at]);
  }
  const before = parts.slice(0, sizeIndex);
  for (const token of before) {
    const keyword = token.toLowerCase();
    const weights = { normal: 400, bold: 700 };
    if (weights[keyword] !== void 0) {
      setStyleValue(target, "fontWeight", weights[keyword]);
      continue;
    }
    if (/^\d{3}$/.test(keyword)) {
      setStyleValue(target, "fontWeight", Number(keyword));
      continue;
    }
    if (keyword === "italic" || keyword === "oblique" || keyword === "small-caps" || keyword === "condensed") {
      notes.push(`${at.file}:${at.line}: font shorthand '${token}' has no IR v0 field; dropped`);
      continue;
    }
    throw new CompileError(`font shorthand '${substituted}' has an unsupported part '${token}'`, [at]);
  }
  const sizeToken = parts[sizeIndex];
  const slash = sizeToken.indexOf("/");
  const sizePart = slash === -1 ? sizeToken : sizeToken.slice(0, slash);
  setStyleValue(target, "fontSize", resolver.length(sizePart, at));
  if (slash !== -1) {
    const linePart = sizeToken.slice(slash + 1);
    if (/^[\d.]+$/.test(linePart)) setStyleValue(target, "lineHeight", Number(linePart));
    else setStyleValue(target, "lineHeight", resolver.length(linePart, at));
  }
  const familyParts = parts.slice(sizeIndex + 1);
  if (familyParts.length > 0) setStyleValue(target, "fontFamily", familyParts.join(" "));
}
function substituteLocalVars(value, localVars) {
  if (localVars.size === 0) return value;
  let current = value;
  for (let pass = 0; pass < 16; pass += 1) {
    const match = /var\(\s*(--[A-Za-z0-9_-]+)/.exec(current);
    if (match === null) return current;
    const start = match.index;
    const open = current.indexOf("(", start);
    let depth = 0;
    let end = -1;
    for (let cursor = open; cursor < current.length; cursor += 1) {
      const char = current[cursor];
      if (char === "(") depth += 1;
      else if (char === ")") {
        depth -= 1;
        if (depth === 0) {
          end = cursor;
          break;
        }
      }
    }
    if (end === -1) return current;
    const replacement = localVars.get(match[1]);
    if (replacement === void 0) return current;
    current = `${current.slice(0, start)}${replacement}${current.slice(end + 1)}`;
  }
  throw new CompileError(`class-local custom properties nest too deeply in '${value}'`);
}
function applyDeclaration(target, build, decl2, resolver, source, notes, localVars = /* @__PURE__ */ new Map(), positionTryRules = /* @__PURE__ */ new Map()) {
  const at = declarationLocation(source, decl2);
  const prop = decl2.prop.toLowerCase();
  const rawValue = decl2.value.trim();
  if (prop.startsWith("--")) return;
  let value = substituteLocalVars(rawValue, localVars);
  if (prop === "justify-self") {
    setStyleValue(target, "justifySelf", parseEnum(prop, value, ["start", "end", "safe start", "safe end"], at));
    return;
  }
  if (prop === "anchor-name" || prop === "position-anchor") {
    const identifier = value.trim();
    if (identifier !== "none" && !/^--[A-Za-z_][\w-]*$/.test(identifier)) throw new CompileError(`'${prop}' needs one named anchor or none`, [at]);
    setStyleValue(target, prop === "anchor-name" ? "anchorName" : "positionAnchor", identifier);
    return;
  }
  if (prop === "position-try-fallbacks") {
    const names = value === "none" ? [] : splitTopLevel(value, ",").map((entry) => entry.trim());
    const fallbacks = names.map((name) => {
      const rule2 = positionTryRules.get(name);
      if (rule2 === void 0) throw new CompileError(`position-try-fallbacks references unknown @position-try '${name}'`, [at]);
      const fallback = { name };
      for (const child of rule2.nodes ?? []) {
        if (child.type !== "decl") continue;
        const field = child.prop.toLowerCase();
        const term = substituteLocalVars(child.value, localVars);
        if (["top", "right", "bottom", "left"].includes(field)) {
          fallback.inset ??= {};
          fallback.inset[field] = parseLengthWithExpressions(term, resolver, declarationLocation(source, child));
        } else {
          if (!["start", "end", "safe start", "safe end"].includes(term.trim())) throw new CompileError(`@position-try '${name}' unsupported ${field}: ${term}`, [declarationLocation(source, child)]);
          const key = field === "align-self" ? "alignSelf" : "justifySelf";
          fallback[key] = term.trim();
        }
      }
      return fallback;
    });
    setStyleValue(target, "positionTryFallbacks", fallbacks);
    notes.push(`${at.file}:${at.line}: ordered @position-try rules preserved for native AttachTo edge flip and window fit`);
    return;
  }
  if (prop === "font") {
    applyFontShorthand(target, value, resolver, at, notes);
    return;
  }
  if (prop === "-webkit-text-fill-color") {
    if (target.color === void 0) setStyleValue(target, "color", resolver.color(value, at));
    notes.push(`${at.file}:${at.line}: '-webkit-text-fill-color' lowered to color (text-mask semantics are native)`);
    return;
  }
  if (prop === "-webkit-user-select") {
    notes.push(`${at.file}:${at.line}: 'user-select' has no IR v0 field; dropped (selection is native)`);
    return;
  }
  if (prop === "-webkit-appearance") {
    notes.push(`${at.file}:${at.line}: '-webkit-appearance' has no IR v0 field; dropped (native controls are themed)`);
    return;
  }
  if (prop.startsWith("-webkit-box") || prop === "-webkit-line-clamp" || prop === "-webkit-box-orient") {
    notes.push(`${at.file}:${at.line}: '${prop}' has no IR v0 field; dropped (legacy flex/line-clamp hint)`);
    return;
  }
  if (prop.startsWith("grid-") || prop.startsWith("animation") || prop.startsWith("transition") || prop.startsWith("transform") || prop === "translate" || prop === "rotate" || prop === "scale" || prop === "perspective" || prop.startsWith("scroll-timeline") || prop.startsWith("scrollbar-") || ["timeline-scope", "object-fit", "object-position"].includes(prop)) {
    notes.push(`${at.file}:${at.line}: '${prop}: ${value}' has no IR v0 field; dropped (grid placement/animation/media fit is native)`);
    return;
  }
  if (prop === "-webkit-app-region") {
    notes.push(`${at.file}:${at.line}: '-webkit-app-region' has no IR v0 field; dropped (window chrome is native)`);
    return;
  }
  if (prop.startsWith("-webkit-mask") || prop === "mask" || prop.startsWith("mask-")) {
    notes.push(`${at.file}:${at.line}: '${prop}: ${value}' has no IR v0 field; dropped (masking is native)`);
    return;
  }
  if (prop.startsWith("-webkit-") || prop.startsWith("-moz-") || prop.startsWith("-ms-")) {
    throw new CompileError(`vendor-prefixed property '${prop}' has no IR v0 representation`, [at]);
  }
  if (DROPPED_PROPERTIES.has(prop)) {
    notes.push(`${at.file}:${at.line}: '${prop}: ${value}' has no IR v0 field; dropped (visual/interaction hint not carried)`);
    return;
  }
  if (prop === "place-items" || prop === "place-content" || prop === "place-self") {
    const parts = splitValues(resolver.substitute(value, at));
    const align = parts[0];
    const justify = parts[1] ?? parts[0];
    if (align !== void 0) {
      setStyleValue(target, prop === "place-self" ? "alignSelf" : "alignItems", align);
    }
    if (justify !== void 0 && prop !== "place-self") {
      setStyleValue(target, "justifyContent", justify);
    }
    notes.push(`${at.file}:${at.line}: '${prop}: ${value}' approximated with align/justify (grid axes collapsed)`);
    return;
  }
  if (prop === "content") {
    notes.push(`${at.file}:${at.line}: 'content: ${value}' has no IR v0 field; dropped (pseudo-element content is not rendered)`);
    return;
  }
  if (prop === "box-sizing") {
    const mode = value.toLowerCase();
    if (mode !== "border-box" && mode !== "content-box") {
      throw new CompileError(`box-sizing: '${value}' is not supported (only border-box / content-box)`, [at]);
    }
    build.boxSizing = mode;
    build.boxSizingAt = at;
    return;
  }
  if (LOGICAL_SIDES[prop] !== void 0) {
    const info = LOGICAL_SIDES[prop];
    const edges = target[info.box] ?? {};
    edges[info.side] = resolver.length(resolver.substitute(value, at), at);
    setStyleValue(target, info.box, edges);
    notes.push(`${at.file}:${at.line}: '${prop}' mapped to ${info.box}-${info.side} (LTR layout)`);
    return;
  }
  if (prop === "box-shadow") {
    const shadow = parseBoxShadow(value, resolver, at);
    if (shadow !== "none") setStyleValue(target, "boxShadow", shadow);
    return;
  }
  if (prop === "gap" || prop === "row-gap" || prop === "column-gap") {
    const parts = splitValues(resolver.substitute(value, at));
    if (prop === "gap") {
      if (parts.length === 0 || parts.length > 2) {
        throw new CompileError(`gap '${value}' must be one or two lengths (row [column])`, [at]);
      }
      const row = parseGapLength(parts[0], resolver, at);
      const column = parts[1] === void 0 ? row : parseGapLength(parts[1], resolver, at);
      if (row === column) setStyleValue(target, "gap", row);
      else {
        setStyleValue(target, "rowGap", row);
        setStyleValue(target, "columnGap", column);
      }
      return;
    }
    if (parts.length !== 1) throw new CompileError(`'${prop}' takes one length, got '${value}'`, [at]);
    setStyleValue(target, prop === "row-gap" ? "rowGap" : "columnGap", parseGapLength(parts[0], resolver, at));
    return;
  }
  if (prop === "visibility") {
    let mode = value.toLowerCase();
    if (/^var\(/i.test(mode)) {
      const fallback = /,\s*([^)]+)\)$/.exec(mode);
      mode = fallback === null ? "" : fallback[1].trim().toLowerCase();
    }
    if (mode === "hidden" || mode === "collapse") {
      if (target.opacity === void 0) setStyleValue(target, "opacity", 0);
      notes.push(`${at.file}:${at.line}: 'visibility: ${mode}' lowered to opacity:0 (keeps layout space; no IR visibility field)`);
      return;
    }
    if (mode === "visible" || mode === "inherit" || mode === "") return;
    throw new CompileError(`visibility '${value}' is not lowered`, [at]);
  }
  if (prop === "position") {
    const kind = value.toLowerCase();
    if (kind === "sticky") {
      throw new CompileError("position: sticky is not lowered (only static/relative/absolute/fixed)", [at]);
    }
    if (!["static", "relative", "absolute", "fixed"].includes(kind)) {
      throw new CompileError(`position '${value}' is not lowered`, [at]);
    }
    positionOf(target).kind = kind;
    return;
  }
  if (prop === "inset" || prop === "inset-inline" || prop === "inset-block" || prop === "inset-inline-start" || prop === "inset-inline-end" || prop === "inset-block-start" || prop === "inset-block-end" || ["top", "right", "bottom", "left"].includes(prop)) {
    const position = positionOf(target);
    position.inset ??= {};
    if (prop === "inset-inline" || prop === "inset-block") {
      const parts = splitValues(resolver.substitute(value, at)).map((part) => parseLengthWithExpressions(part, resolver, at));
      const [first, second = first] = parts;
      if (prop === "inset-inline") {
        position.inset.left = first;
        position.inset.right = second;
      } else {
        position.inset.top = first;
        position.inset.bottom = second;
      }
      notes.push(`${at.file}:${at.line}: '${prop}' mapped to logical inset sides (LTR layout)`);
      return;
    }
    const LOGICAL_INSET = {
      "inset-inline-start": "left",
      "inset-inline-end": "right",
      "inset-block-start": "top",
      "inset-block-end": "bottom"
    };
    const logicalSide = LOGICAL_INSET[prop];
    if (logicalSide !== void 0) {
      position.inset[logicalSide] = parseLengthWithExpressions(value, resolver, at);
      notes.push(`${at.file}:${at.line}: '${prop}' mapped to inset.${logicalSide} (LTR layout)`);
      return;
    }
    if (prop === "inset") {
      const parts = splitValues(resolver.substitute(value, at));
      if (parts.length === 0 || parts.length > 4) {
        throw new CompileError(`inset '${value}' must be one to four lengths`, [at]);
      }
      const [top, right = top, bottom = top, left = right] = parts;
      position.inset.top = parseLengthWithExpressions(top, resolver, at);
      position.inset.right = parseLengthWithExpressions(right, resolver, at);
      position.inset.bottom = parseLengthWithExpressions(bottom, resolver, at);
      position.inset.left = parseLengthWithExpressions(left, resolver, at);
      return;
    }
    position.inset[prop] = parseLengthWithExpressions(value, resolver, at);
    return;
  }
  if (prop === "z-index") {
    const substituted = resolver.substitute(value, at).trim();
    const zIndex = Number(substituted);
    if (!Number.isFinite(zIndex) || !Number.isInteger(zIndex)) {
      notes.push(`${at.file}:${at.line}: z-index '${value}' is not an integer; approximated as 0`);
      positionOf(target).zIndex = 0;
      return;
    }
    positionOf(target).zIndex = zIndex;
    return;
  }
  if (prop in UNSUPPORTED_HINT) throw new CompileError(`${prop} is not supported: ${UNSUPPORTED_HINT[prop]}`, [at]);
  if (prop === "overflow-x" || prop === "overflow-y") {
    const next = parseEnum(prop, value, SIMPLE_ENUMS.overflow, at);
    const existing = target.overflow;
    if (existing === void 0) {
      setStyleValue(target, "overflow", next);
      return;
    }
    if (existing === next) return;
    const rank = { visible: 0, hidden: 1, auto: 2, scroll: 3 };
    const chosen = (rank[next] ?? 0) > (rank[existing] ?? 0) ? next : existing;
    setStyleValue(target, "overflow", chosen);
    notes.push(`${at.file}:${at.line}: '${prop}: ${value}' merged into one overflow '${chosen}' (IR v0 has one overflow enum)`);
    return;
  }
  if (prop === "padding" || prop === "margin") {
    setStyleValue(target, prop, edgesFrom(value, resolver, at));
    return;
  }
  if (LOGICAL_EDGES[prop] !== void 0) {
    const base = prop.startsWith("padding") ? "padding" : "margin";
    const edges = target[base] ?? {};
    const component = prop.endsWith("-block") ? "block" : "inline";
    const values = splitValues(resolver.substitute(value, at)).map((part) => resolver.length(part, at));
    const [first, second] = values;
    if (component === "block") {
      edges.top = first;
      edges.bottom = second ?? first;
    } else {
      edges.left = first;
      edges.right = second ?? first;
    }
    setStyleValue(target, base, edges);
    return;
  }
  for (const [side, edge] of Object.entries(SIDE_TO_EDGE)) {
    if (prop === `padding-${side}`) {
      const edges = target.padding ?? {};
      edges[edge] = resolver.length(resolver.substitute(value, at), at);
      setStyleValue(target, "padding", edges);
      return;
    }
    if (prop === `margin-${side}`) {
      const edges = target.margin ?? {};
      edges[edge] = resolver.length(resolver.substitute(value, at), at);
      setStyleValue(target, "margin", edges);
      return;
    }
    if (prop === `border-${side}`) {
      const parsed = parseBorderShorthand(value, resolver, at, notes);
      if (parsed === "none") build.borders[side] = { width: 0, color: "#00000000" };
      else build.borders[side] = parsed;
      return;
    }
    if (prop === `border-${side}-width`) {
      const current = build.borders[side] ?? { width: 0, color: "#00000000" };
      build.borders[side] = { width: parseBorderWidth(value, resolver, at), color: current.color };
      return;
    }
    if (prop === `border-${side}-color`) {
      const current = build.borders[side] ?? { width: 1, color: "#00000000" };
      build.borders[side] = { width: current.width, color: colorValue(resolver.substitute(value, at), resolver, at) };
      return;
    }
  }
  if (/^border-(top|right|bottom|left)-style$/i.test(prop)) {
    notes.push(`${at.file}:${at.line}: '${prop}: ${value}' lowered to solid (IR v0 has one border style)`);
    return;
  }
  if (prop === "border-block" || prop === "border-inline") {
    const parsed = parseBorderShorthand(value, resolver, at, notes);
    const sides = prop === "border-block" ? ["top", "bottom"] : ["left", "right"];
    for (const side of sides) {
      build.borders[side] = parsed === "none" ? { width: 0, color: "#00000000" } : parsed;
    }
    notes.push(`${at.file}:${at.line}: '${prop}' mapped to ${sides.join("/")} borders (LTR layout)`);
    return;
  }
  if (prop === "border") {
    const parsed = parseBorderShorthand(value, resolver, at, notes);
    if (parsed === "none") build.uniformBorder = { width: 0, color: "#00000000" };
    else build.uniformBorder = parsed;
    return;
  }
  if (prop === "border-width") {
    build.borderWidth = parseBorderWidth(value, resolver, at);
    return;
  }
  if (prop === "border-color") {
    build.borderColor = colorValue(resolver.substitute(value, at), resolver, at);
    return;
  }
  if (prop === "border-style") {
    const style = value.toLowerCase();
    if (style !== "solid" && style !== "none") {
      if (["dashed", "dotted", "double", "groove", "ridge", "inset", "outset"].includes(style)) {
        notes.push(`${at.file}:${at.line}: border-style '${style}' lowered to solid (IR v0 carries one border style)`);
        build.borderStyle = "solid";
        return;
      }
      throw new CompileError(`border-style '${value}' has no IR v0 representation (only solid/none)`, [at]);
    }
    build.borderStyle = style;
    return;
  }
  if (prop === "border-radius") {
    const parts = splitValues(resolver.substitute(value, at));
    if (parts.length > 1) {
      notes.push(`${at.file}:${at.line}: border-radius '${value}' approximated with its first radius (IR v0 has one radius)`);
    }
    setStyleValue(target, "radius", parseLengthWithExpressions(parts[0] ?? value, resolver, at));
    return;
  }
  if (prop === "background" || prop === "background-color") {
    const substituted = resolver.substitute(value, at);
    if (/^none$/i.test(substituted)) {
      notes.push(`${at.file}:${at.line}: background 'none' paints nothing; dropped`);
      return;
    }
    const layers = splitTopLevel(substituted, ",").map((layer) => layer.trim()).filter(Boolean);
    const gradients = layers.filter((layer) => /gradient\(/i.test(layer));
    if (prop === "background-color") {
      if (gradients.length > 0) throw new CompileError(`background-color cannot carry a gradient; use background-image`, [at]);
      if (/url\(/i.test(substituted)) {
        throw new CompileError("background-color url() is not a color; only solid background colors are lowered", [at]);
      }
      setStyleValue(target, "background", colorValue(substituted, resolver, at));
      return;
    }
    if (gradients.length === 0) {
      if (/url\(/i.test(substituted)) throw new CompileError("background url() images have no IR v0 representation", [at]);
      setStyleValue(target, "background", colorValue(substituted, resolver, at));
      return;
    }
    if (gradients.length > 1) {
      notes.push(`${at.file}:${at.line}: background has ${gradients.length} image layers; only the first is kept (IR v0 carries one backgroundImage)`);
    }
    const others = layers.filter((layer) => layer !== gradients[0]);
    if (others.length > 1) {
      notes.push(`${at.file}:${at.line}: background has ${others.length + 1} layers; first color layer kept (IR v0 carries one background)`);
    }
    if (others.length === 1) {
      if (/url\(/i.test(others[0])) throw new CompileError("background url() images have no IR v0 representation", [at]);
      setStyleValue(target, "background", colorValue(others[0], resolver, at));
    }
    setStyleValue(target, "backgroundImage", parseLinearGradient(gradients[0], resolver, at));
    return;
  }
  if (prop === "background-image") {
    const substituted = resolver.substitute(value, at);
    if (/^none$/i.test(substituted.trim())) return;
    if (/url\(/i.test(substituted)) {
      throw new CompileError("background-image url() has no IR v0 representation (IR carries a linear gradient only)", [at]);
    }
    const layers = splitTopLevel(substituted, ",").map((layer) => layer.trim()).filter(Boolean);
    if (layers.length === 0) return;
    if (layers.length > 1) {
      throw new CompileError(`background-image has ${layers.length} layers; IR v0 carries one backgroundImage`, [at]);
    }
    setStyleValue(target, "backgroundImage", parseLinearGradient(layers[0], resolver, at));
    return;
  }
  if (prop === "color") {
    setStyleValue(target, "color", colorValue(resolver.substitute(value, at), resolver, at));
    return;
  }
  if (prop === "font-size") {
    setStyleValue(target, "fontSize", resolver.length(resolver.substitute(value, at), at));
    return;
  }
  if (prop === "font-weight") {
    const substituted = resolver.substitute(value, at).toLowerCase();
    const named = { normal: 400, bold: 700 };
    const weight = named[substituted] ?? Number(substituted);
    if (!Number.isFinite(weight)) throw new CompileError(`unsupported font-weight '${value}'`, [at]);
    setStyleValue(target, "fontWeight", weight);
    return;
  }
  if (prop === "line-height") {
    const substituted = resolver.substitute(value, at);
    if (/^normal$/i.test(substituted.trim())) {
      notes.push(`${at.file}:${at.line}: line-height 'normal' lowered to auto`);
      setStyleValue(target, "lineHeight", "auto");
      return;
    }
    if (/^[\d.]+$/.test(substituted)) {
      setStyleValue(target, "lineHeight", Number(substituted));
      return;
    }
    setStyleValue(target, "lineHeight", resolver.length(substituted, at));
    return;
  }
  if (prop === "letter-spacing") {
    setStyleValue(target, "letterSpacing", resolver.length(resolver.substitute(value, at), at));
    return;
  }
  if (prop === "font-family") {
    setStyleValue(target, "fontFamily", resolver.substitute(value, at));
    return;
  }
  if (prop === "cursor") {
    setStyleValue(target, "cursor", value);
    return;
  }
  if (prop === "flex") {
    applyFlex(target, value, resolver, at);
    return;
  }
  if (prop === "flex-grow") {
    setStyleValue(target, "flexGrow", resolver.number(value, at));
    return;
  }
  if (prop === "flex-shrink") {
    setStyleValue(target, "flexShrink", resolver.number(value, at));
    return;
  }
  if (prop === "flex-basis") {
    setStyleValue(target, "flexBasis", parseLengthWithExpressions(value, resolver, at));
    return;
  }
  if (prop === "display" && /^var\(/i.test(value.trim())) {
    const fallback = /^var\([^,]+,\s*([^)]+)\)$/.exec(value.trim());
    if (fallback !== null) {
      notes.push(`${at.file}:${at.line}: display variable resolved to its fallback '${fallback[1].trim()}'`);
      value = fallback[1].trim();
    } else {
      throw new CompileError(`display '${value}' needs a fallback (runtime variables are not resolved at compile time)`, [at]);
    }
  }
  if (prop === "display" && /^-webkit-box$/i.test(value.trim())) {
    notes.push(`${at.file}:${at.line}: display '-webkit-box' lowered to flex (legacy flexbox spelling)`);
    setStyleValue(target, "display", "flex");
    return;
  }
  if (prop === "overflow" && /^clip$/i.test(value.trim())) {
    notes.push(`${at.file}:${at.line}: overflow 'clip' lowered to hidden`);
    setStyleValue(target, "overflow", "hidden");
    return;
  }
  if (prop === "display" && /^(inline-)?grid$/i.test(value.trim())) {
    notes.push(`${at.file}:${at.line}: display '${value.trim()}' approximated as ${value.trim().toLowerCase() === "inline-grid" ? "inline-flex" : "flex"} (1D layout only; grid placement is not lowered)`);
    setStyleValue(target, "display", value.trim().toLowerCase() === "inline-grid" ? "inline-flex" : "flex");
    return;
  }
  if (prop === "display" && /^inline-block$/i.test(value.trim())) {
    notes.push(`${at.file}:${at.line}: display 'inline-block' lowered to inline (IR v0 has no atomic inline box)`);
    setStyleValue(target, "display", "inline");
    return;
  }
  if (SIMPLE_ENUMS[prop] !== void 0) {
    const key = prop.replace(/-([a-z])/g, (_, char) => char.toUpperCase());
    if (prop === "white-space" && /^pre-line$/i.test(value.trim())) {
      notes.push(`${at.file}:${at.line}: white-space 'pre-line' lowered to pre-wrap`);
      setStyleValue(target, "whiteSpace", "pre-wrap");
      return;
    }
    let enumValue = value.trim().toLowerCase();
    if (["align-items", "align-self", "justify-content", "place-items", "place-content"].includes(prop)) {
      if (enumValue === "start") enumValue = "flex-start";
      if (enumValue === "end") enumValue = "flex-end";
    }
    if (/^(safe|unsafe)\s+/.test(enumValue)) {
      enumValue = enumValue.replace(/^(safe|unsafe)\s+/, "");
      if (enumValue === "end") enumValue = "flex-end";
      if (enumValue === "start") enumValue = "flex-start";
    }
    setStyleValue(target, key, parseEnum(prop, enumValue, SIMPLE_ENUMS[prop], at));
    return;
  }
  if (SIMPLE_LENGTHS.includes(prop)) {
    const LOGICAL_SIZE = {
      "min-inline-size": "minWidth",
      "max-inline-size": "maxWidth",
      "min-block-size": "minHeight",
      "max-block-size": "maxHeight",
      "inline-size": "width",
      "block-size": "height"
    };
    const logical = LOGICAL_SIZE[prop];
    if (logical !== void 0) {
      setStyleValue(target, logical, parseLengthWithExpressions(value, resolver, at));
      notes.push(`${at.file}:${at.line}: '${prop}' mapped to ${logical} (LTR layout)`);
      return;
    }
    const key = prop.replace(/-([a-z])/g, (_, char) => char.toUpperCase());
    if (/^normal$/i.test(value.trim())) {
      notes.push(`${at.file}:${at.line}: '${prop}: normal' lowered to auto (no IR normal keyword)`);
      setStyleValue(target, key, "auto");
      return;
    }
    if (/^fit-content(?:\(.*\))?$/i.test(value.trim())) {
      notes.push(`${at.file}:${at.line}: '${prop}: ${value.trim()}' lowered to max-content (fit-content needs layout)`);
      setStyleValue(target, key, "max-content");
      return;
    }
    setStyleValue(target, key, parseLengthWithExpressions(value, resolver, at));
    return;
  }
  if (SIMPLE_NUMBERS.includes(prop)) {
    const key = prop.replace(/-([a-z])/g, (_, char) => char.toUpperCase());
    const resolved = prop === "opacity" ? resolver.number(value, at) : resolver.length(resolver.substitute(value, at), at);
    if (typeof resolved !== "number") throw new CompileError(`'${prop}' must resolve to a px number, got '${value}'`, [at]);
    setStyleValue(target, key, resolved);
    return;
  }
  throw new CompileError(`CSS property '${prop}' is not supported by IR v0`, [at]);
}
function applyFlex(target, value, resolver, at) {
  const substituted = resolver.substitute(value, at).trim().toLowerCase();
  if (substituted === "none") {
    target.flexGrow = 0;
    target.flexShrink = 0;
    target.flexBasis = "auto";
    return;
  }
  if (substituted === "auto") {
    target.flexGrow = 1;
    target.flexShrink = 1;
    target.flexBasis = "auto";
    return;
  }
  const parts = splitValues(substituted);
  const numbers = [];
  let basis;
  for (const part of parts) {
    if (/^-?[\d.]+$/.test(part)) {
      if (numbers.length === 2 && Number(part) === 0) {
        basis = 0;
        continue;
      }
      numbers.push(Number(part));
      continue;
    }
    basis = resolver.length(part, at);
  }
  if (numbers.length > 2) throw new CompileError(`unsupported flex shorthand '${value}'`, [at]);
  target.flexGrow = numbers[0] ?? 1;
  target.flexShrink = numbers[1] ?? (numbers[0] === void 0 ? 1 : 1);
  target.flexBasis = basis ?? (numbers.length === 1 ? "0%" : "auto");
}
function parseEnum(prop, value, allowed, at) {
  const normalized = value.trim().toLowerCase();
  if (!allowed.includes(normalized)) throw new CompileError(`${prop}: '${value}' is not one of ${allowed.join("|")}`, [at]);
  return normalized;
}
function parseSelector(rule2, source) {
  const raw = rule2.selector;
  const at = ruleLocation(source, rule2);
  if (/:global\(/.test(raw)) throw new CompileError(`:global() selectors have no native mapping ('${raw}')`, [at]);
  const parts = raw.split(",").map((part) => part.trim()).filter(Boolean);
  return parts.map((part) => {
    const normalized = part.replace(/^\.([A-Za-z_][A-Za-z0-9_-]*)(?:\.\1)+/, ".$1");
    const match = /^\.([A-Za-z_][A-Za-z0-9_-]*)((?::[a-z-]+(?:\([^)]*\))?)*)$/.exec(normalized);
    if (match === null) {
      throw new CompileError(`selector '${part}' is not a single class selector (kinds: .class[:state])`, [at]);
    }
    const className = match[1];
    const pseudo = match[2] ?? "";
    if (pseudo === "") return { className, raw: part };
    const tokens = pseudo.match(/:[a-z-]+(?:\([^)]*\))?/g) ?? [];
    let state;
    let note;
    for (const token of tokens) {
      if (token.startsWith(":not(")) {
        note = `selector '${part}': '${token}' is ignored (IR v0 styles are per class, there is no negation)`;
        continue;
      }
      if (token === ":enabled") {
        note = `selector '${part}': ':enabled' ignored (enabled is the default state)`;
        continue;
      }
      const mapped = STATE_PSEUDO[token];
      if (mapped === void 0) {
        if (/^:(first|last|only)-child$/i.test(token) || /^:nth-(last-)?child\(/i.test(token)) {
          note = `selector '${part}': structural pseudo-class '${token}' ignored (IR v0 has no child index; rule applies to every instance of the class)`;
          continue;
        }
        throw new CompileError(`pseudo-class '${token}' is not supported (only :hover :focus :focus-visible :active :disabled)`, [at]);
      }
      if (state !== void 0 && state !== mapped) {
        throw new CompileError(`selector '${part}' combines several states; IR v0 carries one state per patch`, [at]);
      }
      state = mapped;
    }
    return { className, ...state === void 0 ? {} : { state }, raw: part, ...note === void 0 ? {} : { note } };
  });
}
function flushBoxSizing(build, target, padding, at) {
  if (build.boxSizing !== "content-box") return;
  const paddingTotal = (axis) => {
    const sides = axis === "x" ? ["left", "right"] : ["top", "bottom"];
    let total = 0;
    for (const side of sides) {
      const value = padding[side];
      if (value === void 0) continue;
      if (typeof value !== "number") {
        throw new CompileError(
          `box-sizing: content-box needs px padding to convert the border-box size, got padding-${side}: '${String(value)}'`,
          [at]
        );
      }
      total += value;
    }
    return total;
  };
  const borderWidth = (side) => {
    const explicit = build.borders[side];
    if (explicit !== void 0) return explicit.width;
    if (build.uniformBorder !== void 0) return build.uniformBorder.width;
    if (build.borderStyle === "none") return 0;
    return build.borderWidth ?? 0;
  };
  const extra = (axis) => axis === "x" ? paddingTotal("x") + borderWidth("left") + borderWidth("right") : paddingTotal("y") + borderWidth("top") + borderWidth("bottom");
  const sizes = [
    ["width", "x"],
    ["height", "y"],
    ["minWidth", "x"],
    ["minHeight", "y"],
    ["maxWidth", "x"],
    ["maxHeight", "y"],
    ["flexBasis", "x"]
  ];
  for (const [key, axis] of sizes) {
    const value = target[key];
    if (value === void 0) continue;
    if (typeof value !== "number") {
      throw new CompileError(
        `box-sizing: content-box cannot convert ${key} '${String(value)}' to a border-box size at compile time (only px numbers are convertible)`,
        [at]
      );
    }
    setStyleValue(target, key, value + extra(axis));
  }
}
function flushBorders(build, target) {
  const sides = Object.entries(build.borders);
  const uniform = build.uniformBorder;
  if (sides.length === 0) {
    if (uniform !== void 0) {
      if (uniform.width > 0) target.border = uniform;
      return;
    }
    if (build.borderWidth !== void 0 || build.borderColor !== void 0 || build.borderStyle !== void 0) {
      const width = build.borderWidth ?? 1;
      const style = build.borderStyle;
      if (style === "none" || width === 0) return;
      if (build.borderColor === void 0) {
        throw new CompileError("border-width requires an explicit border-color (currentColor has no compile-time value)", [{ file: "", line: 1, column: 1 }]);
      }
      target.border = { width, color: build.borderColor };
    }
    return;
  }
  const colors = /* @__PURE__ */ new Set();
  for (const side of ["top", "right", "bottom", "left"]) {
    const sideBorder = build.borders[side] ?? uniform;
    if (sideBorder === void 0) continue;
    if (sideBorder.width === 0) continue;
    colors.add(sideBorder.color);
  }
  if (colors.size > 1) {
    throw new CompileError("per-side borders with different colors are not supported (IR v0 has one border color)", [{ file: "", line: 1, column: 1 }]);
  }
  for (const side of ["top", "right", "bottom", "left"]) {
    const sideBorder = build.borders[side] ?? uniform;
    if (sideBorder === void 0 || sideBorder.width === 0) continue;
    target[`border${side[0].toUpperCase()}${side.slice(1)}`] = sideBorder;
  }
}
function compileCssModule(file, resolver, allocate, options = {}) {
  const source = new SourceFile(file, import_node_fs2.default.readFileSync(file, "utf8"));
  const classes = /* @__PURE__ */ new Map();
  const styles = /* @__PURE__ */ new Map();
  const builds = /* @__PURE__ */ new Map();
  const breakpoints = [];
  const mediaBreakpoints = /* @__PURE__ */ new Map();
  const structuralRules = [];
  let structuralOrder = 0;
  const unsupported = [];
  const notes = [];
  const cssNodes = sourceNodes(source, file);
  const positionTryRules = /* @__PURE__ */ new Map();
  for (const node of cssNodes) {
    if (node.type !== "atrule" || node.name.toLowerCase() !== "position-try") continue;
    const name = node.params.trim();
    const at = ruleLocation(source, node);
    if (!/^--[A-Za-z_][\w-]*$/.test(name) || node.nodes === void 0 || node.nodes.length === 0) throw new CompileError("@position-try needs a named fallback and declarations", [at]);
    if (positionTryRules.has(name)) throw new CompileError(`duplicate @position-try '${name}'`, [at]);
    for (const child of node.nodes) {
      if (child.type === "comment") continue;
      if (child.type !== "decl" || !["top", "right", "bottom", "left", "align-self", "justify-self"].includes(child.prop.toLowerCase())) throw new CompileError(`@position-try '${name}' contains a declaration not represented by native AttachTo`, [at]);
    }
    positionTryRules.set(name, node);
  }
  if (/(?:^|[^\w.])[\d.]+(?:em|rem|ch)\b/i.test(source.code)) {
    notes.push("relative units em/rem/ch resolved at compile time against a 16px root (ch = 8px digit advance)");
  }
  const buildFor = (className) => {
    const existing = builds.get(className);
    if (existing !== void 0) return existing;
    const styleId = allocate();
    const build = { styleId, base: {}, states: {}, borders: {}, media: {} };
    builds.set(className, build);
    classes.set(className, styleId);
    styles.set(styleId, build.base);
    return build;
  };
  const handleRule = (rule2, mediaName) => {
    const localVars = /* @__PURE__ */ new Map();
    rule2.walkDecls((decl2) => {
      const prop = decl2.prop.trim().toLowerCase();
      if (prop.startsWith("--")) localVars.set(prop, decl2.value.trim());
    });
    const selectorParts = splitTopLevel(rule2.selector, ",").map((part) => part.trim()).filter(Boolean);
    if (selectorParts.some((part) => part.includes("::"))) {
      notes.push(`${ruleLocation(source, rule2).file}:${ruleLocation(source, rule2).line}: pseudo-element rule '${rule2.selector}' dropped (IR renders elements only)`);
      return;
    }
    const isSimple = selectorParts.every((part) => !part.includes(":has(") && !part.includes(":empty") && /^\.[A-Za-z_][A-Za-z0-9_-]*(?::[a-z-]+(?:\([^)]*\))?)*$/.test(part));
    if (!isSimple) {
      const at = ruleLocation(source, rule2);
      for (const part of selectorParts) {
        const subject = splitSelectorCompounds(part).pop() ?? "";
        for (const classMatch of subject.matchAll(/\.([A-Za-z_][A-Za-z0-9_-]*)/g)) {
          buildFor(classMatch[1]);
        }
        const state = subjectStateOf(part);
        const build = { styleId: `rule${structuralOrder}`, base: {}, states: {}, borders: {}, media: {} };
        const target = state === void 0 ? build.base : build.states[state] ??= {};
        rule2.walkDecls((decl2) => applyDeclaration(target, build, decl2, resolver, source, notes, localVars, positionTryRules));
        flushBorders(build, target);
        if (Object.keys(target).length === 0) continue;
        structuralRules.push({
          selector: part,
          file,
          line: at.line,
          column: at.column,
          order: structuralOrder++,
          patch: target,
          ...state === void 0 ? {} : { state },
          ...mediaName === void 0 ? {} : { media: mediaName }
        });
      }
      return;
    }
    const selectors = parseSelector(rule2, source);
    const perClass = /* @__PURE__ */ new Map();
    for (const selector of selectors) {
      if (selector.note !== void 0) notes.push(selector.note);
      if (mediaName !== void 0 && selector.state !== void 0) {
        throw new CompileError(`state ':${selector.state}' inside @media is not lowered (breakpoint patches are base-only)`, [ruleLocation(source, rule2)]);
      }
      const build = buildFor(selector.className);
      perClass.set(`${selector.className}:${selector.state ?? "base"}`, build);
      const target = mediaName !== void 0 ? build.media[mediaName] ??= {} : selector.state === void 0 ? build.base : build.states[selector.state] ??= {};
      rule2.walkDecls((decl2) => applyDeclaration(target, build, decl2, resolver, source, notes, localVars, positionTryRules));
    }
    if (mediaName !== void 0) return;
    for (const build of new Set(perClass.values())) {
      const isBase = [...perClass.entries()].some(([key, value]) => value === build && key.endsWith(":base"));
      flushBorders(build, isBase ? build.base : build.states[[...perClass.entries()].find(([, value]) => value === build)[0].split(":")[1]]);
    }
  };
  const handleAtRule = (atRule2) => {
    const name = atRule2.name.toLowerCase();
    const at = ruleLocation(source, atRule2);
    if (name === "position-try") return;
    if (name === "import") {
      if (options.followImports === void 0) throw new CompileError("@import is only supported through the package CSS graph", [at]);
      const params = atRule2.params.trim().replace(/^url\(\s*['"]?|['"]?\s*\)$/g, "").replace(/^['"]|['"]$/g, "");
      if (/^(https?:)?\/\//.test(params)) throw new CompileError(`remote @import '${params}' is not supported (offline compile)`, [at]);
      const imported = import_node_path2.default.resolve(import_node_path2.default.dirname(file), params);
      if (!import_node_fs2.default.existsSync(imported)) throw new CompileError(`@import '${params}' does not resolve to a file`, [at]);
      if (!options.followImports.has(imported)) {
        const nested = compileCssModule(imported, resolver, allocate, options);
        options.followImports.set(imported, nested);
        for (const [className, styleId] of nested.classes) classes.set(className, styleId);
        for (const [styleId, style] of nested.styles) styles.set(styleId, style);
        for (const nestedRule of nested.structuralRules) {
          structuralRules.push({ ...nestedRule, order: structuralOrder++ });
        }
        breakpoints.push(...nested.breakpoints);
        for (const [breakpoint, width] of nested.mediaBreakpoints) {
          const existing = mediaBreakpoints.get(breakpoint);
          if (existing !== void 0 && existing !== width) {
            throw new CompileError(`breakpoint '${breakpoint}' is imported with conflicting widths ${existing}px / ${width}px`, [at]);
          }
          mediaBreakpoints.set(breakpoint, width);
        }
      }
      return;
    }
    if (name === "media") {
      const query = atRule2.params.trim();
      if (atRule2.nodes !== void 0 && atRule2.nodes.length > 0) {
        const hasDecls = atRule2.nodes.some((child) => child.type === "rule");
        if (hasDecls) {
          if (/\(\s*width\s*>=\s*\d*\.?\d+px\s*\)|\(\s*min-width\s*:/i.test(query)) {
            for (const child of atRule2.nodes) {
              if (child.type === "rule") handleRule(child);
              else if (child.type !== "comment") throw new CompileError(`@media ${query} nests an unsupported at-rule`, [at]);
            }
            notes.push(`${at.file}:${at.line}: '@media ${query}' min-width rule applied unconditionally (native window is desktop width)`);
            breakpoints.push(query);
            return;
          }
          if (/prefers-reduced-motion/i.test(query)) {
            notes.push(`${at.file}:${at.line}: '@media ${query}' dropped (native runtime has no motion preference; transitions are JS-driven)`);
            breakpoints.push(query);
            return;
          }
          const widthBreakpoints = parseWidthBreakpoints(query);
          if (widthBreakpoints !== void 0) {
            for (const breakpoint of widthBreakpoints) {
              const existing = mediaBreakpoints.get(breakpoint.name);
              if (existing !== void 0 && existing !== breakpoint.width) {
                throw new CompileError(`breakpoint '${breakpoint.name}' is defined as ${existing}px and ${breakpoint.width}px`, [at]);
              }
              mediaBreakpoints.set(breakpoint.name, breakpoint.width);
            }
            for (const child of atRule2.nodes) {
              if (child.type === "comment") continue;
              if (child.type === "rule") {
                for (const breakpoint of widthBreakpoints) handleRule(child, breakpoint.name);
                continue;
              }
              if (child.type === "atrule") {
                const nestedName = child.name.toLowerCase();
                if (nestedName === "media" || nestedName === "supports" || nestedName === "layer") {
                  const nestedRules = (child.nodes ?? []).filter((node) => node.type === "rule");
                  for (const nested of nestedRules) {
                    for (const breakpoint of widthBreakpoints) handleRule(nested, breakpoint.name);
                  }
                  notes.push(`${at.file}:${at.line}: nested @${nestedName} inside @media flattened (IR has one breakpoint per patch)`);
                  continue;
                }
              }
              throw new CompileError(`@media ${query} nests an unsupported at-rule`, [at]);
            }
            notes.push(`${at.file}:${at.line}: '@media ${query}' lowered to breakpoint${widthBreakpoints.length > 1 ? "s" : ""} ${widthBreakpoints.map((entry) => entry.name).join(", ")}`);
            breakpoints.push(query);
            return;
          }
          const capability = capabilityOf(query);
          if (capability === "applies") {
            for (const child of atRule2.nodes) {
              if (child.type === "rule") handleRule(child);
              else throw new CompileError(`@media ${query} nests an unsupported at-rule`, [at]);
            }
            notes.push(`${at.file}:${at.line}: '@media ${query}' applied unconditionally (native desktop is hover/fine)`);
            breakpoints.push(query);
            return;
          }
          if (capability === "never") {
            notes.push(`${at.file}:${at.line}: '@media ${query}' does not match a desktop pointer device; rules dropped`);
            breakpoints.push(query);
            return;
          }
          throw new CompileError(
            `@media ${query} is not lowered (only max-width breakpoints, hover and pointer queries are supported)`,
            [at]
          );
        }
      }
      breakpoints.push(query);
      return;
    }
    if (name === "property") {
      notes.push(`${at.file}:${at.line}: @property registration skipped (initial values are read by the compiler)`);
      return;
    }
    if (name === "container" || name === "supports" || name === "layer") {
      notes.push(`${at.file}:${at.line}: @${atRule2.name} has no IR v0 field; rules dropped (container/capability queries are native)`);
      return;
    }
    if (name === "keyframes" || name === "-webkit-keyframes") {
      notes.push(`${at.file}:${at.line}: '@${atRule2.name}' has no IR v0 field; dropped (animations are JS-driven)`);
      return;
    }
    throw new CompileError(`CSS at-rule '@${atRule2.name}' is not supported by IR v0`, [at]);
  };
  for (const node of cssNodes) {
    if (node.type === "rule") handleRule(node);
    else if (node.type === "atrule") handleAtRule(node);
  }
  for (const build of builds.values()) {
    if (build.boxSizing === "content-box" && build.boxSizingAt !== void 0) {
      flushBoxSizing(build, build.base, build.base.padding ?? {}, build.boxSizingAt);
      for (const patch of Object.values(build.states)) {
        if (patch === void 0) continue;
        flushBoxSizing(build, patch, patch.padding ?? build.base.padding ?? {}, build.boxSizingAt);
      }
    }
    const sideStates = build.states;
    if (Object.keys(sideStates).length > 0) {
      const states = {};
      for (const [state, patch] of Object.entries(sideStates)) {
        if (patch !== void 0 && Object.keys(patch).length > 0) states[state] = patch;
      }
      if (Object.keys(states).length > 0) build.base.states = states;
    }
    if (Object.keys(build.media).length > 0) build.base.media = build.media;
    const unsupportedKeys = Object.keys(build.base).filter((key) => key === "borders");
    void unsupportedKeys;
  }
  return { file, classes, styles, breakpoints, mediaBreakpoints, structuralRules, unsupported, notes };
}
function sourceNodes(source, file) {
  try {
    return postcss_default.parse(source.code, { from: file }).nodes;
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    throw new CompileError(`cannot parse CSS: ${message}`, [{ file, line: 1, column: 1 }]);
  }
}

// tools/native-plugin-compiler/src/tokens.snapshot.json
var tokens_snapshot_default = {
  sources: [
    "base.css",
    "brand-font.css",
    "corner-shape.css",
    "design-platform.css",
    "focus.css",
    "gradient-shadow-text.css",
    "onboarding.css",
    "scrollbar.css",
    "shiki.css"
  ],
  designSource: "../../.research/upstream/dsh-full/packages/client/ui-theme/src/styles/design-platform.css",
  themes: {
    light: {
      "--dsh-font-family-text-default": "-apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC',\n    'Hiragino Sans GB', 'Microsoft YaHei', 'Helvetica Neue', Helvetica, Arial, sans-serif",
      "--dsw-font-family": "var(--dsh-font-family-text, var(--dsh-font-family-text-default)), var(--dsh-font-family-text-default)",
      "--dsw-font-family-brand": "'Montserrat', var(--dsh-font-family-text-default)",
      "--dsh-font-family-code-default": "'SF Mono', 'JetBrains Mono', 'Fira Code', Consolas,\n    'Liberation Mono', Menlo, Courier, 'PingFang SC', 'Microsoft YaHei'",
      "--ds-font-family-code": "var(--dsh-font-family-code, var(--dsh-font-family-code-default)), var(--dsh-font-family-code-default)",
      "--ds-ease-in-out": "cubic-bezier(0.4, 0, 0.2, 1)",
      "--ds-transition-duration": "0.2s",
      "--ds-transition-duration-fast": "0.1s",
      "--ds-transition-duration-slow": "0.3s",
      "--dsw-radius-xs": "4px",
      "--dsw-radius-sm": "8px",
      "--dsw-radius-md": "12px",
      "--dsw-radius-lg": "16px",
      "--dsw-radius-xl": "20px",
      "--dsw-radius-panel": "28px",
      "--dsw-alias-settings-card-fill": "var(--dsw-alias-bg-layer-2)",
      "--dsw-alias-settings-card-stroke": "var(--dsw-alias-border-l4)",
      "--dsw-static-amber-100": "rgb(254, 245, 231)",
      "--dsw-static-amber-400": "rgb(247, 173, 49)",
      "--dsw-static-amber-500": "rgb(245, 158, 11)",
      "--dsw-static-amber-600": "rgb(221, 134, 41)",
      "--dsw-static-amber-900": "rgb(39, 36, 31)",
      "--dsw-static-blue-100": "rgb(219, 234, 254)",
      "--dsw-static-blue-300": "rgb(147, 197, 253)",
      "--dsw-static-blue-400": "rgb(96, 165, 250)",
      "--dsw-static-blue-450": "rgb(77, 147, 248)",
      "--dsw-static-blue-500": "rgb(59, 130, 246)",
      "--dsw-static-blue-50": "rgb(239, 246, 255)",
      "--dsw-static-blue-50p": "rgb(234, 243, 255)",
      "--dsw-static-blue-600": "rgb(37, 99, 235)",
      "--dsw-static-blue-75": "rgb(229, 240, 255)",
      "--dsw-static-blue-800": "rgb(30, 64, 175)",
      "--dsw-static-blue-900": "rgb(14, 48, 116)",
      "--dsw-static-blue-950": "rgb(23, 37, 84)",
      "--dsw-static-deepseek-100": "rgb(228, 237, 253)",
      "--dsw-static-deepseek-200": "rgb(211, 226, 255)",
      "--dsw-static-deepseek-300": "rgb(183, 200, 254)",
      "--dsw-static-deepseek-400": "rgb(122, 170, 255)",
      "--dsw-static-deepseek-450": "rgb(86, 134, 254)",
      "--dsw-static-deepseek-500": "rgb(65, 118, 230)",
      "--dsw-static-deepseek-50": "rgb(237, 243, 254)",
      "--dsw-static-deepseek-600": "rgb(72, 104, 178)",
      "--dsw-static-deepseek-700-delete": "rgb(47, 76, 143)",
      "--dsw-static-deepseek-800": "rgb(52, 65, 91)",
      "--dsw-static-deepseek-900": "rgb(40, 49, 66)",
      "--dsw-static-green-100": "rgb(230, 250, 237)",
      "--dsw-static-green-400": "rgb(78, 209, 126)",
      "--dsw-static-green-500": "rgb(34, 197, 94)",
      "--dsw-static-green-500-a08": "rgb(34 197 94 / 8%)",
      "--dsw-static-green-500-a12": "rgb(34 197 94 / 12%)",
      "--dsw-static-green-900": "rgb(35, 60, 44)",
      "--dsw-static-neutral-00": "rgb(255, 255, 255)",
      "--dsw-static-neutral-1000": "rgb(0, 0, 0)",
      "--dsw-static-neutral-100": "rgb(245, 245, 245)",
      "--dsw-static-neutral-150": "rgb(237, 237, 237)",
      "--dsw-static-neutral-200": "rgb(229, 229, 229)",
      "--dsw-static-neutral-250": "rgb(220, 220, 220)",
      "--dsw-static-neutral-300": "rgb(212, 212, 212)",
      "--dsw-static-neutral-400": "rgb(162, 164, 166)",
      "--dsw-static-neutral-500": "rgb(127, 130, 135)",
      "--dsw-static-neutral-50": "rgb(250, 250, 250)",
      "--dsw-static-neutral-550": "rgb(101, 103, 107)",
      "--dsw-static-neutral-600": "rgb(84, 85, 87)",
      "--dsw-static-neutral-700": "rgb(60, 60, 61)",
      "--dsw-static-neutral-800": "rgb(41, 41, 41)",
      "--dsw-static-neutral-850": "rgb(33, 33, 35)",
      "--dsw-static-neutral-900": "rgb(15, 15, 15)",
      "--dsw-static-neutral-bluish-00": "rgb(255, 255, 255)",
      "--dsw-static-neutral-bluish-1000": "rgb(15, 17, 21)",
      "--dsw-static-neutral-bluish-100": "rgb(235, 238, 242)",
      "--dsw-static-neutral-bluish-150": "rgb(233, 236, 242)",
      "--dsw-static-neutral-bluish-200": "rgb(225, 229, 238)",
      "--dsw-static-neutral-bluish-300": "rgb(207, 211, 214)",
      "--dsw-static-neutral-bluish-310": "rgb(202, 210, 219)",
      "--dsw-static-neutral-bluish-400": "rgb(173, 178, 184)",
      "--dsw-static-neutral-bluish-500": "rgb(151, 157, 166)",
      "--dsw-static-neutral-bluish-50": "rgb(249, 250, 251)",
      "--dsw-static-neutral-bluish-55": "rgb(245, 247, 250)",
      "--dsw-static-neutral-bluish-600": "rgb(129, 133, 140)",
      "--dsw-static-neutral-bluish-60": "rgb(245, 246, 247)",
      "--dsw-static-neutral-bluish-700": "rgb(97, 102, 107)",
      "--dsw-static-neutral-bluish-750": "rgb(67, 69, 74)",
      "--dsw-static-neutral-bluish-75": "rgb(241, 243, 245)",
      "--dsw-static-neutral-bluish-800": "rgb(53, 54, 56)",
      "--dsw-static-neutral-bluish-850": "rgb(44, 44, 46)",
      "--dsw-static-neutral-bluish-875": "rgb(35, 35, 36)",
      "--dsw-static-neutral-bluish-900": "rgb(27, 27, 28)",
      "--dsw-static-neutral-bluish-90": "rgb(237, 240, 244)",
      "--dsw-static-neutral-bluish-950": "rgb(21, 21, 23)",
      "--dsw-static-red-100": "rgb(254, 226, 226)",
      "--dsw-static-red-400": "rgb(242, 90, 90)",
      "--dsw-static-red-400-a12": "rgb(242 90 90 / 12%)",
      "--dsw-static-red-500": "rgb(239, 68, 68)",
      "--dsw-static-red-50": "rgb(254, 242, 242)",
      "--dsw-static-red-600": "rgb(236, 19, 19)",
      "--dsw-static-red-600-a08": "rgb(236 19 19 / 8%)",
      "--dsw-static-red-900": "rgb(87, 12, 12)",
      "--dsw-static-violet-400": "rgb(167, 139, 250)",
      "--dsw-static-violet-600": "rgb(124, 58, 237)",
      "--dsw-alias-bg-base": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-bg-document-preview": "var(--dsw-static-neutral-bluish-100)",
      "--dsw-alias-bg-document-selection": "color-mix(in srgb, var(--dsw-static-blue-500) 40%, transparent)",
      "--dsw-alias-label-document-preview": "var(--dsw-static-neutral-bluish-700)",
      "--dsw-alias-bg-layer-1": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-bg-layer-2": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-bg-layer-3": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-bg-mask-1": "rgba(0, 0, 0, 0.24)",
      "--dsw-alias-bg-mask-2": "rgba(0, 0, 0, 0.12)",
      "--dsw-alias-bg-mask-3": "rgba(0, 0, 0, 0.48)",
      "--dsw-alias-bg-mask-photo": "rgba(0, 0, 0, 0.88)",
      "--dsw-alias-bg-mask-drop": "rgba(255, 255, 255, 0.7)",
      "--dsw-alias-bg-module-platform": "var(--dsw-static-neutral-bluish-60)",
      "--dsw-alias-bg-multi-select": "var(--dsw-static-neutral-bluish-60)",
      "--dsw-alias-bg-overlay": "var(--dsw-static-neutral-bluish-150)",
      "--dsw-alias-bg-skeleton": "rgba(0, 0, 0, 0.04)",
      "--dsw-alias-border-inverted2": "rgba(0, 0, 0, 0)",
      "--dsw-alias-border-inverted": "rgba(0, 0, 0, 0)",
      "--dsw-alias-border-l1": "rgba(0, 0, 0, 0.04)",
      "--dsw-alias-border-l2-darkmode-thin": "rgba(0, 0, 0, 0.1)",
      "--dsw-alias-border-l2": "rgba(0, 0, 0, 0.1)",
      "--dsw-alias-border-l3": "rgba(0, 0, 0, 0.12)",
      "--dsw-alias-border-l4": "rgba(0, 0, 0, 0.16)",
      "--dsw-alias-border-selected": "var(--dsw-static-neutral-bluish-400)",
      "--dsw-alias-brand-primary-invert": "var(--dsw-static-neutral-bluish-1000)",
      "--dsw-alias-brand-primary-new-colorprimary-new-color": "rgb(65, 118, 230)",
      "--dsw-alias-brand-primary": "var(--dsw-static-neutral-bluish-1000)",
      "--dsw-alias-brand-text": "var(--dsw-static-neutral-bluish-1000)",
      "--dsw-alias-button-contrast-fill": "var(--dsw-static-neutral-bluish-700)",
      "--dsw-alias-button-elevated-fill": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-button-floating-fill": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-button-floating-hover": "var(--dsw-static-neutral-bluish-75)",
      "--dsw-alias-button-ghost-active-border": "var(--dsw-static-neutral-bluish-500)",
      "--dsw-alias-button-ghost-active-fill": "var(--dsw-static-neutral-bluish-100)",
      "--dsw-alias-button-ghost-active-hover": "var(--dsw-static-neutral-bluish-150)",
      "--dsw-alias-button-info-fill": "var(--dsw-static-deepseek-500)",
      "--dsw-alias-button-info-hover": "var(--dsw-static-deepseek-400)",
      "--dsw-alias-button-primary-dimmed": "var(--dsw-static-neutral-bluish-100)",
      "--dsw-alias-button-primary-fill": "var(--dsw-alias-brand-primary)",
      "--dsw-alias-button-primary-hover": "var(--dsw-static-neutral-bluish-750)",
      "--dsw-alias-button-tool-bar-fill-invisible": "rgba(31, 31, 31, 0.36)",
      "--dsw-alias-button-tool-bar-fill": "rgba(84, 85, 87, 0.5)",
      "--dsw-alias-button-tool-bar-hover": "rgba(84, 85, 87, 0.6)",
      "--dsw-alias-card-fill": "var(--dsw-static-neutral-50)",
      "--dsw-alias-card-fill-hover": "var(--dsw-static-neutral-100)",
      "--dsw-alias-card-tile-fill": "color-mix(in srgb, var(--dsw-static-neutral-00) 50%, transparent)",
      "--dsw-alias-chart-messages": "var(--dsw-static-blue-450)",
      "--dsw-alias-chart-system": "var(--dsw-static-neutral-bluish-400)",
      "--dsw-alias-chart-tools": "var(--dsw-static-violet-400)",
      "--dsw-alias-hovercard-bg": "var(--dsw-static-neutral-bluish-850)",
      "--dsw-alias-hovercard-label-primary": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-hovercard-label-secondary": "var(--dsw-static-neutral-bluish-300)",
      "--dsw-alias-hovercard-label-tertiary": "var(--dsw-static-neutral-bluish-400)",
      "--dsw-alias-hovercard-state-done": "var(--dsw-static-violet-400)",
      "--dsw-alias-hovercard-state-error": "var(--dsw-static-red-400)",
      "--dsw-alias-illustration-background": "var(--dsw-static-neutral-bluish-55)",
      "--dsw-alias-illustration-backing": "var(--dsw-static-neutral-bluish-310)",
      "--dsw-alias-illustration-detail": "var(--dsw-static-neutral-bluish-310)",
      "--dsw-alias-illustration-inset": "var(--dsw-alias-illustration-surface)",
      "--dsw-alias-illustration-shadow": "var(--dsw-alias-illustration-surface)",
      "--dsw-alias-illustration-surface": "var(--dsw-static-neutral-bluish-90)",
      "--dsw-alias-interactive-bg-active": "rgba(38, 49, 72, 0.1)",
      "--dsw-alias-interactive-bg-hover-accent": "rgba(38, 49, 72, 0.14)",
      "--dsw-alias-interactive-bg-hover-danger": "rgba(236, 19, 19, 0.05)",
      "--dsw-alias-interactive-bg-hover-solid": "var(--dsw-static-neutral-bluish-75)",
      "--dsw-alias-interactive-bg-hover": "rgba(38, 49, 72, 0.06)",
      "--dsw-alias-json-tree-hover": "rgb(60 64 67 / 4%)",
      "--dsw-alias-json-tree-icon": "#5f6368",
      "--dsw-alias-json-tree-keyword": "#1c00cf",
      "--dsw-alias-json-tree-number": "#1c00cf",
      "--dsw-alias-json-tree-property": "#881391",
      "--dsw-alias-json-tree-punctuation": "#202124",
      "--dsw-alias-json-tree-string": "#c41a16",
      "--dsw-alias-label-caption": "var(--dsw-static-neutral-bluish-400)",
      "--dsw-alias-label-deep-diving": "color-mix(in srgb, var(--dsw-static-deepseek-500) 70%, var(--dsw-static-blue-950))",
      "--dsw-alias-label-deep-diving-shimmer": "color-mix(in srgb, var(--dsw-static-deepseek-500) 30%, var(--dsw-static-blue-950))",
      "--dsw-alias-label-dimmed": "var(--dsw-static-neutral-bluish-200)",
      "--dsw-alias-label-on-color": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-label-primary-bluish": "var(--dsw-static-blue-900)",
      "--dsw-alias-label-primary-dimmed": "var(--dsw-static-neutral-bluish-950)",
      "--dsw-alias-label-primary-foreground": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-label-primary-inverted": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-label-primary": "var(--dsw-static-neutral-bluish-1000)",
      "--dsw-alias-label-secondary": "var(--dsw-static-neutral-bluish-700)",
      "--dsw-alias-label-shimmer": "color-mix(in srgb, var(--dsw-static-neutral-1000) 30%, transparent)",
      "--dsw-alias-label-tertiary": "var(--dsw-static-neutral-bluish-600)",
      "--dsw-alias-label-quaternary": "var(--dsw-alias-label-tertiary)",
      "--dsw-alias-menu-icon": "var(--dsw-static-neutral-bluish-800)",
      "--dsw-alias-link": "var(--dsw-static-deepseek-500)",
      "--dsw-alias-markdown-citation": "var(--dsw-static-neutral-bluish-100)",
      "--dsw-alias-markdown-code-block-banner": "var(--dsw-static-neutral-bluish-50)",
      "--dsw-alias-markdown-code-block": "var(--dsw-static-neutral-bluish-50)",
      "--dsw-alias-markdown-code-segment-selected": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-markdown-code-segment-unselected": "var(--dsw-static-neutral-bluish-75)",
      "--dsw-alias-markdown-inline-code": "var(--dsw-static-neutral-50)",
      "--dsw-alias-markdown-placeholder": "var(--dsw-static-neutral-bluish-60)",
      "--dsw-alias-markdown-tag": "var(--dsw-static-neutral-bluish-75)",
      "--dsw-alias-scrollbar-bg-l1": "var(--dsw-static-neutral-200)",
      "--dsw-alias-scrollbar-bg-l2": "var(--dsw-static-neutral-200)",
      "--dsw-alias-scrollbar-hover-l1": "var(--dsw-static-neutral-300)",
      "--dsw-alias-scrollbar-hover-l2": "var(--dsw-static-neutral-300)",
      "--dsw-alias-state-business-primary": "var(--dsw-static-deepseek-500)",
      "--dsw-alias-state-business-tertiary": "var(--dsw-static-deepseek-100)",
      "--dsw-alias-code-diff-added": "var(--dsw-static-green-500-a08)",
      "--dsw-alias-code-diff-deleted": "var(--dsw-static-red-600-a08)",
      "--dsw-alias-file-diff-added-bg": "rgb(230, 244, 231)",
      "--dsw-alias-file-diff-added-gutter": "rgb(237, 247, 237)",
      "--dsw-alias-file-diff-added-marker": "rgb(1, 162, 65)",
      "--dsw-alias-file-diff-deleted-bg": "rgb(252, 230, 226)",
      "--dsw-alias-file-diff-deleted-gutter": "rgb(253, 236, 233)",
      "--dsw-alias-file-diff-deleted-marker": "rgb(186, 39, 35)",
      "--dsw-alias-state-done-primary": "var(--dsw-static-violet-600)",
      "--dsw-alias-state-error-primary": "var(--dsw-static-red-600)",
      "--dsw-alias-state-error-secondary": "var(--dsw-static-red-400)",
      "--dsw-alias-state-idle-primary": "var(--dsw-static-neutral-300)",
      "--dsw-alias-state-success-primary": "var(--dsw-static-green-500)",
      "--dsw-alias-state-success-secondary": "var(--dsw-static-green-400)",
      "--dsw-alias-state-success-tertiary": "var(--dsw-static-green-100)",
      "--dsw-alias-state-warn-label": "var(--dsw-static-amber-600)",
      "--dsw-alias-state-warn-primary": "var(--dsw-static-amber-500)",
      "--dsw-alias-state-warn-secondary": "var(--dsw-static-amber-400)",
      "--dsw-alias-state-warn-tertiary": "var(--dsw-static-amber-100)",
      "--dsw-alias-switch-thumb": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-toast-action": "var(--dsw-static-deepseek-400)",
      "--dsw-alias-toast-bg": "var(--dsw-static-neutral-bluish-800)",
      "--dsw-alias-toast-label": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-tooltip-bg": "var(--dsw-static-neutral-bluish-850)",
      "--dsw-alias-tooltip-key-bg": "color-mix(in srgb, var(--dsw-alias-tooltip-bg), white 18%)",
      "--dsw-alias-tooltip-label": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-trajectory-accent": "var(--dsw-static-blue-500)",
      "--dsw-alias-turn-trigger-bg": "var(--dsw-alias-markdown-code-block)",
      "--dsw-alias-turn-trigger-bg-hover": "var(--dsw-alias-interactive-bg-hover)",
      "--dsw-specific-bubble-highlight": "var(--dsw-static-deepseek-200)",
      "--dsw-specific-bubble": "var(--dsw-static-deepseek-50)",
      "--dsw-specific-file-upload-track": "rgba(0, 0, 0, 0.08)",
      "--dsw-specific-guide-hero": "var(--dsw-static-neutral-200)",
      "--dsw-specific-sidebar-right-flash": "var(--dsw-alias-brand-primary-new-colorprimary-new-color)",
      "--dsw-specific-input-major": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-specific-login-input": "var(--dsw-static-neutral-bluish-50)",
      "--dsw-menu-surface-fill": "rgba(252, 253, 254, 0.7)",
      "--dsw-alias-menu-group-header-fill": "rgba(248, 249, 250, 0.94)",
      "--dsw-specific-menu": "var(--dsw-menu-surface-fill)",
      "--dsw-specific-selector": "var(--dsw-static-neutral-bluish-60)",
      "--dsw-specific-sidebar-fill": "var(--dsw-static-neutral-bluish-50)",
      "--dsw-specific-sidebar-nav-item-active-accent": "var(--dsw-static-deepseek-100)",
      "--dsw-specific-sidebar-nav-item-active": "var(--dsw-static-neutral-bluish-100)",
      "--dsw-specific-tip": "var(--dsw-static-neutral-bluish-60)",
      "--dsw-focus-ring-width": "2px",
      "--dsw-linear-gradient-think": "linear-gradient(180deg, #fff 20.19%, rgba(255, 255, 255, 0) 100%)",
      "--dsw-linear-think-select": "linear-gradient(180deg, #f5f6f7 20.19%, rgba(245, 246, 247, 0) 100%)",
      "--dsw-shadow-lv1": "0 2px 4px 0 rgba(0, 0, 0, 0.05)",
      "--dsw-shadow-lv1-blur": "0 4px 12px 0 rgba(0, 0, 0, 0.02)",
      "--dsw-shadow-lv2": "0 4px 12px 0 rgba(0, 0, 0, 0.02), 0 2px 8px 0 rgba(0, 0, 0, 0.04)",
      "--dsw-shadow-lv3": "0 0 1px 0 rgba(0, 0, 0, 0.2), 0 0 4px 0 rgba(0, 0, 0, 0.02), 0 12px 32px 0 rgba(0, 0, 0, 0.08)",
      "--dsw-elevation-stroke-color": "var(--dsw-alias-border-l4)",
      "--dsw-mask-blur": "none",
      "--dsw-menu-backdrop-filter": "blur(40px) saturate(150%)",
      "--dsw-elevation-stroke": "0 0 0 0.5px var(--dsw-elevation-stroke-color)",
      "--dsw-elevation-panel": "var(--dsw-elevation-stroke), 0 3px 8px 0 rgba(0, 0, 0, 0.03), 0 0 16px 0 rgba(0, 0, 0, 0.02)",
      "--dsw-elevation-prominent": "var(--dsw-elevation-stroke), 0 3px 8px 0 rgba(0, 0, 0, 0.04), 0 0 20px 0 rgba(0, 0, 0, 0.05)",
      "--dsw-elevation-soft": "var(--dsw-elevation-stroke), 0 4px 16px 0 rgba(0, 0, 0, 0.03), 0 0 24px 0 rgba(0, 0, 0, 0.03)",
      "--dsh-content-font-delta": "calc(var(--dsh-content-font-size, 14px) - 14px)",
      "--dsh-content-font-size-secondary": "min(calc(var(--dsh-content-font-size, 14px) - 1px), max(13px, calc(var(--dsh-content-font-size, 14px) - 2px)))",
      "--dsh-content-font-delta-secondary": "calc(var(--dsh-content-font-size-secondary) - 13px)",
      "--dsh-code-font-delta": "calc(var(--dsh-code-font-size, 11px) - 11px)",
      "--dsw-font-markdown-h1": "700 calc(21px + var(--dsh-content-font-delta)) / calc(30px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-h1-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-h1-font-weight": "700",
      "--dsw-font-markdown-h1-line-height": "calc(30px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h1-font-size": "calc(21px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h1-font-style": "normal",
      "--dsw-font-markdown-h2": "700 calc(19px + var(--dsh-content-font-delta)) / calc(28px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-h2-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-h2-font-weight": "700",
      "--dsw-font-markdown-h2-line-height": "calc(28px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h2-font-size": "calc(19px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h2-font-style": "normal",
      "--dsw-font-markdown-h3": "700 calc(18px + var(--dsh-content-font-delta)) / calc(26px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-h3-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-h3-font-weight": "700",
      "--dsw-font-markdown-h3-line-height": "calc(26px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h3-font-size": "calc(18px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h3-font-style": "normal",
      "--dsw-font-markdown-h4": "600 var(--dsh-content-font-size, 14px) / calc(24px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-h4-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-h4-font-weight": "600",
      "--dsw-font-markdown-h4-line-height": "calc(24px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h4-font-size": "var(--dsh-content-font-size, 14px)",
      "--dsw-font-markdown-h4-font-style": "normal",
      "--dsw-font-markdown-base": "var(--dsh-content-font-size, 14px) / calc(24px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-base-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-base-font-weight": "400",
      "--dsw-font-markdown-base-line-height": "calc(24px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-base-font-size": "var(--dsh-content-font-size, 14px)",
      "--dsw-font-markdown-base-font-style": "normal",
      "--dsw-font-markdown-base-strong": "600 var(--dsh-content-font-size, 14px) / calc(24px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-base-strong-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-base-strong-font-weight": "600",
      "--dsw-font-markdown-base-strong-line-height": "calc(24px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-base-strong-font-size": "var(--dsh-content-font-size, 14px)",
      "--dsw-font-markdown-base-strong-font-style": "normal",
      "--dsw-font-markdown-base-italic": "italic var(--dsh-content-font-size, 14px) / calc(24px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-base-italic-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-base-italic-font-weight": "400",
      "--dsw-font-markdown-base-italic-line-height": "calc(24px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-base-italic-font-size": "var(--dsh-content-font-size, 14px)",
      "--dsw-font-markdown-base-italic-font-style": "italic",
      "--dsw-font-markdown-base-strong-italic": "italic 600 var(--dsh-content-font-size, 14px) / calc(24px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-base-strong-italic-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-base-strong-italic-font-weight": "600",
      "--dsw-font-markdown-base-strong-italic-line-height": "calc(24px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-base-strong-italic-font-size": "var(--dsh-content-font-size, 14px)",
      "--dsw-font-markdown-base-strong-italic-font-style": "italic",
      "--dsw-font-markdown-table": "var(--dsh-content-font-size-secondary, 13px)/calc(22px + var(--dsh-content-font-delta-secondary, 0px)) var(--dsw-font-family)",
      "--dsw-font-markdown-table-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-table-font-weight": "400",
      "--dsw-font-markdown-table-line-height": "calc(22px + var(--dsh-content-font-delta-secondary, 0px))",
      "--dsw-font-markdown-table-font-size": "var(--dsh-content-font-size-secondary, 13px)",
      "--dsw-font-markdown-table-font-style": "normal",
      "--dsw-font-markdown-table-head": "500 var(--dsh-content-font-size-secondary, 13px)/calc(22px + var(--dsh-content-font-delta-secondary, 0px)) var(--dsw-font-family)",
      "--dsw-font-markdown-table-head-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-table-head-font-weight": "500",
      "--dsw-font-markdown-table-head-line-height": "calc(22px + var(--dsh-content-font-delta-secondary, 0px))",
      "--dsw-font-markdown-table-head-font-size": "var(--dsh-content-font-size-secondary, 13px)",
      "--dsw-font-markdown-table-head-font-style": "normal",
      "--dsw-font-markdown-small": "12px/20px var(--dsw-font-family)",
      "--dsw-font-markdown-small-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-small-font-weight": "400",
      "--dsw-font-markdown-small-line-height": "20px",
      "--dsw-font-markdown-small-font-size": "12px",
      "--dsw-font-markdown-small-font-style": "normal",
      "--dsw-font-markdown-small-strong": "600 12px/20px var(--dsw-font-family)",
      "--dsw-font-markdown-small-strong-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-small-strong-font-weight": "600",
      "--dsw-font-markdown-small-strong-line-height": "20px",
      "--dsw-font-markdown-small-strong-font-size": "12px",
      "--dsw-font-markdown-small-strong-font-style": "normal",
      "--dsw-font-markdown-small-italic": "italic 12px/20px var(--dsw-font-family)",
      "--dsw-font-markdown-small-italic-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-small-italic-font-weight": "400",
      "--dsw-font-markdown-small-italic-line-height": "20px",
      "--dsw-font-markdown-small-italic-font-size": "12px",
      "--dsw-font-markdown-small-italic-font-style": "italic",
      "--dsw-font-markdown-small-strong-italic": "italic 600 12px/20px var(--dsw-font-family)",
      "--dsw-font-markdown-small-strong-italic-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-small-strong-italic-font-weight": "600",
      "--dsw-font-markdown-small-strong-italic-line-height": "20px",
      "--dsw-font-markdown-small-strong-italic-font-size": "12px",
      "--dsw-font-markdown-small-strong-italic-font-style": "italic",
      "--dsw-font-markdown-code": "calc(12px + var(--dsh-code-font-delta)) / calc(19px + var(--dsh-code-font-delta)) var(--ds-font-family-code)",
      "--dsw-font-markdown-code-font-family": "var(--ds-font-family-code)",
      "--dsw-font-markdown-code-font-weight": "400",
      "--dsw-font-markdown-code-line-height": "calc(19px + var(--dsh-code-font-delta))",
      "--dsw-font-markdown-code-font-size": "calc(12px + var(--dsh-code-font-delta))",
      "--dsw-font-markdown-code-font-style": "normal",
      "--dsw-font-markdown-code-block": "var(--dsh-code-font-size, 11px) / calc(19px + var(--dsh-code-font-delta)) var(--ds-font-family-code)",
      "--dsw-font-markdown-code-block-font-family": "var(--ds-font-family-code)",
      "--dsw-font-markdown-code-block-font-weight": "400",
      "--dsw-font-markdown-code-block-line-height": "calc(19px + var(--dsh-code-font-delta))",
      "--dsw-font-markdown-code-block-font-size": "var(--dsh-code-font-size, 11px)",
      "--dsw-font-markdown-code-block-font-style": "normal",
      "--dsw-font-markdown-code-block-small": "var(--dsh-code-font-size, 11px) / calc(16px + var(--dsh-code-font-delta)) var(--ds-font-family-code)",
      "--dsw-font-markdown-code-block-small-font-family": "var(--ds-font-family-code)",
      "--dsw-font-markdown-code-block-small-font-weight": "400",
      "--dsw-font-markdown-code-block-small-line-height": "calc(16px + var(--dsh-code-font-delta))",
      "--dsw-font-markdown-code-block-small-font-size": "var(--dsh-code-font-size, 11px)",
      "--dsw-font-markdown-code-block-small-font-style": "normal",
      "--dsw-font-xl-24": "600 24px/32px var(--dsw-font-family)",
      "--dsw-font-xl-24-font-family": "var(--dsw-font-family)",
      "--dsw-font-xl-24-font-weight": "600",
      "--dsw-font-xl-24-line-height": "32px",
      "--dsw-font-xl-24-font-size": "24px",
      "--dsw-font-xl-24-font-style": "normal",
      "--dsw-font-l-20": "500 20px/28px var(--dsw-font-family)",
      "--dsw-font-l-20-font-family": "var(--dsw-font-family)",
      "--dsw-font-l-20-font-weight": "500",
      "--dsw-font-l-20-line-height": "28px",
      "--dsw-font-l-20-font-size": "20px",
      "--dsw-font-l-20-font-style": "normal",
      "--dsw-font-m-18": "500 16px/28px var(--dsw-font-family)",
      "--dsw-font-m-18-font-family": "var(--dsw-font-family)",
      "--dsw-font-m-18-font-weight": "500",
      "--dsw-font-m-18-line-height": "28px",
      "--dsw-font-m-18-font-size": "16px",
      "--dsw-font-m-18-font-style": "normal",
      "--dsw-font-base-16": "16px/24px var(--dsw-font-family)",
      "--dsw-font-base-16-font-family": "var(--dsw-font-family)",
      "--dsw-font-base-16-font-weight": "400",
      "--dsw-font-base-16-line-height": "24px",
      "--dsw-font-base-16-font-size": "16px",
      "--dsw-font-base-16-font-style": "normal",
      "--dsw-font-base-strong-16": "500 16px/24px var(--dsw-font-family)",
      "--dsw-font-base-strong-16-font-family": "var(--dsw-font-family)",
      "--dsw-font-base-strong-16-font-weight": "500",
      "--dsw-font-base-strong-16-line-height": "24px",
      "--dsw-font-base-strong-16-font-size": "16px",
      "--dsw-font-base-strong-16-font-style": "normal",
      "--dsw-font-s-14": "14px/22px var(--dsw-font-family)",
      "--dsw-font-s-14-font-family": "var(--dsw-font-family)",
      "--dsw-font-s-14-font-weight": "400",
      "--dsw-font-s-14-line-height": "22px",
      "--dsw-font-s-14-font-size": "14px",
      "--dsw-font-s-14-font-style": "normal",
      "--dsw-font-s-strong-14": "500 14px/22px var(--dsw-font-family)",
      "--dsw-font-s-strong-14-font-family": "var(--dsw-font-family)",
      "--dsw-font-s-strong-14-font-weight": "500",
      "--dsw-font-s-strong-14-line-height": "22px",
      "--dsw-font-s-strong-14-font-size": "14px",
      "--dsw-font-s-strong-14-font-style": "normal",
      "--dsw-font-xs-13": "13px/20px var(--dsw-font-family)",
      "--dsw-font-xs-13-font-family": "var(--dsw-font-family)",
      "--dsw-font-xs-13-font-weight": "400",
      "--dsw-font-xs-13-line-height": "20px",
      "--dsw-font-xs-13-font-size": "13px",
      "--dsw-font-xs-13-font-style": "normal",
      "--dsw-font-xs-strong-13": "500 13px/20px var(--dsw-font-family)",
      "--dsw-font-xs-strong-13-font-family": "var(--dsw-font-family)",
      "--dsw-font-xs-strong-13-font-weight": "500",
      "--dsw-font-xs-strong-13-line-height": "20px",
      "--dsw-font-xs-strong-13-font-size": "13px",
      "--dsw-font-xs-strong-13-font-style": "normal",
      "--dsw-font-xxs-12": "12px/18px var(--dsw-font-family)",
      "--dsw-font-xxs-12-font-family": "var(--dsw-font-family)",
      "--dsw-font-xxs-12-font-weight": "400",
      "--dsw-font-xxs-12-line-height": "18px",
      "--dsw-font-xxs-12-font-size": "12px",
      "--dsw-font-xxs-12-font-style": "normal",
      "--dsw-font-xxs-strong-12": "500 12px/18px var(--dsw-font-family)",
      "--dsw-font-xxs-strong-12-font-family": "var(--dsw-font-family)",
      "--dsw-font-xxs-strong-12-font-weight": "500",
      "--dsw-font-xxs-strong-12-line-height": "18px",
      "--dsw-font-xxs-strong-12-font-size": "12px",
      "--dsw-font-xxs-strong-12-font-style": "normal",
      "--dsw-font-xxxs-11": "11px/14px var(--dsw-font-family)",
      "--dsw-font-xxxs-11-font-family": "var(--dsw-font-family)",
      "--dsw-font-xxxs-11-font-weight": "400",
      "--dsw-font-xxxs-11-line-height": "14px",
      "--dsw-font-xxxs-11-font-size": "11px",
      "--dsw-font-xxxs-11-font-style": "normal",
      "--dsw-font-xxxs-strong-11": "500 11px/14px var(--dsw-font-family)",
      "--dsw-font-xxxs-strong-11-font-family": "var(--dsw-font-family)",
      "--dsw-font-xxxs-strong-11-font-weight": "500",
      "--dsw-font-xxxs-strong-11-line-height": "14px",
      "--dsw-font-xxxs-strong-11-font-size": "11px",
      "--dsw-font-xxxs-strong-11-font-style": "normal",
      "--dsw-alias-onboarding-accent": "rgb(57, 100, 254)",
      "--dsw-gradient-onboarding-violet-stops": "#2a2fb6 33.102%, #8b76f6 50.954%, #c5c0ff 85.326%, #2a2fb6",
      "--dsw-gradient-onboarding-blue-stops": "#3964fe 18.75%, #398efe 51.78%, #6dccff 86.252%, #3964fe",
      "--dsw-gradient-onboarding-cyan-stops": "#0293b4 21.154%, #2dc8eb 50.954%, #aff0ff 85.326%, #0293b4",
      "--dsw-alias-onboarding-card-fill": "color-mix(in srgb, var(--dsw-static-neutral-bluish-00) 80%, transparent)",
      "--dsw-alias-onboarding-secondary-fill": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-onboarding-checkbox-border": "color-mix(in srgb, var(--dsw-static-neutral-bluish-1000) 20%, transparent)",
      "--dsh-scrollbar-thumb": "var(--dsw-alias-scrollbar-bg-l1)",
      "--dsh-scrollbar-thumb-hover": "var(--dsw-alias-scrollbar-hover-l1)",
      "--dsh-scrollbar-thumb-border": "0px",
      "--dsh-scrollbar-track-margin": "0px",
      "--dsh-scrollbar-width": "5px",
      "--shiki-foreground": "var(--dsw-alias-label-primary)",
      "--shiki-background": "var(--dsw-alias-markdown-code-block)",
      "--shiki-token-constant": "#1c7ed6",
      "--shiki-token-string": "#2f9e44",
      "--shiki-token-comment": "#868e96",
      "--shiki-token-keyword": "#d6336c",
      "--shiki-token-parameter": "#e8590c",
      "--shiki-token-function": "#6741d9",
      "--shiki-token-string-expression": "#2b8a3e",
      "--shiki-token-punctuation": "#495057",
      "--shiki-token-link": "#1971c2"
    },
    dark: {
      "--dsh-font-family-text-default": "-apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC',\n    'Hiragino Sans GB', 'Microsoft YaHei', 'Helvetica Neue', Helvetica, Arial, sans-serif",
      "--dsw-font-family": "var(--dsh-font-family-text-default)",
      "--dsw-font-family-brand": "'Montserrat', var(--dsh-font-family-text-default)",
      "--dsh-font-family-code-default": "'SF Mono', 'JetBrains Mono', 'Fira Code', Consolas,\n    'Liberation Mono', Menlo, Courier, 'PingFang SC', 'Microsoft YaHei'",
      "--ds-font-family-code": "var(--dsh-font-family-code-default)",
      "--ds-ease-in-out": "cubic-bezier(0.4, 0, 0.2, 1)",
      "--ds-transition-duration": "0.2s",
      "--ds-transition-duration-fast": "0.1s",
      "--ds-transition-duration-slow": "0.3s",
      "--dsw-radius-xs": "4px",
      "--dsw-radius-sm": "8px",
      "--dsw-radius-md": "12px",
      "--dsw-radius-lg": "16px",
      "--dsw-radius-xl": "20px",
      "--dsw-radius-panel": "28px",
      "--dsw-alias-settings-card-fill": "var(--dsw-alias-bg-layer-2)",
      "--dsw-alias-settings-card-stroke": "var(--dsw-alias-border-l4)",
      "--dsw-static-amber-100": "rgb(254, 245, 231)",
      "--dsw-static-amber-400": "rgb(247, 173, 49)",
      "--dsw-static-amber-500": "rgb(245, 158, 11)",
      "--dsw-static-amber-600": "rgb(221, 134, 41)",
      "--dsw-static-amber-900": "rgb(39, 36, 31)",
      "--dsw-static-blue-100": "rgb(219, 234, 254)",
      "--dsw-static-blue-300": "rgb(147, 197, 253)",
      "--dsw-static-blue-400": "rgb(96, 165, 250)",
      "--dsw-static-blue-450": "rgb(77, 147, 248)",
      "--dsw-static-blue-500": "rgb(59, 130, 246)",
      "--dsw-static-blue-50": "rgb(239, 246, 255)",
      "--dsw-static-blue-50p": "rgb(234, 243, 255)",
      "--dsw-static-blue-600": "rgb(37, 99, 235)",
      "--dsw-static-blue-75": "rgb(229, 240, 255)",
      "--dsw-static-blue-800": "rgb(30, 64, 175)",
      "--dsw-static-blue-900": "rgb(14, 48, 116)",
      "--dsw-static-blue-950": "rgb(23, 37, 84)",
      "--dsw-static-deepseek-100": "rgb(228, 237, 253)",
      "--dsw-static-deepseek-200": "rgb(211, 226, 255)",
      "--dsw-static-deepseek-300": "rgb(183, 200, 254)",
      "--dsw-static-deepseek-400": "rgb(122, 170, 255)",
      "--dsw-static-deepseek-450": "rgb(86, 134, 254)",
      "--dsw-static-deepseek-500": "rgb(65, 118, 230)",
      "--dsw-static-deepseek-50": "rgb(237, 243, 254)",
      "--dsw-static-deepseek-600": "rgb(72, 104, 178)",
      "--dsw-static-deepseek-700-delete": "rgb(47, 76, 143)",
      "--dsw-static-deepseek-800": "rgb(52, 65, 91)",
      "--dsw-static-deepseek-900": "rgb(40, 49, 66)",
      "--dsw-static-green-100": "rgb(230, 250, 237)",
      "--dsw-static-green-400": "rgb(78, 209, 126)",
      "--dsw-static-green-500": "rgb(34, 197, 94)",
      "--dsw-static-green-500-a08": "rgb(34 197 94 / 8%)",
      "--dsw-static-green-500-a12": "rgb(34 197 94 / 12%)",
      "--dsw-static-green-900": "rgb(35, 60, 44)",
      "--dsw-static-neutral-00": "rgb(255, 255, 255)",
      "--dsw-static-neutral-1000": "rgb(0, 0, 0)",
      "--dsw-static-neutral-100": "rgb(245, 245, 245)",
      "--dsw-static-neutral-150": "rgb(237, 237, 237)",
      "--dsw-static-neutral-200": "rgb(229, 229, 229)",
      "--dsw-static-neutral-250": "rgb(220, 220, 220)",
      "--dsw-static-neutral-300": "rgb(212, 212, 212)",
      "--dsw-static-neutral-400": "rgb(162, 164, 166)",
      "--dsw-static-neutral-500": "rgb(127, 130, 135)",
      "--dsw-static-neutral-50": "rgb(250, 250, 250)",
      "--dsw-static-neutral-550": "rgb(101, 103, 107)",
      "--dsw-static-neutral-600": "rgb(84, 85, 87)",
      "--dsw-static-neutral-700": "rgb(60, 60, 61)",
      "--dsw-static-neutral-800": "rgb(41, 41, 41)",
      "--dsw-static-neutral-850": "rgb(33, 33, 35)",
      "--dsw-static-neutral-900": "rgb(15, 15, 15)",
      "--dsw-static-neutral-bluish-00": "rgb(255, 255, 255)",
      "--dsw-static-neutral-bluish-1000": "rgb(15, 17, 21)",
      "--dsw-static-neutral-bluish-100": "rgb(235, 238, 242)",
      "--dsw-static-neutral-bluish-150": "rgb(233, 236, 242)",
      "--dsw-static-neutral-bluish-200": "rgb(225, 229, 238)",
      "--dsw-static-neutral-bluish-300": "rgb(207, 211, 214)",
      "--dsw-static-neutral-bluish-310": "rgb(202, 210, 219)",
      "--dsw-static-neutral-bluish-400": "rgb(173, 178, 184)",
      "--dsw-static-neutral-bluish-500": "rgb(151, 157, 166)",
      "--dsw-static-neutral-bluish-50": "rgb(249, 250, 251)",
      "--dsw-static-neutral-bluish-55": "rgb(245, 247, 250)",
      "--dsw-static-neutral-bluish-600": "rgb(129, 133, 140)",
      "--dsw-static-neutral-bluish-60": "rgb(249, 250, 251)",
      "--dsw-static-neutral-bluish-700": "rgb(97, 102, 107)",
      "--dsw-static-neutral-bluish-750": "rgb(67, 69, 74)",
      "--dsw-static-neutral-bluish-75": "rgb(241, 243, 245)",
      "--dsw-static-neutral-bluish-800": "rgb(53, 54, 56)",
      "--dsw-static-neutral-bluish-850": "rgb(44, 44, 46)",
      "--dsw-static-neutral-bluish-875": "rgb(35, 35, 36)",
      "--dsw-static-neutral-bluish-900": "rgb(27, 27, 28)",
      "--dsw-static-neutral-bluish-90": "rgb(237, 240, 244)",
      "--dsw-static-neutral-bluish-950": "rgb(21, 21, 23)",
      "--dsw-static-red-100": "rgb(254, 226, 226)",
      "--dsw-static-red-400": "rgb(242, 90, 90)",
      "--dsw-static-red-400-a12": "rgb(242 90 90 / 12%)",
      "--dsw-static-red-500": "rgb(239, 68, 68)",
      "--dsw-static-red-50": "rgb(254, 242, 242)",
      "--dsw-static-red-600": "rgb(236, 19, 19)",
      "--dsw-static-red-600-a08": "rgb(236 19 19 / 8%)",
      "--dsw-static-red-900": "rgb(87, 12, 12)",
      "--dsw-static-violet-400": "rgb(167, 139, 250)",
      "--dsw-static-violet-600": "rgb(124, 58, 237)",
      "--dsw-alias-bg-base": "var(--dsw-static-neutral-bluish-950)",
      "--dsw-alias-bg-document-preview": "var(--dsw-static-neutral-bluish-950)",
      "--dsw-alias-bg-document-selection": "color-mix(in srgb, var(--dsw-static-blue-500) 40%, transparent)",
      "--dsw-alias-label-document-preview": "var(--dsw-static-neutral-bluish-300)",
      "--dsw-alias-bg-layer-1": "var(--dsw-static-neutral-bluish-875)",
      "--dsw-alias-bg-layer-2": "var(--dsw-static-neutral-bluish-850)",
      "--dsw-alias-bg-layer-3": "var(--dsw-static-neutral-bluish-800)",
      "--dsw-alias-bg-mask-1": "rgba(0, 0, 0, 0.5)",
      "--dsw-alias-bg-mask-2": "rgba(0, 0, 0, 0.2)",
      "--dsw-alias-bg-mask-3": "rgba(0, 0, 0, 0.48)",
      "--dsw-alias-bg-mask-photo": "rgba(0, 0, 0, 0.88)",
      "--dsw-alias-bg-mask-drop": "rgba(39, 39, 48, 0.7)",
      "--dsw-alias-bg-module-platform": "var(--dsw-static-neutral-bluish-800)",
      "--dsw-alias-bg-multi-select": "var(--dsw-static-neutral-850)",
      "--dsw-alias-bg-overlay": "var(--dsw-static-neutral-bluish-700)",
      "--dsw-alias-bg-skeleton": "rgba(255, 255, 255, 0.08)",
      "--dsw-alias-border-inverted2": "rgba(255, 255, 255, 0.08)",
      "--dsw-alias-border-inverted": "rgba(255, 255, 255, 0.06)",
      "--dsw-alias-border-l1": "rgba(255, 255, 255, 0.06)",
      "--dsw-alias-border-l2-darkmode-thin": "rgba(255, 255, 255, 0.06)",
      "--dsw-alias-border-l2": "rgba(255, 255, 255, 0.12)",
      "--dsw-alias-border-l3": "rgba(255, 255, 255, 0.16)",
      "--dsw-alias-border-l4": "rgba(255, 255, 255, 0.2)",
      "--dsw-alias-border-selected": "var(--dsw-static-neutral-bluish-400)",
      "--dsw-alias-brand-primary-invert": "var(--dsw-static-neutral-bluish-50)",
      "--dsw-alias-brand-primary-new-colorprimary-new-color": "var(--dsw-static-deepseek-450)",
      "--dsw-alias-brand-primary": "var(--dsw-static-neutral-bluish-50)",
      "--dsw-alias-brand-text": "var(--dsw-static-neutral-bluish-50)",
      "--dsw-alias-button-contrast-fill": "var(--dsw-static-neutral-bluish-50)",
      "--dsw-alias-button-elevated-fill": "var(--dsw-static-neutral-bluish-750)",
      "--dsw-alias-button-floating-fill": "var(--dsw-static-neutral-bluish-850)",
      "--dsw-alias-button-floating-hover": "var(--dsw-static-neutral-bluish-800)",
      "--dsw-alias-button-ghost-active-border": "var(--dsw-static-neutral-bluish-600)",
      "--dsw-alias-button-ghost-active-fill": "var(--dsw-static-neutral-bluish-750)",
      "--dsw-alias-button-ghost-active-hover": "var(--dsw-static-neutral-bluish-700)",
      "--dsw-alias-button-info-fill": "var(--dsw-static-deepseek-400)",
      "--dsw-alias-button-info-hover": "var(--dsw-static-deepseek-500)",
      "--dsw-alias-button-primary-dimmed": "var(--dsw-static-neutral-bluish-750)",
      "--dsw-alias-button-primary-fill": "var(--dsw-alias-brand-primary)",
      "--dsw-alias-button-primary-hover": "var(--dsw-static-neutral-bluish-100)",
      "--dsw-alias-button-tool-bar-fill-invisible": "rgba(31, 31, 31, 0.36)",
      "--dsw-alias-button-tool-bar-fill": "rgba(84, 85, 87, 0.5)",
      "--dsw-alias-button-tool-bar-hover": "rgba(84, 85, 87, 0.6)",
      "--dsw-alias-card-fill": "var(--dsw-static-neutral-850)",
      "--dsw-alias-card-fill-hover": "var(--dsw-static-neutral-800)",
      "--dsw-alias-card-tile-fill": "color-mix(in srgb, var(--dsw-static-neutral-00) 5%, transparent)",
      "--dsw-alias-chart-messages": "var(--dsw-static-blue-450)",
      "--dsw-alias-chart-system": "var(--dsw-static-neutral-bluish-400)",
      "--dsw-alias-chart-tools": "var(--dsw-static-violet-400)",
      "--dsw-alias-hovercard-bg": "var(--dsw-static-neutral-bluish-850)",
      "--dsw-alias-hovercard-label-primary": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-hovercard-label-secondary": "var(--dsw-static-neutral-bluish-300)",
      "--dsw-alias-hovercard-label-tertiary": "var(--dsw-static-neutral-bluish-400)",
      "--dsw-alias-hovercard-state-done": "var(--dsw-static-violet-400)",
      "--dsw-alias-hovercard-state-error": "var(--dsw-static-red-400)",
      "--dsw-alias-illustration-background": "var(--dsw-static-neutral-bluish-850)",
      "--dsw-alias-illustration-backing": "var(--dsw-static-neutral-bluish-750)",
      "--dsw-alias-illustration-detail": "var(--dsw-static-neutral-bluish-600)",
      "--dsw-alias-illustration-inset": "var(--dsw-alias-illustration-backing)",
      "--dsw-alias-illustration-shadow": "var(--dsw-alias-illustration-backing)",
      "--dsw-alias-illustration-surface": "var(--dsw-static-neutral-bluish-700)",
      "--dsw-alias-interactive-bg-active": "rgba(255, 255, 255, 0.14)",
      "--dsw-alias-interactive-bg-hover-accent": "rgba(255, 255, 255, 0.24)",
      "--dsw-alias-interactive-bg-hover-danger": "rgba(242, 90, 90, 0.15)",
      "--dsw-alias-interactive-bg-hover-solid": "var(--dsw-static-neutral-bluish-800)",
      "--dsw-alias-interactive-bg-hover": "rgba(255, 255, 255, 0.08)",
      "--dsw-alias-json-tree-hover": "rgb(232 234 237 / 5%)",
      "--dsw-alias-json-tree-icon": "#9aa0a6",
      "--dsw-alias-json-tree-keyword": "#99c8ff",
      "--dsw-alias-json-tree-number": "#99c8ff",
      "--dsw-alias-json-tree-property": "#5db0d7",
      "--dsw-alias-json-tree-punctuation": "#e8eaed",
      "--dsw-alias-json-tree-string": "#f28b82",
      "--dsw-alias-label-caption": "var(--dsw-static-neutral-bluish-600)",
      "--dsw-alias-label-deep-diving": "color-mix(in srgb, var(--dsw-static-deepseek-450) 55%, var(--dsw-static-neutral-bluish-400))",
      "--dsw-alias-label-deep-diving-shimmer": "color-mix(in srgb, var(--dsw-static-blue-300) 65%, var(--dsw-static-deepseek-400))",
      "--dsw-alias-label-dimmed": "var(--dsw-static-neutral-bluish-750)",
      "--dsw-alias-label-on-color": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-label-primary-bluish": "var(--dsw-static-neutral-bluish-50)",
      "--dsw-alias-label-primary-dimmed": "var(--dsw-static-neutral-bluish-100)",
      "--dsw-alias-label-primary-foreground": "var(--dsw-static-neutral-bluish-1000)",
      "--dsw-alias-label-primary-inverted": "var(--dsw-static-neutral-bluish-800)",
      "--dsw-alias-label-primary": "var(--dsw-static-neutral-bluish-50)",
      "--dsw-alias-label-secondary": "var(--dsw-static-neutral-bluish-300)",
      "--dsw-alias-label-shimmer": "color-mix(in srgb, var(--dsw-static-neutral-00) 45%, transparent)",
      "--dsw-alias-label-tertiary": "var(--dsw-static-neutral-bluish-400)",
      "--dsw-alias-label-quaternary": "var(--dsw-alias-label-tertiary)",
      "--dsw-alias-menu-icon": "var(--dsw-alias-label-primary-dimmed)",
      "--dsw-alias-link": "var(--dsw-static-deepseek-400)",
      "--dsw-alias-markdown-citation": "var(--dsw-static-neutral-bluish-800)",
      "--dsw-alias-markdown-code-block-banner": "var(--dsw-static-neutral-bluish-850)",
      "--dsw-alias-markdown-code-block": "var(--dsw-static-neutral-bluish-900)",
      "--dsw-alias-markdown-code-segment-selected": "var(--dsw-static-neutral-bluish-800)",
      "--dsw-alias-markdown-code-segment-unselected": "var(--dsw-static-neutral-bluish-900)",
      "--dsw-alias-markdown-inline-code": "var(--dsw-static-neutral-800)",
      "--dsw-alias-markdown-placeholder": "var(--dsw-static-neutral-bluish-850)",
      "--dsw-alias-markdown-tag": "var(--dsw-static-neutral-bluish-850)",
      "--dsw-alias-scrollbar-bg-l1": "var(--dsw-static-neutral-700)",
      "--dsw-alias-scrollbar-bg-l2": "var(--dsw-static-neutral-600)",
      "--dsw-alias-scrollbar-hover-l1": "var(--dsw-static-neutral-600)",
      "--dsw-alias-scrollbar-hover-l2": "var(--dsw-static-neutral-550)",
      "--dsw-alias-state-business-primary": "var(--dsw-static-deepseek-400)",
      "--dsw-alias-state-business-tertiary": "var(--dsw-static-deepseek-800)",
      "--dsw-alias-code-diff-added": "var(--dsw-static-green-500-a12)",
      "--dsw-alias-code-diff-deleted": "var(--dsw-static-red-400-a12)",
      "--dsw-alias-file-diff-added-bg": "rgb(31, 49, 36)",
      "--dsw-alias-file-diff-added-gutter": "rgb(19, 32, 22)",
      "--dsw-alias-file-diff-added-marker": "rgb(65, 201, 119)",
      "--dsw-alias-file-diff-deleted-bg": "rgb(60, 31, 27)",
      "--dsw-alias-file-diff-deleted-gutter": "rgb(40, 19, 14)",
      "--dsw-alias-file-diff-deleted-marker": "rgb(250, 66, 62)",
      "--dsw-alias-state-done-primary": "var(--dsw-static-violet-400)",
      "--dsw-alias-state-error-primary": "var(--dsw-static-red-400)",
      "--dsw-alias-state-error-secondary": "var(--dsw-static-red-400)",
      "--dsw-alias-state-idle-primary": "var(--dsw-static-neutral-600)",
      "--dsw-alias-state-success-primary": "var(--dsw-static-green-500)",
      "--dsw-alias-state-success-secondary": "var(--dsw-static-green-400)",
      "--dsw-alias-state-success-tertiary": "var(--dsw-static-green-900)",
      "--dsw-alias-state-warn-label": "var(--dsw-static-amber-600)",
      "--dsw-alias-state-warn-primary": "var(--dsw-static-amber-500)",
      "--dsw-alias-state-warn-secondary": "var(--dsw-static-amber-400)",
      "--dsw-alias-state-warn-tertiary": "var(--dsw-static-amber-900)",
      "--dsw-alias-switch-thumb": "var(--dsw-static-neutral-bluish-400)",
      "--dsw-alias-toast-action": "var(--dsw-static-deepseek-400)",
      "--dsw-alias-toast-bg": "var(--dsw-static-neutral-bluish-750)",
      "--dsw-alias-toast-label": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-tooltip-bg": "var(--dsw-static-neutral-bluish-750)",
      "--dsw-alias-tooltip-key-bg": "color-mix(in srgb, var(--dsw-alias-tooltip-bg), white 18%)",
      "--dsw-alias-tooltip-label": "var(--dsw-static-neutral-bluish-00)",
      "--dsw-alias-trajectory-accent": "var(--dsw-static-blue-500)",
      "--dsw-alias-turn-trigger-bg": "var(--dsw-alias-interactive-bg-hover)",
      "--dsw-alias-turn-trigger-bg-hover": "var(--dsw-alias-interactive-bg-active)",
      "--dsw-specific-bubble-highlight": "var(--dsw-static-neutral-bluish-750)",
      "--dsw-specific-bubble": "var(--dsw-static-neutral-bluish-850)",
      "--dsw-specific-file-upload-track": "rgba(0, 0, 0, 0.08)",
      "--dsw-specific-guide-hero": "var(--dsw-static-neutral-700)",
      "--dsw-specific-sidebar-right-flash": "var(--dsw-static-neutral-00)",
      "--dsw-specific-input-major": "var(--dsw-static-neutral-bluish-850)",
      "--dsw-specific-login-input": "var(--dsw-static-neutral-bluish-900)",
      "--dsw-menu-surface-fill": "rgba(48, 49, 54, 0.64)",
      "--dsw-alias-menu-group-header-fill": "rgba(48, 49, 54, 0.94)",
      "--dsw-specific-menu": "var(--dsw-menu-surface-fill)",
      "--dsw-specific-selector": "var(--dsw-static-neutral-bluish-800)",
      "--dsw-specific-sidebar-fill": "var(--dsw-static-neutral-bluish-900)",
      "--dsw-specific-sidebar-nav-item-active-accent": "var(--dsw-static-neutral-bluish-800)",
      "--dsw-specific-sidebar-nav-item-active": "var(--dsw-static-neutral-bluish-750)",
      "--dsw-specific-tip": "var(--dsw-static-neutral-bluish-800)",
      "--dsw-focus-ring-width": "2px",
      "--dsw-linear-gradient-think": "linear-gradient(180deg, #151517 20.19%, rgba(21, 21, 23, 0) 100%)",
      "--dsw-linear-think-select": "linear-gradient(180deg, #232325 20.19%, rgba(35, 35, 37, 0) 100%)",
      "--dsw-shadow-lv1": "0 2px 4px 0 rgba(0, 0, 0, 0.05)",
      "--dsw-shadow-lv1-blur": "0 4px 12px 0 rgba(0, 0, 0, 0.02)",
      "--dsw-shadow-lv2": "0 4px 12px 0 rgba(0, 0, 0, 0.02), 0 2px 8px 0 rgba(0, 0, 0, 0.04)",
      "--dsw-shadow-lv3": "0 0 1px 0 rgba(0, 0, 0, 0.2), 0 0 4px 0 rgba(0, 0, 0, 0.02), 0 12px 32px 0 rgba(0, 0, 0, 0.08)",
      "--dsw-elevation-stroke-color": "var(--dsw-alias-border-l3)",
      "--dsw-mask-blur": "none",
      "--dsw-menu-backdrop-filter": "blur(40px) saturate(150%)",
      "--dsw-elevation-stroke": "0 0 0 0.5px var(--dsw-elevation-stroke-color)",
      "--dsw-elevation-panel": "var(--dsw-elevation-stroke), 0 3px 8px 0 rgba(0, 0, 0, 0.03), 0 0 16px 0 rgba(0, 0, 0, 0.02)",
      "--dsw-elevation-prominent": "var(--dsw-elevation-stroke), 0 3px 8px 0 rgba(0, 0, 0, 0.04), 0 0 20px 0 rgba(0, 0, 0, 0.05)",
      "--dsw-elevation-soft": "var(--dsw-elevation-stroke), 0 4px 16px 0 rgba(0, 0, 0, 0.03), 0 0 24px 0 rgba(0, 0, 0, 0.03)",
      "--dsh-content-font-delta": "calc(var(--dsh-content-font-size, 14px) - 14px)",
      "--dsh-content-font-size-secondary": "min(calc(var(--dsh-content-font-size, 14px) - 1px), max(13px, calc(var(--dsh-content-font-size, 14px) - 2px)))",
      "--dsh-content-font-delta-secondary": "calc(var(--dsh-content-font-size-secondary) - 13px)",
      "--dsh-code-font-delta": "calc(var(--dsh-code-font-size, 11px) - 11px)",
      "--dsw-font-markdown-h1": "700 calc(21px + var(--dsh-content-font-delta)) / calc(30px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-h1-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-h1-font-weight": "700",
      "--dsw-font-markdown-h1-line-height": "calc(30px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h1-font-size": "calc(21px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h1-font-style": "normal",
      "--dsw-font-markdown-h2": "700 calc(19px + var(--dsh-content-font-delta)) / calc(28px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-h2-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-h2-font-weight": "700",
      "--dsw-font-markdown-h2-line-height": "calc(28px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h2-font-size": "calc(19px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h2-font-style": "normal",
      "--dsw-font-markdown-h3": "700 calc(18px + var(--dsh-content-font-delta)) / calc(26px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-h3-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-h3-font-weight": "700",
      "--dsw-font-markdown-h3-line-height": "calc(26px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h3-font-size": "calc(18px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h3-font-style": "normal",
      "--dsw-font-markdown-h4": "600 var(--dsh-content-font-size, 14px) / calc(24px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-h4-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-h4-font-weight": "600",
      "--dsw-font-markdown-h4-line-height": "calc(24px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-h4-font-size": "var(--dsh-content-font-size, 14px)",
      "--dsw-font-markdown-h4-font-style": "normal",
      "--dsw-font-markdown-base": "var(--dsh-content-font-size, 14px) / calc(24px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-base-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-base-font-weight": "400",
      "--dsw-font-markdown-base-line-height": "calc(24px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-base-font-size": "var(--dsh-content-font-size, 14px)",
      "--dsw-font-markdown-base-font-style": "normal",
      "--dsw-font-markdown-base-strong": "600 var(--dsh-content-font-size, 14px) / calc(24px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-base-strong-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-base-strong-font-weight": "600",
      "--dsw-font-markdown-base-strong-line-height": "calc(24px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-base-strong-font-size": "var(--dsh-content-font-size, 14px)",
      "--dsw-font-markdown-base-strong-font-style": "normal",
      "--dsw-font-markdown-base-italic": "italic var(--dsh-content-font-size, 14px) / calc(24px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-base-italic-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-base-italic-font-weight": "400",
      "--dsw-font-markdown-base-italic-line-height": "calc(24px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-base-italic-font-size": "var(--dsh-content-font-size, 14px)",
      "--dsw-font-markdown-base-italic-font-style": "italic",
      "--dsw-font-markdown-base-strong-italic": "italic 600 var(--dsh-content-font-size, 14px) / calc(24px + var(--dsh-content-font-delta)) var(--dsw-font-family)",
      "--dsw-font-markdown-base-strong-italic-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-base-strong-italic-font-weight": "600",
      "--dsw-font-markdown-base-strong-italic-line-height": "calc(24px + var(--dsh-content-font-delta))",
      "--dsw-font-markdown-base-strong-italic-font-size": "var(--dsh-content-font-size, 14px)",
      "--dsw-font-markdown-base-strong-italic-font-style": "italic",
      "--dsw-font-markdown-table": "var(--dsh-content-font-size-secondary, 13px)/calc(22px + var(--dsh-content-font-delta-secondary, 0px)) var(--dsw-font-family)",
      "--dsw-font-markdown-table-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-table-font-weight": "400",
      "--dsw-font-markdown-table-line-height": "calc(22px + var(--dsh-content-font-delta-secondary, 0px))",
      "--dsw-font-markdown-table-font-size": "var(--dsh-content-font-size-secondary, 13px)",
      "--dsw-font-markdown-table-font-style": "normal",
      "--dsw-font-markdown-table-head": "500 var(--dsh-content-font-size-secondary, 13px)/calc(22px + var(--dsh-content-font-delta-secondary, 0px)) var(--dsw-font-family)",
      "--dsw-font-markdown-table-head-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-table-head-font-weight": "500",
      "--dsw-font-markdown-table-head-line-height": "calc(22px + var(--dsh-content-font-delta-secondary, 0px))",
      "--dsw-font-markdown-table-head-font-size": "var(--dsh-content-font-size-secondary, 13px)",
      "--dsw-font-markdown-table-head-font-style": "normal",
      "--dsw-font-markdown-small": "12px/20px var(--dsw-font-family)",
      "--dsw-font-markdown-small-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-small-font-weight": "400",
      "--dsw-font-markdown-small-line-height": "20px",
      "--dsw-font-markdown-small-font-size": "12px",
      "--dsw-font-markdown-small-font-style": "normal",
      "--dsw-font-markdown-small-strong": "600 12px/20px var(--dsw-font-family)",
      "--dsw-font-markdown-small-strong-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-small-strong-font-weight": "600",
      "--dsw-font-markdown-small-strong-line-height": "20px",
      "--dsw-font-markdown-small-strong-font-size": "12px",
      "--dsw-font-markdown-small-strong-font-style": "normal",
      "--dsw-font-markdown-small-italic": "italic 12px/20px var(--dsw-font-family)",
      "--dsw-font-markdown-small-italic-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-small-italic-font-weight": "400",
      "--dsw-font-markdown-small-italic-line-height": "20px",
      "--dsw-font-markdown-small-italic-font-size": "12px",
      "--dsw-font-markdown-small-italic-font-style": "italic",
      "--dsw-font-markdown-small-strong-italic": "italic 600 12px/20px var(--dsw-font-family)",
      "--dsw-font-markdown-small-strong-italic-font-family": "var(--dsw-font-family)",
      "--dsw-font-markdown-small-strong-italic-font-weight": "600",
      "--dsw-font-markdown-small-strong-italic-line-height": "20px",
      "--dsw-font-markdown-small-strong-italic-font-size": "12px",
      "--dsw-font-markdown-small-strong-italic-font-style": "italic",
      "--dsw-font-markdown-code": "calc(12px + var(--dsh-code-font-delta)) / calc(19px + var(--dsh-code-font-delta)) var(--ds-font-family-code)",
      "--dsw-font-markdown-code-font-family": "var(--ds-font-family-code)",
      "--dsw-font-markdown-code-font-weight": "400",
      "--dsw-font-markdown-code-line-height": "calc(19px + var(--dsh-code-font-delta))",
      "--dsw-font-markdown-code-font-size": "calc(12px + var(--dsh-code-font-delta))",
      "--dsw-font-markdown-code-font-style": "normal",
      "--dsw-font-markdown-code-block": "var(--dsh-code-font-size, 11px) / calc(19px + var(--dsh-code-font-delta)) var(--ds-font-family-code)",
      "--dsw-font-markdown-code-block-font-family": "var(--ds-font-family-code)",
      "--dsw-font-markdown-code-block-font-weight": "400",
      "--dsw-font-markdown-code-block-line-height": "calc(19px + var(--dsh-code-font-delta))",
      "--dsw-font-markdown-code-block-font-size": "var(--dsh-code-font-size, 11px)",
      "--dsw-font-markdown-code-block-font-style": "normal",
      "--dsw-font-markdown-code-block-small": "var(--dsh-code-font-size, 11px) / calc(16px + var(--dsh-code-font-delta)) var(--ds-font-family-code)",
      "--dsw-font-markdown-code-block-small-font-family": "var(--ds-font-family-code)",
      "--dsw-font-markdown-code-block-small-font-weight": "400",
      "--dsw-font-markdown-code-block-small-line-height": "calc(16px + var(--dsh-code-font-delta))",
      "--dsw-font-markdown-code-block-small-font-size": "var(--dsh-code-font-size, 11px)",
      "--dsw-font-markdown-code-block-small-font-style": "normal",
      "--dsw-font-xl-24": "600 24px/32px var(--dsw-font-family)",
      "--dsw-font-xl-24-font-family": "var(--dsw-font-family)",
      "--dsw-font-xl-24-font-weight": "600",
      "--dsw-font-xl-24-line-height": "32px",
      "--dsw-font-xl-24-font-size": "24px",
      "--dsw-font-xl-24-font-style": "normal",
      "--dsw-font-l-20": "500 20px/28px var(--dsw-font-family)",
      "--dsw-font-l-20-font-family": "var(--dsw-font-family)",
      "--dsw-font-l-20-font-weight": "500",
      "--dsw-font-l-20-line-height": "28px",
      "--dsw-font-l-20-font-size": "20px",
      "--dsw-font-l-20-font-style": "normal",
      "--dsw-font-m-18": "500 16px/28px var(--dsw-font-family)",
      "--dsw-font-m-18-font-family": "var(--dsw-font-family)",
      "--dsw-font-m-18-font-weight": "500",
      "--dsw-font-m-18-line-height": "28px",
      "--dsw-font-m-18-font-size": "16px",
      "--dsw-font-m-18-font-style": "normal",
      "--dsw-font-base-16": "16px/24px var(--dsw-font-family)",
      "--dsw-font-base-16-font-family": "var(--dsw-font-family)",
      "--dsw-font-base-16-font-weight": "400",
      "--dsw-font-base-16-line-height": "24px",
      "--dsw-font-base-16-font-size": "16px",
      "--dsw-font-base-16-font-style": "normal",
      "--dsw-font-base-strong-16": "500 16px/24px var(--dsw-font-family)",
      "--dsw-font-base-strong-16-font-family": "var(--dsw-font-family)",
      "--dsw-font-base-strong-16-font-weight": "500",
      "--dsw-font-base-strong-16-line-height": "24px",
      "--dsw-font-base-strong-16-font-size": "16px",
      "--dsw-font-base-strong-16-font-style": "normal",
      "--dsw-font-s-14": "14px/22px var(--dsw-font-family)",
      "--dsw-font-s-14-font-family": "var(--dsw-font-family)",
      "--dsw-font-s-14-font-weight": "400",
      "--dsw-font-s-14-line-height": "22px",
      "--dsw-font-s-14-font-size": "14px",
      "--dsw-font-s-14-font-style": "normal",
      "--dsw-font-s-strong-14": "500 14px/22px var(--dsw-font-family)",
      "--dsw-font-s-strong-14-font-family": "var(--dsw-font-family)",
      "--dsw-font-s-strong-14-font-weight": "500",
      "--dsw-font-s-strong-14-line-height": "22px",
      "--dsw-font-s-strong-14-font-size": "14px",
      "--dsw-font-s-strong-14-font-style": "normal",
      "--dsw-font-xs-13": "13px/20px var(--dsw-font-family)",
      "--dsw-font-xs-13-font-family": "var(--dsw-font-family)",
      "--dsw-font-xs-13-font-weight": "400",
      "--dsw-font-xs-13-line-height": "20px",
      "--dsw-font-xs-13-font-size": "13px",
      "--dsw-font-xs-13-font-style": "normal",
      "--dsw-font-xs-strong-13": "500 13px/20px var(--dsw-font-family)",
      "--dsw-font-xs-strong-13-font-family": "var(--dsw-font-family)",
      "--dsw-font-xs-strong-13-font-weight": "500",
      "--dsw-font-xs-strong-13-line-height": "20px",
      "--dsw-font-xs-strong-13-font-size": "13px",
      "--dsw-font-xs-strong-13-font-style": "normal",
      "--dsw-font-xxs-12": "12px/18px var(--dsw-font-family)",
      "--dsw-font-xxs-12-font-family": "var(--dsw-font-family)",
      "--dsw-font-xxs-12-font-weight": "400",
      "--dsw-font-xxs-12-line-height": "18px",
      "--dsw-font-xxs-12-font-size": "12px",
      "--dsw-font-xxs-12-font-style": "normal",
      "--dsw-font-xxs-strong-12": "500 12px/18px var(--dsw-font-family)",
      "--dsw-font-xxs-strong-12-font-family": "var(--dsw-font-family)",
      "--dsw-font-xxs-strong-12-font-weight": "500",
      "--dsw-font-xxs-strong-12-line-height": "18px",
      "--dsw-font-xxs-strong-12-font-size": "12px",
      "--dsw-font-xxs-strong-12-font-style": "normal",
      "--dsw-font-xxxs-11": "11px/14px var(--dsw-font-family)",
      "--dsw-font-xxxs-11-font-family": "var(--dsw-font-family)",
      "--dsw-font-xxxs-11-font-weight": "400",
      "--dsw-font-xxxs-11-line-height": "14px",
      "--dsw-font-xxxs-11-font-size": "11px",
      "--dsw-font-xxxs-11-font-style": "normal",
      "--dsw-font-xxxs-strong-11": "500 11px/14px var(--dsw-font-family)",
      "--dsw-font-xxxs-strong-11-font-family": "var(--dsw-font-family)",
      "--dsw-font-xxxs-strong-11-font-weight": "500",
      "--dsw-font-xxxs-strong-11-line-height": "14px",
      "--dsw-font-xxxs-strong-11-font-size": "11px",
      "--dsw-font-xxxs-strong-11-font-style": "normal",
      "--dsw-alias-onboarding-accent": "rgb(57, 100, 254)",
      "--dsw-gradient-onboarding-violet-stops": "#2a2fb6 33.102%, #8b76f6 50.954%, #c5c0ff 85.326%, #2a2fb6",
      "--dsw-gradient-onboarding-blue-stops": "#3964fe 18.75%, #398efe 51.78%, #6dccff 86.252%, #3964fe",
      "--dsw-gradient-onboarding-cyan-stops": "#0293b4 21.154%, #2dc8eb 50.954%, #aff0ff 85.326%, #0293b4",
      "--dsw-alias-onboarding-card-fill": "color-mix(in srgb, var(--dsw-static-neutral-bluish-850) 80%, transparent)",
      "--dsw-alias-onboarding-secondary-fill": "rgb(72, 73, 76)",
      "--dsw-alias-onboarding-checkbox-border": "var(--dsw-alias-border-l2)",
      "--dsh-scrollbar-thumb": "var(--dsw-alias-scrollbar-bg-l1)",
      "--dsh-scrollbar-thumb-hover": "var(--dsw-alias-scrollbar-hover-l1)",
      "--dsh-scrollbar-thumb-border": "0px",
      "--dsh-scrollbar-track-margin": "0px",
      "--dsh-scrollbar-width": "5px",
      "--shiki-foreground": "var(--dsw-alias-label-primary)",
      "--shiki-background": "var(--dsw-alias-markdown-code-block)",
      "--shiki-token-constant": "#4dabf7",
      "--shiki-token-string": "#69db7c",
      "--shiki-token-comment": "#adb5bd",
      "--shiki-token-keyword": "#faa2c1",
      "--shiki-token-parameter": "#ffa94d",
      "--shiki-token-function": "#b197fc",
      "--shiki-token-string-expression": "#8ce99a",
      "--shiki-token-punctuation": "#ced4da",
      "--shiki-token-link": "#74c0fc"
    }
  },
  platformOverrides: [
    "html[data-platform='darwin'] body",
    "html[data-platform='darwin'] body[data-ds-dark-theme]",
    "html[data-input-modality='pointer'] body :focus-visible:not(:read-write)"
  ]
};

// tools/native-plugin-compiler/src/tokens.ts
var ROOT_FONT_SIZE = 16;
var CH_WIDTH = ROOT_FONT_SIZE / 2;
function relativeUnitPx(unit) {
  switch (unit.toLowerCase()) {
    case "em":
    case "rem":
      return ROOT_FONT_SIZE;
    case "ch":
      return CH_WIDTH;
    default:
      return void 0;
  }
}
var snapshot = tokens_snapshot_default;
function findVarReference(value) {
  const lower = value.toLowerCase();
  let index = lower.indexOf("var(");
  while (index !== -1) {
    const before = index === 0 ? void 0 : value[index - 1];
    if (before === void 0 || !/[A-Za-z0-9_-]/.test(before)) break;
    index = lower.indexOf("var(", index + 4);
  }
  if (index === -1) return null;
  const open = index + 3;
  let depth = 0;
  let end = -1;
  for (let cursor = open; cursor < value.length; cursor += 1) {
    const char = value[cursor];
    if (char === "(") depth += 1;
    else if (char === ")") {
      depth -= 1;
      if (depth === 0) {
        end = cursor;
        break;
      }
    }
  }
  if (end === -1) return null;
  const inner = value.slice(open + 1, end);
  let innerDepth = 0;
  let comma = -1;
  for (let cursor = 0; cursor < inner.length; cursor += 1) {
    const char = inner[cursor];
    if (char === "(") innerDepth += 1;
    else if (char === ")") innerDepth -= 1;
    else if (char === "," && innerDepth === 0) {
      comma = cursor;
      break;
    }
  }
  const name = (comma === -1 ? inner : inner.slice(0, comma)).trim();
  const fallback = comma === -1 ? void 0 : inner.slice(comma + 1).trim();
  return { start: index, end: end + 1, name, ...fallback === void 0 ? {} : { fallback } };
}
function substituteVars(value, lookup, at, depth = 0, approximateUndefined) {
  if (depth > 24) throw new CompileError("token reference cycle (var() nesting > 24)", [at]);
  const reference = findVarReference(value);
  if (reference === null) return value.trim();
  const replacement = lookup(reference.name) ?? reference.fallback ?? approximateUndefined?.(reference.name);
  if (replacement === void 0) {
    throw new CompileError(`undefined design token '${reference.name}' (no value in the ${"theme"} snapshot)`, [at]);
  }
  const next = `${value.slice(0, reference.start)}${replacement}${value.slice(reference.end)}`;
  return substituteVars(next, lookup, at, depth + 1, approximateUndefined);
}
function createResolver(theme, tokens = snapshot, at, fallback, onApproximation, approximateUndefined) {
  const table = tokens.themes[theme];
  if (table === void 0) throw new CompileError(`unknown theme '${theme}' (expected dark|light)`, at ? [at] : []);
  const where = at ?? { file: "<tokens>", line: 1, column: 1 };
  const lookup = (name) => table[name] ?? fallback?.(name);
  const substitute = (value, location) => substituteVars(value, lookup, location, 0, approximateUndefined);
  const raw = (name, location) => {
    const direct = table[name];
    if (direct === void 0) throw new CompileError(`undefined design token '${name}'`, [location]);
    return substituteVars(direct, lookup, location, 0, approximateUndefined);
  };
  return {
    theme,
    raw,
    substitute,
    length: (value, location) => resolveLength(substitute(value, location), location, onApproximation),
    color: (value, location) => resolveColor(substitute(value, location), location),
    number: (value, location) => {
      const resolved = substitute(value, location);
      const parsed = parseNumber(resolved);
      if (parsed === void 0) throw new CompileError(`expected a number, got '${value}'`, [location]);
      return parsed;
    }
  };
}
function parseNumber(value) {
  const match = /^\s*(-?\d+(?:\.\d+)?)\s*$/.exec(value);
  return match === null ? void 0 : Number(match[1]);
}
function tokenizeExpression(value) {
  const tokens = [];
  let index = 0;
  while (index < value.length) {
    const char = value[index];
    if (/\s/.test(char)) {
      index += 1;
      continue;
    }
    if (char === "-" && /[0-9.]/.test(value[index + 1] ?? "") && (tokens.length === 0 || tokens[tokens.length - 1].kind === "op")) {
      const match = /^-\d*\.?\d+/.exec(value.slice(index));
      if (match === null) throw new Error(`bad number in '${value}'`);
      index += match[0].length;
      const unitMatch = /^(%|px|em|rem|ch|vw|vh|vmin|vmax|s|ms|deg|turn|fr)?/.exec(value.slice(index));
      const unit = unitMatch?.[0] ?? "";
      index += unit.length;
      tokens.push({ kind: "number", value: Number(match[0]), unit });
      continue;
    }
    if (/[0-9.]/.test(char)) {
      const match = /^\d*\.?\d+/.exec(value.slice(index));
      if (match === null) throw new Error(`bad number in '${value}'`);
      index += match[0].length;
      const unitMatch = /^(%|px|em|rem|ch|vw|vh|vmin|vmax|s|ms|deg|turn|fr)?/.exec(value.slice(index));
      const unit = unitMatch?.[0] ?? "";
      index += unit.length;
      tokens.push({ kind: "number", value: Number(match[0]), unit });
      continue;
    }
    if ("+-*/(),".includes(char)) {
      tokens.push({ kind: "op", value: char });
      index += 1;
      continue;
    }
    const nameMatch = /^[A-Za-z][A-Za-z0-9-]*/.exec(value.slice(index));
    if (nameMatch !== null) {
      tokens.push({ kind: "name", value: nameMatch[0] });
      index += nameMatch[0].length;
      continue;
    }
    throw new Error(`unexpected character '${char}' in '${value}'`);
  }
  return tokens;
}
function evaluateExpression(value, at, onApproximation) {
  value = value.replace(/anchor\([^)]*\)/gi, "0px");
  let tokens;
  try {
    tokens = tokenizeExpression(value);
  } catch (error) {
    throw new CompileError(error instanceof Error ? error.message : String(error), [at]);
  }
  let cursor = 0;
  const peek = () => tokens[cursor];
  const eat = (op) => {
    const token = peek();
    if (token?.kind === "op" && token.value === op) {
      cursor += 1;
      return true;
    }
    return false;
  };
  const combine = (left, right, op, source) => {
    if (op === "+" || op === "-") {
      if (left.unit === "") return { value: op === "+" ? left.value + right.value : left.value - right.value, unit: right.unit };
      if (right.unit === "") return { value: op === "+" ? left.value + right.value : left.value - right.value, unit: left.unit };
      if (left.unit !== right.unit) {
        if (left.unit === "%" || right.unit === "%") {
          const other = left.unit === "%" ? right : left;
          onApproximation?.(`calc percentage branch dropped in '${source}'`);
          return { value: other.value, unit: other.unit };
        }
        throw new CompileError(`cannot mix ${left.unit} and ${right.unit} in '${source}' at compile time (needs a layout engine)`, [at]);
      }
      return { value: op === "+" ? left.value + right.value : left.value - right.value, unit: left.unit };
    }
    if (op === "*") {
      if (left.unit !== "" && right.unit !== "") throw new CompileError(`cannot multiply two lengths in '${source}'`, [at]);
      return { value: left.value * right.value, unit: left.unit || right.unit };
    }
    if (right.value === 0) throw new CompileError(`division by zero in '${source}'`, [at]);
    return { value: left.value / right.value, unit: left.unit };
  };
  const parsePrimary = (source) => {
    const token = peek();
    if (token === void 0) throw new CompileError(`incomplete expression '${source}'`, [at]);
    if (token.kind === "number") {
      cursor += 1;
      return normalizeQuantity(token.value, token.unit, source, at);
    }
    if (token.kind === "op" && token.value === "(") {
      cursor += 1;
      const inner = parseAdditive(source);
      if (!eat(")")) throw new CompileError(`missing ')' in '${source}'`, [at]);
      return inner;
    }
    if (token.kind === "name") {
      cursor += 1;
      const fn = token.value.toLowerCase();
      if (!eat("(")) throw new CompileError(`unsupported function '${token.value}' in '${source}'`, [at]);
      const args = [];
      if (!eat(")")) {
        do {
          args.push(parseAdditive(source));
        } while (eat(","));
        if (!eat(")")) throw new CompileError(`missing ')' in '${source}'`, [at]);
      }
      return applyMathFunction(fn, args, source, at, onApproximation);
    }
    throw new CompileError(`unexpected token '${String(token.value)}' in '${source}'`, [at]);
  };
  const parseMultiplicative = (source) => {
    let left = parsePrimary(source);
    for (; ; ) {
      if (eat("*")) {
        left = combine(left, parsePrimary(source), "*", source);
        continue;
      }
      if (eat("/")) {
        left = combine(left, parsePrimary(source), "/", source);
        continue;
      }
      return left;
    }
  };
  const parseAdditive = (source) => {
    let left = parseMultiplicative(source);
    for (; ; ) {
      if (eat("+")) {
        left = combine(left, parseMultiplicative(source), "+", source);
        continue;
      }
      if (eat("-")) {
        left = combine(left, parseMultiplicative(source), "-", source);
        continue;
      }
      return left;
    }
  };
  const result = parseAdditive(value);
  if (cursor !== tokens.length) throw new CompileError(`trailing tokens in '${value}'`, [at]);
  return result;
}
function normalizeQuantity(value, unit, source, at) {
  if (unit === "") return { value, unit: "" };
  if (unit === "px") return { value, unit: "px" };
  if (unit === "%") return { value, unit: "%" };
  const factor = relativeUnitPx(unit);
  if (factor !== void 0) return { value: value * factor, unit: "px" };
  throw new CompileError(`unit '${unit}' in '${source}' has no compile-time value (needs a layout engine)`, [at]);
}
function applyMathFunction(name, args, source, at, onApproximation) {
  if (args.length === 0) throw new CompileError(`empty ${name}() in '${source}'`, [at]);
  let effective = args;
  const units = new Set(effective.map((arg) => arg.unit));
  if (units.size > 1) {
    if (name !== "calc" && units.has("%")) {
      const withoutPercent = effective.filter((arg) => arg.unit !== "%");
      if (withoutPercent.length > 0) {
        onApproximation?.(`${name}() dropped percentage branch(es) in '${source}' (px branch wins)`);
        effective = withoutPercent;
      }
    }
    const remainingUnits = new Set(effective.map((arg) => arg.unit));
    if (remainingUnits.size > 1) throw new CompileError(`${name}() mixes units in '${source}'`, [at]);
  }
  const unit = effective[0].unit;
  const values = effective.map((arg) => arg.value);
  switch (name) {
    case "calc":
      if (effective.length !== 1) throw new CompileError(`calc() takes one expression in '${source}'`, [at]);
      return effective[0];
    case "min":
      return { value: Math.min(...values), unit };
    case "max":
      return { value: Math.max(...values), unit };
    case "clamp": {
      if (effective.length === 1) return effective[0];
      if (effective.length === 2) return { value: Math.min(values[0], values[1]), unit };
      if (effective.length !== 3) throw new CompileError(`clamp() takes three arguments in '${source}'`, [at]);
      return { value: Math.min(Math.max(values[0], values[1]), values[2]), unit };
    }
    default:
      throw new CompileError(`unsupported CSS function '${name}()' in '${source}'`, [at]);
  }
}
function resolveLength(value, at, onApproximation) {
  const trimmed = value.trim();
  if (trimmed === "auto" || trimmed === "fill" || trimmed === "none" || trimmed === "max-content" || trimmed === "min-content" || trimmed === "fit-content") return trimmed;
  if (trimmed === "inherit") return "auto";
  if (/^[\d.]/.test(trimmed) && /^-?\d*\.?\d+%$/.test(trimmed)) return trimmed;
  if (/^(calc|min|max|clamp)\(/.test(trimmed)) {
    const quantity = evaluateExpression(trimmed, at, onApproximation);
    if (quantity.unit === "%") {
      throw new CompileError(`'${trimmed}' has only a percentage branch; no px/number branch to fall back to`, [at]);
    }
    if (quantity.unit === "") throw new CompileError(`'${trimmed}' is not a length (missing unit)`, [at]);
    return trim(quantity.value);
  }
  const number = parseNumber(trimmed);
  if (number !== void 0) return number;
  const px = /^(-?\d*\.?\d+)px$/.exec(trimmed);
  if (px !== null) return Number(px[1]);
  const relative = /^(-?\d*\.?\d+)(em|rem|ch)$/.exec(trimmed);
  if (relative !== null) return trim(Number(relative[1]) * relativeUnitPx(relative[2]));
  throw new CompileError(`unsupported length '${trimmed}'`, [at]);
}
function trim(value) {
  return Math.round(value * 1e3) / 1e3;
}
function parseColor(value, at) {
  const trimmed = value.trim().toLowerCase();
  if (trimmed === "transparent") return { r: 0, g: 0, b: 0, a: 0 };
  if (trimmed === "currentcolor") throw new CompileError("currentColor has no compile-time value; set an explicit token color", [at]);
  const hex = /^#([0-9a-f]{3,8})$/.exec(trimmed);
  if (hex !== null) {
    const digits = hex[1];
    const expand = (part) => Number.parseInt(part.length === 1 ? part + part : part, 16);
    if (digits.length === 3 || digits.length === 4) {
      return {
        r: expand(digits[0]),
        g: expand(digits[1]),
        b: expand(digits[2]),
        a: digits.length === 4 ? expand(digits[3]) / 255 : 1
      };
    }
    if (digits.length === 6 || digits.length === 8) {
      return {
        r: expand(digits.slice(0, 2)),
        g: expand(digits.slice(2, 4)),
        b: expand(digits.slice(4, 6)),
        a: digits.length === 8 ? expand(digits.slice(6, 8)) / 255 : 1
      };
    }
    throw new CompileError(`unsupported color '${value}'`, [at]);
  }
  const rgbMatch = /^rgba?\(([^)]*)\)$/.exec(trimmed);
  if (rgbMatch !== null) {
    const parts = rgbMatch[1].split(/[\s,/]+/).filter(Boolean);
    if (parts.length < 3 || parts.length > 4) throw new CompileError(`unsupported color '${value}'`, [at]);
    const channel = (part) => part.endsWith("%") ? Math.round(Number.parseFloat(part) / 100 * 255) : Number.parseFloat(part);
    const alpha = parts[3] === void 0 ? 1 : parts[3].endsWith("%") ? Number.parseFloat(parts[3]) / 100 : Number.parseFloat(parts[3]);
    return { r: channel(parts[0]), g: channel(parts[1]), b: channel(parts[2]), a: alpha };
  }
  const hslMatch = /^hsla?\(([^)]*)\)$/.exec(trimmed);
  if (hslMatch !== null) {
    const parts = hslMatch[1].split(/[\s,/]+/).filter(Boolean);
    if (parts.length < 3) throw new CompileError(`unsupported color '${value}'`, [at]);
    const hue = (Number.parseFloat(parts[0]) % 360 + 360) % 360;
    const saturation = Number.parseFloat(parts[1]) / 100;
    const lightness = Number.parseFloat(parts[2]) / 100;
    const alpha = parts[3] === void 0 ? 1 : parts[3].endsWith("%") ? Number.parseFloat(parts[3]) / 100 : Number.parseFloat(parts[3]);
    return { ...hslToRgb(hue, saturation, lightness), a: alpha };
  }
  throw new CompileError(`unsupported color '${value}' (only hex/rgb/hsl/transparent/color-mix are lowered)`, [at]);
}
function hslToRgb(hue, saturation, lightness) {
  const chroma = (1 - Math.abs(2 * lightness - 1)) * saturation;
  const segment = hue / 60;
  const second = chroma * (1 - Math.abs(segment % 2 - 1));
  let rgb;
  if (segment < 1) rgb = [chroma, second, 0];
  else if (segment < 2) rgb = [second, chroma, 0];
  else if (segment < 3) rgb = [0, chroma, second];
  else if (segment < 4) rgb = [0, second, chroma];
  else if (segment < 5) rgb = [second, 0, chroma];
  else rgb = [chroma, 0, second];
  const match = lightness - chroma / 2;
  return {
    r: Math.round((rgb[0] + match) * 255),
    g: Math.round((rgb[1] + match) * 255),
    b: Math.round((rgb[2] + match) * 255)
  };
}
function mixColors(value, at) {
  const match = /^color-mix\(\s*in\s+srgb\s*,([\s\S]*)\)$/i.exec(value.trim());
  if (match === null) throw new CompileError(`unsupported color-mix '${value}' (only 'in srgb' with two colors)`, [at]);
  const parts = splitTopLevel2(match[1], ",").map((part) => part.trim()).filter(Boolean);
  if (parts.length !== 2) throw new CompileError(`color-mix needs exactly two colors, got ${parts.length}`, [at]);
  const parsed = parts.map((part) => {
    const percentMatch = /(\d*\.?\d+)%\s*$/.exec(part);
    const percent = percentMatch === null ? void 0 : Number(percentMatch[1]);
    const color = percentMatch === null ? part : part.slice(0, percentMatch.index).trim();
    return { rgba: parseColor(color, at), percent };
  });
  let [left, right] = parsed;
  const leftPercent = left.percent;
  const rightPercent = right.percent;
  if (leftPercent === void 0 && rightPercent === void 0) {
    left.percent = 50;
    right.percent = 50;
  } else if (leftPercent === void 0) left.percent = 100 - rightPercent;
  else if (rightPercent === void 0) right.percent = 100 - leftPercent;
  const total = left.percent + right.percent;
  if (total === 0) throw new CompileError(`color-mix percentages sum to zero in '${value}'`, [at]);
  const weightLeft = left.percent / total;
  const weightRight = 1 - weightLeft;
  const mix = (channel) => Math.round(left.rgba[channel] * weightLeft + right.rgba[channel] * weightRight);
  return toHex({ r: mix("r"), g: mix("g"), b: mix("b"), a: left.rgba.a * weightLeft + right.rgba.a * weightRight });
}
function splitTopLevel2(value, delimiter) {
  const parts = [];
  let depth = 0;
  let start = 0;
  for (let index = 0; index < value.length; index += 1) {
    const char = value[index];
    if (char === "(") depth += 1;
    else if (char === ")") depth -= 1;
    else if (char === delimiter && depth === 0) {
      parts.push(value.slice(start, index));
      start = index + 1;
    }
  }
  parts.push(value.slice(start));
  return parts;
}
function toHex(color) {
  const channel = (value) => Math.max(0, Math.min(255, Math.round(value))).toString(16).padStart(2, "0");
  const base = `#${channel(color.r)}${channel(color.g)}${channel(color.b)}`;
  return color.a >= 0.999 ? base : `${base}${channel(color.a * 255)}`;
}
function resolveColor(value, at) {
  const trimmed = value.trim();
  if (/^color-mix\(/i.test(trimmed)) return mixColors(trimmed, at);
  return toHex(parseColor(trimmed, at));
}

// tools/native-plugin-compiler/src/ir.ts
var IR_VERSION = 0;
var ELEMENT_TAGS = [
  "div",
  "span",
  "button",
  "input",
  "label",
  "a",
  "ul",
  "li",
  "p",
  "h1",
  "h2",
  "h3",
  "svg",
  "path",
  "use",
  "img",
  "textarea",
  "select",
  "option"
];
var EVENT_NAMES = [
  "onClick",
  "onChange",
  "onKeyDown",
  "onFocus",
  "onBlur",
  "onPointerEnter",
  "onPointerLeave",
  "onDiscard",
  "onDone",
  "onKeyUpCapture",
  "onCompositionStartCapture",
  "onCompositionEndCapture"
];
var STYLE_STATES = ["hover", "focus", "focus-visible", "active", "disabled"];
var SLOT_KINDS = ["single", "list", "keyed", "chain", "hoc"];
var SLOT_SCOPES = ["root", "session", "session-maybe"];
function isPlainObject(value) {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
var LENGTH_STRING = /^(?:-?\d+(?:\.\d+)?(?:px|%|em|rem|ch|vw|vh|vmin|vmax)?|auto|fill|fit-content|none|max-content|min-content)$/;
function checkLengthValue(value, where, problems, allowExpression) {
  if (typeof value === "number") {
    if (!Number.isFinite(value)) problems.push(`${where}: length must be finite, got ${String(value)}`);
    return;
  }
  if (typeof value === "string" && LENGTH_STRING.test(value)) {
    if (!allowExpression && /(?:vw|vh|vmin|vmax)$/.test(value)) {
      problems.push(`${where}: viewport units are only allowed in width/height/min/max/flexBasis/position.inset`);
    }
    return;
  }
  if (allowExpression && isPlainObject(value)) {
    checkLengthExpression(value, where, problems);
    return;
  }
  problems.push(`${where}: length must be a number, a length string, or a length expression, got ${JSON.stringify(value)}`);
}
function checkLengthExpression(value, where, problems) {
  const kind = value.kind;
  const lengthTerm = (term, at) => {
    if (typeof term === "string" && term.endsWith("%")) {
      problems.push(`${at}: percentages are not allowed inside calc/min/max/clamp`);
      return;
    }
    if (typeof term === "string" && /(?:vw|vh|vmin|vmax)$/.test(term)) return;
    if (isPlainObject(term)) checkLengthExpression(term, at, problems);
    else if (typeof term !== "number" && typeof term !== "string") problems.push(`${at}: invalid length term ${JSON.stringify(term)}`);
  };
  if (kind === "anchor") {
    if (!["top", "right", "bottom", "left"].includes(String(value.side))) problems.push(`${where}.side: top|right|bottom|left required`);
    if (Object.keys(value).some((key) => key !== "kind" && key !== "side")) problems.push(`${where}: unknown key in anchor length expression`);
    return;
  }
  if (kind === "vw" || kind === "vh" || kind === "vmin" || kind === "vmax") {
    if (typeof value.value !== "number" || !Number.isFinite(value.value)) problems.push(`${where}.value: finite number required`);
    if (Object.keys(value).some((key) => key !== "kind" && key !== "value")) problems.push(`${where}: unknown key in viewport length expression`);
    return;
  }
  if (kind === "calc") {
    if (!["add", "sub", "mul", "div"].includes(String(value.op))) problems.push(`${where}.op: add|sub|mul|div required`);
    if (!Array.isArray(value.terms) || value.terms.length < 2) problems.push(`${where}.terms: at least two terms required`);
    else value.terms.forEach((term, index) => lengthTerm(term, `${where}.terms[${index}]`));
    return;
  }
  if (kind === "min" || kind === "max") {
    if (!Array.isArray(value.terms) || value.terms.length === 0) problems.push(`${where}.terms: at least one term required`);
    else value.terms.forEach((term, index) => lengthTerm(term, `${where}.terms[${index}]`));
    return;
  }
  if (kind === "clamp") {
    for (const key of ["min", "value", "max"]) {
      if (value[key] === void 0) problems.push(`${where}.${key}: required`);
      else lengthTerm(value[key], `${where}.${key}`);
    }
    return;
  }
  problems.push(`${where}.kind: vw|vh|vmin|vmax|calc|min|max|clamp required`);
}
function checkLength(value, where, problems, allowExpression = false) {
  checkLengthValue(value, where, problems, allowExpression);
}
var COLOR = /^#[0-9a-f]{3,8}$|^rgba?\(|^hsla?\(|^transparent$|^currentcolor$/i;
function checkColor(value, where, problems) {
  if (typeof value !== "string" || !COLOR.test(value)) problems.push(`${where}: color must be a css color string, got ${JSON.stringify(value)}`);
}
var STYLE_ENUMS = {
  justifySelf: ["start", "end", "safe start", "safe end"],
  display: ["flex", "inline-flex", "block", "inline", "none", "contents"],
  flexDirection: ["row", "column", "row-reverse", "column-reverse"],
  alignItems: ["flex-start", "center", "flex-end", "stretch", "baseline"],
  alignSelf: ["flex-start", "center", "flex-end", "stretch", "baseline"],
  justifyContent: ["flex-start", "center", "flex-end", "space-between", "space-around", "space-evenly"],
  flexWrap: ["wrap", "nowrap", "wrap-reverse"],
  overflow: ["visible", "hidden", "auto", "scroll"],
  textAlign: ["left", "center", "right", "justify", "start", "end"],
  whiteSpace: ["normal", "nowrap", "pre-wrap", "pre"],
  textOverflow: ["ellipsis", "clip"]
};
var STYLE_NUMBERS = ["gap", "rowGap", "columnGap", "fontSize", "fontWeight", "opacity", "flexGrow", "flexShrink", "letterSpacing"];
var STYLE_LENGTHS = ["radius", "lineHeight", "width", "height", "minWidth", "minHeight", "maxWidth", "maxHeight", "flexBasis"];
var STYLE_EXPRESSION_LENGTHS = ["width", "height", "minWidth", "minHeight", "maxWidth", "maxHeight", "flexBasis"];
var STYLE_COLORS = ["background", "color"];
var STYLE_EDGES = ["padding", "margin"];
var STYLE_BORDERS = ["border", "borderTop", "borderRight", "borderBottom", "borderLeft"];
var STYLE_STRINGS = ["cursor", "fontFamily", "background", "color", "anchorName", "positionAnchor"];
var STYLE_OBJECTS = ["boxShadow", "backgroundImage"];
var GAP_KEYS = ["gap", "rowGap", "columnGap"];
var HEX_COLOR = /^#(?:[0-9a-f]{3}|[0-9a-f]{4}|[0-9a-f]{6}|[0-9a-f]{8})$/i;
var SHADOW_MAX_DIP2 = 1e6;
var BOX_SHADOW_KEYS = ["x", "y", "blur", "spread", "color", "inset"];
var BACKGROUND_IMAGE_KEYS = ["kind", "from", "to", "angle", "stops"];
var MAX_GRADIENT_STOPS = 32;
var STYLE_KEYS = [
  ...STYLE_EDGES,
  ...STYLE_NUMBERS,
  ...STYLE_LENGTHS,
  ...STYLE_COLORS,
  ...STYLE_BORDERS,
  ...Object.keys(STYLE_ENUMS),
  ...STYLE_STRINGS,
  ...STYLE_OBJECTS,
  "position",
  "media",
  "positionTryFallbacks"
];
var POSITION_KINDS = ["relative", "absolute", "fixed", "static"];
function checkPosition(value, where, problems) {
  if (!isPlainObject(value)) {
    problems.push(`${where}: position must be {kind, inset?, zIndex?}`);
    return;
  }
  if (!POSITION_KINDS.includes(String(value.kind))) {
    problems.push(`${where}.kind: must be one of ${POSITION_KINDS.join("|")} (sticky is not lowered)`);
  }
  if (value.inset !== void 0) {
    if (!isPlainObject(value.inset)) problems.push(`${where}.inset: edges object required`);
    else {
      for (const side of ["top", "right", "bottom", "left"]) {
        const edge = value.inset[side];
        if (edge === void 0) continue;
        checkLength(edge, `${where}.inset.${side}`, problems, true);
      }
    }
  }
  if (value.zIndex !== void 0 && (typeof value.zIndex !== "number" || !Number.isFinite(value.zIndex))) {
    problems.push(`${where}.zIndex: finite number required`);
  }
}
function checkBoxShadow(value, where, problems) {
  if (!isPlainObject(value)) {
    problems.push(`${where}: boxShadow must be {x, y, blur, spread, color, inset?}`);
    return;
  }
  for (const key of Object.keys(value)) {
    if (!BOX_SHADOW_KEYS.includes(key)) {
      problems.push(`${where}: unknown boxShadow key '${key}' (allowed: ${BOX_SHADOW_KEYS.join(", ")})`);
    }
  }
  for (const key of ["x", "y", "blur", "spread"]) {
    const field = value[key];
    if (typeof field !== "number" || !Number.isFinite(field)) problems.push(`${where}.${key}: a finite DIP number is required`);
    else if (Math.abs(field) > SHADOW_MAX_DIP2) problems.push(`${where}.${key}: ${field} is outside the ±${SHADOW_MAX_DIP2} DIP range`);
  }
  if (typeof value.blur === "number" && value.blur < 0) problems.push(`${where}.blur: blur must not be negative, got ${value.blur}`);
  if (typeof value.color !== "string" || !HEX_COLOR.test(value.color)) {
    problems.push(`${where}.color: '#rgb' / '#rgba' / '#rrggbb' / '#rrggbbaa' is required`);
  }
  if (value.inset !== void 0 && typeof value.inset !== "boolean") problems.push(`${where}.inset: boolean required`);
}
function checkBackgroundImage(value, where, problems) {
  if (!isPlainObject(value)) {
    problems.push(`${where}: backgroundImage must be {kind: "linear", angle?, from?, to?, stops?}`);
    return;
  }
  for (const key of Object.keys(value)) {
    if (!BACKGROUND_IMAGE_KEYS.includes(key)) {
      problems.push(`${where}: unknown backgroundImage key '${key}' (allowed: ${BACKGROUND_IMAGE_KEYS.join(", ")})`);
    }
  }
  if (value.kind !== "linear") {
    problems.push(`${where}.kind: 'linear' is required (IR v0 carries linear gradients only)`);
  }
  if (value.angle !== void 0 && (typeof value.angle !== "number" || !Number.isFinite(value.angle))) {
    problems.push(`${where}.angle: CSS degrees as a finite number required`);
  }
  const stops = value.stops;
  if (stops !== void 0) {
    if (!Array.isArray(stops)) {
      problems.push(`${where}.stops: an array of {pos, color} is required`);
      return;
    }
    if (stops.length === 0) {
    } else if (stops.length < 2) {
      problems.push(`${where}.stops: a gradient needs at least two color stops`);
      return;
    } else if (stops.length > MAX_GRADIENT_STOPS) {
      problems.push(`${where}.stops: ${stops.length} stops is more than the ${MAX_GRADIENT_STOPS} the renderer carries`);
      return;
    } else {
      let previous = 0;
      stops.forEach((stop, index) => {
        const at = `${where}.stops[${index}]`;
        if (!isPlainObject(stop)) {
          problems.push(`${at}: must be {pos, color}`);
          return;
        }
        for (const key of Object.keys(stop)) {
          if (key !== "pos" && key !== "color") problems.push(`${at}: unknown stop key '${key}' (allowed: pos, color)`);
        }
        if (typeof stop.pos !== "number" || !Number.isFinite(stop.pos) || stop.pos < 0 || stop.pos > 1) {
          problems.push(`${at}.pos: a number in 0..1 is required`);
        } else {
          if (index > 0 && stop.pos < previous) problems.push(`${at}.pos: ${stop.pos} comes after ${previous}; stops must be non-decreasing`);
          previous = stop.pos;
        }
        if (typeof stop.color !== "string" || !HEX_COLOR.test(stop.color)) {
          problems.push(`${at}.color: '#rgb' / '#rrggbb' / '#rrggbbaa' is required`);
        }
      });
      return;
    }
  }
  for (const field of ["from", "to"]) {
    const color = value[field];
    if (color === void 0) {
      if (stops === void 0 || Array.isArray(stops) && stops.length === 0) {
        problems.push(`${where}.${field}: a linear gradient needs from and to, or at least two stops`);
      }
      continue;
    }
    if (typeof color !== "string" || !HEX_COLOR.test(color)) problems.push(`${where}.${field}: a hex color is required`);
  }
}
function checkStyleDecl(style, where, problems, allowStates, breakpointNames = []) {
  if (!isPlainObject(style)) {
    problems.push(`${where}: style must be an object`);
    return;
  }
  for (const [key, value] of Object.entries(style)) {
    if (value === void 0) continue;
    const at = `${where}.${key}`;
    if (key === "media") {
      if (!allowStates) {
        problems.push(`${at}: media is only allowed on a style entry, not inside a state/media patch`);
        continue;
      }
      if (!isPlainObject(value)) {
        problems.push(`${at}: media must be an object keyed by breakpoint name`);
        continue;
      }
      for (const [name, patch] of Object.entries(value)) {
        if (!breakpointNames.includes(name)) {
          problems.push(`${at}.${name}: unknown breakpoint (ir.breakpoints has ${breakpointNames.join(", ") || "none"})`);
          continue;
        }
        checkStyleDecl(patch, `${at}.${name}`, problems, false);
      }
      continue;
    }
    if (key === "positionTryFallbacks") {
      if (!Array.isArray(value)) {
        problems.push(`${at}: ordered fallback array required`);
        continue;
      }
      value.forEach((entry, index) => {
        const path5 = `${at}[${index}]`;
        if (!isPlainObject(entry)) {
          problems.push(`${path5}: fallback object required`);
          return;
        }
        if (typeof entry.name !== "string" || !/^--[A-Za-z_][\w-]*$/.test(entry.name)) problems.push(`${path5}.name: named fallback required`);
        for (const field of Object.keys(entry)) if (!["name", "inset", "alignSelf", "justifySelf"].includes(field)) problems.push(`${path5}.${field}: unknown fallback field`);
        if (entry.inset !== void 0) checkPosition({ kind: "fixed", inset: entry.inset }, path5, problems);
        for (const field of ["alignSelf", "justifySelf"]) if (entry[field] !== void 0 && !["start", "end", "safe start", "safe end"].includes(String(entry[field]))) problems.push(`${path5}.${field}: start|end|safe start|safe end required`);
      });
      continue;
    }
    if (key === "anchorName" || key === "positionAnchor") {
      if (typeof value !== "string" || value !== "" && value !== "none" && !/^--[A-Za-z_][\w-]*$/.test(value)) problems.push(`${at}: one named anchor or none required`);
      continue;
    }
    if (key === "position") {
      checkPosition(value, at, problems);
      continue;
    }
    if (key === "states") {
      if (!allowStates) {
        problems.push(`${at}: states are only allowed on a style entry, not inside a state patch`);
        continue;
      }
      if (!isPlainObject(value)) {
        problems.push(`${at}: states must be an object`);
        continue;
      }
      for (const [state, patch] of Object.entries(value)) {
        if (!STYLE_STATES.includes(state)) {
          problems.push(`${at}: unknown state '${state}' (allowed: ${STYLE_STATES.join(", ")})`);
          continue;
        }
        checkStyleDecl(patch, `${at}.${state}`, problems, false);
      }
      continue;
    }
    if (key === "boxShadow") {
      if (Array.isArray(value)) {
        if (value.length === 0) problems.push(`${at}: a shadow list needs at least one layer`);
        value.forEach((layer, index) => checkBoxShadow(layer, `${at}[${index}]`, problems));
        continue;
      }
      checkBoxShadow(value, at, problems);
      continue;
    }
    if (key === "backgroundImage") {
      checkBackgroundImage(value, at, problems);
      continue;
    }
    if (STYLE_EDGES.includes(key)) {
      if (!isPlainObject(value)) {
        problems.push(`${at}: edges must be an object`);
        continue;
      }
      for (const side of ["top", "right", "bottom", "left"]) {
        if (value[side] === void 0) continue;
        checkLength(value[side], `${at}.${side}`, problems);
      }
      continue;
    }
    if (STYLE_BORDERS.includes(key)) {
      if (!isPlainObject(value)) {
        problems.push(`${at}: border must be {width,color}`);
        continue;
      }
      if (typeof value.width !== "number" || !Number.isFinite(value.width)) problems.push(`${at}.width: border width must be a number`);
      checkColor(value.color, `${at}.color`, problems);
      continue;
    }
    if (STYLE_NUMBERS.includes(key)) {
      if (typeof value !== "number" || !Number.isFinite(value)) {
        problems.push(`${at}: must be a finite number`);
      } else if (GAP_KEYS.includes(key) && value < 0) {
        problems.push(`${at}: gaps must not be negative, got ${value}`);
      }
      continue;
    }
    if (STYLE_LENGTHS.includes(key)) {
      checkLength(value, at, problems, STYLE_EXPRESSION_LENGTHS.includes(key));
      continue;
    }
    if (STYLE_COLORS.includes(key)) {
      checkColor(value, at, problems);
      continue;
    }
    const allowed = STYLE_ENUMS[key];
    if (allowed !== void 0) {
      if (typeof value !== "string" || !allowed.includes(value)) {
        problems.push(`${at}: must be one of ${allowed.join("|")}, got ${JSON.stringify(value)}`);
      }
      continue;
    }
    if (STYLE_STRINGS.includes(key)) {
      if (typeof value !== "string") problems.push(`${at}: must be a string`);
      continue;
    }
    problems.push(`${at}: unknown style key '${key}'`);
  }
}
var NODE_KINDS = ["portal", "element", "text", "component", "svgUse", "conditional", "sessionArea", "list", "slot", "fragment", "children"];
function validate(ir, logicIds) {
  const problems = [];
  if (!isPlainObject(ir)) return ["ir: must be an object"];
  if (ir.version !== IR_VERSION) return [`ir.version: expected ${IR_VERSION}, got ${String(ir.version)}`];
  const plugin2 = ir.plugin;
  if (!isPlainObject(plugin2)) problems.push("ir.plugin: must be an object");
  else {
    if (typeof plugin2.name !== "string" || plugin2.name.length === 0) problems.push("ir.plugin.name: non-empty string required");
    if (typeof plugin2.entry !== "string" || plugin2.entry.length === 0) problems.push("ir.plugin.entry: non-empty string required");
    if (plugin2.root !== void 0 && typeof plugin2.root !== "string") problems.push("ir.plugin.root: string required");
    if (plugin2.inject !== void 0) {
      if (!Array.isArray(plugin2.inject)) problems.push("ir.plugin.inject: an array of service names is required");
      else {
        plugin2.inject.forEach((service, index) => {
          if (typeof service !== "string" || service.length === 0) problems.push(`ir.plugin.inject[${index}]: non-empty service name required`);
        });
      }
    }
  }
  const nodes = isPlainObject(ir.nodes) ? ir.nodes : void 0;
  const components = isPlainObject(ir.components) ? ir.components : void 0;
  const styles = isPlainObject(ir.styles) ? ir.styles : void 0;
  if (nodes === void 0) problems.push("ir.nodes: must be an object");
  if (components === void 0) problems.push("ir.components: must be an object");
  if (styles === void 0) problems.push("ir.styles: must be an object");
  if (!Array.isArray(ir.slots)) problems.push("ir.slots: must be an array");
  const breakpointNames = [];
  if (ir.breakpoints !== void 0) {
    if (!isPlainObject(ir.breakpoints)) problems.push("ir.breakpoints: must be an object name -> maxWidth");
    else {
      for (const [name, width] of Object.entries(ir.breakpoints)) {
        if (name.length === 0) problems.push("ir.breakpoints: breakpoint names must be non-empty");
        if (typeof width !== "number" || !Number.isFinite(width) || width <= 0) {
          problems.push(`ir.breakpoints.${name}: a positive max-width number is required`);
        }
        breakpointNames.push(name);
      }
    }
  }
  if (ir.locale !== void 0) {
    if (!isPlainObject(ir.locale)) problems.push("ir.locale: must be an object namespace -> dictionaries");
    else {
      for (const [namespace, dict] of Object.entries(ir.locale)) {
        const at = `ir.locale.${namespace}`;
        if (namespace.length === 0) problems.push("ir.locale: namespace names must be non-empty");
        if (!isPlainObject(dict)) {
          problems.push(`${at}: must be an object (language -> {key: text} or key -> text)`);
          continue;
        }
        for (const [key, value] of Object.entries(dict)) {
          if (typeof value === "string") {
            if (key.length === 0) problems.push(`${at}: dictionary keys must be non-empty`);
            continue;
          }
          if (isPlainObject(value)) {
            for (const [innerKey, text] of Object.entries(value)) {
              if (innerKey.length === 0) problems.push(`${at}.${key}: dictionary keys must be non-empty`);
              if (typeof text !== "string") problems.push(`${at}.${key}.${innerKey}: translated text must be a string`);
            }
            continue;
          }
          problems.push(`${at}.${key}: must be a translation string or a language -> {key: text} object`);
        }
      }
    }
  }
  if (nodes === void 0 || components === void 0 || styles === void 0) return problems;
  for (const [styleId, style] of Object.entries(styles)) {
    if (!/^s\d+$/.test(styleId)) problems.push(`styles.${styleId}: style ids must be s<number>`);
    checkStyleDecl(style, `styles.${styleId}`, problems, true, breakpointNames);
  }
  const nodeExists = (id, where) => {
    if (typeof id !== "string") {
      problems.push(`${where}: node id must be a string`);
      return false;
    }
    if (!/^r\d+$/.test(id)) {
      problems.push(`${where}: node ids must be r<number>, got '${id}'`);
      return false;
    }
    if (!(id in nodes)) {
      problems.push(`${where}: unknown node '${id}'`);
      return false;
    }
    return true;
  };
  const styleExists = (id, where) => {
    if (id === void 0) return;
    if (typeof id !== "string" || !(id in styles)) problems.push(`${where}: unknown style '${String(id)}'`);
  };
  const eventsOk = (events, where) => {
    if (events === void 0) return;
    if (!isPlainObject(events)) {
      problems.push(`${where}: events must be an object`);
      return;
    }
    for (const [name, id] of Object.entries(events)) {
      if (!EVENT_NAMES.includes(name)) problems.push(`${where}: unsupported event '${name}'`);
      if (typeof id !== "string" || !/^h\d+$/.test(id)) problems.push(`${where}.${name}: handler id must be h<number>`);
      else if (logicIds !== void 0 && !logicIds.handlers.has(id)) problems.push(`${where}.${name}: handler '${id}' missing from logic.js`);
    }
  };
  const propsValueOk = (value, where, allowNested, depth = 0) => {
    if (depth > 64) {
      problems.push(`${where}: nested prop value exceeds 64 levels`);
      return;
    }
    if (value === null || typeof value === "string" || typeof value === "number" || typeof value === "boolean") return;
    if (isPlainObject(value)) {
      const keys = Object.keys(value);
      if (keys.length === 1 && typeof value.expr === "string") {
        if (!/^e\d+$/.test(value.expr)) problems.push(`${where}: expression id must be e<number>`);
        else if (logicIds !== void 0 && !logicIds.exprs.has(value.expr)) problems.push(`${where}: expression '${value.expr}' missing from logic.js`);
        return;
      }
      if (keys.length === 1 && typeof value.node === "string") {
        if (!allowNested) problems.push(`${where}: {node} is only allowed inside component prop objects/arrays`);
        else if (!/^r\d+$/.test(value.node)) problems.push(`${where}: node reference must be r<number>`);
        else if (!(value.node in nodes)) problems.push(`${where}: unknown node '${value.node}'`);
        return;
      }
      if (!allowNested) {
        problems.push(`${where}: prop must be a JSON literal, {expr}, {node}`);
        return;
      }
      for (const [key, child] of Object.entries(value)) propsValueOk(child, `${where}.${key}`, true, depth + 1);
      return;
    }
    if (Array.isArray(value)) {
      if (!allowNested) {
        problems.push(`${where}: array props are only allowed on component nodes`);
        return;
      }
      value.forEach((child, index) => propsValueOk(child, `${where}[${index}]`, true, depth + 1));
      return;
    }
    problems.push(`${where}: prop must be a JSON literal, {expr}, {node}, object or array`);
  };
  const propsOk = (props, where, allowNested = false) => {
    if (props === void 0) return;
    if (!isPlainObject(props)) {
      problems.push(`${where}: props must be an object`);
      return;
    }
    for (const [name, value] of Object.entries(props)) propsValueOk(value, `${where}.${name}`, allowNested);
  };
  const exprOk = (id, where) => {
    if (typeof id !== "string" || !/^e\d+$/.test(id)) {
      problems.push(`${where}: expression id must be e<number>`);
      return;
    }
    if (logicIds !== void 0 && !logicIds.exprs.has(id)) problems.push(`${where}: expression '${id}' missing from logic.js`);
  };
  const listOk = (id, where) => {
    if (typeof id !== "string" || !/^l\d+$/.test(id)) {
      problems.push(`${where}: list id must be l<number>`);
      return;
    }
    if (logicIds !== void 0 && !logicIds.lists.has(id)) problems.push(`${where}: list '${id}' missing from logic.js`);
  };
  for (const [nodeId, node] of Object.entries(nodes)) {
    if (!/^r\d+$/.test(nodeId)) problems.push(`nodes.${nodeId}: node ids must be r<number>`);
    if (!isPlainObject(node)) {
      problems.push(`nodes.${nodeId}: must be an object`);
      continue;
    }
    const kind = node.kind;
    if (typeof kind !== "string" || !NODE_KINDS.includes(kind)) {
      problems.push(`nodes.${nodeId}.kind: unknown node kind '${String(kind)}'`);
      continue;
    }
    styleExists(node.style, `nodes.${nodeId}.style`);
    for (const key of ["anchorNameExpr", "positionAnchorExpr"]) {
      if (node[key] === void 0) continue;
      if (kind !== "element" && kind !== "component") problems.push(`nodes.${nodeId}.${key}: only element/component nodes carry anchor expressions`);
      exprOk(node[key], `nodes.${nodeId}.${key}`);
    }
    if (node.key !== void 0 && typeof node.key !== "string") problems.push(`nodes.${nodeId}.key: string required`);
    if (node.keyExpr !== void 0) {
      if (kind !== "element" && kind !== "component" && kind !== "svgUse" && kind !== "slot") {
        problems.push(`nodes.${nodeId}.keyExpr: only element/component/svgUse/slot nodes carry a dynamic key`);
      } else {
        exprOk(node.keyExpr, `nodes.${nodeId}.keyExpr`);
        if (node.key !== void 0) problems.push(`nodes.${nodeId}: key and keyExpr are mutually exclusive`);
      }
    }
    if (kind === "element" && (node.ref !== void 0 || node.refCallback !== void 0)) {
      if (node.ref !== void 0 && node.refCallback !== void 0) problems.push(`nodes.${nodeId}: ref and refCallback are mutually exclusive`);
      if (node.ref !== void 0) {
        if (typeof node.ref !== "string" || !/^r\d+$/.test(node.ref)) problems.push(`nodes.${nodeId}.ref: node id (r<number>) required`);
        else if (node.ref !== nodeId) problems.push(`nodes.${nodeId}.ref: handle id must equal the element node id`);
      }
      if (node.refCallback !== void 0) {
        if (typeof node.refCallback !== "string" || !/^h\d+$/.test(node.refCallback)) problems.push(`nodes.${nodeId}.refCallback: handler id (h<number>) required`);
        else if (logicIds !== void 0 && !logicIds.handlers.has(node.refCallback)) problems.push(`nodes.${nodeId}.refCallback: handler '${node.refCallback}' missing from logic.js`);
      }
    }
    if (node.children !== void 0) {
      if (!Array.isArray(node.children)) problems.push(`nodes.${nodeId}.children: array required`);
      else for (const [index, child] of node.children.entries()) nodeExists(child, `nodes.${nodeId}.children[${index}]`);
    }
    switch (kind) {
      case "portal":
        if (node.target !== "body") problems.push(`nodes.${nodeId}.target: portal target must be body`);
        if (!Array.isArray(node.children) || node.children.length === 0) problems.push(`nodes.${nodeId}.children: portal needs at least one child`);
        if (Object.keys(node).some((key) => !["kind", "target", "children"].includes(key))) problems.push(`nodes.${nodeId}: portal carries only kind/target/children`);
        break;
      case "element":
        if (typeof node.tag !== "string" || !ELEMENT_TAGS.includes(node.tag)) {
          problems.push(`nodes.${nodeId}.tag: unsupported tag '${String(node.tag)}'`);
        }
        eventsOk(node.events, `nodes.${nodeId}.events`);
        propsOk(node.props, `nodes.${nodeId}.props`);
        break;
      case "text": {
        const hasValue = typeof node.value === "string";
        const hasExpr = typeof node.expr === "string";
        if (hasValue === hasExpr) problems.push(`nodes.${nodeId}: text needs exactly one of value/expr`);
        if (hasExpr) exprOk(node.expr, `nodes.${nodeId}.expr`);
        break;
      }
      case "component":
        eventsOk(node.events, `nodes.${nodeId}.events`);
        if (node.refCallback !== void 0) {
          if (typeof node.ref === "string" && components[node.ref] !== void 0) problems.push(`nodes.${nodeId}.refCallback: only registered native primitives sink refs`);
          if (typeof node.refCallback !== "string" || !/^h\d+$/.test(node.refCallback)) problems.push(`nodes.${nodeId}.refCallback: handler id (h<number>) required`);
          else if (logicIds !== void 0 && !logicIds.handlers.has(node.refCallback)) problems.push(`nodes.${nodeId}.refCallback: handler '${node.refCallback}' missing from logic.js`);
        }
        if (typeof node.ref !== "string" || node.ref.length === 0) problems.push(`nodes.${nodeId}.ref: non-empty string required`);
        propsOk(node.props, `nodes.${nodeId}.props`, true);
        if (node.spreads !== void 0) {
          if (!Array.isArray(node.spreads)) problems.push(`nodes.${nodeId}.spreads: array required`);
          else for (const [index, expr] of node.spreads.entries()) exprOk(expr, `nodes.${nodeId}.spreads[${index}]`);
        }
        break;
      case "svgUse":
        if (typeof node.icon !== "string" || node.icon.length === 0) problems.push(`nodes.${nodeId}.icon: non-empty string required`);
        propsOk(node.props, `nodes.${nodeId}.props`);
        break;
      case "conditional":
      case "sessionArea":
        exprOk(node.expr, `nodes.${nodeId}.expr`);
        if (!Array.isArray(node.children) || node.children.length < 1 || node.children.length > 2) {
          problems.push(`nodes.${nodeId}.children: conditional needs 1 or 2 child node ids`);
        }
        break;
      case "list":
        listOk(node.expr, `nodes.${nodeId}.expr`);
        if (!Array.isArray(node.children) || node.children.length !== 1) {
          problems.push(`nodes.${nodeId}.children: list needs exactly one item template`);
        }
        if (node.item !== void 0 && typeof node.item !== "string") problems.push(`nodes.${nodeId}.item: string required`);
        if (node.index !== void 0 && typeof node.index !== "string") problems.push(`nodes.${nodeId}.index: string required`);
        break;
      case "slot":
        if (typeof node.name !== "string" || node.name.length === 0) problems.push(`nodes.${nodeId}.name: non-empty slot name required`);
        propsOk(node.props, `nodes.${nodeId}.props`, true);
        if (node.spreads !== void 0) {
          if (!Array.isArray(node.spreads)) problems.push(`nodes.${nodeId}.spreads: array required`);
          else for (const [index, expr] of node.spreads.entries()) exprOk(expr, `nodes.${nodeId}.spreads[${index}]`);
        }
        if (node.entryKey !== void 0 && (typeof node.entryKey !== "string" || node.entryKey.length === 0)) {
          problems.push(`nodes.${nodeId}.entryKey: non-empty dispatch key string required`);
        }
        break;
      case "children":
        if (node.children !== void 0 || node.style !== void 0 || node.events !== void 0 || node.props !== void 0 || node.spreads !== void 0) {
          problems.push(`nodes.${nodeId}: a children node renders the injected children and carries nothing else`);
        }
        break;
      case "fragment":
        if (!Array.isArray(node.children) || node.children.length === 0) {
          problems.push(`nodes.${nodeId}.children: a fragment needs at least one child`);
        } else {
          for (const [index, child] of node.children.entries()) nodeExists(child, `nodes.${nodeId}.children[${index}]`);
        }
        if (node.style !== void 0 || node.events !== void 0 || node.props !== void 0) {
          problems.push(`nodes.${nodeId}: a fragment carries only children (no style/events/props)`);
        }
        break;
    }
  }
  for (const [compId, component] of Object.entries(components)) {
    if (!/^comp\d+$/.test(compId)) problems.push(`components.${compId}: component ids must be comp<number>`);
    if (!isPlainObject(component)) {
      problems.push(`components.${compId}: must be an object`);
      continue;
    }
    nodeExists(component.render, `components.${compId}.render`);
    if (!Array.isArray(component.hooks)) {
      problems.push(`components.${compId}.hooks: array required`);
      continue;
    }
    component.hooks.forEach((hook, index) => {
      const where = `components.${compId}.hooks[${index}]`;
      if (!isPlainObject(hook)) {
        problems.push(`${where}: must be an object`);
        return;
      }
      if (!["state", "ref", "local", "memo", "callback", "effect", "context"].includes(String(hook.kind))) problems.push(`${where}.kind: unknown hook kind '${String(hook.kind)}'`);
      if (typeof hook.slot !== "number" || !Number.isInteger(hook.slot) || hook.slot < 0) problems.push(`${where}.slot: non-negative integer required`);
      if (hook.kind === "local") {
        const init = hook.init;
        if (init === void 0) problems.push(`${where}.init: a local slot requires init (use null or a JSON literal)`);
        else if (init !== null && typeof init !== "string" && typeof init !== "number" && typeof init !== "boolean" && !(isPlainObject(init) && (typeof init.expr === "string" || typeof init.node === "string"))) {
          problems.push(`${where}.init: a local slot initial value must be a JSON literal`);
        }
        return;
      }
      if (hook.kind === "state") {
        const init = hook.init;
        const hasInitExpr = typeof hook.initExpr === "string";
        if (hasInitExpr) {
          if (!/^e\d+$/.test(hook.initExpr)) problems.push(`${where}.initExpr: expression id e<number> required`);
          else if (logicIds !== void 0 && !logicIds.exprs.has(hook.initExpr)) problems.push(`${where}.initExpr: expression '${hook.initExpr}' missing from logic.js`);
          if (init !== null && init !== void 0) problems.push(`${where}.init: a state slot is either literal (init) or deferred (initExpr), not both`);
          return;
        }
        if (init === null || typeof init === "string" || typeof init === "number" || typeof init === "boolean") return;
        problems.push(`${where}.init: state initial values must be JSON literals (official plugins often start undefined; omit init)`);
      }
      if (hook.kind === "effect") {
        if (hook.depsExpr !== void 0) exprOk(hook.depsExpr, `${where}.depsExpr`);
        if (hook.deps !== void 0 && !Array.isArray(hook.deps)) problems.push(`${where}.deps: array of strings required`);
        if (hook.run !== void 0 && !/^h\d+$/.test(String(hook.run))) problems.push(`${where}.run: handler id h<number> required`);
      }
      if (hook.kind === "context" && typeof hook.name !== "string") problems.push(`${where}.name: string required`);
    });
  }
  if (Array.isArray(ir.slots)) {
    ir.slots.forEach((slot, index) => {
      const where = `ir.slots[${index}]`;
      if (!isPlainObject(slot)) {
        problems.push(`${where}: must be an object`);
        return;
      }
      if (typeof slot.name !== "string" || slot.name.length === 0) problems.push(`${where}.name: non-empty string required`);
      if (typeof slot.component !== "string" || !(slot.component in components)) problems.push(`${where}.component: unknown component '${String(slot.component)}'`);
      if (slot.id !== void 0 && typeof slot.id !== "string") problems.push(`${where}.id: string required`);
      if (slot.title !== void 0 && typeof slot.title !== "string") problems.push(`${where}.title: string required`);
      if (slot.icon !== void 0 && typeof slot.icon !== "string") problems.push(`${where}.icon: string required`);
      if (slot.order !== void 0 && (typeof slot.order !== "number" || !Number.isFinite(slot.order))) problems.push(`${where}.order: number required`);
      if (slot.key !== void 0 && (typeof slot.key !== "string" || slot.key.length === 0)) {
        problems.push(`${where}.key: non-empty keyed dispatch key required`);
      }
      if (slot.priority !== void 0 && (typeof slot.priority !== "number" || !Number.isFinite(slot.priority))) {
        problems.push(`${where}.priority: finite number required`);
      }
      if (slot.select !== void 0) {
        if (typeof slot.select !== "string" || !/^s\d+$/.test(slot.select)) {
          problems.push(`${where}.select: chain selector id (s<number>) required`);
        } else if (logicIds?.selectors !== void 0 && !logicIds.selectors.has(slot.select)) {
          problems.push(`${where}.select: selector '${slot.select}' missing from logic.js`);
        }
      }
      if (slot.store !== void 0) {
        if (typeof slot.store !== "string" || slot.store.length === 0) {
          problems.push(`${where}.store: a store name or a logic id is required`);
        } else if (/^e\d+$/.test(slot.store) && logicIds !== void 0 && !logicIds.exprs.has(slot.store)) {
          problems.push(`${where}.store: expression '${slot.store}' missing from logic.js`);
        }
      }
      if (slot.locale !== void 0 && (typeof slot.locale !== "string" || slot.locale.length === 0)) {
        problems.push(`${where}.locale: non-empty dictionary namespace required`);
      }
      if (slot.registrant !== void 0 && typeof slot.registrant !== "string") problems.push(`${where}.registrant: string required`);
      if (slot.label !== void 0 && typeof slot.label !== "string") problems.push(`${where}.label: string required`);
      if (slot.labelExpr !== void 0) {
        if (typeof slot.labelExpr !== "string" || !/^e\d+$/.test(slot.labelExpr)) problems.push(`${where}.labelExpr: expression id (e<number>) required`);
        else if (logicIds !== void 0 && !logicIds.exprs.has(slot.labelExpr)) problems.push(`${where}.labelExpr: expression '${slot.labelExpr}' missing from logic.js`);
      }
      if (slot.inject !== void 0) {
        if (!Array.isArray(slot.inject)) problems.push(`${where}.inject: an array of injected-face names is required`);
        else {
          slot.inject.forEach((name, at) => {
            if (typeof name !== "string" || name.length === 0) problems.push(`${where}.inject[${at}]: non-empty face name required`);
          });
        }
      }
      if (slot.children !== void 0) {
        if (!isPlainObject(slot.children)) problems.push(`${where}.children: an object slotName -> {kind, scope} is required`);
        else {
          for (const [childName, spec] of Object.entries(slot.children)) {
            const at = `${where}.children.${childName}`;
            if (childName.length === 0) problems.push(`${at}: child slot name must be non-empty`);
            if (!isPlainObject(spec)) {
              problems.push(`${at}: {kind, scope, inline?} required`);
              continue;
            }
            if (!SLOT_KINDS.includes(String(spec.kind))) {
              problems.push(`${at}.kind: must be one of ${SLOT_KINDS.join("|")}, got ${JSON.stringify(spec.kind)}`);
            }
            if (!SLOT_SCOPES.includes(String(spec.scope))) {
              problems.push(`${at}.scope: must be one of ${SLOT_SCOPES.join("|")}, got ${JSON.stringify(spec.scope)}`);
            }
            if (spec.inline !== void 0 && typeof spec.inline !== "boolean") problems.push(`${at}.inline: boolean required`);
            if (spec.inject !== void 0) {
              if (!Array.isArray(spec.inject)) problems.push(`${at}.inject: an array of injected-face member names is required`);
              else spec.inject.forEach((name, index2) => {
                if (typeof name !== "string" || name.length === 0) problems.push(`${at}.inject[${index2}]: non-empty face name required`);
              });
            }
            for (const key of Object.keys(spec)) {
              if (!["kind", "scope", "inline", "inject"].includes(key)) problems.push(`${at}: unknown child spec key '${key}' (allowed: kind, scope, inline, inject)`);
            }
          }
        }
      }
    });
  }
  if (ir.factories !== void 0) {
    if (!Array.isArray(ir.factories)) problems.push("ir.factories: must be an array of factory declarations");
    else {
      const factoryNames = /* @__PURE__ */ new Set();
      ir.factories.forEach((factory, index) => {
        const where = `ir.factories[${index}]`;
        if (!isPlainObject(factory)) {
          problems.push(`${where}: must be an object`);
          return;
        }
        if (typeof factory.name !== "string" || factory.name.length === 0) {
          problems.push(`${where}.name: non-empty factory name required`);
        } else if (factoryNames.has(factory.name)) {
          problems.push(`${where}.name: factory '${factory.name}' is declared twice`);
        } else {
          factoryNames.add(factory.name);
        }
        if (typeof factory.component !== "string" || !(factory.component in components)) {
          problems.push(`${where}.component: unknown component '${String(factory.component)}'`);
        }
        if (!SLOT_SCOPES.includes(String(factory.scope))) {
          problems.push(`${where}.scope: must be one of ${SLOT_SCOPES.join("|")}, got ${JSON.stringify(factory.scope)}`);
        }
        if (factory.locale !== void 0 && (typeof factory.locale !== "string" || factory.locale.length === 0)) {
          problems.push(`${where}.locale: non-empty dictionary namespace required`);
        }
        if (factory.slots !== void 0) {
          if (!isPlainObject(factory.slots)) problems.push(`${where}.slots: an object localName -> {scope, kind?, inline?, inject?} required`);
          else {
            for (const [local, spec] of Object.entries(factory.slots)) {
              const at = `${where}.slots.${local}`;
              if (local.length === 0) problems.push(`${where}.slots: local position names must be non-empty`);
              if (!isPlainObject(spec)) {
                problems.push(`${at}: {scope, kind?, inline?, inject?} required`);
                continue;
              }
              if (!SLOT_SCOPES.includes(String(spec.scope))) {
                problems.push(`${at}.scope: must be one of ${SLOT_SCOPES.join("|")}, got ${JSON.stringify(spec.scope)}`);
              }
              if (spec.kind !== void 0 && !SLOT_KINDS.includes(String(spec.kind))) {
                problems.push(`${at}.kind: must be one of ${SLOT_KINDS.join("|")}, got ${JSON.stringify(spec.kind)}`);
              }
              if (spec.inline !== void 0 && typeof spec.inline !== "boolean") problems.push(`${at}.inline: boolean required`);
              if (spec.inject !== void 0) {
                if (!Array.isArray(spec.inject)) problems.push(`${at}.inject: an array of injected-face member names is required`);
                else spec.inject.forEach((name, position) => {
                  if (typeof name !== "string" || name.length === 0) problems.push(`${at}.inject[${position}]: non-empty face name required`);
                });
              }
              for (const key of Object.keys(spec)) {
                if (!["scope", "kind", "inline", "inject"].includes(key)) {
                  problems.push(`${at}: unknown factory slot spec key '${key}' (allowed: scope, kind, inline, inject)`);
                }
              }
            }
          }
        }
        for (const key of Object.keys(factory)) {
          if (!["name", "component", "scope", "locale", "slots"].includes(key)) {
            problems.push(`${where}: unknown factory key '${key}' (allowed: name, component, scope, locale, slots)`);
          }
        }
      });
    }
  }
  return problems;
}

// tools/native-plugin-compiler/src/slots.ts
var OFFICIAL_LOCALES = ["zh", "en", "ja", "es", "fr", "de", "ru", "pt"];
var SLOT_DECLARATIONS = {
  // ui-renderer: the only a-priori seat.
  "root": { kind: "single", scope: "root", file: "ui-renderer/src/client/registry.ts", line: 44 },
  // ui-layout (declares sidebar / main / rightbar / shell.*): `ui-layout/src/client/index.ts:70-107`.
  "sidebar": { kind: "single", scope: "root", file: "ui-layout/src/client/index.ts", line: 70 },
  "main": { kind: "keyed", scope: "root", file: "ui-layout/src/client/index.ts", line: 75 },
  "rightbar": { kind: "single", scope: "root", file: "ui-layout/src/client/index.ts", line: 89 },
  "shell.overlay": { kind: "list", scope: "root", file: "ui-layout/src/client/index.ts", line: 107 },
  // ui-conversation: main.conversation, composer chain, home hero hoc frame.
  "main.conversation": { kind: "single", scope: "session-maybe", file: "ui-conversation/src/client/contract/slots.ts", line: 229 },
  "conversation.composer": { kind: "chain", scope: "session", file: "ui-conversation/src/client/contract/slots.ts", line: 290 },
  "conversation.hero.frame": { kind: "hoc", scope: "root", file: "ui-conversation/src/client/contract/slots.ts", line: 294 },
  // ui-chat: turn tail list + markdown fence hoc layer.
  "conversation.chat.markdown.fence": { kind: "hoc", scope: "session", file: "ui-chat/src/client/contract/slots.ts", line: 433 },
  "conversation.chat.turnTail": { kind: "list", scope: "session", file: "ui-chat/src/client/contract/slots.ts", line: 506 },
  // ui-session-panel: the Session panel section list and its inline indicator.
  "conversation.session.panel.section": { kind: "list", scope: "session", file: "ui-session-panel/src/client/slots.ts", line: 24 },
  "conversation.session.panel.indicator": { kind: "list", scope: "session", inline: true, file: "ui-session-panel/src/client/slots.ts", line: 44 },
  // ui-sidebar: the official brand artwork seats.
  "sidebar.brand.mark": { kind: "single", scope: "root", file: "ui-sidebar/src/client/contract/slots.ts", line: 43 },
  "sidebar.brand.name": { kind: "single", scope: "root", file: "ui-sidebar/src/client/contract/slots.ts", line: 48 },
  // ui-sidebar-right: the Session-bound right column and its keyed tab seats.
  "rightbar.session": { kind: "single", scope: "session", file: "ui-sidebar-right/src/client/contract/slots.ts", line: 43 },
  "sidebar.right.pane.tab": { kind: "keyed", scope: "session", file: "ui-sidebar-right/src/client/contract/slots.ts", line: 59 },
  "sidebar.right.pane.tab.title": { kind: "keyed", scope: "session", file: "ui-sidebar-right/src/client/contract/slots.ts", line: 73 },
  // ui-context-menu: the two keyed menu row seats (icon is inline).
  "contextMenu.icon": { kind: "keyed", scope: "root", inline: true, file: "ui-context-menu/src/client/index.ts", line: 41 },
  "contextMenu.content": { kind: "keyed", scope: "root", file: "ui-context-menu/src/client/index.ts", line: 43 },
  // ui-deliverables: the file-action rows of a delivery card and of a review tab.
  "deliverables.file.actions": { kind: "list", scope: "session", file: "ui-deliverables/src/client/file-actions.ts", line: 8 },
  "deliverables.review.file.actions": { kind: "list", scope: "session", file: "ui-deliverables/src/client/file-actions.ts", line: 19 },
  // ui-workspace: keyed notice dispatch + the directory-flow seat of the picker.
  "workspace.toast": { kind: "keyed", scope: "root", file: "ui-workspace/src/client/contract/toast.ts", line: 53 },
  "workspace.picker.directoryFlow": { kind: "single", scope: "root", file: "ui-workspace/src/client/contract/slots.ts", line: 157 },
  // ui-settings + ui-settings-models.
  "settings.section": { kind: "list", scope: "root", file: "ui-settings/src/client/contract/slots.ts", line: 81 },
  "settings.onboarding": { kind: "list", scope: "root", file: "ui-settings/src/client/contract/slots.ts", line: 100 },
  "settings.general.item": { kind: "list", scope: "root", file: "ui-settings/src/client/contract/slots.ts", line: 115 },
  "settings.models.provider-card": { kind: "keyed", scope: "root", file: "ui-settings-models/src/client/slot-contract.ts", line: 33 },
  "settings.models.footer": { kind: "list", scope: "root", file: "ui-settings-models/src/client/slot-contract.ts", line: 40 },
  // ui-plugin-manager: one row per plugin/config page.
  "plugins.item": { kind: "list", scope: "root", file: "ui-plugin-manager/src/client/slot-contract.ts", line: 153 },
  // ui-tool: the per-tool body seat, dispatched by the tool name.
  "tool.call.toolview": { kind: "keyed", scope: "session", file: "ui-tool/src/client/contract/slots.ts", line: 21 }
};
function slotDeclaration(name) {
  return SLOT_DECLARATIONS[name];
}
function registrationOptionNames(declaration) {
  const common = ["name", "id", "children", "store", "locale", "registrant", "priority", "inject", "label"];
  if (declaration === void 0) return [...common, "order", "key", "select"];
  switch (declaration.kind) {
    case "keyed":
      return [...common, "key"];
    case "list":
      return [...common, "order"];
    case "chain":
      return [...common, "select"];
    case "hoc":
      return [...common, "key", "order"];
    default:
      return [...common];
  }
}
function renderSlotOptionNames(declaration) {
  if (declaration === void 0) return ["children", "entryKey", "fallback"];
  if (declaration.kind === "hoc") return ["children", "entryKey"];
  if (declaration.kind === "chain") return ["fallback"];
  return ["entryKey"];
}

// tools/native-plugin-compiler/src/compile.ts
var HOOK_NAMES = /* @__PURE__ */ new Set([
  "useState",
  "useEffect",
  "useLayoutEffect",
  "useMemo",
  "useRef",
  "useCallback",
  "useContext",
  "useId",
  "useSyncExternalStore",
  "useDebugValue"
]);
var CALLBACK_PROP_EVENTS = {
  SettingsValueField: { onEdit: "onChange", onChange: "onChange" },
  SettingsForm: { onSave: "onClick", onDiscard: "onDiscard" },
  Toast: { onDone: "onDone" }
};
var HANDLER_PROLOGUE = "if (typeof ev === 'string') { ev = evt2 || {}; }";
var GLOBAL_ALLOWLIST = /* @__PURE__ */ new Set([
  "Math",
  "JSON",
  "Number",
  "String",
  "Boolean",
  "Array",
  "Object",
  "Date",
  "RegExp",
  "parseInt",
  "parseFloat",
  "isNaN",
  "isFinite",
  "encodeURIComponent",
  "decodeURIComponent",
  "undefined",
  "NaN",
  "Infinity",
  "console",
  "Reflect",
  "Symbol",
  "Promise",
  "process",
  "AbortController",
  "Error",
  "TypeError",
  "RangeError",
  "window",
  "document",
  "globalThis",
  "navigator",
  "getComputedStyle",
  "setInterval",
  "setTimeout",
  "clearInterval",
  "clearTimeout",
  "requestAnimationFrame",
  "cancelAnimationFrame",
  "IntersectionObserver",
  "ResizeObserver",
  "MutationObserver",
  "Element",
  "HTMLElement",
  "Node",
  "HTMLInputElement",
  "HTMLTextAreaElement",
  "HTMLButtonElement",
  "HTMLDivElement",
  "Intl",
  "URLSearchParams",
  "URL",
  "Temporal",
  "queueMicrotask",
  "matchMedia"
]);
var NEWABLE_GLOBALS = /* @__PURE__ */ new Set([
  "Map",
  "Set",
  "WeakMap",
  "WeakSet",
  "Date",
  "RegExp",
  "Error",
  "TypeError",
  "RangeError",
  "Array",
  "Object",
  "AbortController",
  "IntersectionObserver",
  "ResizeObserver",
  "MutationObserver",
  "URLSearchParams",
  "URL"
]);
var DOM_GLOBALS = /* @__PURE__ */ new Set(["window", "document", "Element", "HTMLElement", "Node", "navigator", "getComputedStyle"]);
var TIMER_GLOBALS = /* @__PURE__ */ new Set(["setInterval", "setTimeout", "clearInterval", "clearTimeout", "requestAnimationFrame", "cancelAnimationFrame"]);
var OBSERVER_GLOBALS = /* @__PURE__ */ new Set(["IntersectionObserver", "ResizeObserver", "MutationObserver"]);
var INTL_CONSTRUCTORS = /* @__PURE__ */ new Set(["DateTimeFormat", "NumberFormat", "Segmenter", "Collator"]);
var TAG_ALIASES = {
  section: "div",
  article: "div",
  main: "div",
  header: "div",
  footer: "div",
  nav: "div",
  aside: "div",
  form: "div",
  fieldset: "div",
  figure: "div",
  figcaption: "div",
  details: "div",
  summary: "div",
  dialog: "div",
  dl: "div",
  dt: "div",
  dd: "div",
  ol: "ul",
  h4: "h3",
  h5: "h3",
  h6: "h3",
  strong: "span",
  b: "span",
  em: "span",
  i: "span",
  small: "span",
  code: "span",
  mark: "span",
  abbr: "span",
  time: "span",
  kbd: "span",
  sub: "span",
  sup: "span",
  s: "span",
  u: "span",
  q: "span",
  cite: "span"
};
var PackageCompiler = class {
  pkgDir;
  options;
  resolver;
  warnings = [];
  pkgName;
  entryFile;
  modules = /* @__PURE__ */ new Map();
  cssModules = /* @__PURE__ */ new Map();
  /** Style id 鈫?first CSS class that produced it (diagnostics only). */
  styleClassNames = /* @__PURE__ */ new Map();
  styles = /* @__PURE__ */ new Map();
  nodes = /* @__PURE__ */ new Map();
  components = /* @__PURE__ */ new Map();
  componentNames = /* @__PURE__ */ new Map();
  componentCache = /* @__PURE__ */ new Map();
  exprs = /* @__PURE__ */ new Map();
  handlers = /* @__PURE__ */ new Map();
  lists = /* @__PURE__ */ new Map();
  slots = [];
  /** Chain routing selectors (`ir.slots[].select`), emitted as `__np.sN(owner)`. */
  selectors = /* @__PURE__ */ new Map();
  selectorCounter = 0;
  /**
   * Component Factory definitions (`ctx.slots.registerFactory`): replayed by
   * `__np.apply`, never part of `ir.slots`. The render side reaches them through
   * `factory:<local>` slot nodes.
   */
  factories = [];
  /** The factory definition whose body is being compiled (for `useFactorySlot` defaults). */
  currentFactoryName;
  /** Factory name -> local position -> default component id (from `useFactorySlot(name, Fallback)`). */
  factoryDefaults = /* @__PURE__ */ new Map();
  /**
   * Store declarations (`ctx.defineStore({name, init, actions})`), replayed by
   * `__np.apply` and read through the `props.useStore`/`props.actions` seat.
   * Official packages build the handle with `defineStore({init, actions})` from
   * `@deepseek-ai/dsh-client-store`; the compiler names it and emits the
   * runtime's data form (store_seat.go storeSpecFromValue).
   */
  stores = [];
  storeNames = /* @__PURE__ */ new Set();
  /** defineStore call (file#span) -> minted store name, so one handle is declared once. */
  declaredStoreCalls = /* @__PURE__ */ new Map();
  /** Action logic bodies (`aN`), emitted as `__np.aN(ctx)` with ctx.props.draft/params. */
  actionFns = /* @__PURE__ */ new Map();
  actionCounter = 0;
  /** Cordis services the package declares (`export const inject = [...]`). */
  pluginInject = [];
  /**
   * `const t = ctx.locale.bind(NS)` binders in `apply()`: the local name the
   * registration options use, lowered to the logic runtime's `ctx.t`.
   */
  applyLocaleBinders = /* @__PURE__ */ new Map();
  /**
   * `apply()`-scope value bindings (`const store = createStore()`), so a
   * registration option that names one (`store: store`) lowers to the same
   * expression instead of failing as an unknown value.
   */
  applyBindings = /* @__PURE__ */ new Map();
  deferredApplySideEffects = [];
  deferredLocaleNamespaces = [];
  /** Locale dictionaries registered by the package, emitted as `ir.locale`. */
  localeDictionaries = {};
  localeCoverage = [];
  deferredSlotSeats = [];
  skippedRegistrations = [];
  compiledFiles = /* @__PURE__ */ new Set();
  unsupportedTags = /* @__PURE__ */ new Set();
  unsupportedHooks = /* @__PURE__ */ new Set();
  unsupportedProps = /* @__PURE__ */ new Set();
  notes = [];
  deferredInjectHooks = [];
  deferredCallbackProps = [];
  deferredHostCalls = [];
  deferredStateInits = [];
  deferredFunctionProps = [];
  inlinedHooks = [];
  deferredReactNodes = [];
  tagAliases = [];
  providerPassthrough = [];
  breakpoints = /* @__PURE__ */ new Set();
  styleCounter = 0;
  nodeCounter = 0;
  exprCounter = 0;
  handlerCounter = 0;
  listCounter = 0;
  compCounter = 0;
  idCounter = 0;
  hookInlineCounter = 0;
  exprDepth = 0;
  tempCounter = 0;
  /** Guards against recursive function values / render helpers blowing the stack. */
  loweringFunctionValues = /* @__PURE__ */ new Set();
  inlineRenderStack = /* @__PURE__ */ new Set();
  moduleConstCache = /* @__PURE__ */ new Map();
  /**
   * Module-level `let`/`var` bindings: mutable state lives in the logic module
   * (`globalThis.__npv`) so reads and writes share one value across handlers.
   */
  moduleVars = /* @__PURE__ */ new Map();
  moduleVarCounter = 0;
  /** Lowered classes (workspace/local) emitted as ES5 constructors into logic.js. */
  loweredClasses = /* @__PURE__ */ new Map();
  classCounter = 0;
  workspaceRoot;
  workspacePackages;
  notedWorkspaceHelpers = /* @__PURE__ */ new Set();
  /** Runtime shims the generated logic.js must define (process / AbortController). */
  usedShims = /* @__PURE__ */ new Set();
  /** Lazy index of class-local CSS custom properties declared anywhere in the workspace. */
  workspaceCssVars;
  workspaceVarNotes = /* @__PURE__ */ new Set();
  notedSnapshotAliases = /* @__PURE__ */ new Set();
  /** Width breakpoints discovered across CSS modules (name -> max-width DIP). */
  breakpointsByName = /* @__PURE__ */ new Map();
  /** Selector rules awaiting compile-time structural matching over the IR tree. */
  structuralRules = [];
  /** CSS class names carried by each generated style id (for structural matching). */
  classNamesByStyle = /* @__PURE__ */ new Map();
  constructor(pkgDir, options) {
    this.pkgDir = import_node_path3.default.resolve(pkgDir);
    this.options = options;
    this.resolver = createResolver(
      options.theme,
      options.tokens,
      void 0,
      (name) => this.workspaceCssVar(name),
      (message) => this.noteApproximation("percent-branch-dropped", message),
      (name) => this.unknownCssVar(name)
    );
    const manifestPath = import_node_path3.default.join(this.pkgDir, "package.json");
    if (!import_node_fs3.default.existsSync(manifestPath)) throw new CompileError(`missing package.json in ${this.pkgDir}`);
    const manifest = JSON.parse(import_node_fs3.default.readFileSync(manifestPath, "utf8"));
    this.pkgName = typeof manifest.name === "string" ? manifest.name : import_node_path3.default.basename(this.pkgDir);
    this.entryFile = this.findEntry();
  }
  findEntry() {
    const candidates = [
      import_node_path3.default.join(this.pkgDir, "src", "client", "index.ts"),
      import_node_path3.default.join(this.pkgDir, "src", "client", "index.tsx"),
      import_node_path3.default.join(this.pkgDir, "src", "index.ts"),
      import_node_path3.default.join(this.pkgDir, "src", "index.tsx")
    ];
    for (const candidate of candidates) if (import_node_fs3.default.existsSync(candidate)) return candidate;
    throw new CompileError(`no browser entry found (expected src/client/index.ts or src/index.ts) in ${this.pkgDir}`);
  }
  // ---------------------------------------------------------------- modules
  loadModule(file) {
    const absolute = import_node_path3.default.resolve(file);
    const cached = this.modules.get(absolute);
    if (cached !== void 0) return cached;
    if (!import_node_fs3.default.existsSync(absolute)) throw new CompileError(`module not found: ${import_node_path3.default.relative(process.cwd(), absolute)}`);
    const module2 = parseModule(absolute);
    this.modules.set(absolute, module2);
    this.compiledFiles.add(absolute);
    return module2;
  }
  importBinding(module2, local) {
    for (const record of module2.imports) {
      for (const binding of record.bindings) {
        if (binding.local === local) return { record, imported: binding.imported };
      }
    }
    return void 0;
  }
  resolveSpecifier(from, specifier) {
    const base = import_node_path3.default.resolve(import_node_path3.default.dirname(from.file), specifier);
    const candidates = [base, `${base}.ts`, `${base}.tsx`, import_node_path3.default.join(base, "index.ts"), import_node_path3.default.join(base, "index.tsx")];
    for (const candidate of candidates) {
      if (import_node_fs3.default.existsSync(candidate) && import_node_fs3.default.statSync(candidate).isFile()) return candidate;
    }
    const workspace = this.resolveWorkspaceSpecifier(specifier);
    if (workspace !== void 0) return workspace;
    throw new CompileError(`cannot resolve module '${specifier}' from ${import_node_path3.default.relative(process.cwd(), from.file)}`);
  }
  // ------------------------------------------------------------ workspace
  /** The monorepo root (the nearest ancestor with pnpm-workspace.yaml), if any. */
  findWorkspaceRoot() {
    if (this.workspaceRoot !== void 0) return this.workspaceRoot ?? void 0;
    let dir = this.pkgDir;
    for (let depth = 0; depth < 12; depth += 1) {
      if (import_node_fs3.default.existsSync(import_node_path3.default.join(dir, "pnpm-workspace.yaml")) || import_node_fs3.default.existsSync(import_node_path3.default.join(dir, "pnpm-workspace.yml"))) {
        this.workspaceRoot = dir;
        return dir;
      }
      const parent = import_node_path3.default.dirname(dir);
      if (parent === dir) break;
      dir = parent;
    }
    this.workspaceRoot = null;
    return void 0;
  }
  /** package name -> package directory for every workspace package under `packages/`. */
  workspaceIndex() {
    if (this.workspacePackages !== void 0) return this.workspacePackages;
    const packages = /* @__PURE__ */ new Map();
    this.workspacePackages = packages;
    const root2 = this.findWorkspaceRoot();
    if (root2 === void 0) return packages;
    const visit = (dir, depth) => {
      if (depth > 4) return;
      let entries;
      try {
        entries = import_node_fs3.default.readdirSync(dir, { withFileTypes: true });
      } catch {
        return;
      }
      for (const entry of entries) {
        if (!entry.isDirectory() || entry.name === "node_modules" || entry.name.startsWith(".")) continue;
        const full = import_node_path3.default.join(dir, entry.name);
        const manifest = import_node_path3.default.join(full, "package.json");
        if (import_node_fs3.default.existsSync(manifest)) {
          try {
            const parsed = JSON.parse(import_node_fs3.default.readFileSync(manifest, "utf8"));
            if (typeof parsed.name === "string") packages.set(parsed.name, full);
          } catch {
          }
        }
        visit(full, depth + 1);
      }
    };
    visit(import_node_path3.default.join(root2, "packages"), 1);
    return packages;
  }
  /**
   * Resolve a workspace package subpath to its TypeScript source (the `exports`
   * types path mirrors the `src/` layout). Used for pure helpers the package
   * imports from sibling workspace packages; a package dependency is inlined
   * only when the referenced function body is lowerable.
   */
  resolveWorkspaceSpecifier(specifier) {
    if (!specifier.startsWith("@")) return void 0;
    const segments = specifier.split("/");
    if (segments.length < 2) return void 0;
    const name = `${segments[0]}/${segments[1]}`;
    const dir = this.workspaceIndex().get(name);
    if (dir === void 0) return void 0;
    const subpath = segments.slice(2).join("/");
    const src = import_node_path3.default.join(dir, "src");
    const candidates = [];
    if (subpath === "") {
      candidates.push(import_node_path3.default.join(src, "index.ts"), import_node_path3.default.join(src, "index.tsx"), import_node_path3.default.join(dir, "index.ts"));
    } else {
      candidates.push(
        import_node_path3.default.join(src, `${subpath}.ts`),
        import_node_path3.default.join(src, `${subpath}.tsx`),
        import_node_path3.default.join(src, subpath, "index.ts"),
        import_node_path3.default.join(src, subpath, "index.tsx")
      );
      try {
        const manifest = JSON.parse(import_node_fs3.default.readFileSync(import_node_path3.default.join(dir, "package.json"), "utf8"));
        const entry = manifest.exports?.[`./${subpath}`];
        const types = typeof entry === "object" && entry !== null ? entry.types : void 0;
        if (typeof types === "string") {
          const rest = types.replace(/^\.\//, "").replace(/^lib\/types\//, "").replace(/^lib\//, "").replace(/\.d\.ts$/, "").replace(/\.js$/, "");
          candidates.push(import_node_path3.default.join(src, `${rest}.ts`), import_node_path3.default.join(src, `${rest}.tsx`), import_node_path3.default.join(src, rest, "index.ts"));
        }
      } catch {
      }
    }
    for (const candidate of candidates) {
      if (import_node_fs3.default.existsSync(candidate) && import_node_fs3.default.statSync(candidate).isFile()) return candidate;
    }
    return void 0;
  }
  /** Follow `export { x } from '…'` chains to the declaring module. */
  resolveExported(module2, name, seen = /* @__PURE__ */ new Set()) {
    const entry = module2.exports.get(name) ?? module2.declarations.get(name);
    if (entry === void 0) {
      for (const from of module2.exportAll) {
        const key2 = `${module2.file}#all#${from}#${name}`;
        if (seen.has(key2)) continue;
        seen.add(key2);
        const target2 = this.resolveValueModule(module2, { record: { specifier: from } });
        if (target2 === void 0) continue;
        const found = this.resolveExported(target2, name, seen);
        if (found !== void 0) return found;
      }
      return void 0;
    }
    if (entry.kind !== "re-export") return { module: module2, entry };
    const key = `${module2.file}#${name}`;
    if (seen.has(key)) return void 0;
    seen.add(key);
    const target = this.resolveValueModule(module2, { record: { specifier: entry.from } });
    if (target === void 0) return void 0;
    return this.resolveExported(target, entry.imported, seen);
  }
  /** Last-resort value for a custom property set by runtime code (not in CSS). */
  unknownCssVar(name) {
    this.noteApproximation("undefined-token", `custom property '${name}' has no definition; approximated`);
    return /color|bg|background|label|border|shadow|fill|stroke/i.test(name) ? "#00000000" : "0px";
  }
  /**
   * A class-local custom property declared in another workspace package
   * (`--dsh-composer-side-clearance` in ui-conversation). The theme snapshot
   * cannot know these, so the compiler indexes workspace CSS once and inlines a
   * static value; every approximation is recorded in coverage.notes.
   */
  workspaceCssVar(name) {
    if (name === "--dsh-windows-titlebar-height") {
      this.noteApproximation("titlebar-height-zero", "runtime window titlebar variable approximated as 0px");
      return "0px";
    }
    if (this.workspaceCssVars === void 0) {
      this.workspaceCssVars = /* @__PURE__ */ new Map();
      const root2 = this.findWorkspaceRoot();
      if (root2 !== void 0) {
        const visit = (dir, depth) => {
          if (depth > 8) return;
          let entries2;
          try {
            entries2 = import_node_fs3.default.readdirSync(dir, { withFileTypes: true });
          } catch {
            return;
          }
          for (const entry of entries2) {
            if (entry.isDirectory()) {
              if (entry.name === "node_modules" || entry.name === "lib" || entry.name === "dist" || entry.name.startsWith(".")) continue;
              visit(import_node_path3.default.join(dir, entry.name), depth + 1);
              continue;
            }
            if (!entry.name.endsWith(".css")) continue;
            const file = import_node_path3.default.join(dir, entry.name);
            let text;
            try {
              text = import_node_fs3.default.readFileSync(file, "utf8");
            } catch {
              continue;
            }
            const declaration = /(--[A-Za-z0-9_-]+)\s*:\s*([^;]+);/g;
            for (let match = declaration.exec(text); match !== null; match = declaration.exec(text)) {
              const value = match[2].replace(/\s+/g, " ").trim();
              const line = text.slice(0, match.index).split("\n").length;
              const list2 = this.workspaceCssVars.get(match[1]) ?? [];
              list2.push({ value, file, line });
              this.workspaceCssVars.set(match[1], list2);
            }
            const propertyDeclaration = /@property\s+(--[A-Za-z0-9_-]+)\s*\{([^}]*)\}/g;
            for (let match = propertyDeclaration.exec(text); match !== null; match = propertyDeclaration.exec(text)) {
              const initial = /initial-value\s*:\s*([^;]+);/.exec(match[2]);
              if (initial === null) continue;
              const line = text.slice(0, match.index).split("\n").length;
              const list2 = this.workspaceCssVars.get(match[1]) ?? [];
              list2.push({ value: initial[1].trim(), file, line, initial: true });
              this.workspaceCssVars.set(match[1], list2);
            }
          }
        };
        visit(import_node_path3.default.join(root2, "packages"), 1);
      }
    }
    const entries = this.workspaceCssVars.get(name);
    if (entries === void 0 || entries.length === 0) return void 0;
    const ordered = [...entries].sort((a, b) => Number(a.initial === true) - Number(b.initial === true));
    const values = [...new Set(ordered.map((entry) => entry.value))];
    const chosen = values[0];
    if (!this.workspaceVarNotes.has(name)) {
      this.workspaceVarNotes.add(name);
      const sources = entries.slice(0, 3).map((entry) => `${this.rel(entry.file)}:${entry.line}=${entry.value}`).join(", ");
      this.notes.push(
        `CSS custom property '${name}' is not in the theme snapshot; inlined from workspace CSS (${sources}${entries.length > 3 ? ", …" : ""}); using '${chosen}'${values.length > 1 ? ` (approximation of ${values.join(" / ")})` : ""}`
      );
    }
    return chosen;
  }
  /** Resolve a value import (relative or workspace package) to its module. */
  resolveValueModule(module2, binding) {
    const specifier = binding.record.specifier;
    if (specifier.startsWith(".")) return this.loadModule(this.resolveSpecifier(module2, specifier));
    const target = this.resolveWorkspaceSpecifier(specifier);
    if (target !== void 0) {
      if (!this.notedWorkspaceHelpers.has(specifier)) {
        this.notedWorkspaceHelpers.add(specifier);
        this.notes.push(`${this.rel(module2.file)}: value import '${specifier}' resolved to workspace source (helper inlined)`);
      }
      return this.loadModule(target);
    }
    return void 0;
  }
  cssModuleFor(module2, specifier, at) {
    const file = this.resolveSpecifier(module2, specifier);
    const cached = this.cssModules.get(file);
    if (cached !== void 0) return cached;
    const sourceText = import_node_fs3.default.readFileSync(file, "utf8");
    if (sourceText.includes("--dsw-alias-label-quaternary") && !this.notedSnapshotAliases.has("quaternary")) {
      this.notedSnapshotAliases.add("quaternary");
      this.notes.push(
        `--dsw-alias-label-quaternary has no upstream definition; the token snapshot aliases it to --dsw-alias-label-tertiary (recorded as a compile-time approximation)`
      );
    }
    const result = compileCssModule(file, this.resolver, () => `s${this.styleCounter++}`, {
      followImports: /* @__PURE__ */ new Map()
    });
    for (const [styleId, style] of result.styles) this.styles.set(styleId, style);
    for (const [className, styleId] of result.classes) {
      if (!this.styleClassNames.has(styleId)) this.styleClassNames.set(styleId, `.${className}`);
      const names = this.classNamesByStyle.get(styleId) ?? /* @__PURE__ */ new Set();
      names.add(className);
      this.classNamesByStyle.set(styleId, names);
    }
    for (const rule2 of result.structuralRules) this.structuralRules.push(rule2);
    for (const query of result.breakpoints) this.breakpoints.add(query);
    for (const [breakpoint, width] of result.mediaBreakpoints) {
      const existing = this.breakpointsByName.get(breakpoint);
      if (existing !== void 0 && existing !== width) {
        throw new CompileError(`breakpoint '${breakpoint}' is ${existing}px in one stylesheet and ${width}px in another`, [{ file, line: 1, column: 1 }]);
      }
      this.breakpointsByName.set(breakpoint, width);
    }
    for (const note of result.notes) {
      this.notes.push(`${this.rel(file)}: ${note}`);
      this.categorizeCssNote(note);
    }
    if (/(?:cqh|cqw|cqmin|cqmax)\b/i.test(sourceText)) {
      this.noteApproximation("container-query-unit", `${this.rel(file)}: cqh/cqw approximated with viewport units`);
    }
    const binding = { module: result, file };
    this.cssModules.set(file, binding);
    this.compiledFiles.add(file);
    void at;
    return binding;
  }
  // ------------------------------------------------------------ entry scan
  /**
   * Find the render surface by scanning the entry's `apply` in source order,
   * including registrations that sit behind a local helper function
   * (`registerAgentTeamUi(ctx)`) or inside a `ctx.slots.inject(...)` callback.
   * The registrations become `ir.slots` *and* a runtime `__np.apply` replay, so
   * the native runtime can also discover them by executing the plugin.
   */
  collectSlots() {
    const { module: module2, applyEntry } = this.applyDeclaration();
    this.readPluginInject(module2);
    const found = this.scanFunction(module2, applyEntry, /* @__PURE__ */ new Set());
    if (found === 0) {
      throw new CompileError(
        `${import_node_path3.default.relative(process.cwd(), this.entryFile)}: no ctx.slots.register({name}, Component) call found -> the transpiler cannot find a render surface`
      );
    }
    this.auditApply(module2, applyEntry);
    this.deferUnsupportedApplyClosures();
  }
  // -------------------------------------------------------- apply contract
  /** One `apply()` side effect the synthesized `__np.apply` cannot replay. */
  applyAuditFindings = [];
  auditedApplyFunctions = /* @__PURE__ */ new Set();
  declaredOwnerCallbacks = /* @__PURE__ */ new Set();
  nativeApplyClosures = [];
  nativeApplyReplays = [];
  nativeApplyBoundCall(path5) {
    return ["ctx.sidebarRightTabs.register", "ctx.slots.provideRoot", "ctx.resources.register", "ctx.resources.source", "ctx.resources.pin", "ctx.resources.dispose"].includes(path5) || this.options.applyEffects !== "report" && ["ctx.uiSession.registerPendingInteraction", "ctx.remote.$on"].includes(path5);
  }
  nativeApplyBoundNode(node) {
    const path5 = this.calleeText(unwrapTs(node.callee));
    if (this.nativeApplyBoundCall(path5)) return true;
    if (this.options.applyEffects === "report" || path5 !== "ctx.inject") return false;
    const services = callArguments(node)[0];
    if (services?.type !== "ArrayExpression") return false;
    const names = arrayElements(services);
    return names.length > 0 && names.every((name) => name?.type === "StringLiteral" && name.value === "shortcuts");
  }
  rememberNativeApply(module2, node) {
    if (!this.nativeApplyReplays.some((item) => item.module.file === module2.file && item.node.span.start === node.span.start)) this.nativeApplyReplays.push({ module: module2, node });
  }
  nativeApplyExpression(module2, node) {
    let code = module2.source.slice(node.span.start, node.span.end);
    if (node.type === "MethodProperty") code = "function" + code.slice(code.indexOf("("));
    const compiled = (0, import_core2.transformSync)("var __nativeValue = (" + code + ");", { jsc: { parser: { syntax: "typescript", tsx: true }, target: "es5" }, isModule: false }).code;
    return "(function(){" + compiled + "return __nativeValue;})()";
  }
  nativeApplyStatement(module2, node) {
    return (0, import_core2.transformSync)(module2.source.slice(node.span.start, node.span.end), { jsc: { parser: { syntax: "typescript", tsx: true }, target: "es5" }, isModule: false }).code;
  }
  nativeApplyReplayLines() {
    const { module: module2, applyEntry } = this.applyDeclaration();
    const captures = [];
    if (this.nativeApplyReplays.length === 0 && !this.slots.some((slot) => slot.injectCode !== void 0)) return [];
    const body = applyEntry.body;
    const statements = body.stmts ?? [];
    const referenced = /* @__PURE__ */ new Set();
    for (const item of this.nativeApplyReplays) walk(item.node, (value) => {
      if (isIdentifier(value)) referenced.add(value.value);
    });
    for (const closure of this.nativeApplyClosures) walk(closure, (value) => {
      if (isIdentifier(value)) referenced.add(value.value);
    });
    let changed = true;
    while (changed) {
      changed = false;
      for (const statement of statements) {
        if (statement.type === "FunctionDeclaration" && isIdentifier(statement.identifier) && referenced.has(statement.identifier.value)) {
          walk(statement, (value) => {
            if (isIdentifier(value) && !referenced.has(value.value)) {
              referenced.add(value.value);
              changed = true;
            }
          });
        }
        if (statement.type !== "VariableDeclaration") continue;
        for (const declaration of statement.declarations ?? []) {
          if (isIdentifier(declaration.id) && referenced.has(declaration.id.value)) walk(declaration, (value) => {
            if (isIdentifier(value) && !referenced.has(value.value)) {
              referenced.add(value.value);
              changed = true;
            }
          });
        }
      }
    }
    for (const statement of statements) {
      if (statement.type === "FunctionDeclaration" && isIdentifier(statement.identifier) && referenced.has(statement.identifier.value)) captures.push(statement);
      if (statement.type === "VariableDeclaration") {
        const declarations = statement.declarations ?? [];
        if (declarations.some((value) => isIdentifier(value.id) && referenced.has(value.id.value))) captures.push(statement);
      }
    }
    const calls = this.nativeApplyReplays.filter((item) => !this.nativeApplyReplays.some((parent) => parent !== item && parent.module.file === item.module.file && parent.node.span.start <= item.node.span.start && parent.node.span.end >= item.node.span.end));
    const statementsToReplay = [...captures.map((node) => ({ module: module2, node })), ...calls.filter((call) => !captures.some((node) => call.module.file === module2.file && node.span.start <= call.node.span.start && node.span.end >= call.node.span.end))];
    const capturedNames = /* @__PURE__ */ new Set();
    for (const node of captures) {
      if (node.type === "FunctionDeclaration" && isIdentifier(node.identifier)) capturedNames.add(node.identifier.value);
      for (const item of node.declarations ?? []) if (isIdentifier(item.id)) capturedNames.add(item.id.value);
    }
    const dependencies = [];
    const emitted = /* @__PURE__ */ new Set();
    const bindings = /* @__PURE__ */ new Map();
    const captureDependency = (owner, name) => {
      if (capturedNames.has(name) || GLOBAL_ALLOWLIST.has(name) || NEWABLE_GLOBALS.has(name)) return;
      const imported = this.importBinding(owner, name);
      if (imported?.record.typeOnly === true || imported?.record.bindings.find((binding) => binding.local === name)?.typeOnly === true) return;
      if (!owner.declarations.has(name) && imported === void 0) return;
      const key = `${owner.file}#${name}`;
      if (emitted.has(key)) return;
      emitted.add(key);
      const previous = bindings.get(name);
      if (previous !== void 0 && previous !== key) throw owner.source.error(`native apply dependency '${name}' has conflicting module owners`, 1);
      bindings.set(name, key);
      const target = imported === void 0 ? void 0 : this.resolveValueModule(owner, imported);
      const resolved = this.resolveExported(owner, name) ?? (target === void 0 ? void 0 : this.resolveExported(target, imported.imported));
      const entry = resolved?.entry;
      const classEntry = this.resolveClass(owner, name);
      if (classEntry !== void 0) {
        this.classCode(classEntry);
        dependencies.push(`var ${name} = ${this.loweredClassReference(classEntry)};`);
        return;
      }
      const functionNode = entry?.kind === "function" ? entry.node : entry?.kind === "variable" && isNode(entry.init) && isFunctionNode(entry.init) ? entry.init : void 0;
      const fn = functionNode === void 0 || resolved === void 0 ? void 0 : { module: resolved.module, node: functionNode };
      if (fn !== void 0 && isFunctionNode(fn.node)) {
        walk(fn.node, (value) => {
          if (isIdentifier(value)) captureDependency(fn.module, value.value);
        });
        dependencies.push(`var ${name} = ${this.nativeApplyExpression(fn.module, fn.node)};`);
      } else {
        dependencies.push(`var ${name} = ${this.lowerIdentifier(this.moduleEnv(owner), { type: "Identifier", value: name, span: { start: 1, end: 1 } })};`);
      }
    };
    for (const item of statementsToReplay) walk(item.node, (value) => {
      if (isIdentifier(value)) captureDependency(item.module, value.value);
    });
    return [...dependencies, ...statementsToReplay.sort((a, b) => a.node.span.start - b.node.span.start).map((item) => this.nativeApplyStatement(item.module, item.node) + ";")];
  }
  /**
   * `export const inject = ['slots', 'locale']` — the Cordis service list the
   * package declares (`ops/plugin-api.md` §2 A6). Resolved through re-exports
   * (`export { apply, inject } from './mount.ts'`) and carried in
   * `ir.plugin.inject`.
   */
  readPluginInject(entry) {
    let module2 = entry;
    for (let depth = 0; depth < 8; depth += 1) {
      const declaration = module2.exports.get("inject") ?? module2.declarations.get("inject");
      if (declaration === void 0) return;
      if (declaration.kind === "re-export") {
        module2 = this.loadModule(this.resolveSpecifier(module2, declaration.from));
        continue;
      }
      if (declaration.kind !== "variable" || declaration.init === null) {
        throw new CompileError(
          `${import_node_path3.default.relative(process.cwd(), module2.file)}: 'inject' must be an exported array literal of service names (Cordis inject declaration)`
        );
      }
      const init = unwrapTs(declaration.init);
      if (init.type !== "ArrayExpression") {
        throw new CompileError(
          `${import_node_path3.default.relative(process.cwd(), module2.file)}: 'inject' must be an array literal of service names (Cordis inject declaration)`
        );
      }
      for (const element of arrayElements(init)) {
        if (element === void 0) continue;
        const value = unwrapTs(element);
        if (value.type !== "StringLiteral" || typeof value.value !== "string") {
          throw new CompileError(
            `${import_node_path3.default.relative(process.cwd(), module2.file)}: 'inject' entries must be string literals (Cordis service names)`
          );
        }
        if (!this.pluginInject.includes(value.value)) this.pluginInject.push(value.value);
      }
      return;
    }
  }
  /**
   * Audit `apply()` against what the synthesized `__np.apply` actually replays:
   * slot registrations (plus the declarations that are pure metadata:
   * `ctx.locale.register`/`bind`, `ctx.effect` wrappers, local helper calls and
   * `ctx.slots.inject` callbacks). Everything else — a service call the native
   * runtime cannot bind, a store built outside a registration, an assignment —
   * used to be dropped without a word; it now fails the compile with
   * `文件:行号` and the official interface name, or lands in
   * `coverage.deferred.applySideEffects` when `--apply-effects report` asked for
   * the render surface only.
   */
  auditApply(module2, applyEntry) {
    this.auditApplyFunction(module2, applyEntry);
    if (this.applyAuditFindings.length === 0) return;
    const mode = this.options.applyEffects ?? "fail";
    if (mode === "report") {
      for (const finding of this.applyAuditFindings) {
        this.deferredApplySideEffects.push({ call: finding.call, file: finding.file, line: finding.line });
      }
      return;
    }
    const first = this.applyAuditFindings[0];
    const rest = this.applyAuditFindings.length > 1 ? `
  apply() has ${this.applyAuditFindings.length - 1} more effect(s) the native replay cannot express: ` + this.applyAuditFindings.slice(1, 6).map((finding) => `${finding.file}:${finding.line} ${finding.call}`).join("; ") : "";
    throw first.module.source.error(first.message + rest, first.at);
  }
  /** Report mode preserves the render surface without hoisting a callback out of
   * an unsupported parent scope or replaying an unsupported captured initializer. */
  deferUnsupportedApplyClosures() {
    if (this.options.applyEffects !== "report") return;
    const deferred = /* @__PURE__ */ new Set();
    for (const slot of this.slots) {
      const source = slot.injectSource;
      if (source === void 0) continue;
      const { module: module2, node } = source;
      const findings = this.applyAuditFindings.filter((finding2) => finding2.module.file === module2.file);
      if (findings.length === 0) continue;
      const unsupported = [];
      walk(module2.program, (value) => {
        for (const finding2 of findings) {
          if (value.span.start === finding2.at) unsupported.push({ node: value, ...finding2 });
        }
      });
      const contains = (parent, child) => parent.span.start <= child.span.start && parent.span.end >= child.span.end;
      const scopes = [];
      walk(module2.program, (value) => {
        if (value.type === "BlockStatement" && contains(value, node)) scopes.push(value);
      });
      scopes.sort((a, b) => b.span.end - b.span.start - (a.span.end - a.span.start));
      const declarations = /* @__PURE__ */ new Map();
      for (const scope of scopes) for (const statement of scope.stmts ?? []) {
        if (statement.type === "VariableDeclaration") for (const declaration of statement.declarations ?? []) {
          if (isIdentifier(declaration.id)) declarations.set(declaration.id.value, declaration);
        }
        if (statement.type === "FunctionDeclaration" && isIdentifier(statement.identifier)) declarations.set(statement.identifier.value, statement);
      }
      const visited = /* @__PURE__ */ new Set();
      const reasonFor = (value) => {
        if (visited.has(value)) return void 0;
        visited.add(value);
        const direct = unsupported.find((finding2) => contains(finding2.node, value) || contains(value, finding2.node));
        if (direct !== void 0) return direct;
        let reason;
        walk(value, (identifier) => {
          if (reason !== void 0 || !isIdentifier(identifier)) return;
          const declaration = declarations.get(identifier.value);
          if (declaration !== void 0) reason = reasonFor(declaration);
        });
        return reason;
      };
      const finding = reasonFor(node);
      if (finding === void 0) continue;
      delete slot.injectCode;
      deferred.add(node);
      this.deferredApplySideEffects.push({
        call: "slots.register(" + JSON.stringify(slot.name) + ").inject",
        file: this.rel(module2.file),
        line: this.lineOf(module2, node.span.start),
        reason: "callback scope or captured initializer depends on deferred " + finding.call + " at " + finding.file + ":" + finding.line
      });
    }
    for (let index = this.nativeApplyClosures.length - 1; index >= 0; index--) {
      if (deferred.has(this.nativeApplyClosures[index])) this.nativeApplyClosures.splice(index, 1);
    }
  }
  auditApplyFunction(module2, fnNode) {
    const body = fnNode.body;
    if (!isNode(body) || body.type !== "BlockStatement") return;
    const key = `${module2.file}#${body.span.start}`;
    if (this.auditedApplyFunctions.has(key)) return;
    this.auditedApplyFunctions.add(key);
    const aliases = { slotFaces: /* @__PURE__ */ new Set(), registerFns: /* @__PURE__ */ new Set() };
    this.collectSlotAliases(module2, body, aliases);
    for (const statement of body.stmts ?? []) this.auditApplyStatement(module2, statement, aliases);
  }
  auditApplyStatement(module2, node, aliases) {
    const value = unwrapTs(node);
    switch (value.type) {
      case "VariableDeclaration":
        for (const item of value.declarations ?? []) {
          const init = item.init;
          if (isNode(init)) this.auditApplyValue(module2, init, aliases);
        }
        return;
      case "ExpressionStatement":
        this.auditApplyEffect(module2, unwrapTs(value.expression), aliases);
        return;
      case "IfStatement": {
        this.auditApplyValue(module2, unwrapTs(value.test), aliases);
        const consequent = unwrapTs(value.consequent);
        if (consequent.type === "BlockStatement") {
          for (const statement of consequent.stmts ?? []) this.auditApplyStatement(module2, statement, aliases);
        } else this.auditApplyStatement(module2, consequent, aliases);
        const alternate = value.alternate === void 0 || value.alternate === null ? void 0 : unwrapTs(value.alternate);
        if (alternate !== void 0) {
          if (alternate.type === "BlockStatement") {
            for (const statement of alternate.stmts ?? []) this.auditApplyStatement(module2, statement, aliases);
          } else this.auditApplyStatement(module2, alternate, aliases);
        }
        return;
      }
      case "BlockStatement":
        for (const statement of value.stmts ?? []) this.auditApplyStatement(module2, statement, aliases);
        return;
      case "ReturnStatement":
        if (isNode(value.argument)) this.auditApplyValue(module2, value.argument, aliases);
        return;
      case "ForOfStatement": {
        this.auditApplyValue(module2, unwrapTs(value.right), aliases);
        const body = unwrapTs(value.body);
        if (body.type === "BlockStatement") {
          for (const statement of body.stmts ?? []) this.auditApplyStatement(module2, statement, aliases);
        } else this.auditApplyStatement(module2, body, aliases);
        return;
      }
      case "TryStatement": {
        const block = unwrapTs(value.block);
        if (block.type === "BlockStatement") {
          for (const statement of block.stmts ?? []) this.auditApplyStatement(module2, statement, aliases);
        }
        const handler = value.handler;
        if (isNode(handler)) {
          const handlerBody = unwrapTs(handler.body);
          if (handlerBody.type === "BlockStatement") {
            for (const statement of handlerBody.stmts ?? []) this.auditApplyStatement(module2, statement, aliases);
          }
        }
        return;
      }
      case "EmptyStatement":
      case "FunctionDeclaration":
      case "ClassDeclaration":
        return;
      default:
        this.applyAuditFindings.push({
          module: module2,
          at: value.span.start,
          call: `<${value.type}>`,
          file: this.rel(module2.file),
          line: this.lineOf(module2, value.span.start),
          message: `apply() statement '${value.type}' is not replayable: the native runtime only re-registers slots, so this statement would be dropped (see .research/native-plugin/spec/00-overview.md: apply() service wiring must be bound by np-integration/np-runtime)`
        });
    }
  }
  /** Expression statement: only effectful calls reach here. */
  auditApplyEffect(module2, node, aliases) {
    if (node.type === "YieldExpression" || node.type === "AwaitExpression") {
      const argument = node.argument;
      if (isNode(argument)) this.auditApplyEffect(module2, unwrapTs(argument), aliases);
      return;
    }
    if (node.type !== "CallExpression") {
      this.auditApplyValue(module2, node, aliases);
      this.applyAuditFindings.push({
        module: module2,
        at: node.span.start,
        call: `<${node.type}>`,
        file: this.rel(module2.file),
        line: this.lineOf(module2, node.span.start),
        message: `apply() expression '${node.type}' is a side effect the native replay cannot express (only slot registrations and locale declarations are replayed)`
      });
      return;
    }
    const callee = unwrapTs(node.callee);
    const path5 = this.calleeText(callee);
    const args = callArguments(node);
    if (this.isSlotRegisterCall(callee, aliases)) {
      for (const argument of args) this.auditApplyValue(module2, argument, aliases);
      return;
    }
    if (this.isSlotInjectCall(callee, aliases)) {
      const callback = args[args.length - 1];
      if (callback !== void 0 && isNode(callback)) this.auditApplyFunctionLike(module2, callback);
      return;
    }
    if (this.nativeApplyBoundNode(node)) {
      this.rememberNativeApply(module2, node);
      return;
    }
    if (path5 === "ctx.effect") {
      let native = false;
      walk(node, (value) => {
        if (value.type === "CallExpression" && this.nativeApplyBoundNode(value)) native = true;
      });
      if (native) this.rememberNativeApply(module2, node);
      const callback = args[0];
      if (callback !== void 0 && isNode(callback)) this.auditApplyFunctionLike(module2, callback);
      return;
    }
    if (path5 === "ctx.locale.register") {
      this.recordLocaleRegister(module2, node, "ctx.locale.register");
      return;
    }
    if (path5 === "ctx.locale.bind") return;
    if (path5 === "ctx.defineStore") {
      this.declareStore(module2, node);
      return;
    }
    if (path5 === "ctx.slots.registerFactory") {
      for (const argument of args) this.auditApplyValue(module2, argument, aliases);
      return;
    }
    if (isIdentifier(callee)) {
      const helper = this.resolveLocalFunction(module2, callee.value);
      if (helper !== void 0) {
        this.auditApplyFunction(helper.module, helper.node);
        return;
      }
    }
    this.applyAuditFindings.push({
      module: module2,
      at: node.span.start,
      call: path5,
      file: this.rel(module2.file),
      line: this.lineOf(module2, node.span.start),
      message: `apply() calls '${path5}', an official interface the native apply replay does not bind: only ctx.slots.register / ctx.slots.inject / ctx.effect / ctx.locale.register / ctx.locale.bind are replayed, so this wiring would be dropped (见 ops/plugin-api.md §2 A7、§1.5 服务面). Bind it in np-integration/np-runtime before compiling the package.`
    });
  }
  /** Expression position: flag only the service calls the replay cannot bind. */
  auditApplyValue(module2, node, aliases) {
    const value = unwrapTs(node);
    if (isFunctionLike(value)) return;
    if (value.type === "CallExpression" || value.type === "NewExpression") {
      const callee = unwrapTs(value.callee);
      const path5 = this.calleeText(callee);
      const args = callArguments(value);
      if (value.type === "CallExpression" && (this.isSlotRegisterCall(callee, aliases) || this.isSlotInjectCall(callee, aliases))) {
        for (const argument of args) this.auditApplyValue(module2, argument, aliases);
        return;
      }
      if (this.nativeApplyBoundNode(value)) {
        this.rememberNativeApply(module2, value);
        return;
      }
      if (path5 === "ctx.effect") {
        let native = false;
        walk(value, (item) => {
          if (item.type === "CallExpression" && this.nativeApplyBoundNode(item)) native = true;
        });
        if (native) this.rememberNativeApply(module2, value);
        const callback = args[0];
        if (callback !== void 0 && isNode(callback)) this.auditApplyFunctionLike(module2, callback);
        return;
      }
      if (path5 === "ctx.locale.register") {
        this.recordLocaleRegister(module2, value, path5);
        return;
      }
      if (path5 === "ctx.locale.bind" || path5 === "ctx.slots") return;
      if (path5 === "ctx.defineStore") {
        this.declareStore(module2, value);
        return;
      }
      if (path5 === "ctx.slots.registerFactory") {
        for (const argument of args) this.auditApplyValue(module2, argument, aliases);
        return;
      }
      if (path5.startsWith("ctx.") && path5 !== "ctx.slots.register") {
        this.applyAuditFindings.push({
          module: module2,
          at: value.span.start,
          call: path5,
          file: this.rel(module2.file),
          line: this.lineOf(module2, value.span.start),
          message: `apply() reads '${path5}', an official service face (Cordis inject, ops/plugin-api.md §1.5) that the native apply replay does not bind; the value would be silently missing at runtime. Bind it in np-integration/np-runtime first.`
        });
      }
      for (const argument of args) this.auditApplyValue(module2, argument, aliases);
      return;
    }
    for (const child of this.childNodesInSourceOrder(value)) this.auditApplyValue(module2, child, aliases);
  }
  /** A callback passed to `ctx.effect` / `ctx.slots.inject`: scan its body as apply code. */
  auditApplyFunctionLike(module2, node) {
    const value = unwrapTs(node);
    const body = value.body;
    if (!isNode(body)) return;
    if (body.type === "BlockStatement") {
      this.auditApplyFunction(module2, value);
      return;
    }
    this.auditApplyValue(module2, body, { slotFaces: /* @__PURE__ */ new Set(), registerFns: /* @__PURE__ */ new Set() });
  }
  recordLocaleRegister(module2, call, callText) {
    const args = callArguments(call);
    const first = args[0] === void 0 ? void 0 : unwrapTs(args[0]);
    const namespace = first === void 0 ? void 0 : this.staticStringValue(module2, first);
    if (namespace === void 0) {
      this.applyAuditFindings.push({
        module: module2,
        at: call.span.start,
        call: callText,
        file: this.rel(module2.file),
        line: this.lineOf(module2, call.span.start),
        message: "ctx.locale.register needs a static namespace string (official ctx.locale.register(ns, dicts), packages/client/locale/src/client/index.ts:379-421) so ir.slots[].locale can point at it"
      });
      return;
    }
    if (!this.deferredLocaleNamespaces.some((entry) => entry.namespace === namespace)) {
      this.deferredLocaleNamespaces.push({
        namespace,
        file: this.rel(module2.file),
        line: this.lineOf(module2, call.span.start)
      });
    }
    if (this.localeDictionaries[namespace] !== void 0) return;
    const dictionaries = args[1] === void 0 ? void 0 : this.staticDictionary(module2, unwrapTs(args[1]), namespace);
    if (dictionaries === void 0) {
      this.notes.push(
        `${this.rel(module2.file)}:${this.lineOf(module2, call.span.start)}: ctx.locale.register('${namespace}') dictionaries are not statically resolvable, so ir.locale carries no entries for this namespace and the host falls back to the translation keys (LocaleNote)`
      );
      return;
    }
    this.localeDictionaries[namespace] = dictionaries;
    const languages = Object.entries(dictionaries).filter(([, value]) => typeof value === "object").map(([key]) => key);
    const keys = languages.length > 0 ? new Set(languages.flatMap((language) => Object.keys(dictionaries[language]))).size : Object.keys(dictionaries).length;
    this.localeCoverage.push({
      namespace,
      ...languages.length === 0 ? {} : { languages },
      keys,
      file: this.rel(module2.file),
      line: this.lineOf(module2, call.span.start)
    });
  }
  /**
   * Resolve one `ctx.locale.register(ns, dicts)` dictionary table:
   * `{ zh, en, … }` (language -> {key: text}) or a single-language
   * `{ key: text }`. Only static string translations convert; anything dynamic
   * (a function, a computed value) makes the whole namespace unresolvable.
   */
  staticDictionary(module2, node, namespace) {
    const value = this.resolveStaticObject(module2, node, 0);
    if (value === void 0) return void 0;
    const nested = /* @__PURE__ */ new Map();
    const flat = /* @__PURE__ */ new Map();
    for (const entry of value) {
      const map = this.resolveStaticObject(entry.module, entry.value, 0);
      if (map !== void 0) {
        const translations = {};
        for (const inner of map) {
          const text2 = this.staticTranslation(inner.module, inner.value);
          if (text2 === void 0) return void 0;
          translations[inner.name] = text2;
        }
        nested.set(entry.name, translations);
        continue;
      }
      const text = this.staticTranslation(entry.module, entry.value);
      if (text === void 0) return void 0;
      flat.set(entry.name, text);
    }
    const languageNames = [...nested.keys()].filter((name) => OFFICIAL_LOCALES.includes(name));
    if (languageNames.length > 0) {
      if (nested.size !== languageNames.length || flat.size > 0) {
        this.notes.push(
          `${this.rel(module2.file)}: ctx.locale.register('${namespace}') mixes language tables with other members; only the official-language tables are carried in ir.locale`
        );
      }
      const languages = {};
      for (const name of languageNames) languages[name] = nested.get(name);
      return languages;
    }
    if (nested.size > 0) {
      return void 0;
    }
    return Object.fromEntries(flat);
  }
  /** A static translation string: a literal, a template without holes, or a module const. */
  staticTranslation(module2, node) {
    return this.staticStringValue(module2, node);
  }
  /**
   * Resolve a value to its static object entries: an object literal, a
   * `{ zh, en }` shorthand table, or a module-level const (possibly imported).
   */
  resolveStaticObject(module2, node, depth) {
    if (depth > 6) return void 0;
    const value = unwrapTs(node);
    if (value.type === "ObjectExpression") {
      const entries = this.objectOptionEntries(value);
      if (entries === void 0) return void 0;
      return entries.map((entry) => ({ name: entry.name, module: module2, value: entry.value }));
    }
    if (!isIdentifier(value)) return void 0;
    const declaration = module2.declarations.get(value.value) ?? module2.exports.get(value.value);
    if (declaration !== void 0) {
      if (declaration.kind !== "variable" || declaration.init === null) return void 0;
      return this.resolveStaticObject(module2, declaration.init, depth + 1);
    }
    const binding = this.importBinding(module2, value.value);
    if (binding === void 0 || !binding.record.specifier.startsWith(".")) return void 0;
    const target = this.loadModule(this.resolveSpecifier(module2, binding.record.specifier));
    const imported = target.exports.get(binding.imported) ?? target.declarations.get(binding.imported);
    if (imported === void 0 || imported.kind !== "variable" || imported.init === null) return void 0;
    return this.resolveStaticObject(target, imported.init, depth + 1);
  }
  isSlotInjectCall(callee, aliases) {
    if (callee.type !== "MemberExpression") return false;
    if (propertyName(callee) !== "inject") return false;
    const object = unwrapTs(callee.object);
    if (isIdentifier(object)) return aliases.slotFaces.has(object.value);
    return object.type === "MemberExpression" && propertyName(object) === "slots";
  }
  /** The dotted source text of a callee (`ctx.locale.register`, `registerUi`). */
  calleeText(node) {
    const value = unwrapTs(node);
    if (isIdentifier(value)) return value.value;
    if (value.type === "MemberExpression") {
      const object = this.calleeText(value.object);
      const name = propertyName(value);
      if (name === void 0) return object;
      return object === "" ? name : `${object}.${name}`;
    }
    return `<${value.type}>`;
  }
  /** Scan one function for registrations; returns how many were recorded. */
  scanFunction(module2, fnNode, seenFns, subs) {
    const body = fnNode.body;
    if (!isNode(body) || body.type !== "BlockStatement") return 0;
    const aliases = { slotFaces: /* @__PURE__ */ new Set(), registerFns: /* @__PURE__ */ new Set() };
    this.collectSlotAliases(module2, body, aliases);
    const statements = body.stmts ?? [];
    let found = 0;
    for (const statement of statements) found += this.scanNode(module2, statement, seenFns, aliases, subs);
    return found;
  }
  /**
   * `const { register } = ctx.slots` / `const slots = ctx.slots` / `const bind =
   * ctx.slots.register.bind(ctx.slots)` — names that behave like the slot face.
   */
  collectSlotAliases(module2, root2, aliases) {
    walk(root2, (node) => {
      if (node.type !== "VariableDeclaration") return;
      for (const item of node.declarations ?? []) {
        const init = item.init;
        if (!isNode(init)) continue;
        const boundName = unwrapTs(item.id);
        if (isIdentifier(boundName)) this.applyBindings.set(boundName.value, { module: module2, init });
        const value = unwrapTs(init);
        if (value.type === "CallExpression") {
          const callee = unwrapTs(value.callee);
          if (callee.type === "MemberExpression" && propertyName(callee) === "bind") {
            const face = unwrapTs(callee.object);
            if (face.type === "MemberExpression" && propertyName(face) === "locale") {
              const target2 = unwrapTs(item.id);
              if (isIdentifier(target2)) this.applyLocaleBinders.set(target2.value, "ctx.t");
            }
          }
          continue;
        }
        if (value.type !== "MemberExpression") continue;
        if (propertyName(value) !== "slots") continue;
        const target = unwrapTs(item.id);
        if (isIdentifier(target)) {
          aliases.slotFaces.add(target.value);
          continue;
        }
        if (target.type === "ObjectPattern") {
          for (const property of target.properties ?? []) {
            if (property.type !== "AssignmentPatternProperty") continue;
            const key = property.key;
            if (isNode(key) && key.value === "register") aliases.registerFns.add(String(key.value));
          }
        }
      }
    });
    void module2;
  }
  /** Depth-first, source-ordered scan of one node for slot registrations. */
  scanNode(module2, node, seenFns, aliases, subs) {
    if (node.type === "ForOfStatement") {
      const unrolled = this.scanStaticEntriesLoop(module2, node, seenFns, aliases, subs);
      if (unrolled !== void 0) return unrolled;
    }
    if (node.type === "CallExpression") {
      const callee = unwrapTs(node.callee);
      if (this.isSlotRegisterCall(callee, aliases)) {
        this.recordRegistration(module2, node, subs);
        return 1;
      }
      if (this.isSlotFactoryCall(callee, aliases)) {
        this.recordFactory(module2, node);
        return 0;
      }
      const helper = isIdentifier(callee) ? this.resolveLocalFunction(module2, callee.value) : void 0;
      if (helper !== void 0) {
        const key = `${helper.module.file}#${helper.name}`;
        if (!seenFns.has(key)) {
          seenFns.add(key);
          return this.scanFunction(helper.module, helper.node, seenFns);
        }
        return 0;
      }
    }
    const ordered = this.childNodesInSourceOrder(node);
    let found = 0;
    for (const child of ordered) found += this.scanNode(module2, child, seenFns, aliases, subs);
    return found;
  }
  isSlotFactoryCall(callee, aliases) {
    if (callee.type !== "MemberExpression") return false;
    if (propertyName(callee) !== "registerFactory") return false;
    const object = unwrapTs(callee.object);
    if (isIdentifier(object)) return aliases.slotFaces.has(object.value);
    return object.type === "MemberExpression" && propertyName(object) === "slots";
  }
  /**
   * `for (const [key, Icon] of Object.entries({ a: A, b: B })) { yield slots.register({ name, key }, Icon) }`
   * unrolled into one registration per entry, so every component is compiled.
   */
  scanStaticEntriesLoop(module2, node, seenFns, aliases, subs) {
    const left = unwrapTs(node.left);
    if (left.type !== "VariableDeclaration") return void 0;
    const item = (left.declarations ?? [])[0];
    const id = item === void 0 ? void 0 : unwrapTs(item.id);
    if (id === void 0 || id.type !== "ArrayPattern") return void 0;
    const elements = id.elements ?? [];
    const keyNode = elements[0];
    const valueNode = elements[1];
    if (keyNode === void 0 || valueNode === void 0 || !isNode(keyNode) || !isNode(valueNode)) return void 0;
    const keyLocal = unwrapTs(keyNode);
    const valueLocal = unwrapTs(valueNode);
    if (!isIdentifier(keyLocal) || !isIdentifier(valueLocal)) return void 0;
    const right = unwrapTs(node.right);
    if (right.type !== "CallExpression") return void 0;
    const callee = unwrapTs(right.callee);
    if (callee.type !== "MemberExpression" || propertyName(callee) !== "entries") return void 0;
    const object = unwrapTs(callee.object);
    if (!isIdentifier(object) || object.value !== "Object") return void 0;
    const args = callArguments(right);
    if (args.length !== 1) return void 0;
    const source = unwrapTs(args[0]);
    if (source.type !== "ObjectExpression") return void 0;
    const body = node.body;
    if (!isNode(body)) return void 0;
    const statements = body.type === "BlockStatement" ? body.stmts ?? [] : [body];
    let found = 0;
    for (const property of source.properties ?? []) {
      if (property.type !== "KeyValueProperty") return void 0;
      const key = property.key;
      const keyName = isNode(key) && typeof key.value === "string" ? key.value : void 0;
      if (keyName === void 0) return void 0;
      const next = new Map(subs ?? []);
      next.set(keyLocal.value, { text: keyName });
      next.set(valueLocal.value, { node: unwrapTs(property.value) });
      for (const statement of statements) found += this.scanNode(module2, statement, seenFns, aliases, next);
    }
    return found;
  }
  childNodesInSourceOrder(node) {
    const result = [];
    for (const [key, value] of Object.entries(node)) {
      if (key === "span" || key === "type") continue;
      const items = Array.isArray(value) ? value : [value];
      for (const item of items) {
        if (isNode(item)) result.push(item);
        else if (item !== null && typeof item === "object") {
          for (const inner of Object.values(item)) {
            if (isNode(inner)) result.push(inner);
          }
        }
      }
    }
    result.sort((left, right) => left.span.start - right.span.start);
    return result;
  }
  isSlotRegisterCall(callee, aliases) {
    if (isIdentifier(callee)) return aliases.registerFns.has(callee.value);
    if (callee.type !== "MemberExpression") return false;
    if (propertyName(callee) !== "register") return false;
    const object = unwrapTs(callee.object);
    if (isIdentifier(object)) return aliases.slotFaces.has(object.value);
    return object.type === "MemberExpression" && propertyName(object) === "slots";
  }
  resolveLocalFunction(module2, name) {
    const local = this.resolveExported(module2, name);
    if (local !== void 0) return this.functionOfExport(local, name);
    const binding = this.importBinding(module2, name);
    if (binding === void 0) return void 0;
    const target = this.resolveValueModule(module2, binding);
    if (target === void 0) return void 0;
    const imported = this.resolveExported(target, binding.imported);
    if (imported === void 0) return void 0;
    return this.functionOfExport(imported, binding.imported);
  }
  functionOfExport(entry, name) {
    if (entry.entry.kind === "function") return { module: entry.module, name, node: entry.entry.node };
    if (entry.entry.kind === "variable" && entry.entry.init !== null) {
      const fn = this.unwrapComponentFunction(entry.module, entry.entry.init);
      if (fn !== void 0) return { module: entry.module, name, node: fn };
    }
    return void 0;
  }
  /** Turn one `slots.register(options, Component)` call into an `ir.slots` entry. */
  recordRegistration(module2, call, subs) {
    const args = callArguments(call);
    if (args.length < 2) {
      throw module2.source.error("slot registration needs (options, Component)", call.span.start);
    }
    const optionsNode = unwrapTs(args[0]);
    let componentNode = unwrapTs(args[1]);
    if (isIdentifier(componentNode) && subs?.get(componentNode.value)?.node !== void 0) {
      componentNode = subs.get(componentNode.value).node;
    }
    if (optionsNode.type !== "ObjectExpression") {
      throw module2.source.error("slot registration options must be an object literal with a static name", optionsNode.span.start);
    }
    const slotName = this.staticProperty(optionsNode, "name", subs);
    if (slotName === void 0) {
      throw module2.source.error("slot registration needs a static `name` string in its options", optionsNode.span.start);
    }
    const location = module2.source.location(call.span.start);
    const closureStart = this.nativeApplyClosures.length;
    const parsed = this.registrationOptions(module2, optionsNode, slotName, subs);
    const included = this.options.includeComponents;
    const componentName = isIdentifier(componentNode) ? componentNode.value : void 0;
    if (included !== void 0 && componentName !== void 0 && !included.includes(componentName)) {
      this.nativeApplyClosures.length = closureStart;
      this.skippedRegistrations.push({
        name: slotName,
        component: componentName,
        file: this.rel(module2.file),
        line: location.line,
        reason: "excluded by --include-components (fixture compile)"
      });
      return;
    }
    let componentId;
    const storeSeat = parsed.store !== void 0;
    if (isIdentifier(componentNode)) {
      const iconName = this.iconPrimitiveName(module2, componentNode.value);
      if (iconName !== void 0) {
        componentId = this.syntheticComponent(module2, componentNode.value, location, { kind: "svgUse", icon: iconName });
      } else {
        const binding = this.importBinding(module2, componentNode.value);
        if (binding !== void 0 && binding.record.specifier === "@deepseek-ai/dsh-client-ui-primitives") {
          componentId = this.syntheticComponent(module2, componentNode.value, location, { kind: "component", ref: this.primitiveRef(binding.imported) });
        } else {
          componentId = this.componentFor(module2, componentNode.value, componentNode.span.start, true, storeSeat);
        }
      }
    } else if (isFunctionNode(componentNode)) {
      componentId = this.compileComponent(module2, componentNode, componentNode.type === "FunctionDeclaration" ? String(componentNode.identifier?.value ?? `Slot${this.compCounter + 1}`) : `Slot${this.compCounter + 1}`, storeSeat);
    } else {
      throw module2.source.error(
        "slot registration must pass a component identifier or an inline function so the component can be compiled",
        componentNode.span.start
      );
    }
    this.slots.push({
      name: slotName,
      component: componentId,
      ...parsed,
      file: this.rel(module2.file),
      line: location.line
    });
  }
  /**
   * The static entries of one object literal: `{ name: value }`, shorthand
   * `{ store }` (an Identifier member) and method shorthand `{ inject() {} }`.
   * Returns undefined for a spread, a computed key or an unsupported member, so
   * the caller can report "needs static keys" with the official contract name.
   */
  objectOptionEntries(node) {
    const entries = [];
    for (const property of node.properties ?? []) {
      if (property.type === "KeyValueProperty") {
        const key = property.key;
        const name = isNode(key) && typeof key.value === "string" ? key.value : void 0;
        if (name === void 0) return void 0;
        entries.push({ name, value: unwrapTs(property.value) });
        continue;
      }
      if (property.type === "Identifier" && typeof property.value === "string") {
        entries.push({ name: property.value, value: property });
        continue;
      }
      if (property.type === "MethodProperty") {
        const key = property.key;
        const name = isNode(key) && typeof key.value === "string" ? key.value : void 0;
        if (name === void 0) return void 0;
        entries.push({ name, value: property });
        continue;
      }
      return void 0;
    }
    return entries;
  }
  /**
   * Read one `slots.register(options, Component)` options object against the
   * official registration contract (`BaseOptions` + `KindOptions`, official
   * `packages/client/ui-slots/src/index.ts:802-887`, declaration per slot in
   * `src/slots.ts`). Returning the IR fields directly keeps the IR and the
   * official option names one table.
   */
  registrationOptions(module2, optionsNode, slotName, subs) {
    const declaration = slotDeclaration(slotName);
    const allowed = new Set(registrationOptionNames(declaration));
    const parsed = {};
    const entries = this.objectOptionEntries(optionsNode);
    if (entries === void 0) {
      throw module2.source.error(
        `slot registration options need static keys (a spread or computed key cannot be checked against the official '${slotName}' declaration)`,
        optionsNode.span.start
      );
    }
    for (const entry of entries) {
      const optionName = entry.name;
      if (!allowed.has(optionName)) {
        const where = declaration === void 0 ? `'${slotName}' has no transcribed SlotMap declaration` : `'${slotName}' is ${declaration.kind}/${declaration.scope} (${declaration.file}:${declaration.line})`;
        throw module2.source.error(
          `slots.register option '${optionName}' is not an official registration option here: ${where} accepts ${[...allowed].join(", ")} (official KindOptions/BaseOptions, ui-slots/src/index.ts:802-887)`,
          entry.value.span.start
        );
      }
      const value = entry.value;
      const at = value.span.start;
      switch (optionName) {
        case "name":
          break;
        case "id":
        case "title":
        case "icon":
        case "registrant":
        case "locale":
        case "label":
          if (optionName === "label" && isFunctionNode(value)) {
            parsed.labelExpr = this.addLabelExpr(module2, value, at);
            break;
          }
          {
            const text = this.staticStringProperty(module2, optionsNode, optionName, subs);
            if (text === void 0) {
              throw module2.source.error(
                `slots.register option '${optionName}' must be a static string so the IR can carry it (official ${optionName === "locale" ? "BaseOptions.locale, ui-slots/src/index.ts:884" : "registration option"})`,
                at
              );
            }
            if (optionName === "label") parsed.label = text;
            else if (optionName === "locale") parsed.locale = text;
            else if (optionName === "registrant") parsed.registrant = text;
            else if (optionName === "title") parsed.title = text;
            else if (optionName === "icon") parsed.icon = text;
            else if (optionName === "id") parsed.id = text;
          }
          break;
        case "order":
        case "priority": {
          const number = this.numericOption(optionsNode, optionName);
          if (number === void 0) {
            throw module2.source.error(
              `slots.register option '${optionName}' must be a numeric literal (${optionName === "priority" ? "official cell shadowing rank, ui-slots/src/index.ts:788-800" : "official list order, ui-slots/src/index.ts:812-817"})`,
              at
            );
          }
          if (optionName === "order") parsed.order = number;
          else parsed.priority = number;
          break;
        }
        case "key": {
          const text = this.staticStringProperty(module2, optionsNode, "key", subs);
          if (text === void 0) {
            throw module2.source.error(
              "slots.register option 'key' must be a static string (official keyed dispatch key, ui-slots/src/index.ts:807-811); a dynamic key cannot be dispatched natively",
              at
            );
          }
          parsed.key = text;
          break;
        }
        case "select":
          parsed.select = this.addSelector(module2, value, at);
          break;
        case "children":
          parsed.children = this.childSlotSpecs(module2, value, slotName);
          break;
        case "store": {
          const nameHint = isIdentifier(value) ? value.value : void 0;
          parsed.store = this.storeNameFrom(module2, value, nameHint);
          break;
        }
        case "inject": {
          const faceNames = this.injectFaceNames(module2, value, slotName, at);
          if (faceNames !== void 0) {
            parsed.inject = faceNames;
            for (const name of faceNames) this.declaredOwnerCallbacks.add(name);
          }
          if (isFunctionLike(value) || value.type === "MethodProperty") {
            this.nativeApplyClosures.push(value);
            parsed.injectCode = this.nativeApplyExpression(module2, value);
            parsed.injectSource = { module: module2, node: value };
          }
          break;
        }
        default:
          throw module2.source.error(`slots.register option '${optionName}' is not implemented by this compiler`, at);
      }
    }
    if (declaration?.kind === "keyed" && parsed.key === void 0) {
      throw module2.source.error(
        `slot '${slotName}' is a keyed slot (${declaration.file}:${declaration.line}) and every registration owes a static 'key' (official KindOptions, ui-slots/src/index.ts:807-811)`,
        optionsNode.span.start
      );
    }
    if (declaration?.kind === "chain" && parsed.select === void 0) {
      throw module2.source.error(
        `slot '${slotName}' is a chain slot (${declaration.file}:${declaration.line}) and every registration owes a 'select' function (official ChainSelect, ui-slots/src/index.ts:819-824)`,
        optionsNode.span.start
      );
    }
    for (const optionName of ["key", "order", "priority"]) {
      if (parsed[optionName] !== void 0 && declaration !== void 0 && !allowed.has(optionName)) {
        throw module2.source.error(
          `slot '${slotName}' is ${declaration.kind} (${declaration.file}:${declaration.line}) and takes no '${optionName}' option`,
          optionsNode.span.start
        );
      }
    }
    const seatFields = [
      ["key", "keyed-dispatch"],
      ["priority", "priority-shadowing"],
      ["select", "chain-election"],
      ["children", "children-declaration"],
      ["store", "store-seat"],
      ["locale", "locale-seat"],
      ["inject", "inject-face"],
      ["labelExpr", "label-thunk"]
    ];
    for (const [field, feature] of seatFields) {
      if (parsed[field] === void 0) continue;
      this.deferredSlotSeats.push({
        feature,
        slot: slotName,
        component: "",
        file: this.rel(module2.file),
        line: this.lineOf(module2, optionsNode.span.start)
      });
    }
    return parsed;
  }
  lineOf(module2, at) {
    return module2.source.location(at).line;
  }
  /**
   * The static string a value denotes: a literal, a no-substitution template,
   * or a module-level `const X = '…'` (possibly imported from a package-local
   * module). Official registrations spell option values as constants
   * (`locale: NS`, `key: ACTION_CARD_FENCE`), so this resolver is what keeps
   * those registrations expressible instead of "dynamic option" errors.
   */
  staticStringValue(module2, node, depth = 0) {
    if (depth > 8) return void 0;
    const value = unwrapTs(node);
    if (value.type === "StringLiteral" && typeof value.value === "string") return value.value;
    if (value.type === "TemplateLiteral" && (value.expressions ?? []).length === 0) {
      const quasis = value.quasis ?? [];
      const cooked = quasis[0]?.cooked ?? quasis[0]?.raw;
      return typeof cooked === "string" ? cooked : void 0;
    }
    if (!isIdentifier(value)) return void 0;
    const declaration = module2.declarations.get(value.value) ?? module2.exports.get(value.value);
    if (declaration !== void 0) {
      if (declaration.kind === "variable" && declaration.init !== null) return this.staticStringValue(module2, declaration.init, depth + 1);
      return void 0;
    }
    const applyBinding = this.applyBindings.get(value.value);
    if (applyBinding !== void 0 && applyBinding.module.file === module2.file) {
      return this.staticStringValue(applyBinding.module, applyBinding.init, depth + 1);
    }
    const binding = this.importBinding(module2, value.value);
    if (binding === void 0 || !binding.record.specifier.startsWith(".")) return void 0;
    const target = this.loadModule(this.resolveSpecifier(module2, binding.record.specifier));
    const imported = target.exports.get(binding.imported) ?? target.declarations.get(binding.imported);
    if (imported === void 0 || imported.kind !== "variable" || imported.init === null) return void 0;
    return this.staticStringValue(target, imported.init, depth + 1);
  }
  /** The value node of one static option key in an object literal. */
  optionValueNode(objectNode, name) {
    const entries = this.objectOptionEntries(objectNode);
    if (entries === void 0) return void 0;
    return entries.find((entry) => entry.name === name)?.value;
  }
  /**
   * One static string option of an object literal: a literal, a loop-renamed
   * name (`subs`), or a module-level constant (`locale: NS`).
   */
  staticStringProperty(module2, objectNode, name, subs) {
    const value = this.optionValueNode(objectNode, name);
    if (value === void 0) return void 0;
    return this.staticStringValue(module2, value) ?? this.staticProperty(objectNode, name, subs);
  }
  /** A numeric literal option (`order`, `priority`); `undefined` when absent. */
  numericOption(objectNode, name) {
    const value = this.optionValueNode(objectNode, name);
    if (value === void 0) return void 0;
    if (value.type === "NumericLiteral" && typeof value.value === "number" && Number.isFinite(value.value)) return value.value;
    if (value.type === "UnaryExpression" && value.operator === "-" && isNode(value.argument)) {
      const argument = unwrapTs(value.argument);
      if (argument.type === "NumericLiteral" && typeof argument.value === "number") return -argument.value;
    }
    return void 0;
  }
  /**
   * `children: { '<slot>': { kind, scope, inline? } }` — the official
   * `ChildrenDecl` (`ui-slots/src/index.ts:165-182`). Declaring a child slot is
   * how an entry proves it may render it; the spec is compile-time checked
   * against `SlotKind`/`SlotScope` (`:101`/`:104`).
   */
  childSlotSpecs(module2, node, slotName) {
    if (node.type !== "ObjectExpression") {
      throw module2.source.error(
        `'children' on the '${slotName}' registration must be an object literal { '<child slot>': { kind, scope, inline? } } (official ChildrenDecl, ui-slots/src/index.ts:182)`,
        node.span.start
      );
    }
    const specs = {};
    for (const property of node.properties ?? []) {
      if (property.type !== "KeyValueProperty") {
        throw module2.source.error("child slot declarations need static slot names", property.span?.start ?? node.span.start);
      }
      const key = property.key;
      const childName = isNode(key) && typeof key.value === "string" ? key.value : void 0;
      if (childName === void 0) throw module2.source.error("child slot declarations need static string slot names", property.span?.start ?? node.span.start);
      const specNode = unwrapTs(property.value);
      if (specNode.type !== "ObjectExpression") {
        throw module2.source.error(
          `child slot '${childName}' needs an object literal { kind, scope } (official SlotSpec, ui-slots/src/index.ts:165-179)`,
          specNode.span.start
        );
      }
      const kindText = this.staticStringProperty(module2, specNode, "kind");
      const scopeText = this.staticStringProperty(module2, specNode, "scope");
      if (kindText === void 0 || !SLOT_KINDS.includes(kindText)) {
        throw module2.source.error(
          `child slot '${childName}' needs a kind of ${SLOT_KINDS.join("|")} (official SlotKind, ui-slots/src/index.ts:101)`,
          specNode.span.start
        );
      }
      if (scopeText === void 0 || !SLOT_SCOPES.includes(scopeText)) {
        throw module2.source.error(
          `child slot '${childName}' needs a scope of ${SLOT_SCOPES.join("|")} (official SlotScope, ui-slots/src/index.ts:104)`,
          specNode.span.start
        );
      }
      const kind = kindText;
      const scope = scopeText;
      let inline = false;
      let inject;
      for (const specProperty of specNode.properties ?? []) {
        if (specProperty.type !== "KeyValueProperty") {
          throw module2.source.error(`child slot '${childName}' spec needs static keys (kind, scope, inline, inject)`, specProperty.span?.start ?? specNode.span.start);
        }
        const specKey = specProperty.key;
        const specName = isNode(specKey) && typeof specKey.value === "string" ? specKey.value : void 0;
        if (specName === "inline") {
          const inlineValue = unwrapTs(specProperty.value);
          if (inlineValue.type !== "BooleanLiteral" || inlineValue.value !== true) {
            throw module2.source.error(`child slot '${childName}' inline must be the literal true (official SlotSpec.inline, ui-slots/src/index.ts:171)`, inlineValue.span.start);
          }
          inline = true;
          continue;
        }
        if (specName === "inject") {
          const faceNames = this.injectFaceNames(module2, unwrapTs(specProperty.value), childName, specProperty.span?.start ?? specNode.span.start);
          if (faceNames !== void 0) inject = faceNames;
          continue;
        }
        if (specName !== void 0 && ["kind", "scope"].includes(specName)) continue;
        throw module2.source.error(
          `child slot '${childName}' spec key '${String(specName)}' is not official; a child spec is { kind, scope, inline?, inject? } (ui-slots/src/index.ts:165-179)`,
          specProperty.span?.start ?? specNode.span.start
        );
      }
      specs[childName] = {
        kind,
        scope,
        ...inline ? { inline: true } : {},
        ...inject === void 0 ? {} : { inject }
      };
    }
    return specs;
  }
  /**
   * The keys of a registration's injected face (`inject: () => ({ hooks, onX })`).
   * The values are service closures that live in `logic.js`; the IR records the
   * names so the host can report a face it cannot bind (official `StoredEntry.inject`,
   * `ui-slots/src/index.ts:900`).
   *
   * A face the compiler cannot enumerate (`inject: () => controller.inject()`, an
   * official pattern in ui-settings-shell/ui-settings-agent-loop) returns
   * undefined: the IR carries no invented names, and
   * `coverage.deferred.slotSeats` records `inject-face-dynamic` so np-runtime
   * reports the unbound face instead of silently rendering an empty one.
   */
  injectFaceNames(module2, node, slotName, at) {
    const value = unwrapTs(node);
    let returned;
    if (isFunctionNode(value) || value.type === "MethodProperty") {
      const body = value.body;
      if (!isNode(body)) return this.dynamicInjectFace(module2, slotName, at);
      if (body.type !== "BlockStatement") returned = unwrapTs(body);
      else {
        const statements = body.stmts ?? [];
        const last = statements[statements.length - 1];
        if (statements.length !== 1 || last?.type !== "ReturnStatement" || !isNode(last.argument)) {
          return this.dynamicInjectFace(module2, slotName, at);
        }
        returned = unwrapTs(last.argument);
      }
    } else {
      returned = value;
    }
    if (returned === void 0 || returned.type !== "ObjectExpression") {
      return this.dynamicInjectFace(module2, slotName, at);
    }
    const entries = this.objectOptionEntries(returned);
    if (entries === void 0) {
      throw module2.source.error(
        `'${slotName}' inject face needs static keys (the runtime must know which face members to bind)`,
        returned.span.start
      );
    }
    return entries.map((entry) => entry.name);
  }
  dynamicInjectFace(module2, slotName, at) {
    this.deferredSlotSeats.push({
      feature: "inject-face-dynamic",
      slot: slotName,
      component: "",
      file: this.rel(module2.file),
      line: this.lineOf(module2, at)
    });
    this.notes.push(
      `${this.rel(module2.file)}:${this.lineOf(module2, at)}: '${slotName}' inject face is produced by an expression the compiler cannot enumerate (official BaseOptions.inject, ui-slots/src/index.ts:900); the IR carries no face names, and np-runtime must report the unbound face`
    );
    return void 0;
  }
  /**
   * Lower a chain `select` (`ui-slots/src/index.ts:819-824`) to a logic
   * selector: `globalThis.__np.sN(owner)` over `ctx.props`.
   */
  addSelector(module2, node, at) {
    if (!isFunctionNode(node)) {
      throw module2.source.error(
        "chain slot 'select' must be a function (official ChainSelect, ui-slots/src/index.ts:819-824); a value cannot route a chain",
        at
      );
    }
    const params = functionParams(node);
    const first = params[0] === void 0 ? void 0 : unwrapTs(params[0]);
    if (first === void 0 || !isIdentifier(first) && first.type !== "ObjectPattern") {
      throw module2.source.error(
        'a chain select needs an owner-props parameter, e.g. `select: (owner) => owner.mode === "x" ? "x" : null` (official ChainSelect, ui-slots/src/index.ts:819-824)',
        at
      );
    }
    const env = this.applyExprEnv(module2);
    if (isIdentifier(first)) env.paramBindings.set(first.value, "ctx.props");
    else this.bindCode(env, first, "ctx.props", at);
    const body = node.body;
    if (!isNode(body)) throw module2.source.error("a chain select needs a body", at);
    let code;
    if (body.type === "BlockStatement") {
      const statements = body.stmts ?? [];
      const last = statements[statements.length - 1];
      if (statements.length !== 1 || last?.type !== "ReturnStatement" || !isNode(last.argument)) {
        throw module2.source.error(
          "a chain select must be a single expression or one 'return …' (selectors are pure owner-prop reads, ui-slots/src/index.ts:819-824)",
          at
        );
      }
      code = this.lowerExpr(env, last.argument);
    } else {
      code = this.lowerExpr(env, body);
    }
    const id = `s${this.selectorCounter++}`;
    this.selectors.set(id, code);
    return id;
  }
  /** Lower a thunked list label (`() => t('title')`) to an expression id. */
  addLabelExpr(module2, node, at) {
    const env = this.applyExprEnv(module2);
    const body = node.body;
    if (!isNode(body)) throw module2.source.error("a label thunk needs a body", at);
    let expression = body;
    if (body.type === "BlockStatement") {
      const statements = body.stmts ?? [];
      const last = statements[statements.length - 1];
      if (statements.length !== 1 || last?.type !== "ReturnStatement" || !isNode(last.argument)) {
        throw module2.source.error("a label thunk must be a single expression or one 'return …' (official SlotLabel, ui-slots/src/index.ts:819)", at);
      }
      expression = last.argument;
    }
    return this.addExpr(this.lowerExpr(env, expression));
  }
  /**
   * The lowering environment for expressions evaluated at registration time
   * (`select`, `store`, thunked `label`). It is a module-level context plus the
   * locale binders `apply()` declared (`const t = ctx.locale.bind(NS)`), which
   * the logic runtime exposes as `ctx.t`.
   */
  /**
   * Resolve a registration's `store:` value to the store's IR name. The native
   * store is data, not a closure: the compiler finds the `defineStore(...)` the
   * handle came from (directly, through a package-local factory such as
   * `createJobsSectionStore()`, or through `ctx.defineStore`) and mints the name
   * the runtime seats (store_seat.go).
   */
  storeNameFrom(module2, node, nameHint) {
    const resolved = this.resolveDefineStoreCall(module2, node);
    if (resolved === void 0) {
      throw module2.source.error(
        "the `store:` seat must come from defineStore(...): the native store declaration travels as data (`ctx.defineStore({name, init, actions})`, store_seat.go storeSpecFromValue; official defineStore, packages/client/store/src/index.ts:218). Declare the store with defineStore({init, actions}) and pass its handle to `store:`.",
        node.span.start
      );
    }
    const hint = nameHint ?? (isIdentifier(unwrapTs(node)) ? void 0 : this.calleeTextOf(unwrapTs(node)));
    return this.declareStore(resolved.module, resolved.call, hint);
  }
  /** The dotted callee of a call expression, for a store name hint (`createXStore`). */
  calleeTextOf(node) {
    if (node.type !== "CallExpression") return void 0;
    const callee = unwrapTs(node.callee);
    if (isIdentifier(callee)) return callee.value;
    return void 0;
  }
  /**
   * Find the `defineStore({...})` call behind a store handle expression,
   * following `const store = createXStore()` bindings and package-local factory
   * functions (`return defineStore({...})`).
   */
  resolveDefineStoreCall(module2, node, depth = 0, visited = /* @__PURE__ */ new Set()) {
    if (depth > 8) return void 0;
    const value = unwrapTs(node);
    if (isFunctionNode(value)) {
      const body = value.body;
      if (!isNode(body)) return void 0;
      if (body.type !== "BlockStatement") return this.resolveDefineStoreCall(module2, body, depth + 1, visited);
      const statements = body.stmts ?? [];
      const last = statements[statements.length - 1];
      if (last?.type !== "ReturnStatement" || !isNode(last.argument)) return void 0;
      return this.resolveDefineStoreCall(module2, last.argument, depth + 1, visited);
    }
    if (value.type === "Identifier") {
      const key = `${module2.file}#binding#${value.value}`;
      if (visited.has(key)) return void 0;
      visited.add(key);
      const binding = this.applyBindings.get(value.value);
      if (binding !== void 0) return this.resolveDefineStoreCall(binding.module, binding.init, depth + 1, visited);
      const local = this.resolveLocalFunction(module2, value.value);
      if (local !== void 0) return this.resolveDefineStoreCall(local.module, local.node, depth + 1, visited);
      return void 0;
    }
    if (value.type !== "CallExpression") return void 0;
    const callee = unwrapTs(value.callee);
    if (isIdentifier(callee)) {
      const binding = this.importBinding(module2, callee.value);
      if (binding !== void 0 && binding.imported === "defineStore") return { module: module2, call: value };
      if (callee.value === "defineStore" && binding === void 0) return { module: module2, call: value };
      const local = this.resolveLocalFunction(module2, callee.value);
      if (local !== void 0) {
        const key = `${local.module.file}#fn#${local.name}`;
        if (visited.has(key)) return void 0;
        visited.add(key);
        return this.resolveDefineStoreCall(local.module, local.node, depth + 1, visited);
      }
      return void 0;
    }
    if (callee.type === "MemberExpression" && propertyName(callee) === "defineStore") return { module: module2, call: value };
    return void 0;
  }
  /**
   * Declare one store: `defineStore({name?, init, actions})` (official
   * `DefineStore`, packages/client/store/src/index.ts:218) →
   * `ctx.defineStore({name, init, actions: {<name>: <logic id>}})`.
   */
  declareStore(module2, call, nameHint) {
    const key = `${module2.file}#${call.span.start}`;
    const existing = this.declaredStoreCalls.get(key);
    if (existing !== void 0) return existing;
    const args = callArguments(call);
    const optionsNode = args[0] === void 0 ? void 0 : unwrapTs(args[0]);
    if (optionsNode === void 0 || optionsNode.type !== "ObjectExpression") {
      throw module2.source.error("defineStore needs an options object literal { name?, init, actions }", call.span.start);
    }
    const entries = this.objectOptionEntries(optionsNode);
    if (entries === void 0) throw module2.source.error("defineStore options need static keys", optionsNode.span.start);
    let name;
    let init;
    const actions = {};
    for (const entry of entries) {
      const value = entry.value;
      switch (entry.name) {
        case "name":
        case "id":
          name = this.staticStringValue(module2, value);
          if (name === void 0) throw module2.source.error("defineStore name must be a static string", value.span.start);
          break;
        case "init": {
          let initNode = value;
          if (isFunctionNode(value)) {
            const body = value.body;
            if (!isNode(body)) throw module2.source.error("defineStore init needs a body", value.span.start);
            if (body.type === "BlockStatement") {
              const statements = body.stmts ?? [];
              const last = statements[statements.length - 1];
              if (statements.length !== 1 || last?.type !== "ReturnStatement" || !isNode(last.argument)) {
                throw module2.source.error(
                  "defineStore init must be a JSON literal or a thunk returning one (the state declaration travels as data; move computation into an action)",
                  value.span.start
                );
              }
              initNode = unwrapTs(last.argument);
            } else {
              initNode = unwrapTs(body);
            }
          }
          init = this.literalToPropsValue(module2, initNode, `${this.rel(module2.file)} defineStore init`);
          break;
        }
        case "actions": {
          if (value.type !== "ObjectExpression") {
            throw module2.source.error("defineStore actions must be an object literal { name: (draft, …args) => … }", value.span.start);
          }
          for (const action of this.objectOptionEntries(value) ?? []) {
            actions[action.name] = this.addStoreAction(module2, action.value, action.name);
          }
          break;
        }
        default:
          throw module2.source.error(
            `defineStore option '${entry.name}' is not part of the native store declaration (name, init, actions; official StoreSpec, packages/client/store/src/contract.ts:56-93)`,
            value.span.start
          );
      }
    }
    const minted = this.uniqueStoreName(name ?? nameHint ?? `store${this.stores.length + 1}`);
    this.declaredStoreCalls.set(key, minted);
    this.stores.push({
      name: minted,
      ...init === void 0 ? {} : { init },
      actions,
      file: this.rel(module2.file),
      line: this.lineOf(module2, call.span.start)
    });
    return minted;
  }
  uniqueStoreName(hint) {
    const base = hint.replace(/[^A-Za-z0-9_.-]+/g, "-") || "store";
    let name = base;
    let index = 2;
    while (this.storeNames.has(name)) {
      name = `${base}.${index}`;
      index += 1;
    }
    this.storeNames.add(name);
    return name;
  }
  /** A JSON-literal value for a store `init` declaration. */
  literalToPropsValue(module2, node, what) {
    const value = unwrapTs(node);
    switch (value.type) {
      case "StringLiteral":
        return String(value.value ?? "");
      case "NumericLiteral":
        return Number(value.value);
      case "BooleanLiteral":
        return value.value === true;
      case "NullLiteral":
        return null;
      case "ArrayExpression":
        return arrayElements(value).map((element) => element === void 0 ? null : this.literalToPropsValue(module2, element, what));
      case "ObjectExpression": {
        const entries = this.objectOptionEntries(value);
        if (entries === void 0) throw module2.source.error(`${what} must be a JSON literal (static keys only)`, value.span.start);
        const object = {};
        for (const entry of entries) object[entry.name] = this.literalToPropsValue(module2, entry.value, what);
        return object;
      }
      default:
        throw module2.source.error(
          `${what} must be a JSON literal so the store state can be declared at load time; move computation into an action`,
          value.span.start
        );
    }
  }
  /**
   * Lower one store action to a logic function id (runtime `aN`):
   * `(draft, …args) => { … }` becomes `function (ctx) { … }` reading
   * `ctx.props.draft` (a cloned draft) and `ctx.props.params` (the call
   * arguments, always an array) — store_seat.go runStoreAction.
   */
  addStoreAction(module2, fn, actionName) {
    const value = unwrapTs(fn);
    if (!isFunctionNode(value)) {
      throw module2.source.error(
        `store action '${actionName}' must be a function: the runtime calls it by logic function id (store_seat.go runStoreAction)`,
        value.span.start
      );
    }
    if (value.async === true) {
      throw module2.source.error(
        `store action '${actionName}' is async: a store write is a synchronous draft mutation (official ActionsDecl, packages/client/store/src/contract.ts:56-93)`,
        value.span.start
      );
    }
    const env = this.moduleEnv(module2);
    const params = functionParams(value);
    params.forEach((param, index) => {
      const p = unwrapTs(param);
      if (!isIdentifier(p)) {
        throw module2.source.error(`store action '${actionName}' parameters must be plain identifiers`, p.span.start);
      }
      env.paramBindings.set(p.value, index === 0 ? "ctx.props.draft" : `ctx.props.params[${index - 1}]`);
    });
    const body = value.body;
    if (!isNode(body)) throw module2.source.error(`store action '${actionName}' needs a body`, value.span.start);
    const code = body.type === "BlockStatement" ? this.lowerStatements(env, body.stmts ?? [], `store action '${actionName}'`) : `return ${this.lowerExpr(env, body)};`;
    const id = `a${this.actionCounter++}`;
    this.actionFns.set(id, code);
    return id;
  }
  applyExprEnv(module2) {
    const env = this.moduleEnv(module2);
    for (const [name, code] of this.applyLocaleBinders) env.codeLocals.set(name, code);
    for (const [name, binding] of this.applyBindings) {
      if (binding.module.file !== module2.file) continue;
      env.locals.set(name, { init: binding.init, at: binding.init.span.start });
    }
    return env;
  }
  /**
   * The module and node that declare `apply`, following `export { apply } from
   * './mount.ts'` re-exports (a common official-package layout).
   */
  applyDeclaration() {
    let module2 = this.loadModule(this.entryFile);
    const seen = /* @__PURE__ */ new Set();
    for (let depth = 0; depth < 8; depth += 1) {
      const declaration = module2.declarations.get("apply") ?? module2.exports.get("apply");
      if (declaration === void 0) {
        throw new CompileError(`${import_node_path3.default.relative(process.cwd(), module2.file)}: no 'apply(ctx)' export -> not a UI plugin package`);
      }
      if (declaration.kind === "function") return { module: module2, applyEntry: declaration.node };
      if (declaration.kind === "re-export") {
        if (seen.has(declaration.from)) break;
        seen.add(declaration.from);
        module2 = this.loadModule(this.resolveSpecifier(module2, declaration.from));
        continue;
      }
      break;
    }
    throw new CompileError(`${import_node_path3.default.relative(process.cwd(), this.entryFile)}: 'apply' is not a function declaration`);
  }
  /** A slot registered directly with artwork or a primitive: wrap it in a one-node component. */
  syntheticComponent(module2, label, location, node) {
    const render = this.addNode(node);
    const compId = `comp${++this.compCounter}`;
    this.components.set(compId, { render, hooks: [] });
    this.componentNames.set(compId, { name: label, file: location.file, line: location.line });
    this.notes.push(
      `${this.rel(module2.file)}:${location.line}: slot component '${label}' is ${node.kind === "svgUse" ? "artwork" : "a primitive"}; wrapped in a one-node component`
    );
    return compId;
  }
  staticProperty(objectNode, name, subs) {
    for (const property of objectNode.properties ?? []) {
      if (property.type !== "KeyValueProperty") continue;
      const key = property.key;
      const keyName = isNode(key) && typeof key.value === "string" ? key.value : void 0;
      if (keyName !== name) continue;
      const value = unwrapTs(property.value);
      if (isNode(value) && value.type === "StringLiteral" && typeof value.value === "string") return value.value;
      if (value.type === "Identifier" && subs !== void 0) {
        const text = subs.get(String(value.value))?.text;
        if (text !== void 0) return text;
      }
    }
    return void 0;
  }
  // ------------------------------------------------------------ components
  /** Compile a component referenced by an identifier in `module`. */
  componentFor(module2, localName, at, registered, storeSeat = false) {
    const cacheKey = `${module2.file}#${localName}`;
    const cached = this.componentCache.get(cacheKey);
    if (cached !== void 0) return cached;
    const localDeclaration = module2.declarations.get(localName) ?? module2.exports.get(localName);
    if (localDeclaration !== void 0) return this.compileComponentFromDeclaration(module2, localDeclaration, localName, storeSeat);
    const binding = this.importBinding(module2, localName);
    if (binding === void 0) {
      throw module2.source.error(`'${localName}' is not a component declared or imported in this module`, at);
    }
    const specifier = binding.record.specifier;
    if (specifier === "@deepseek-ai/dsh-client-ui-primitives") {
      return this.primitiveRef(binding.imported);
    }
    if (specifier.startsWith(".")) {
      if (binding.record.typeOnly) {
        throw module2.source.error(`'${localName}' is a type-only import and cannot be used as a JSX component`, at);
      }
      const target = this.loadModule(this.resolveSpecifier(module2, specifier));
      const declaration = target.exports.get(binding.imported) ?? target.declarations.get(binding.imported);
      if (declaration === void 0) {
        throw module2.source.error(`'${specifier}' does not export a value named '${binding.imported}'`, at);
      }
      return this.compileComponentFromDeclaration(target, declaration, binding.imported);
    }
    void registered;
    throw module2.source.error(
      `component '${localName}' is imported from '${specifier}'; only primitives (@deepseek-ai/dsh-client-ui-primitives) and local modules can provide components in v0`,
      at
    );
  }
  primitiveRef(name) {
    if (name === "default" || name === "*" || name === "") {
      throw new CompileError("primitive namespace imports are not supported; import the component by name");
    }
    return name;
  }
  compileComponentFromDeclaration(module2, declaration, name, storeSeat = false) {
    let functionNode;
    if (declaration.kind === "function") functionNode = declaration.node;
    else if (declaration.kind === "variable" && declaration.init !== null) {
      functionNode = this.unwrapComponentFunction(module2, declaration.init);
    }
    if (functionNode === void 0) {
      throw new CompileError(
        `${this.rel(module2.file)}: '${name}' is not a function component (React.memo(...) is supported)`
      );
    }
    return this.compileComponent(module2, functionNode, name, storeSeat);
  }
  /**
   * `memo(function X(){})` / `memo(X)` / plain function. `memo` may be the bare
   * import (`import { memo } from 'react'`) or `React.memo`; the wrapped argument
   * is the component either way, and `memo(LocalView)` resolves `LocalView` in the
   * declaring module (`ui-sidebar-files/src/client/FileTree.tsx:317`).
   */
  unwrapComponentFunction(module2, node, depth = 0) {
    if (depth > 8) return void 0;
    const value = unwrapTs(node);
    if (isFunctionNode(value)) return value;
    if (value.type === "CallExpression") {
      const args = callArguments(value);
      if (args.length > 0) {
        const inner = unwrapTs(args[0]);
        if (isFunctionNode(inner)) return inner;
        if (isIdentifier(inner)) {
          const callee = unwrapTs(value.callee);
          const isMemo = isIdentifier(callee) && callee.value === "memo" || callee.type === "MemberExpression" && propertyName(callee) === "memo";
          if (!isMemo) return void 0;
          const declaration = module2.declarations.get(inner.value) ?? module2.exports.get(inner.value);
          if (declaration === void 0 || declaration.kind === "re-export") return void 0;
          const wrapped = declaration.kind === "variable" && declaration.init !== null ? declaration.init : declaration.node;
          return this.unwrapComponentFunction(module2, wrapped, depth + 1);
        }
      }
    }
    return void 0;
  }
  compileComponent(module2, functionNode, name, storeSeat = false) {
    const cacheKey = `${module2.file}#${name}`;
    const cached = this.componentCache.get(cacheKey);
    if (cached !== void 0) return cached;
    const compId = `comp${++this.compCounter}`;
    this.componentCache.set(cacheKey, compId);
    const seat = storeSeat;
    const location = module2.source.location(functionNode.span.start);
    this.componentNames.set(compId, { name, file: location.file, line: location.line });
    const env = {
      module: module2,
      name,
      compId,
      propsParam: null,
      propsNames: /* @__PURE__ */ new Map(),
      states: /* @__PURE__ */ new Map(),
      setters: /* @__PURE__ */ new Map(),
      refs: /* @__PURE__ */ new Map(),
      memos: /* @__PURE__ */ new Map(),
      contexts: /* @__PURE__ */ new Map(),
      locals: /* @__PURE__ */ new Map(),
      hooks: [],
      slotCount: 0,
      itemNames: null,
      eventParam: null,
      eventValueExpr: "ev",
      inHandler: false,
      jsLocals: /* @__PURE__ */ new Set(),
      codeLocals: /* @__PURE__ */ new Map(),
      jsxLocals: /* @__PURE__ */ new Map(),
      paramBindings: /* @__PURE__ */ new Map(),
      alias: /* @__PURE__ */ new Map(),
      propsAliases: /* @__PURE__ */ new Set(),
      ownerActions: /* @__PURE__ */ new Map(),
      ...seat ? { storeSeat: true } : {}
    };
    const params = functionParams(functionNode);
    const first = params[0];
    if (first !== void 0) this.bindPropsParameter(env, first);
    const body = functionNode.body;
    if (!isNode(body) || body.type !== "BlockStatement") {
      const rootId2 = this.compileReturnValue(env, body);
      this.finishComponent(env, rootId2);
      this.componentCache.set(cacheKey, compId);
      return compId;
    }
    const statements = body.stmts ?? [];
    const rootId = this.compileComponentBody(env, statements);
    this.finishComponent(env, rootId);
    this.componentCache.set(cacheKey, compId);
    return compId;
  }
  bindPropsParameter(env, param) {
    const value = unwrapTs(param);
    if (isIdentifier(value)) {
      env.propsParam = value.value;
      return;
    }
    if (value.type === "ObjectPattern") {
      const excluded = /* @__PURE__ */ new Set(["__hooks"]);
      let restName;
      for (const property of value.properties ?? []) {
        if (property.type === "RestElement") {
          const argument = unwrapTs(property.argument);
          if (!isIdentifier(argument)) throw env.module.source.error("the rest props binding must be an identifier", property.span?.start ?? 0);
          restName = argument.value;
          continue;
        }
        if (property.type === "AssignmentPatternProperty") {
          const key2 = property.key;
          if (!isNode(key2) || typeof key2.value !== "string") {
            throw env.module.source.error("destructured props support only static names", property.span?.start ?? 0);
          }
          excluded.add(String(key2.value));
          const fallback = property.value;
          if (!isNode(fallback)) {
            env.propsNames.set(key2.value, key2.value);
          } else {
            env.codeLocals.set(key2.value, `(ctx.props.${key2.value} !== undefined ? ctx.props.${key2.value} : ${this.lowerExpr(env, unwrapTs(fallback))})`);
          }
          continue;
        }
        if (property.type !== "KeyValuePatternProperty") {
          throw env.module.source.error(`destructured props support only {name} / {name: local} forms (${property.type})`, property.span?.start ?? 0);
        }
        const key = property.key;
        const propName = isNode(key) && typeof key.value === "string" ? key.value : void 0;
        const localRaw = unwrapTs(property.value);
        const local = localRaw.type === "AssignmentPattern" && isNode(localRaw.left) ? unwrapTs(localRaw.left) : localRaw;
        if (propName !== void 0 && (local.type === "ObjectPattern" || local.type === "ArrayPattern")) {
          this.bindPatternCodeLocals(env, local, `ctx.props[${JSON.stringify(propName)}]`);
          excluded.add(propName);
          continue;
        }
        if (propName === void 0 || !isIdentifier(local)) {
          throw env.module.source.error(`destructured props support only {name} / {name: local} forms (${local.type})`, property.span?.start ?? 0);
        }
        excluded.add(propName);
        env.propsNames.set(local.value, propName);
      }
      if (restName !== void 0) {
        const skip = [...excluded].map((name) => `k === ${JSON.stringify(name)}`).join(" || ");
        env.codeLocals.set(restName, `(function (o) { var r = {}; for (var k in o) { if (${skip}) continue; r[k] = o[k]; } return r; })(ctx.props)`);
      }
      return;
    }
    throw env.module.source.error(`unsupported props parameter '${value.type}' (use props or a destructured object)`, value.span.start);
  }
  finishComponent(env, rootId) {
    this.components.set(env.compId, { render: rootId, hooks: env.hooks });
  }
  compileComponentBody(env, statements) {
    let root2 = null;
    const earlyReturns = [];
    const sideEffects = env.renderEffects ??= [];
    let pendingLet = null;
    for (const statement of statements) {
      if (statement.type !== "FunctionDeclaration") continue;
      const nameNode = statement.identifier;
      if (isNode(nameNode) && typeof nameNode.value === "string") {
        env.locals.set(this.keyOf(env, nameNode.value), { init: statement, at: statement.span.start });
      }
    }
    for (const statement of statements) {
      if (statement.type === "FunctionDeclaration") continue;
      if (statement.type === "EmptyStatement" || statement.type === "TsTypeAliasDeclaration" || statement.type === "TsInterfaceDeclaration" || statement.type === "TsEnumDeclaration") continue;
      if (statement.type === "VariableDeclaration") {
        const declarations = statement.declarations ?? [];
        const uninitialized = declarations.filter((item) => !isNode(item.init));
        if (uninitialized.length > 0 && declarations.length === 1) {
          const id = unwrapTs(uninitialized[0].id);
          if (!isIdentifier(id)) {
            throw env.module.source.error(`'${this.patternText(env.module, id)}' has no initializer; locals must be initialised`, id.span.start);
          }
          pendingLet = { name: id.value, at: id.span.start };
          continue;
        }
        const declarationKind = String(statement.kind ?? "var");
        if ((declarationKind === "let" || declarationKind === "var") && declarations.every((item) => isIdentifier(unwrapTs(item.id)) && isNode(item.init))) {
          for (const item of declarations) {
            const id = unwrapTs(item.id);
            if (!isIdentifier(id)) continue;
            const allocated = this.allocateLetSlot(env, item.init);
            env.letSlots ??= /* @__PURE__ */ new Map();
            env.letSlots.set(this.keyOf(env, id.value), { slot: allocated.slot });
            env.codeLocals.set(this.keyOf(env, id.value), `ctx.local(${allocated.slot})`);
            if (allocated.initCode !== void 0) sideEffects.push(`ctx.setLocal(${allocated.slot}, ${allocated.initCode})`);
          }
          continue;
        }
        this.bindHookOrLocal(env, statement);
        continue;
      }
      if (statement.type === "ExpressionStatement") {
        const expression = unwrapTs(statement.expression);
        const callee = expression.type === "CallExpression" ? unwrapTs(expression.callee) : void 0;
        const calleeName = callee !== void 0 && isIdentifier(callee) ? callee.value : void 0;
        const reactHook = calleeName === void 0 ? void 0 : this.reactHookName(env.module, calleeName);
        const importedFromReact = calleeName !== void 0 && this.importBinding(env.module, calleeName)?.record.specifier === "react" && /^use[A-Z]/.test(calleeName);
        if (expression.type === "CallExpression" && (reactHook !== void 0 || importedFromReact)) {
          if (reactHook === void 0) {
            this.unsupportedHooks.add(calleeName);
            throw env.module.source.error(
              `React hook '${calleeName}' is not supported by the transpiler (no IR v0 lowering)`,
              statement.span.start
            );
          }
          this.lowerHook(env, reactHook, statement, expression);
          continue;
        }
        if (expression.type === "CallExpression" && calleeName !== void 0 && calleeName.startsWith("use")) {
          const custom = this.resolveLocalFunction(env.module, calleeName);
          if (custom !== void 0) {
            this.inlineCustomHook(env, custom, expression, { type: "Identifier", span: statement.span, value: "__discard" }, statement.span.start);
            continue;
          }
        }
        if (expression.type === "AssignmentExpression") {
          const left = unwrapTs(expression.left);
          if (isIdentifier(left) && env.letSlots?.has(this.keyOf(env, left.value))) {
            sideEffects.push(this.lowerExpr(env, expression));
            continue;
          }
          if (left.type === "MemberExpression") {
            sideEffects.push(this.lowerExpr(env, expression));
            continue;
          }
        }
        throw env.module.source.error(
          "side-effect statements are not supported in a component body (only hooks, const bindings, if-guards and return)",
          statement.span.start
        );
      }
      if (statement.type === "IfStatement") {
        if (pendingLet !== null) {
          const chainId = this.compileLetAssignmentChain(env, statement, pendingLet.name);
          if (chainId !== void 0) {
            env.jsxLocals.set(this.keyOf(env, pendingLet.name), chainId);
            pendingLet = null;
            continue;
          }
        }
        const consequent = this.singleReturn(statement.consequent);
        if (consequent === void 0) {
          const blockReturn = this.blockReturn(env, statement.consequent);
          if (blockReturn !== void 0) {
            earlyReturns.push({ condition: this.lowerExpr(env, statement.test), value: blockReturn });
            continue;
          }
          const effect = this.singleExpressionStatement(statement.consequent);
          if (effect !== void 0 && (statement.alternate === void 0 || statement.alternate === null)) {
            const test = this.lowerExpr(env, statement.test);
            const code = this.lowerExpr({ ...env, inHandler: true }, effect);
            sideEffects.push(`(${test} ? ${code} : true)`);
            continue;
          }
          if (!this.containsReturn(statement.consequent) && !this.containsReturn(statement.alternate)) {
            const test = this.lowerExpr(env, statement.test);
            const thenCode = this.lowerComponentEffect(env, statement.consequent);
            const elseCode = statement.alternate === void 0 || statement.alternate === null ? "" : this.lowerComponentEffect(env, statement.alternate);
            sideEffects.push(
              `(${test} ? (function () { ${thenCode} return true; })() : ${elseCode === "" ? "true" : `(function () { ${elseCode} return true; })()`})`
            );
            continue;
          }
          throw env.module.source.error("only `if (cond) return <jsx|null>` guards are lowered in a component body", statement.span.start);
        }
        const condition = this.lowerExpr(env, statement.test);
        const isNothing = consequent === null || consequent.type === "Identifier" && consequent.value === "undefined" || consequent.type === "BooleanLiteral" && consequent.value === false;
        if (isNothing) {
          earlyReturns.push({ condition: `!(${condition})`, value: null });
        } else {
          earlyReturns.push({ condition, value: this.compileReturnValue(env, consequent) });
        }
        continue;
      }
      if (statement.type === "FunctionDeclaration") {
        const nameNode = statement.identifier;
        const name = isNode(nameNode) && typeof nameNode.value === "string" ? nameNode.value : void 0;
        if (name === void 0) throw env.module.source.error("a component-body function needs a name", statement.span.start);
        env.locals.set(this.keyOf(env, name), { init: statement, at: statement.span.start });
        continue;
      }
      if (statement.type === "SwitchStatement") {
        root2 = this.compileSwitchReturn(env, statement);
        continue;
      }
      if (statement.type === "ReturnStatement") {
        const argument = statement.argument;
        root2 = this.compileReturnValue(env, isNode(argument) ? argument : null);
        continue;
      }
      throw env.module.source.error(
        `statement '${statement.type}' is not supported in a component body (only hooks, const bindings, if-guards and return)`,
        statement.span.start
      );
    }
    if (root2 === null) {
      throw env.module.source.error(`component '${env.name}' has no return statement`, env.module.program.span.start);
    }
    for (let index = earlyReturns.length - 1; index >= 0; index -= 1) {
      const guard = earlyReturns[index];
      if (guard.value === null) {
        const negated = this.addExpr(`!(${guard.condition})`);
        root2 = this.addNode({ kind: "conditional", expr: negated, children: [root2] });
        continue;
      }
      root2 = this.addNode({ kind: "conditional", expr: this.addExpr(guard.condition), children: [guard.value, root2] });
    }
    for (let index = sideEffects.length - 1; index >= 0; index -= 1) {
      root2 = this.addNode({ kind: "conditional", expr: this.addExpr(`(${sideEffects[index]}, true)`), children: [root2] });
    }
    if (pendingLet !== null) {
      throw env.module.source.error(`'${pendingLet.name}' has no initializer; locals must be initialised`, pendingLet.at);
    }
    return root2;
  }
  singleReturn(node) {
    if (!isNode(node)) return void 0;
    const value = unwrapTs(node);
    if (value.type === "ReturnStatement") {
      const argument = value.argument;
      return isNode(argument) ? unwrapTs(argument) : null;
    }
    if (value.type === "BlockStatement") {
      const statements = value.stmts ?? [];
      if (statements.length !== 1) return void 0;
      return this.singleReturn(statements[0]);
    }
    return void 0;
  }
  /** The expression of a one-statement block (`if (c) setX()`), or undefined. */
  singleExpressionStatement(node) {
    if (!isNode(node)) return void 0;
    const value = unwrapTs(node);
    if (value.type === "ExpressionStatement") {
      const expression = value.expression;
      return isNode(expression) ? unwrapTs(expression) : void 0;
    }
    if (value.type === "BlockStatement") {
      const statements = value.stmts ?? [];
      if (statements.length !== 1) return void 0;
      return this.singleExpressionStatement(statements[0]);
    }
    return void 0;
  }
  /** `switch (x) { case A: return <Y/>; default: return null }` as nested conditionals (first match wins). */
  compileSwitchReturn(env, statement) {
    const discriminant = this.lowerExpr(env, statement.discriminant);
    const cases = statement.cases ?? [];
    const branches = [];
    let pending = [];
    let root2 = null;
    for (const branch of cases) {
      const test = branch.test;
      const consequent = branch.consequent ?? [];
      if (!isNode(test)) {
        const returned2 = this.returnFromCase(env, consequent, "switch default");
        root2 = returned2 === null ? this.addText("") : this.compileReturnValue(env, returned2);
        continue;
      }
      pending.push(`(${discriminant} === ${this.lowerExpr(env, unwrapTs(test))})`);
      if (consequent.length === 0) continue;
      const returned = this.returnFromCase(env, consequent, "switch case");
      branches.push({ conditions: pending, value: this.compileReturnValue(env, returned) });
      pending = [];
    }
    if (root2 === null) {
      throw env.module.source.error("switch in a component body needs a default branch that returns", statement.span.start);
    }
    for (let index = branches.length - 1; index >= 0; index -= 1) {
      const entry = branches[index];
      root2 = this.addNode({ kind: "conditional", expr: this.addExpr(entry.conditions.join(" || ")), children: [entry.value, root2] });
    }
    return root2;
  }
  returnFromCase(env, consequent, label) {
    if (consequent.length !== 1) {
      throw env.module.source.error(`${label} must contain a single return statement`, consequent[0]?.span.start ?? 1);
    }
    const statement = unwrapTs(consequent[0]);
    if (statement.type !== "ReturnStatement") {
      throw env.module.source.error(`${label} must contain a single return statement`, statement.span.start);
    }
    const argument = statement.argument;
    return isNode(argument) ? unwrapTs(argument) : null;
  }
  /** `return <jsx>` / `return cond ? <A/> : null` / `return t('x')` / `return null`. */
  compileReturnValue(env, node) {
    if (node === null) return this.addText("");
    return this.compileRenderValue(env, unwrapTs(node));
  }
  /**
   * One IR node for a value that occupies a render position (component return
   * value or JSX child expression). JSX, `cond ? <A/> : <B/>`, `cond && <A/>`
   * and calls to local render helpers become nodes; anything else becomes a
   * dynamic text node (the runtime coerces the value).
   */
  /** One `children` node per component, recorded once in `deferred.slotSeats`. */
  childrenNodeComponents = /* @__PURE__ */ new Set();
  /**
   * Whether a render expression is the framework-injected `children` prop:
   * `{children}` after `function Layer({ hero, children })`, or
   * `{props.children}` (`HocShare.children`, official
   * `ui-slots/src/index.ts:377-378`). A local variable of the same name wins,
   * as in React.
   */
  isInjectedChildrenRef(env, value) {
    if (value.type === "Identifier") {
      if (value.value !== "children") return false;
      const name = value.value;
      if (env.jsLocals.has(name) || env.codeLocals.has(name) || env.locals.has(name) || env.paramBindings.has(name)) return false;
      return env.propsNames.get(name) === "children";
    }
    if (value.type === "MemberExpression") {
      if (propertyName(value) !== "children") return false;
      const object = unwrapTs(value.object);
      if (!isIdentifier(object)) return false;
      return object.value === env.propsParam || env.propsNames.get(object.value) === "props";
    }
    return false;
  }
  addChildrenNode(env, at) {
    if (!this.childrenNodeComponents.has(env.compId)) {
      this.childrenNodeComponents.add(env.compId);
      this.deferredSlotSeats.push({
        feature: "children-node",
        slot: "",
        component: env.compId,
        file: this.rel(env.module.file),
        line: this.lineOf(env.module, at)
      });
    }
    return this.addNode({ kind: "children" });
  }
  compileRenderValue(env, value) {
    if (value.type === "Identifier") {
      const node = env.jsxLocals.get(this.keyOf(env, value.value));
      if (node !== void 0) return node;
    }
    if (this.isInjectedChildrenRef(env, value)) return this.addChildrenNode(env, value.span.start);
    if (value.type === "JSXElement" || value.type === "JSXFragment") return this.compileJsx(env, value);
    if (value.type === "NullLiteral" || value.type === "Identifier" && value.value === "undefined" || value.type === "BooleanLiteral" && value.value === false) {
      return this.addText("");
    }
    if (value.type === "StringLiteral") return this.addText(String(value.value ?? ""));
    if (value.type === "ConditionalExpression") {
      const consequent = unwrapTs(value.consequent);
      const alternate = unwrapTs(value.alternate);
      const thenId = this.renderBranch(env, consequent, value.span.start);
      const elseId = this.renderBranch(env, alternate, value.span.start);
      if (thenId === null) {
        const test = this.addExpr(`!(${this.lowerExpr(env, value.test)})`);
        return this.addNode({ kind: "conditional", expr: test, children: [elseId] });
      }
      if (elseId === null) {
        return this.addNode({ kind: "conditional", expr: this.addExpr(this.lowerExpr(env, value.test)), children: [thenId] });
      }
      return this.addNode({ kind: "conditional", expr: this.addExpr(this.lowerExpr(env, value.test)), children: [thenId, elseId] });
    }
    const logical = value.type === "LogicalExpression" || value.type === "BinaryExpression" ? String(value.operator) : "";
    if (logical === "&&") {
      const right = unwrapTs(value.right);
      const rightId = this.renderBranch(env, right, value.span.start);
      if (rightId !== null) {
        return this.addNode({ kind: "conditional", expr: this.addExpr(this.lowerExpr(env, value.left)), children: [rightId] });
      }
    }
    if (logical === "||") {
      const right = unwrapTs(value.right);
      const left = unwrapTs(value.left);
      const rightId = this.renderBranch(env, right, value.span.start);
      const leftId = this.renderBranch(env, left, value.span.start);
      if (rightId !== null && leftId !== null) {
        return this.addNode({ kind: "conditional", expr: this.addExpr(this.lowerExpr(env, left)), children: [leftId, rightId] });
      }
    }
    if (value.type === "CallExpression") {
      const slot = this.renderSlotCallOf(env, value);
      if (slot !== void 0) return this.compileSlotValue(env, value, slot);
      const callee = unwrapTs(value.callee);
      const calleeName = isIdentifier(callee) ? callee.value : callee.type === "MemberExpression" ? propertyName(callee) : void 0;
      if (calleeName === "createElement" || isIdentifier(callee) && this.importBinding(env.module, callee.value)?.imported === "createElement") {
        return this.compileCreateElement(env, value);
      }
      const calleeImport = isIdentifier(callee) ? this.importBinding(env.module, callee.value) : void 0;
      if (calleeName === "createPortal" || calleeImport?.imported === "createPortal") {
        const portalArgs = callArguments(value);
        const target = portalArgs[1] === void 0 ? void 0 : unwrapTs(portalArgs[1]);
        if (portalArgs.length < 2 || target?.type !== "MemberExpression" || propertyName(target) !== "body" || !isIdentifier(unwrapTs(target.object)) || unwrapTs(target.object).value !== "document") {
          throw env.module.source.error("createPortal supports only document.body as the native overlay target", value.span.start);
        }
        return this.addNode({ kind: "portal", target: "body", children: [this.compileRenderValue(env, unwrapTs(portalArgs[0]))] });
      }
      const helper = isIdentifier(callee) ? this.resolveRenderFunction(env, callee.value) : void 0;
      if (helper !== void 0) {
        const codes = callArguments(value).map((argument) => this.lowerExpr(env, argument));
        return this.compileFunctionRender(env, helper, this.parameterBindings(env, helper.node, codes, value.span.start), value.span.start);
      }
    }
    return this.addNode({ kind: "text", expr: this.addExpr(this.lowerExpr(env, value)) });
  }
  /** One branch of a render ternary: a node id, or null when the branch renders nothing. */
  renderBranch(env, value, at) {
    if (value.type === "NullLiteral" || value.type === "BooleanLiteral" && value.value === false || value.type === "Identifier" && value.value === "undefined") {
      return null;
    }
    if (value.type === "JSXElement" || value.type === "JSXFragment") return this.compileJsx(env, value);
    if (value.type === "ConditionalExpression" || value.type === "LogicalExpression" && ["&&", "||"].includes(String(value.operator))) {
      return this.compileRenderValue(env, value);
    }
    void at;
    return this.compileRenderValue(env, value);
  }
  /** `props.renderSlot(name, props)` / destructured `renderFactorySlot(name, props)`. */
  /** `renderSlot` / `renderFactorySlot` / `renderSlotChain` on the owner props. */
  renderSlotCallOf(env, call) {
    const callee = unwrapTs(call.callee);
    const methods = ["renderSlot", "renderFactorySlot", "renderSlotChain"];
    const isMethod = (text) => methods.includes(text ?? "");
    let method;
    if (isIdentifier(callee)) {
      if (isMethod(callee.value) && env.propsNames.has(callee.value)) method = callee.value;
    } else if (callee.type === "MemberExpression") {
      const name = propertyName(callee);
      if (isMethod(name)) {
        const object = unwrapTs(callee.object);
        const objectIsProps = isIdentifier(object) && (object.value === env.propsParam || env.propsNames.get(object.value) === "props");
        if (objectIsProps) method = name;
      }
    }
    if (method === void 0) return void 0;
    const args = callArguments(call);
    return {
      name: method,
      props: args.length > 1 ? unwrapTs(args[1]) : null,
      options: args.length > 2 ? unwrapTs(args[2]) : null
    };
  }
  /**
   * A render-position slot call becomes one `slot` node:
   *
   * - `renderSlot(name, owner, {children, entryKey})` — the plain/hoc seat; the
   *   owner bag rides `spreads` so function values survive, hoc `children` are
   *   the wrapped content, `entryKey` is the dispatch key.
   * - `renderSlotChain(name, owner, {fallback})` — chain seat: the node's
   *   `children` are the all-decline fallback body (slot dispatch elects an
   *   entry with `__np.sN(owner)` and renders this when every selector declines).
   * - `renderFactorySlot(name, input, {slots, fallback})` — a Component Factory
   *   occurrence: `props.factory` names the factory, `props.slots` carries the
   *   caller-selected local components, `children` the missing-definition fallback.
   */
  compileSlotValue(env, call, slot) {
    const args = callArguments(call);
    const nameNode = args[0] === void 0 ? void 0 : unwrapTs(args[0]);
    if (nameNode === void 0 || nameNode.type !== "StringLiteral" || typeof nameNode.value !== "string") {
      throw env.module.source.error(
        `${slot.name} needs a static string slot name so the runtime can look up the content`,
        (nameNode ?? call).span.start
      );
    }
    const slotName = String(nameNode.value);
    const node = { kind: "slot", name: slotName };
    if (slot.props !== null && slot.props.type !== "NullLiteral" && !(isIdentifier(slot.props) && slot.props.value === "undefined")) {
      node.spreads = [this.addExpr(this.lowerExpr(env, slot.props))];
    }
    const optionNames = slot.name === "renderFactorySlot" ? ["slots", "fallback"] : slot.name === "renderSlotChain" ? ["fallback", "fallbackOnly", "overlay"] : renderSlotOptionNames(slotDeclaration(slotName));
    if (slot.name === "renderFactorySlot") {
      node.props = { factory: slotName };
    }
    if (slot.options !== null && !(isIdentifier(slot.options) && slot.options.value === "undefined") && slot.options.type !== "NullLiteral") {
      const optionsNode = unwrapTs(slot.options);
      if (optionsNode.type !== "ObjectExpression") {
        throw env.module.source.error(
          `${slot.name}('${slotName}') options must be an object literal so ${optionNames.join("/")} can be lowered (official HocRenderOpts/ChainRenderOpts/FactoryRenderOpts, ui-slots/src/index.ts:280-316,733-760)`,
          optionsNode.span.start
        );
      }
      const entries = this.objectOptionEntries(optionsNode);
      if (entries === void 0) {
        throw env.module.source.error(`${slot.name}('${slotName}') options need static keys`, optionsNode.span.start);
      }
      for (const entry of entries) {
        const optionName = entry.name;
        if (!optionNames.includes(optionName)) {
          throw env.module.source.error(
            `${slot.name}('${slotName}') option '${optionName}' is not an official render option for this slot (allowed: ${optionNames.join(", ")}; official HocRenderOpts/ChainRenderOpts/FactoryRenderOpts, ui-slots/src/index.ts:280-316,733-760)`,
            entry.value.span.start
          );
        }
        const value = entry.value;
        if (optionName === "children") {
          const contentId = this.compileRenderValue(env, value);
          node.children = [contentId];
          continue;
        }
        if (optionName === "entryKey") {
          const key = this.staticStringValue(env.module, value);
          if (key === void 0) {
            throw env.module.source.error(
              `${slot.name}('${slotName}') entryKey must be a static string: a dynamic dispatch key cannot be resolved by the native slot seat (official HocRenderOpts.entryKey, ui-slots/src/index.ts:304-309)`,
              value.span.start
            );
          }
          node.entryKey = key;
          continue;
        }
        if (optionName === "fallback") {
          if (value.type === "NullLiteral" || isIdentifier(value) && value.value === "undefined") continue;
          node.children = [this.compileRenderValue(env, value)];
          continue;
        }
        if (optionName === "slots") {
          const slotsNode = value;
          if (slotsNode.type !== "ObjectExpression") {
            throw env.module.source.error(
              `${slot.name}('${slotName}') 'slots' must be an object literal { localName: Component } (official FactoryRenderOpts.slots, ui-slots/src/index.ts:733-760)`,
              slotsNode.span.start
            );
          }
          const locals = {};
          for (const local of this.objectOptionEntries(slotsNode) ?? []) {
            locals[local.name] = this.referencedComponentId(env.module, local.value, local.value.span.start);
          }
          node.props = { ...node.props ?? {}, slots: locals };
          continue;
        }
        if (optionName === "fallbackOnly" || optionName === "overlay") {
          const literal = unwrapTs(value);
          if (literal.type !== "BooleanLiteral") {
            throw env.module.source.error(`${slot.name}('${slotName}') ${optionName} must be a boolean literal`, literal.span.start);
          }
          if (literal.value === true) {
            const location2 = env.module.source.location(call.span.start);
            this.deferredSlotSeats.push({
              feature: `chain-render-option:${optionName}`,
              slot: slotName,
              component: env.compId,
              file: this.rel(env.module.file),
              line: location2.line
            });
            this.notes.push(
              `${this.rel(env.module.file)}:${location2.line}: renderSlotChain('${slotName}') ${optionName}: true is recorded but the native chain dispatch does not implement it yet (official ChainRenderOpts, ui-slots/src/index.ts:280-287)`
            );
          }
          continue;
        }
        throw env.module.source.error(
          `${slot.name}('${slotName}') option '${optionName}' has no lowering yet`,
          value.span.start
        );
      }
    }
    const location = env.module.source.location(call.span.start);
    this.deferredReactNodes.push({ kind: "slot", name: slotName, component: env.compId, file: this.rel(env.module.file), line: location.line });
    this.notes.push(
      `${this.rel(env.module.file)}:${location.line}: ${slot.name}('${slotName}') lowered to a slot node (runtime looks up the owner content)`
    );
    return this.addNode(node);
  }
  /**
   * The component id of one JSX/component value in a prop position: icons, native
   * primitives and package components all become compiled components. Used by
   * `renderFactorySlot(..., {slots: {local: Component}})`.
   */
  referencedComponentId(module2, node, at) {
    const value = unwrapTs(node);
    const location = { file: this.rel(module2.file), line: this.lineOf(module2, at) };
    if (isIdentifier(value)) {
      const iconName = this.iconPrimitiveName(module2, value.value);
      if (iconName !== void 0) return this.syntheticComponent(module2, value.value, location, { kind: "svgUse", icon: iconName });
      const binding = this.importBinding(module2, value.value);
      if (binding !== void 0 && binding.record.specifier === "@deepseek-ai/dsh-client-ui-primitives") {
        return this.syntheticComponent(module2, value.value, location, { kind: "component", ref: this.primitiveRef(binding.imported) });
      }
      return this.componentFor(module2, value.value, at, true);
    }
    if (isFunctionNode(value)) return this.compileComponent(module2, value, `Slot${this.compCounter + 1}`);
    throw module2.source.error(
      "a factory local must name a component imported or declared in the package (`slots: { accessory: Component }`)",
      at
    );
  }
  /** `createElement(Component, props, ...children)` -> a component node. */
  compileCreateElement(env, call) {
    const args = callArguments(call);
    const target = args[0] === void 0 ? void 0 : unwrapTs(args[0]);
    if (target === void 0 || !isIdentifier(target)) {
      throw env.module.source.error("createElement needs a statically named component as its first argument", call.span.start);
    }
    const ref = this.componentFor(env.module, target.value, target.span.start, false);
    const propsNode = args[1] === void 0 ? void 0 : unwrapTs(args[1]);
    const props = {};
    if (propsNode !== void 0 && propsNode.type !== "NullLiteral" && !(isIdentifier(propsNode) && propsNode.value === "undefined")) {
      if (propsNode.type !== "ObjectExpression") {
        throw env.module.source.error("createElement props must be an object literal (or null)", propsNode.span.start);
      }
      for (const property of propsNode.properties ?? []) {
        if (property.type !== "KeyValueProperty") {
          throw env.module.source.error("createElement props support only static keys", property.span?.start ?? 0);
        }
        const key = property.key;
        const keyName = isNode(key) && typeof key.value === "string" ? key.value : void 0;
        if (keyName === void 0) throw env.module.source.error("createElement props support only static keys", property.span?.start ?? 0);
        props[keyName] = this.lowerExpr(env, property.value);
      }
    }
    const children = [];
    for (const child of args.slice(2)) {
      if (child.type === "NullLiteral") continue;
      children.push(this.compileRenderValue(env, unwrapTs(child)));
    }
    const node = {
      kind: "component",
      ref,
      ...Object.keys(props).length === 0 ? {} : { props: Object.fromEntries(Object.entries(props).map(([name, code]) => [name, { expr: this.addExpr(code) }])) },
      ...children.length === 0 ? {} : { children }
    };
    return this.addNode(node);
  }
  /** `if (c) { const x = …; return <jsx> }`: a branch-local bind + return. */
  blockReturn(env, node) {
    if (!isNode(node)) return void 0;
    const value = unwrapTs(node);
    if (value.type !== "BlockStatement") return void 0;
    const statements = value.stmts ?? [];
    if (statements.length === 0) return void 0;
    const last = statements[statements.length - 1];
    if (last.type !== "ReturnStatement") return void 0;
    const scoped = {
      ...env,
      jsLocals: new Set(env.jsLocals),
      codeLocals: new Map(env.codeLocals),
      locals: new Map(env.locals),
      jsxLocals: new Map(env.jsxLocals),
      alias: new Map(env.alias)
    };
    for (const statement of statements.slice(0, -1)) {
      if (statement.type === "VariableDeclaration") {
        this.bindHookOrLocal(scoped, statement);
        continue;
      }
      if (statement.type === "EmptyStatement") continue;
      return void 0;
    }
    const argument = last.argument;
    env.slotCount = scoped.slotCount;
    return this.compileReturnValue(scoped, isNode(argument) ? argument : null);
  }
  /** Bind a nested destructuring pattern to a code expression (component/props locals). */
  bindPatternCodeLocals(env, pattern, code) {
    const value = unwrapTs(pattern);
    if (isIdentifier(value)) {
      env.codeLocals.set(this.keyOf(env, value.value), code);
      return;
    }
    if (value.type === "AssignmentPattern" && isNode(value.left)) {
      this.bindPatternCodeLocals(env, value.left, code);
      return;
    }
    if (value.type === "ObjectPattern") {
      for (const property of value.properties ?? []) {
        if (property.type === "RestElement") {
          const argument = unwrapTs(property.argument);
          if (isIdentifier(argument)) env.codeLocals.set(this.keyOf(env, argument.value), code);
          continue;
        }
        const key = property.key;
        const field = isNode(key) && typeof key.value === "string" ? key.value : void 0;
        if (field === void 0) throw new CompileError("nested props destructuring needs static keys");
        const child = property.value;
        if (isNode(child)) this.bindPatternCodeLocals(env, child, `(${code})[${JSON.stringify(field)}]`);
      }
      return;
    }
    if (value.type === "ArrayPattern") {
      for (const [index, element] of (value.elements ?? []).entries()) {
        if (!isNode(element)) continue;
        const local = unwrapTs(element);
        if (local.type === "RestElement") {
          const argument = unwrapTs(local.argument);
          if (isIdentifier(argument)) env.codeLocals.set(this.keyOf(env, argument.value), `(${code}).slice(${index})`);
          continue;
        }
        this.bindPatternCodeLocals(env, local, `(${code})[${index}]`);
      }
      return;
    }
    throw new CompileError("nested props destructuring supports identifiers, objects and arrays");
  }
  /** True when a statement subtree returns (nested functions excluded). */
  containsReturn(node) {
    if (!isNode(node)) return false;
    if (isFunctionNode(node)) return false;
    if (node.type === "ReturnStatement") return true;
    for (const [key, value] of Object.entries(node)) {
      if (key === "span") continue;
      const items = Array.isArray(value) ? value : [value];
      for (const item of items) {
        if (isNode(item) && this.containsReturn(item)) return true;
      }
    }
    return false;
  }
  /** Lower a render-time state-sync block (`if (c) { setX(); setY() }`). */
  lowerComponentEffect(env, node) {
    const value = unwrapTs(node);
    const statements = value.type === "BlockStatement" ? value.stmts ?? [] : [value];
    return this.lowerStatements({ ...env, inHandler: true, jsLocals: new Set(env.jsLocals) }, statements, "render effect");
  }
  /** `let body; if (c) body = <A>; else body = <B>` -> nested conditional nodes. */
  compileLetAssignmentChain(env, node, name) {
    const value = unwrapTs(node);
    if (value.type === "BlockStatement") {
      const statements = value.stmts ?? [];
      if (statements.length !== 1) return void 0;
      return this.compileLetAssignmentChain(env, statements[0], name);
    }
    if (value.type === "ExpressionStatement") {
      const expression = unwrapTs(value.expression);
      if (expression.type !== "AssignmentExpression" || String(expression.operator) !== "=") return void 0;
      const left = unwrapTs(expression.left);
      if (!isIdentifier(left, name)) return void 0;
      return this.compileRenderValue(env, unwrapTs(expression.right));
    }
    if (value.type === "IfStatement") {
      const thenId = this.compileLetAssignmentChain(env, value.consequent, name);
      if (thenId === void 0) return void 0;
      const condition = this.addExpr(this.lowerExpr(env, value.test));
      if (value.alternate === void 0 || value.alternate === null) {
        return this.addNode({ kind: "conditional", expr: condition, children: [thenId] });
      }
      const elseId = this.compileLetAssignmentChain(env, value.alternate, name);
      if (elseId === void 0) return void 0;
      return this.addNode({ kind: "conditional", expr: condition, children: [thenId, elseId] });
    }
    return void 0;
  }
  bindHookOrLocal(env, declaration) {
    const kind = String(declaration.kind ?? "const");
    for (const item of declaration.declarations ?? []) {
      const id = item.id;
      const init = item.init;
      if (!isNode(id)) continue;
      const target = unwrapTs(id);
      if (!isNode(init)) {
        throw env.module.source.error(`'${kind} ${this.patternText(env.module, target)}' has no initializer; locals must be initialised`, target.span.start);
      }
      const value = unwrapTs(init);
      if (value.type === "CallExpression") {
        const factoryLocal = this.factoryLocalCallOf(env, value);
        if (factoryLocal !== void 0) {
          if (!isIdentifier(target)) {
            throw env.module.source.error("useFactorySlot binds a component position and must be assigned to an identifier (`const Views = useFactorySlot('views')`)", target.span.start);
          }
          env.factoryLocals ??= /* @__PURE__ */ new Map();
          env.factoryLocals.set(this.keyOf(env, target.value), factoryLocal.local);
          if (factoryLocal.fallback !== null) {
            if (this.currentFactoryName === void 0) {
              throw env.module.source.error(
                "useFactorySlot's default component is only lowered inside a registerFactory definition body (official useFactorySlot(name, Fallback), ui-slots/src/index.ts:508-512)",
                factoryLocal.fallback.span.start
              );
            }
            const defaultId = this.referencedComponentId(env.module, factoryLocal.fallback, factoryLocal.fallback.span.start);
            let defaults = this.factoryDefaults.get(this.currentFactoryName);
            if (defaults === void 0) {
              defaults = /* @__PURE__ */ new Map();
              this.factoryDefaults.set(this.currentFactoryName, defaults);
            }
            defaults.set(factoryLocal.local, defaultId);
          }
          this.deferredSlotSeats.push({
            feature: "factory-local",
            slot: `factory:${factoryLocal.local}`,
            component: env.compId,
            file: this.rel(env.module.file),
            line: this.lineOf(env.module, value.span.start)
          });
          continue;
        }
        const injected = this.injectedHookOf(env, value);
        if (injected !== void 0) {
          this.lowerInjectedHook(env, injected.name, injected.selector, injected.at, target, injected.args);
          continue;
        }
        const callee = unwrapTs(value.callee);
        if (isIdentifier(callee)) {
          const hookName = this.reactHookName(env.module, callee.value);
          if (hookName !== void 0) {
            this.lowerHook(env, hookName, target, value);
            continue;
          }
          if (callee.value.startsWith("use") && callee.value !== "useStore") {
            const reactBinding = this.importBinding(env.module, callee.value);
            if (reactBinding !== void 0 && reactBinding.record.specifier === "react") {
              this.unsupportedHooks.add(callee.value);
              throw env.module.source.error(
                `React hook '${callee.value}' is not supported by the transpiler (no IR v0 lowering)`,
                callee.span.start
              );
            }
            const custom = this.resolveLocalFunction(env.module, callee.value);
            if (custom !== void 0) {
              try {
                this.inlineCustomHook(env, custom, value, target, callee.span.start);
              } catch (error) {
                this.unsupportedHooks.add(callee.value);
                this.notes.push(
                  `${this.rel(env.module.file)}:${env.module.source.location(callee.span.start).line}: custom hook '${callee.value}' could not be inlined; see coverage.unsupported.hooks`
                );
                throw error;
              }
              continue;
            }
            this.unsupportedHooks.add(callee.value);
            throw env.module.source.error(
              `custom hook '${callee.value}' is neither a React hook nor an inject-face hook nor declared in the package; its body cannot be inlined (no hook graph)`,
              callee.span.start
            );
          }
          if (callee.value === "useStore" && env.propsNames.get("useStore") === "useStore") {
          } else if (callee.value === "useStore") {
            throw env.module.source.error(
              "useStore is not bound from the component props; destructure it (`{ useStore }` or `props.useStore`) — it is the official store seat (PropsStore.useStore, packages/client/store/src/contract.ts:134-135)",
              callee.span.start
            );
          }
        }
        const calleeType = callee.type === "MemberExpression" ? propertyName(callee) : void 0;
        if (calleeType !== void 0 && /^use[A-Z]/.test(calleeType) && calleeType !== "useStore" && calleeType !== "useFactorySlot") {
          this.unsupportedHooks.add(`props.${calleeType}`);
          throw env.module.source.error(
            `'${calleeType}()' is called on an object that is not the props parameter; only props.useXxx (inject face) can be lowered`,
            callee.span.start
          );
        }
      }
      if (target.type === "ObjectPattern") {
        let base;
        let ownerBase;
        if (isIdentifier(value) && value.value === env.propsParam) {
          base = "props";
        } else if (isIdentifier(value) && env.propsNames.has(value.value)) {
          const propName = env.propsNames.get(value.value);
          base = `ctx.props.${propName}`;
          ownerBase = `props.${propName}`;
        } else {
          base = this.lowerExpr(env, value);
          ownerBase = this.ownerPathOf(env, value);
        }
        for (const property of target.properties ?? []) {
          if (property.type === "AssignmentPatternProperty") {
            const key = property.key;
            const name = isNode(key) && typeof key.value === "string" ? key.value : void 0;
            if (name === void 0) throw env.module.source.error("destructured keys must be static names", property.span?.start ?? 0);
            const propName = env.propsNames.get(name) ?? name;
            if (base === "props") {
              env.propsNames.set(name, propName);
            } else {
              env.codeLocals.set(this.keyOf(env, name), base + "[" + JSON.stringify(propName) + "]");
              if (ownerBase !== void 0) env.ownerActions.set(this.keyOf(env, name), `${ownerBase}.${propName}`);
            }
            continue;
          }
          if (property.type === "KeyValuePatternProperty") {
            const key = property.key;
            const name = isNode(key) && typeof key.value === "string" ? key.value : void 0;
            const local = unwrapTs(property.value);
            if (name !== void 0 && (local.type === "ObjectPattern" || local.type === "ArrayPattern")) {
              this.bindPatternCodeLocals(env, local, base === "props" ? `ctx.props[${JSON.stringify(name)}]` : `${base}[${JSON.stringify(name)}]`);
              continue;
            }
            if (name === void 0 || !isIdentifier(local)) throw env.module.source.error("destructuring supports {name} / {name: local} #1", property.span?.start ?? 0);
            if (base === "props") env.propsNames.set(local.value, env.propsNames.get(name) ?? name);
            else {
              env.codeLocals.set(this.keyOf(env, local.value), base + "[" + JSON.stringify(name) + "]");
              if (ownerBase !== void 0) env.ownerActions.set(this.keyOf(env, local.value), `${ownerBase}.${name}`);
            }
            continue;
          }
          if (property.type === "RestElement") {
            const argument = unwrapTs(property.argument);
            if (isIdentifier(argument)) {
              env.codeLocals.set(
                this.keyOf(env, argument.value),
                base === "props" ? "ctx.props" : `(function (o) { var r = {}; for (var k in o) { r[k] = o[k]; } return r; })(${base})`
              );
              this.noteApproximation("object-rest-shallow", `${this.rel(env.module.file)}: object rest keeps bound keys (shallow copy)`);
              continue;
            }
            throw env.module.source.error("object rest needs an identifier binding", property.span?.start ?? 0);
          }
          throw env.module.source.error("unsupported destructuring pattern", property.span?.start ?? 0);
        }
        continue;
      }
      if (target.type === "ArrayPattern") {
        const base = this.lowerExpr(env, value);
        const elements = target.elements ?? [];
        elements.forEach((element, index) => {
          if (!isNode(element)) return;
          const local = unwrapTs(element);
          if (local.type === "RestElement") {
            const argument = unwrapTs(local.argument);
            if (isIdentifier(argument)) {
              env.codeLocals.set(this.keyOf(env, argument.value), `(${base}).slice(${index})`);
              return;
            }
          }
          if (!isIdentifier(local)) throw env.module.source.error("array destructuring supports identifiers only", local.span.start);
          env.codeLocals.set(this.keyOf(env, local.value), `(${base})[${index}]`);
        });
        continue;
      }
      if (!isIdentifier(target)) {
        throw env.module.source.error("only a single identifier, object or array destructuring can bind a render value", target.span.start);
      }
      if (value.type === "JSXElement" || value.type === "JSXFragment") {
        env.jsxLocals.set(this.keyOf(env, target.value), this.compileJsx(env, value));
        continue;
      }
      if (value.type === "ConditionalExpression") {
        const left = unwrapTs(value.consequent);
        const right = unwrapTs(value.alternate);
        const leftSlot = left.type === "CallExpression" && this.renderSlotCallOf(env, left) !== void 0;
        const rightSlot = right.type === "CallExpression" && this.renderSlotCallOf(env, right) !== void 0;
        if (leftSlot && right.type === "NullLiteral" || rightSlot && left.type === "NullLiteral") {
          env.jsxLocals.set(this.keyOf(env, target.value), this.compileRenderValue(env, value));
          const condition = this.lowerExpr(env, value.test);
          env.codeLocals.set(this.keyOf(env, target.value), `(${condition} ? ${leftSlot ? "true" : "null"} : ${rightSlot ? "true" : "null"})`);
          continue;
        }
      }
      env.locals.set(this.keyOf(env, target.value), { init: value, at: value.span.start });
    }
  }
  reactHookName(module2, localName) {
    const binding = this.importBinding(module2, localName);
    if (binding !== void 0 && binding.record.specifier === "react" && HOOK_NAMES.has(binding.imported)) return binding.imported;
    if (binding === void 0 && HOOK_NAMES.has(localName)) {
      throw module2.source.error(`hook '${localName}' is used without importing it from 'react'`, 1);
    }
    return void 0;
  }
  patternText(module2, node) {
    return module2.source.slice(node.span.start, node.span.end);
  }
  /** True when an identifier names the props object or a helper parameter bound to it. */
  isPropsObject(env, node) {
    if (!isIdentifier(node)) return false;
    return node.value === env.propsParam || env.propsNames.has(node.value) || env.propsNames.get(node.value) === "props" || env.propsAliases.has(node.value);
  }
  /**
   * One Component Factory definition (`ctx.slots.registerFactory(options,
   * Component)`, official `SlotFactoryMap`/`SlotFactoryDef`,
   * `ui-slots/src/index.ts:149-157,752-774`). Factory definitions are not slot
   * seats, so they never enter `ir.slots`: the synthesized `__np.apply` replays the
   * call and the runtime's `factoryFromValue` records name, scope, locale and the
   * default local component table (slot_factory.go).
   *
   * Local Component positions (`SlotFactoryDef.slots`, `:156`) have two source
   * forms:
   *
   *  - the official spec object `{ scope }` (`RuntimeFactorySlots`, `:686-688`,
   *    erased form `StoredFactory.slots`, `:785`) — recorded in
   *    `ir.factories[].slots`, because the replay has no place for it;
   *  - a Component value, this compiler's default-local shorthand, the same table
   *    `useFactorySlot(name, Fallback)` fills — carried by the replay.
   */
  recordFactory(module2, call) {
    const args = callArguments(call);
    if (args.length < 2) {
      throw module2.source.error("slots.registerFactory needs (options, Component)", call.span.start);
    }
    const optionsNode = unwrapTs(args[0]);
    if (optionsNode.type !== "ObjectExpression") {
      throw module2.source.error("slots.registerFactory options must be an object literal with a static name", optionsNode.span.start);
    }
    const entries = this.objectOptionEntries(optionsNode);
    if (entries === void 0) {
      throw module2.source.error("slots.registerFactory options need static keys", optionsNode.span.start);
    }
    let name;
    let scope;
    let locale;
    const declaredLocals = {};
    const declaredSpecs = {};
    const droppedOptions = [];
    for (const entry of entries) {
      const value = entry.value;
      switch (entry.name) {
        case "name":
          name = this.staticStringValue(module2, value);
          if (name === void 0) {
            throw module2.source.error("slots.registerFactory needs a static `name` (official SlotFactoryMap key)", value.span.start);
          }
          break;
        case "scope":
          scope = this.staticStringValue(module2, value);
          if (scope === void 0 || !SLOT_SCOPES.includes(scope)) {
            throw module2.source.error(`slots.registerFactory scope must be one of ${SLOT_SCOPES.join("|")} (official SlotScope, ui-slots/src/index.ts:104)`, value.span.start);
          }
          break;
        case "locale":
          locale = this.staticStringValue(module2, value);
          if (locale === void 0) {
            throw module2.source.error("slots.registerFactory locale must be a static dictionary namespace (official SlotFactoryDef.locale)", value.span.start);
          }
          break;
        case "slots": {
          if (value.type !== "ObjectExpression") {
            throw module2.source.error(
              "slots.registerFactory slots must be an object literal { localName: { scope } } (official RuntimeFactorySlots, ui-slots/src/index.ts:686-688)",
              value.span.start
            );
          }
          const locals = this.objectOptionEntries(value);
          if (locals === void 0) {
            throw module2.source.error(
              "slots.registerFactory slots need static local position names (a computed key cannot name a SlotFactoryMap local position, official RuntimeFactorySlots, ui-slots/src/index.ts:686-688)",
              value.span.start
            );
          }
          for (const local of locals) {
            const localNode = unwrapTs(local.value);
            if (localNode.type === "ObjectExpression") {
              declaredSpecs[local.name] = this.factoryLocalSlotSpec(module2, name ?? "<factory>", local.name, localNode);
              continue;
            }
            if (isIdentifier(localNode) || isFunctionNode(localNode)) {
              declaredLocals[local.name] = this.referencedComponentId(module2, localNode, local.value.span.start);
              continue;
            }
            throw module2.source.error(
              `registerFactory('${name ?? "<factory>"}') local '${local.name}' must be a spec object { scope } or a Component (official RuntimeFactorySlots, ui-slots/src/index.ts:686-688; StoredFactory.slots, :785)`,
              local.value.span.start
            );
          }
          break;
        }
        case "children":
        case "store":
        case "inject":
        case "registrant":
          droppedOptions.push(entry.name);
          break;
        default:
          throw module2.source.error(
            `slots.registerFactory option '${entry.name}' is not an official factory option (official SlotFactoryDef, ui-slots/src/index.ts:149-157: name, scope, slots, children, store, inject, locale)`,
            value.span.start
          );
      }
    }
    if (name === void 0) {
      throw module2.source.error("slots.registerFactory needs a static `name` (official SlotFactoryMap key)", optionsNode.span.start);
    }
    if (scope === void 0) {
      throw module2.source.error(
        "slots.registerFactory needs a static 'scope' (official SlotFactoryDef.scope, ui-slots/src/index.ts:150; RuntimeFactorySlots locals inherit it)",
        optionsNode.span.start
      );
    }
    const componentNode = unwrapTs(args[1]);
    const previousFactory = this.currentFactoryName;
    this.currentFactoryName = name;
    let componentId;
    try {
      componentId = this.referencedComponentId(module2, componentNode, componentNode.span.start);
    } finally {
      this.currentFactoryName = previousFactory;
    }
    const defaults = this.factoryDefaults.get(name);
    const slots = { ...defaults === void 0 ? {} : Object.fromEntries(defaults), ...declaredLocals };
    const location = module2.source.location(call.span.start);
    const file = this.rel(module2.file);
    this.factories.push({
      name,
      component: componentId,
      scope,
      ...locale === void 0 ? {} : { locale },
      ...Object.keys(slots).length === 0 ? {} : { slots },
      ...Object.keys(declaredSpecs).length === 0 ? {} : { slotSpecs: declaredSpecs },
      file,
      line: location.line
    });
    if (droppedOptions.length > 0) {
      this.deferredSlotSeats.push({
        feature: `factory-option:${droppedOptions.join("+")}`,
        slot: name,
        component: componentId,
        file: this.rel(module2.file),
        line: location.line
      });
      this.notes.push(
        `${this.rel(module2.file)}:${location.line}: registerFactory('${name}') declares ${droppedOptions.join("/")} that the native factory seat does not read yet (factoryFromValue records name/scope/locale/slots); recorded as a runtime work item`
      );
    }
    const declarationOnly = ["kind", "inline", "inject"].filter((member) => Object.values(declaredSpecs).some((spec) => spec[member] !== void 0));
    if (declarationOnly.length > 0) {
      const locals = Object.keys(declaredSpecs).join(", ");
      this.deferredSlotSeats.push({
        feature: `factory-local:${declarationOnly.join("+")}`,
        slot: name,
        component: componentId,
        file,
        line: location.line
      });
      this.notes.push(
        `${file}:${location.line}: registerFactory('${name}') local positions (${locals}) declare ${declarationOnly.join("/")}; the native factory local seat binds the declared scope only (official FactoryLocalSlotDef, ui-slots/src/index.ts:143-146), so the IR carries the rest as declaration facts`
      );
    }
  }
  /**
   * One Factory local Component position spec (`{ scope, kind?, inline?, inject? }`).
   *
   * The official registration form is `{ scope }` (`RuntimeFactorySlots`,
   * `ui-slots/src/index.ts:686-688`; declaration `FactoryLocalSlotDef`, `:143-146`);
   * `kind`/`inline`/`inject` are the remaining `SlotSpec` members (`:165-174`) and
   * are recorded when a declaration states them. A member the native seat cannot
   * place is a compile error here, never a dropped option.
   */
  factoryLocalSlotSpec(module2, factory, local, node) {
    const entries = this.objectOptionEntries(node);
    if (entries === void 0) {
      throw module2.source.error(
        `registerFactory('${factory}') local '${local}' needs static keys { scope } (official RuntimeFactorySlots, ui-slots/src/index.ts:686-688)`,
        node.span.start
      );
    }
    let scope;
    let kind;
    let inline = false;
    let inject;
    for (const entry of entries) {
      const value = entry.value;
      switch (entry.name) {
        case "scope":
          scope = this.staticStringValue(module2, value);
          if (scope === void 0 || !SLOT_SCOPES.includes(scope)) {
            throw module2.source.error(
              `registerFactory('${factory}') local '${local}' scope must be one of ${SLOT_SCOPES.join("|")} (official SlotScope, ui-slots/src/index.ts:104)`,
              value.span.start
            );
          }
          break;
        case "kind":
          kind = this.staticStringValue(module2, value);
          if (kind === void 0 || !SLOT_KINDS.includes(kind)) {
            throw module2.source.error(
              `registerFactory('${factory}') local '${local}' kind must be one of ${SLOT_KINDS.join("|")} (official SlotKind, ui-slots/src/index.ts:101)`,
              value.span.start
            );
          }
          break;
        case "inline":
          if (value.type !== "BooleanLiteral" || value.value !== true) {
            throw module2.source.error(
              `registerFactory('${factory}') local '${local}' inline must be the literal true (official SlotSpec.inline, ui-slots/src/index.ts:169)`,
              value.span.start
            );
          }
          inline = true;
          break;
        case "inject": {
          const faceNames = this.injectFaceNames(module2, value, `${factory}.${local}`, entry.value.span.start);
          if (faceNames !== void 0) inject = faceNames;
          break;
        }
        default:
          throw module2.source.error(
            `registerFactory('${factory}') local '${local}' spec key '${entry.name}' is not a local position member; a local position is { scope, kind?, inline?, inject? } (official FactoryLocalSlotDef, ui-slots/src/index.ts:143-146; RuntimeFactorySlots, :686-688)`,
            value.span.start
          );
      }
    }
    if (scope === void 0) {
      throw module2.source.error(
        `registerFactory('${factory}') local '${local}' needs a scope of ${SLOT_SCOPES.join("|")} (official RuntimeFactorySlots, ui-slots/src/index.ts:686-688)`,
        node.span.start
      );
    }
    return {
      scope,
      ...kind === void 0 ? {} : { kind },
      ...inline ? { inline: true } : {},
      ...inject === void 0 ? {} : { inject }
    };
  }
  /**
   * `const Views = useFactorySlot('views', FallbackComponent)` — a component
   * position filled by the enclosing Component Factory (official
   * `useFactorySlot`, `ui-slots/src/index.ts:508-512`). The IR renders it as a
   * `factory:<local>` slot node; the runtime resolves the caller's selection or
   * the definition's default (slot_factory.go renderFactoryLocal).
   *
   * The official second argument is the definition's default component. The
   * runtime cannot render it from the body, so it is compiled once and becomes
   * the factory's DefaultLocals entry (`registerFactory({slots: {local: id}})`),
   * which is exactly the upstream default-local semantics.
   */
  factoryLocalCallOf(env, call) {
    const callee = unwrapTs(call.callee);
    let isCall = false;
    if (isIdentifier(callee) && callee.value === "useFactorySlot") {
      isCall = env.propsNames.get(callee.value) === "useFactorySlot";
    } else if (callee.type === "MemberExpression" && propertyName(callee) === "useFactorySlot") {
      const object = unwrapTs(callee.object);
      isCall = isIdentifier(object) && this.isPropsObject(env, object);
    }
    if (!isCall) return void 0;
    const args = callArguments(call);
    const nameNode = args[0] === void 0 ? void 0 : unwrapTs(args[0]);
    if (nameNode === void 0 || nameNode.type !== "StringLiteral" || typeof nameNode.value !== "string") {
      throw env.module.source.error(
        "useFactorySlot needs a static local position name (`useFactorySlot('views')`, official PropsRenderFactories.useFactorySlot, ui-slots/src/index.ts:508-512)",
        (nameNode ?? call).span.start
      );
    }
    const fallback = args[1] === void 0 ? void 0 : unwrapTs(args[1]);
    if (fallback !== void 0 && (fallback.type === "NullLiteral" || isIdentifier(fallback) && fallback.value === "undefined")) {
      return { local: String(nameNode.value), fallback: null };
    }
    return { local: String(nameNode.value), fallback: fallback ?? null };
  }
  /**
   * The store seat props share (`PropsStore`, packages/client/store/src/contract.ts:134-135):
   *
   * - `props.useStore(selector)` -> `ctx.props.useStore("<logic id>")`; the
   *   selector logic function reads the current snapshot as `ctx.props.state`
   *   (same value as `ctx.props.snapshot`) and returns the selected value, as
   *   the runtime's storeSelect does.
   * - `props.actions.<verb>(args…)` -> `ctx.props.actions.<verb>(args…)`; the
   *   verb's logic function is declared by `ctx.defineStore` in apply and reads
   *   the draft as `ctx.props.draft` and the call arguments as
   *   `ctx.props.params` (`runStoreAction`).
   *
   * The seat is only added to a component whose registration declares `store:`,
   * so a component without one fails instead of reading an undefined seat.
   */
  storeSeatCallOf(env, call, args) {
    const callee = unwrapTs(call.callee);
    if (callee.type === "MemberExpression") {
      const object = unwrapTs(callee.object);
      if (this.isActionsObject(env, object)) {
        if (env.storeSeat !== true) {
          throw env.module.source.error(
            "props.actions needs the component's registration to declare a `store:` seat (official PropsStore.actions, packages/client/store/src/contract.ts:134-135)",
            call.span.start
          );
        }
        const verb = propertyName(callee);
        if (verb === void 0) throw env.module.source.error("props.actions needs a static action name", callee.span.start);
        return `ctx.props.actions.${verb}(${args.map((arg) => this.lowerExpr(env, arg)).join(", ")})`;
      }
    }
    let isSelect = false;
    if (isIdentifier(callee) && callee.value === "useStore") {
      isSelect = env.propsNames.get("useStore") === "useStore";
    } else if (callee.type === "MemberExpression" && propertyName(callee) === "useStore") {
      const object = unwrapTs(callee.object);
      isSelect = isIdentifier(object) && this.isPropsObject(env, object);
    }
    if (!isSelect) return void 0;
    if (env.storeSeat !== true) {
      throw env.module.source.error(
        "props.useStore(selector) needs the component's registration to declare a `store:` seat (official PropsStore.useStore, packages/client/store/src/contract.ts:134-135): the runtime does not add the seat to a component whose slot entry declares no store",
        call.span.start
      );
    }
    if (args.length === 0) return "ctx.props.useStore()";
    const selectorId = this.addStoreSelector(env.module, unwrapTs(args[0]), call.span.start);
    return `ctx.props.useStore(${JSON.stringify(selectorId)})`;
  }
  /** `actions` / `props.actions`: the store write face of the component props. */
  isActionsObject(env, node) {
    const value = unwrapTs(node);
    if (isIdentifier(value)) return env.propsNames.get(value.value) === "actions";
    if (value.type === "MemberExpression" && propertyName(value) === "actions") {
      const object = unwrapTs(value.object);
      return isIdentifier(object) && this.isPropsObject(env, object);
    }
    return false;
  }
  /**
   * Lower a `useStore` selector to a logic expression id. The runtime calls the
   * function with the snapshot under `ctx.props.state` (store_seat.go
   * storeSelect), so the selector's first parameter is bound to that value.
   */
  addStoreSelector(module2, selector, at) {
    let fn;
    let fnModule = module2;
    if (isFunctionNode(selector)) {
      fn = selector;
    } else if (isIdentifier(selector)) {
      const resolved = this.resolveLocalFunction(module2, selector.value);
      if (resolved !== void 0) {
        const node = unwrapTs(resolved.node);
        if (isFunctionNode(node)) {
          fn = node;
          fnModule = resolved.module;
        } else if (node.type === "VariableDeclaration") {
          const init = (node.declarations ?? [])[0]?.init;
          if (isNode(init)) {
            const value = unwrapTs(init);
            if (isFunctionNode(value)) fn = value;
          }
        }
      }
    }
    if (fn === void 0) {
      throw module2.source.error(
        "a useStore selector must be a function (`useStore((state) => state.open)`) or a package-local/imported function; the runtime calls it by logic function id (official PropsStore.useStore, packages/client/store/src/contract.ts:134-135)",
        at
      );
    }
    const env = this.moduleEnv(fnModule);
    const params = functionParams(fn);
    const first = params[0] === void 0 ? void 0 : unwrapTs(params[0]);
    if (first !== void 0 && isIdentifier(first)) {
      env.paramBindings.set(first.value, "ctx.props.state");
    }
    const body = fn.body;
    if (!isNode(body)) throw module2.source.error("a useStore selector needs a body", at);
    let code;
    if (body.type === "BlockStatement") {
      const statements = body.stmts ?? [];
      const last = statements[statements.length - 1];
      if (statements.length !== 1 || last?.type !== "ReturnStatement" || !isNode(last.argument)) {
        throw module2.source.error(
          "a useStore selector must be a single expression or one `return …` (selectors are pure snapshot reads)",
          at
        );
      }
      code = this.lowerExpr(env, last.argument);
    } else {
      code = this.lowerExpr(env, body);
    }
    return this.addExpr(code);
  }
  /** `props.useShellCard(sel)` / destructured `useUpload(sel)` 闂?hook name + selector. */
  injectedHookOf(env, call) {
    const callee = unwrapTs(call.callee);
    let localName;
    if (isIdentifier(callee)) {
      localName = callee.value;
      if (!/^use[A-Z]/.test(localName)) return void 0;
      const supplied = env.propsNames.get(localName) ?? (localName === "props" ? void 0 : void 0);
      if (supplied === void 0) return void 0;
    } else if (callee.type === "MemberExpression") {
      const object = unwrapTs(callee.object);
      const method = propertyName(callee);
      if (!isIdentifier(object) || method === void 0) return void 0;
      const objectIsProps = this.isPropsObject(env, object) || isIdentifier(object) && (env.codeLocals.get(this.keyOf(env, object.value))?.startsWith("ctx.props") ?? false);
      if (!objectIsProps || !/^use[A-Z]/.test(method)) return void 0;
      localName = method;
    }
    if (localName === void 0) return void 0;
    if (localName === "useFactorySlot") {
      throw env.module.source.error(
        "props.useFactorySlot(...) is only lowered as `const X = useFactorySlot('local')` (a JSX component position, official ui-slots/src/index.ts:508-512)",
        call.span.start
      );
    }
    if (localName === "useStore" || localName === "actions") {
      return void 0;
    }
    const hookName = localName.charAt(3).toLowerCase() + localName.slice(4);
    const args = callArguments(call);
    const selector = args.length > 0 ? unwrapTs(args[0]) : null;
    return { name: hookName, selector, args: args.map(unwrapTs), at: call.span.start };
  }
  /**
   * Lower an inject-face hook to an owner-data accessor. The snapshot lives in
   * `ctx.props.__hooks.<name>`; a selector function is inlined over it, and a
   * non-function selector (`useProjection('plan')`, `useRemoteAccess('session/create')`)
   * is used as a key into the same snapshot map.
   */
  lowerInjectedHook(env, name, selector, at, target, args) {
    const code = this.injectedHookCode(env, name, selector, at, args);
    const pattern = unwrapTs(target);
    if (isIdentifier(pattern)) {
      env.codeLocals.set(this.keyOf(env, pattern.value), code);
      return;
    }
    if (pattern.type === "ObjectPattern") {
      for (const property of pattern.properties ?? []) {
        if (property.type === "AssignmentPatternProperty") {
          const key = property.key;
          const field = isNode(key) && typeof key.value === "string" ? key.value : void 0;
          if (field === void 0) throw env.module.source.error("destructured hook fields need static names", property.span?.start ?? 0);
          env.codeLocals.set(this.keyOf(env, field), `(${code})[${JSON.stringify(field)}]`);
          continue;
        }
        if (property.type === "KeyValuePatternProperty") {
          const key = property.key;
          const field = isNode(key) && typeof key.value === "string" ? key.value : void 0;
          const local = unwrapTs(property.value);
          if (field === void 0 || !isIdentifier(local)) throw env.module.source.error("destructuring supports {name} / {name: local} #2", property.span?.start ?? 0);
          env.codeLocals.set(this.keyOf(env, local.value), `(${code})[${JSON.stringify(field)}]`);
          continue;
        }
        throw env.module.source.error("unsupported destructuring pattern for an injected hook", property.span?.start ?? 0);
      }
      return;
    }
    throw env.module.source.error("an injected hook must bind to an identifier or an object pattern", pattern.span.start);
  }
  /** Code for the snapshot of an inject-face hook, with its selector applied. */
  injectedHookCode(env, name, selector, at, args) {
    let legacy = this.legacyInjectedHookCode(env, name, selector, at);
    if (args.length > 1 && args[0] !== void 0 && !isFunctionNode(args[0])) {
      const second = this.lowerExpr(env, args[1]);
      legacy = "(typeof (" + second + ') === "function" ? (' + second + ")(" + legacy + ") : typeof (" + second + ') === "string" ? ((' + legacy + ") || {})[" + second + "] : (" + legacy + "))";
    }
    const prop = JSON.stringify("use" + name.charAt(0).toUpperCase() + name.slice(1));
    const argumentsCode = args.map((argument) => this.lowerExpr(env, argument)).join(", ");
    return "(typeof ctx.props[" + prop + '] === "function" ? ctx.props[' + prop + "](" + argumentsCode + ") : (" + legacy + "))";
  }
  legacyInjectedHookCode(env, name, selector, at) {
    const location = env.module.source.location(at);
    const snapshot2 = `(ctx.props.__hooks && ctx.props.__hooks.${name})`;
    let code = snapshot2;
    let selectorText = "";
    let form = "none";
    if (selector !== null) {
      selectorText = this.patternText(env.module, selector);
      if (isFunctionNode(selector)) {
        form = "selector-function";
        const params = functionParams(selector);
        const bindings = new Map(env.paramBindings);
        if (params[0] !== void 0) bindings.set(this.bindingName(unwrapTs(params[0])), `(${snapshot2} || {})`);
        const scoped = { ...env, paramBindings: bindings, inHandler: true, effect: false, jsLocals: new Set(env.jsLocals) };
        const body = functionExpressionBody(selector);
        if (body !== null) {
          code = this.lowerExpr(scoped, body);
        } else {
          const selectorBody = selector.body;
          if (!isNode(selectorBody) || selectorBody.type !== "BlockStatement") {
            throw env.module.source.error(`injected hook '${name}' selector must be a function`, selector.span.start);
          }
          const statements = selectorBody.stmts ?? [];
          const paramName = params[0] === void 0 ? "__sel" : this.bindingName(unwrapTs(params[0]));
          const inner = { ...scoped, paramBindings: new Map(bindings) };
          inner.paramBindings.set(paramName, "__sel");
          const lowered = this.lowerStatements(inner, statements, `selector of ${name}`);
          code = `(function (__sel) {
${indent(lowered)}
})(${snapshot2})`;
        }
      } else {
        form = `key:${selector.type}`;
        code = `((${snapshot2}) || {})[${this.lowerExpr(env, selector)}]`;
      }
    }
    this.deferredInjectHooks.push({
      name,
      selector: selectorText,
      form,
      file: this.rel(env.module.file),
      line: location.line
    });
    this.notes.push(
      `${this.rel(env.module.file)}:${location.line}: inject-face hook '${name}' lowered to ctx.props.__hooks.${name} (${form}; runtime binding deferred)`
    );
    return code;
  }
  /**
   * The dotted name of an owner callback reached through `props`: `props.save`
   * 闂?`save`, `props.edit` 闂?`edit`, destructured `save` 闂?`save`.
   */
  ownerCallbackOf(env, callee) {
    if (isIdentifier(callee)) {
      const prop = env.propsNames.get(callee.value);
      if (prop !== void 0 && !/^use[A-Z]/.test(callee.value)) return prop;
      return void 0;
    }
    if (callee.type !== "MemberExpression") return void 0;
    const object = unwrapTs(callee.object);
    const method = propertyName(callee);
    if (method === void 0) return void 0;
    if (isIdentifier(object) && (object.value === env.propsParam || env.propsNames.get(object.value) === "props")) {
      return method === "t" ? void 0 : method;
    }
    return void 0;
  }
  /** Invoke the actual owner callback; preserve the legacy host bridge for undeclared owners. */
  hostCallCode(env, prop, args, at) {
    const direct = "ctx.props[" + JSON.stringify(prop) + "]";
    const params = args.map((argument) => this.lowerExpr(env, argument)).join(", ");
    const fallback = this.declaredOwnerCallbacks.has(prop) ? "(function(){throw new Error(" + JSON.stringify("declared owner callback is unavailable: " + prop) + ")})()" : this.hostCallMethod(env, "props." + prop, args, at);
    return "(typeof " + direct + ' === "function" ? ' + direct + "(" + params + ") : " + fallback + ")";
  }
  /** A call to an owner-provided callback: `props.<name>` or `props.actions.<name>`. */
  hostCallMethod(env, method, args, at) {
    const location = env.module.source.location(at);
    const last = method.slice(method.lastIndexOf(".") + 1);
    if (method === "props.actions" || method.startsWith("props.actions.")) {
      if (env.storeSeat === true) {
        throw env.module.source.error(
          `'${method}' is the official slot store actions seat (PropsStore.actions, packages/client/store/src/contract.ts:134-135); it has no native component binding yet, so it must not be bridged as an owner callback — np-runtime has to create the store instance and expose ctx.actions`,
          at
        );
      }
    }
    if (last === "renderSlotChain" || last === "renderFactorySlot" || last === "renderSlot" || last === "children") {
      throw env.module.source.error(
        `${method}() produces ReactNode content; only a direct call in a render position is lowered (renderSlot / renderSlotChain(fallback) / renderFactorySlot(slots,fallback) become slot nodes) — assign it to a JSX component position or wrap it in a render position first`,
        at
      );
    }
    this.deferredHostCalls.push({
      method,
      file: this.rel(env.module.file),
      line: location.line
    });
    const payload = `JSON.stringify([${args.map((argument) => this.lowerExpr(env, argument)).join(", ")}])`;
    return `(function () { var __r = ctx.hostCall(${JSON.stringify(method)}, ${payload}); try { return JSON.parse(__r); } catch (__e) { return __r; } })()`;
  }
  /**
   * The dotted owner path of a value reached through props:
   * `props.actions.setTab`, `props.save`, `actions.setTab` (destructured bag).
   */
  ownerPathOf(env, node) {
    const value = unwrapTs(node);
    if (isIdentifier(value)) {
      if (value.value === env.propsParam) return "props";
      if (env.propsNames.get(value.value) === "props") return "props";
      const propName = env.propsNames.get(value.value);
      if (propName !== void 0 && !/^use[A-Z]/.test(value.value)) return `props.${propName}`;
      if (env.propsAliases.has(value.value)) return "props";
      return void 0;
    }
    if (value.type === "MemberExpression") {
      const objectPath = this.ownerPathOf(env, value.object);
      if (objectPath === void 0) return void 0;
      const name = propertyName(value);
      return name === void 0 ? void 0 : `${objectPath}.${name}`;
    }
    return void 0;
  }
  nextSlot(env) {
    return env.slotCount++;
  }
  /** Cache a function in the component owner; dependency comparison follows Object.is. */
  cacheFunction(env, code, deps) {
    const slot = this.nextSlot(env);
    env.hooks.push({ kind: "ref", slot, init: {} });
    (env.renderEffects ??= []).push(`(function () {
  var previous = ctx.state(${slot}).current;
  var deps = ${deps};
  var same = previous && deps !== undefined && previous.deps !== undefined && deps.length === previous.deps.length;
  if (same) {
    for (var i = 0; i < deps.length; i++) {
      var a = deps[i], b = previous.deps[i];
      if (!(a === b ? (a !== 0 || 1 / a === 1 / b) : (a !== a && b !== b))) { same = false; break; }
    }
  }
  if (!same) ctx.setState(${slot}, { current: { deps: deps, callback: ${code} } });
})()`);
    return { slot, value: `ctx.state(${slot}).current.callback` };
  }
  /** Component-body `let` binding: a render-local cell (reset each render by the runtime). */
  allocateLetSlot(env, init) {
    const slot = this.nextSlot(env);
    let initial = null;
    let initCode;
    if (init !== void 0) {
      const value = unwrapTs(init);
      if (isLiteralNode(value)) initial = literalToProp(value);
      else initCode = this.lowerExpr(env, value);
    }
    env.hooks.push({ kind: "local", slot, init: initial });
    return { slot, ...initCode === void 0 ? {} : { initCode } };
  }
  lowerHook(env, hookName, target, call) {
    const args = callArguments(call);
    const at = call.span.start;
    const module2 = env.module;
    switch (hookName) {
      case "useState": {
        const slot = this.nextSlot(env);
        let initial = null;
        let initExpr;
        if (args.length > 0) {
          const init = unwrapTs(args[0]);
          if (isLiteralNode(init)) {
            initial = literalToProp(init);
          } else if (isFunctionNode(init)) {
            const body = functionExpressionBody(init);
            if (body === null) throw module2.source.error("useState lazy initializer must be a single expression", init.span.start);
            initExpr = this.addExpr(this.lowerExpr(env, body));
          } else {
            initExpr = this.addExpr(this.lowerExpr(env, init));
          }
        }
        const location = module2.source.location(at);
        const pattern = unwrapTs(target);
        if (pattern.type === "ArrayPattern") {
          const elements = pattern.elements ?? [];
          const valueName = elements[0];
          const setterName = elements[1];
          if (isNode(valueName)) env.states.set(this.keyOf(env, this.bindingName(valueName)), { slot });
          if (isNode(setterName)) env.setters.set(this.keyOf(env, this.bindingName(setterName)), { slot });
          if (!isNode(valueName)) {
            throw module2.source.error("useState must destructure [value, setValue]", pattern.span.start);
          }
          if (!isNode(setterName)) {
            this.notes.push(
              `${this.rel(module2.file)}:${module2.source.location(at).line}: useState binds the value only (no setter in the pattern)`
            );
          }
        } else if (isIdentifier(pattern)) {
          env.states.set(this.keyOf(env, pattern.value), { slot });
          this.notes.push(`${this.rel(module2.file)}:${location.line}: useState value without a setter (state is read-only in this component)`);
        } else {
          throw module2.source.error("useState must destructure [value, setValue]", pattern.span.start);
        }
        env.hooks.push({
          kind: "state",
          slot,
          init: initial,
          ...initExpr === void 0 ? {} : { initExpr }
        });
        const setter = [...env.setters.values()].find((value) => value.slot === slot);
        if (setter !== void 0) {
          setter.callbackSlot = this.cacheFunction(env, `function (__value) { return ctx.setState(${slot}, __value); }`, "[]").slot;
        }
        if (initExpr !== void 0) {
          this.deferredStateInits.push({
            component: env.compId,
            slot,
            expr: initExpr,
            file: this.rel(module2.file),
            line: location.line
          });
          this.notes.push(
            `${this.rel(module2.file)}:${location.line}: useState init is not a JSON literal; IR carries initExpr ${initExpr} (runtime evaluates it at instance init)`
          );
        }
        return;
      }
      case "useRef": {
        const slot = this.nextSlot(env);
        const pattern = this.bindingName(unwrapTs(target));
        let init = {};
        if (args.length > 0) {
          const initNode = unwrapTs(args[0]);
          if (isLiteralNode(initNode)) init = { current: literalToProp(initNode) };
          else {
            this.notes.push(
              `${this.rel(module2.file)}:${module2.source.location(at).line}: useRef initial value is not a literal; the ref starts as {}`
            );
          }
        }
        env.refs.set(this.keyOf(env, pattern), { slot });
        env.hooks.push({ kind: "ref", slot, init });
        return;
      }
      case "useMemo": {
        const slot = this.nextSlot(env);
        const fn = args.length > 0 ? unwrapTs(args[0]) : void 0;
        if (fn === void 0 || !isFunctionNode(fn)) throw module2.source.error("useMemo needs an inline function", at);
        const body = functionExpressionBody(fn);
        const name = this.keyOf(env, this.bindingName(unwrapTs(target)));
        if (body === null) {
          env.codeLocals.set(name, this.inlineLocalFunction(env, fn, [], at));
          env.hooks.push({ kind: "memo", slot });
          return;
        }
        env.memos.set(name, { slot, body, at });
        env.hooks.push({ kind: "memo", slot });
        return;
      }
      case "useCallback": {
        const fn = args.length > 0 ? unwrapTs(args[0]) : void 0;
        if (fn === void 0 || !isFunctionNode(fn)) throw module2.source.error("useCallback needs an inline function", at);
        const depsArg = args.length > 1 ? unwrapTs(args[1]) : void 0;
        if (depsArg !== void 0 && depsArg.type !== "ArrayExpression") throw module2.source.error("useCallback dependencies must be an array literal", depsArg.span.start);
        const deps = depsArg === void 0 ? "undefined" : `[${arrayElements(depsArg).map((dep) => dep === void 0 ? "undefined" : this.lowerExpr(env, dep)).join(", ")}]`;
        const name = this.bindingName(unwrapTs(target));
        const cached = this.cacheFunction(env, this.lowerFunctionValue(env, fn), deps);
        env.codeLocals.set(this.keyOf(env, name), cached.value);
        this.notes.push(`${this.rel(module2.file)}:${module2.source.location(at).line}: useCallback '${name}' memoized in owner ref slot ${cached.slot}`);
        return;
      }
      case "useId": {
        const id = `np-${env.compId}-${++this.idCounter}`;
        const pattern = unwrapTs(target);
        if (!isIdentifier(pattern)) throw module2.source.error("useId must bind a single identifier", pattern.span.start);
        env.codeLocals.set(this.keyOf(env, pattern.value), JSON.stringify(id));
        this.notes.push(`${this.rel(module2.file)}:${module2.source.location(at).line}: useId lowered to the constant '${id}'`);
        return;
      }
      case "useSyncExternalStore": {
        const snapshotFn = args.length > 1 ? unwrapTs(args[1]) : void 0;
        if (snapshotFn === void 0 || !isFunctionNode(snapshotFn)) {
          throw module2.source.error("useSyncExternalStore needs a getSnapshot function as its second argument", at);
        }
        const body = functionExpressionBody(snapshotFn);
        if (body === null) throw module2.source.error("useSyncExternalStore getSnapshot must be a single expression", snapshotFn.span.start);
        const pattern = unwrapTs(target);
        if (!isIdentifier(pattern)) throw module2.source.error("useSyncExternalStore must bind a single identifier", pattern.span.start);
        env.codeLocals.set(this.keyOf(env, pattern.value), this.lowerExpr(env, body));
        this.notes.push(
          `${this.rel(module2.file)}:${module2.source.location(at).line}: useSyncExternalStore lowered to getSnapshot() (no subscription; host events re-render)`
        );
        return;
      }
      case "useContext": {
        const slot = this.nextSlot(env);
        const arg = args.length > 0 ? unwrapTs(args[0]) : void 0;
        const name = arg !== void 0 && isIdentifier(arg) ? arg.value : void 0;
        if (name === void 0) throw module2.source.error("useContext needs an identifier context constant", at);
        env.contexts.set(this.keyOf(env, this.bindingName(unwrapTs(target))), { slot, name });
        env.hooks.push({ kind: "context", slot, name });
        throw module2.source.error(`useContext('${name}') is lowered to a hook slot but the native runtime has no React context to read`, at);
      }
      case "useEffect":
      case "useLayoutEffect": {
        const slot = this.nextSlot(env);
        if (hookName === "useLayoutEffect") {
          this.notes.push(`${this.rel(module2.file)}:${module2.source.location(at).line}: useLayoutEffect lowered as useEffect`);
        }
        const fn = args.length > 0 ? unwrapTs(args[0]) : void 0;
        if (fn === void 0 || !isFunctionNode(fn)) throw module2.source.error(`${hookName} needs an inline function`, at);
        const body = fn.body;
        if (!isNode(body)) throw module2.source.error(`${hookName} callback needs a body`, fn.span.start);
        let runId;
        if (body.type === "BlockStatement") {
          runId = this.compileHandler(env, body, null, `effect ${env.name}`);
        } else {
          const code = this.lowerExpr({ ...env, inHandler: true, jsLocals: new Set(env.jsLocals) }, body);
          runId = this.addHandler(
            `function (ctx, ev, evt2) {
  ${HANDLER_PROLOGUE}
  var __cleanup = ${code};
  if (typeof __cleanup === 'function' && ctx.onCleanup) { ctx.onCleanup(__cleanup); }
  return __cleanup;
}`
          );
        }
        const depsArg = args.length > 1 ? unwrapTs(args[1]) : void 0;
        if (depsArg !== void 0 && depsArg.type !== "ArrayExpression") throw module2.source.error(`${hookName} dependencies must be an array literal`, depsArg.span.start);
        const deps = depsArg === void 0 ? "undefined" : `[${arrayElements(depsArg).map((dep) => dep === void 0 ? "undefined" : this.lowerExpr(env, dep)).join(", ")}]`;
        env.hooks.push({ kind: "effect", slot, depsExpr: this.addExpr(deps), run: runId });
        return;
      }
      default:
        this.unsupportedHooks.add(hookName);
        throw module2.source.error(`hook '${hookName}' is not supported`, at);
    }
  }
  bindingName(pattern) {
    const value = unwrapTs(pattern);
    if (!isIdentifier(value)) throw new CompileError("expected an identifier binding");
    return value.value;
  }
  // --------------------------------------------------------- custom hooks
  /** True when a value is (or branches to) JSX. */
  returnsJsxValue(node) {
    if (node === null || node === void 0) return false;
    const value = unwrapTs(node);
    switch (value.type) {
      case "JSXElement":
      case "JSXFragment":
        return true;
      case "ConditionalExpression":
        return this.returnsJsxValue(value.consequent) || this.returnsJsxValue(value.alternate);
      case "LogicalExpression":
        return this.returnsJsxValue(value.right);
      default:
        return false;
    }
  }
  functionReturnsJsx(fn) {
    const body = fn.body;
    if (!isNode(body)) return false;
    if (body.type !== "BlockStatement") return this.returnsJsxValue(body);
    let found = false;
    walk(body, (node) => {
      if (node.type === "ReturnStatement" && this.returnsJsxValue(node.argument)) found = true;
    });
    return found;
  }
  /** A local function *value* (`const Row = (x) => <div/>`) used as a JSX element. */
  resolveLocalRenderHelper(env, name) {
    const local = env.locals.get(this.keyOf(env, name));
    if (local === void 0) return void 0;
    const init = unwrapTs(local.init);
    if (isFunctionNode(init) && this.functionReturnsJsx(init)) return { module: env.module, name, node: init };
    return void 0;
  }
  /** A local / module function that returns JSX and can be inlined as a render helper. */
  resolveRenderFunction(env, name) {
    const local = env.locals.get(this.keyOf(env, name));
    if (local !== void 0) {
      const init = unwrapTs(local.init);
      if (isFunctionNode(init) && this.functionReturnsJsx(init)) return { module: env.module, name, node: init };
    }
    const declaration = env.module.declarations.get(name) ?? env.module.exports.get(name);
    if (declaration !== void 0 && declaration.kind === "function" && this.functionReturnsJsx(declaration.node)) {
      return { module: env.module, name, node: declaration.node };
    }
    const binding = this.importBinding(env.module, name);
    if (binding !== void 0) {
      const target = this.resolveValueModule(env.module, binding);
      if (target !== void 0) {
        const resolved = this.resolveExported(target, binding.imported);
        if (resolved !== void 0 && resolved.entry.kind === "function" && this.functionReturnsJsx(resolved.entry.node)) {
          return { module: resolved.module, name: binding.imported, node: resolved.entry.node };
        }
      }
    }
    return void 0;
  }
  /** Bind every name of a parameter pattern to a lowered code fragment. */
  bindPatternToCode(env, pattern, code, bindings) {
    const value = unwrapTs(pattern);
    if (isIdentifier(value)) {
      bindings.set(value.value, code);
      return;
    }
    if (value.type === "AssignmentPattern") {
      const left = value.left;
      if (isNode(left)) this.bindPatternToCode(env, left, code, bindings);
      return;
    }
    if (value.type === "ObjectPattern") {
      for (const property of value.properties ?? []) {
        if (property.type === "RestElement") {
          const argument = unwrapTs(property.argument);
          if (isIdentifier(argument)) {
            bindings.set(argument.value, code);
            continue;
          }
          throw env.module.source.error("object rest needs an identifier binding", property.span?.start ?? 0);
        }
        if (property.type === "AssignmentPatternProperty") {
          const key = property.key;
          const field = isNode(key) && typeof key.value === "string" ? key.value : void 0;
          if (field === void 0) throw env.module.source.error("destructured parameters need static keys", property.span?.start ?? 0);
          bindings.set(field, `(${code})[${JSON.stringify(field)}]`);
          continue;
        }
        if (property.type === "KeyValuePatternProperty") {
          const key = property.key;
          const field = isNode(key) && typeof key.value === "string" ? key.value : void 0;
          const local = unwrapTs(property.value);
          if (field === void 0 || !isIdentifier(local)) throw env.module.source.error("destructuring supports {name} / {name: local} #3", property.span?.start ?? 0);
          bindings.set(local.value, `(${code})[${JSON.stringify(field)}]`);
          continue;
        }
        throw env.module.source.error("unsupported parameter destructuring pattern", property.span?.start ?? 0);
      }
      return;
    }
    if (value.type === "ArrayPattern") {
      const elements = value.elements ?? [];
      elements.forEach((element, index) => {
        if (!isNode(element)) return;
        this.bindPatternToCode(env, element, `(${code})[${index}]`, bindings);
      });
      return;
    }
    throw env.module.source.error(`parameter pattern '${value.type}' is not lowered`, value.span.start);
  }
  /** Bindings for one inlined render-helper call: parameter name -> lowered code. */
  parameterBindings(env, fn, codes, at) {
    const params = functionParams(fn);
    const bindings = new Map(env.paramBindings);
    params.forEach((param, index) => {
      this.bindPatternToCode(env, param, codes[index] ?? "undefined", bindings);
    });
    void at;
    return bindings;
  }
  /** Compile an inlined render helper (its body must return JSX or a value per branch). */
  compileFunctionRender(env, helper, bindings, at) {
    const guardKey = `${helper.module.file}#${helper.node.span.start}`;
    if (this.inlineRenderStack.has(guardKey)) {
      throw helper.module.source.error("render helper recurses into itself; recursive render helpers are not lowered in v0", at);
    }
    this.inlineRenderStack.add(guardKey);
    try {
      return this.compileFunctionRenderBody(env, helper, bindings, at);
    } finally {
      this.inlineRenderStack.delete(guardKey);
    }
  }
  compileFunctionRenderBody(env, helper, bindings, at) {
    const scoped = {
      ...env,
      module: helper.module,
      paramBindings: bindings,
      inHandler: true,
      jsLocals: new Set(env.jsLocals),
      alias: env.alias
    };
    const body = helper.node.body;
    if (!isNode(body)) throw env.module.source.error("inlined render helper needs a body", at);
    if (body.type !== "BlockStatement") return this.compileRenderValue(scoped, unwrapTs(body));
    let root2 = null;
    for (const statement of body.stmts ?? []) {
      if (statement.type === "VariableDeclaration") {
        this.bindHookOrLocal(scoped, statement);
        continue;
      }
      if (statement.type === "ReturnStatement") {
        const argument = statement.argument;
        root2 = isNode(argument) ? this.compileRenderValue(scoped, unwrapTs(argument)) : this.addText("");
        continue;
      }
      if (statement.type === "EmptyStatement" || statement.type === "TsTypeAliasDeclaration") continue;
      throw helper.module.source.error(
        `inlined render helper statement '${statement.type}' is not supported (only const bindings and return)`,
        statement.span.start
      );
    }
    if (root2 === null) throw helper.module.source.error("inlined render helper has no return value", at);
    return root2;
  }
  /** Bind a lowered code fragment to a local pattern. */
  bindCode(env, target, code, at) {
    const pattern = unwrapTs(target);
    if (isIdentifier(pattern)) {
      env.codeLocals.set(this.keyOf(env, pattern.value), code);
      return;
    }
    if (pattern.type === "ObjectPattern") {
      for (const property of pattern.properties ?? []) {
        if (property.type === "AssignmentPatternProperty") {
          const key = property.key;
          const field = isNode(key) && typeof key.value === "string" ? key.value : void 0;
          if (field === void 0) throw env.module.source.error("destructured hook fields need static names", property.span?.start ?? 0);
          env.codeLocals.set(this.keyOf(env, field), `(${code})[${JSON.stringify(field)}]`);
          continue;
        }
        if (property.type === "KeyValuePatternProperty") {
          const key = property.key;
          const field = isNode(key) && typeof key.value === "string" ? key.value : void 0;
          const local = unwrapTs(property.value);
          if (field === void 0 || !isIdentifier(local)) throw env.module.source.error("destructuring supports {name} / {name: local} #4", property.span?.start ?? 0);
          env.codeLocals.set(this.keyOf(env, local.value), `(${code})[${JSON.stringify(field)}]`);
          continue;
        }
        throw env.module.source.error("unsupported destructuring pattern for an inlined hook", property.span?.start ?? 0);
      }
      return;
    }
    if (pattern.type === "ArrayPattern") {
      const elements = pattern.elements ?? [];
      elements.forEach((element, index) => {
        if (!isNode(element)) return;
        const local = unwrapTs(element);
        if (local.type === "RestElement") {
          const argument = unwrapTs(local.argument);
          if (isIdentifier(argument)) {
            env.codeLocals.set(this.keyOf(env, argument.value), `(${code}).slice(${index})`);
            return;
          }
        }
        if (!isIdentifier(local)) throw env.module.source.error("array destructuring supports identifiers only", local.span.start);
        env.codeLocals.set(this.keyOf(env, local.value), `(${code})[${index}]`);
      });
      return;
    }
    throw env.module.source.error("an inlined hook must bind to an identifier, object or array pattern", pattern.span.start);
    void at;
  }
  collectDeclaredNames(statement, into) {
    walk(statement, (node) => {
      if (node.type !== "VariableDeclaration") return;
      for (const item of node.declarations ?? []) {
        const id = item.id;
        if (!isNode(id)) continue;
        walk(id, (binding) => {
          if (binding.type === "Identifier" && typeof binding.value === "string") into.add(binding.value);
        });
      }
    });
  }
  /**
   * Inline a package-defined hook into the calling component: the body's hooks
   * allocate slots in call order, its locals are renamed, and its return value
   * is bound to the call's target.
   */
  inlineCustomHook(env, helper, call, target, at) {
    const fn = helper.node;
    const body = fn.body;
    if (!isNode(body) || body.type !== "BlockStatement") {
      throw helper.module.source.error(`custom hook '${helper.name}' must have a block body to be inlined`, at);
    }
    const args = callArguments(call);
    const childEnv = {
      ...env,
      module: helper.module,
      name: `${env.name}.${helper.name}`,
      alias: new Map(env.alias),
      jsLocals: new Set(env.jsLocals),
      paramBindings: new Map(env.paramBindings)
    };
    const codes = args.map((argument) => this.lowerExpr(env, argument));
    childEnv.paramBindings = this.parameterBindings(env, fn, codes, at);
    const hookParams = functionParams(fn);
    hookParams.forEach((param, index) => {
      const value = unwrapTs(param);
      if (isIdentifier(value) && codes[index] === "ctx.props") childEnv.propsAliases.add(value.value);
    });
    const prefix = `__h${++this.hookInlineCounter}_`;
    const declared = /* @__PURE__ */ new Set();
    const statements = body.stmts ?? [];
    for (const statement of statements) this.collectDeclaredNames(statement, declared);
    for (const name of declared) childEnv.alias.set(name, `${prefix}${name}`);
    let returnValue = null;
    for (const statement of statements) {
      if (statement.type === "VariableDeclaration") {
        this.bindHookOrLocal(childEnv, statement);
        continue;
      }
      if (statement.type === "ExpressionStatement") {
        const expression = unwrapTs(statement.expression);
        if (expression.type === "CallExpression") {
          const callee = unwrapTs(expression.callee);
          if (isIdentifier(callee)) {
            const hookName = this.reactHookName(helper.module, callee.value);
            if (hookName !== void 0) {
              this.lowerHook(childEnv, hookName, { type: "Identifier", span: statement.span, value: "__discard" }, expression);
              continue;
            }
            if (callee.value.startsWith("use")) {
              const nested = this.resolveHookFunction(helper.module, callee.value);
              if (nested !== void 0) {
                this.inlineCustomHook(childEnv, nested, expression, { type: "Identifier", span: statement.span, value: "__discard" }, expression.span.start);
                continue;
              }
            }
          }
        }
        if (expression.type === "AssignmentExpression" && unwrapTs(expression.left).type === "MemberExpression") {
          (env.renderEffects ??= []).push(this.lowerExpr(childEnv, expression));
          continue;
        }
        throw helper.module.source.error(`custom hook '${helper.name}' side-effect statement '${expression.type}' is not supported (hooks and ref assignments only)`, statement.span.start);
      }
      if (statement.type === "ReturnStatement") {
        const argument = statement.argument;
        returnValue = isNode(argument) ? unwrapTs(argument) : null;
        continue;
      }
      if (statement.type === "EmptyStatement" || statement.type === "TsTypeAliasDeclaration" || statement.type === "TsInterfaceDeclaration") continue;
      throw helper.module.source.error(
        `custom hook '${helper.name}' body statement '${statement.type}' is not supported by the hook inliner`,
        statement.span.start
      );
    }
    env.slotCount = childEnv.slotCount;
    if (returnValue === null) {
      const location2 = helper.module.source.location(at);
      this.inlinedHooks.push({ name: helper.name, component: env.compId, file: this.rel(helper.module.file), line: location2.line });
      this.notes.push(
        `${this.rel(helper.module.file)}:${location2.line}: custom hook '${helper.name}' inlined as a side-effect hook (no return value)`
      );
      return;
    }
    const location = helper.module.source.location(at);
    if (this.returnsJsxValue(returnValue)) {
      const pattern = unwrapTs(target);
      if (!isIdentifier(pattern)) throw helper.module.source.error("a custom hook returning JSX must bind a single identifier", pattern.span.start);
      env.jsxLocals.set(this.keyOf(env, pattern.value), this.compileJsx(childEnv, returnValue));
    } else {
      this.bindCode(env, target, this.lowerExpr(childEnv, returnValue), at);
    }
    this.inlinedHooks.push({ name: helper.name, component: env.compId, file: this.rel(helper.module.file), line: location.line });
    this.notes.push(
      `${this.rel(helper.module.file)}:${location.line}: custom hook '${helper.name}' inlined into ${env.name} (hook graph expanded in call order)`
    );
  }
  /** A package-local function used as a hook (`useSessionScheduleFacts`). */
  resolveHookFunction(module2, name) {
    const resolved = this.resolveLocalFunction(module2, name);
    if (resolved === void 0) return void 0;
    return resolved;
  }
  // ----------------------------------------------------------- expressions
  addNode(node) {
    const id = `r${this.nodeCounter++}`;
    this.nodes.set(id, node);
    return id;
  }
  addText(value) {
    return this.addNode({ kind: "text", value });
  }
  addExpr(code) {
    const id = `e${this.exprCounter++}`;
    this.exprs.set(id, code);
    return id;
  }
  addHandler(code) {
    const id = `h${this.handlerCounter++}`;
    this.handlers.set(id, code);
    return id;
  }
  addList(code) {
    const id = `l${this.listCounter++}`;
    this.lists.set(id, code);
    return id;
  }
  /** Lower an expression to ES5 code over the runtime `ctx`. */
  lowerExpr(env, node) {
    if (this.exprDepth >= 200) {
      this.exprDepth = 0;
      throw env.module.source.error(
        "expression expansion exceeded 200 nested levels: a local, memo or inline helper refers to itself",
        node.span.start
      );
    }
    this.exprDepth += 1;
    try {
      return this.lowerExprValue(env, node);
    } finally {
      this.exprDepth -= 1;
    }
  }
  lowerExprValue(env, node) {
    const value = unwrapTs(node);
    switch (value.type) {
      case "StringLiteral":
        return JSON.stringify(String(value.value ?? ""));
      case "NumericLiteral":
        return String(value.value);
      case "BooleanLiteral":
        return value.value === true ? "true" : "false";
      case "NullLiteral":
        return "null";
      case "Identifier":
        return this.lowerIdentifier(env, value);
      case "ThisExpression":
        return env.thisCode ?? "this";
      case "PrivateName": {
        if (env.classId === void 0) throw env.module.source.error("private class member used outside a lowered class", value.span.start);
        return JSON.stringify(this.privateNameFor(env, String(value.value)));
      }
      case "TemplateLiteral":
        return this.lowerTemplate(env, value);
      case "RegExpLiteral":
        return `(new RegExp(${JSON.stringify(String(value.pattern ?? ""))}, ${JSON.stringify(String(value.flags ?? ""))}))`;
      case "ParenthesisExpression":
        return this.lowerExpr(env, value.expression);
      case "MemberExpression":
        return this.lowerMember(env, value);
      case "SuperPropExpression":
        return this.lowerMember(env, value);
      case "CallExpression":
        return this.lowerCall(env, value);
      case "UnaryExpression":
        return this.lowerUnary(env, value);
      case "BinaryExpression": {
        if (String(value.operator) === "??") {
          const left = this.lowerExpr(env, value.left);
          return `(function (v) { return v != null ? v : ${this.lowerExpr(env, value.right)}; })(${left})`;
        }
        return `(${this.lowerExpr(env, value.left)} ${String(value.operator)} ${this.lowerExpr(env, value.right)})`;
      }
      case "OptionalChainingExpression":
        return this.lowerOptionalChain(env, value);
      case "LogicalExpression":
        return `(${this.lowerExpr(env, value.left)} ${String(value.operator)} ${this.lowerExpr(env, value.right)})`;
      case "ConditionalExpression":
        return `(${this.lowerExpr(env, value.test)} ? ${this.lowerExpr(env, value.consequent)} : ${this.lowerExpr(env, value.alternate)})`;
      case "ArrayExpression":
        return `[${arrayElements(value).map((element) => element === void 0 ? "" : this.lowerExpr(env, element)).join(", ")}]`;
      case "ObjectExpression":
        return this.lowerObject(env, value);
      case "AssignmentExpression":
        return this.lowerAssignment(env, value);
      case "SpreadElement":
        throw env.module.source.error("spread is only supported inside object/array literals or JSX props", value.span.start);
      case "OptionalChaining":
      case "ArrowFunctionExpression":
      case "FunctionExpression":
        return this.lowerFunctionValue(env, value);
      case "NewExpression": {
        const callee = unwrapTs(value.callee);
        if (callee.type === "MemberExpression") {
          const object = unwrapTs(callee.object);
          const method = propertyName(callee);
          if (isIdentifier(object) && object.value === "Intl" && method !== void 0) {
            if (!INTL_CONSTRUCTORS.has(method)) {
              throw env.module.source.error(`Intl.${method} is not in the minimal native Intl shim (DateTimeFormat/NumberFormat/Segmenter/Collator only)`, value.span.start);
            }
            this.usedShims.add("intl");
            if (method === "Collator") this.usedShims.add("intlCollator");
            const args2 = callArguments(value).map((argument) => this.lowerExpr(env, argument)).join(", ");
            return `(new Intl.${method}(${args2}))`;
          }
          throw env.module.source.error(
            `constructor '${propertyName(callee) ?? "<computed>"}' is not available in the native runtime`,
            value.span.start
          );
        }
        if (!isIdentifier(callee) || !NEWABLE_GLOBALS.has(callee.value)) {
          if (isIdentifier(callee)) {
            const textSearch = this.importBinding(env.module, callee.value);
            if (textSearch !== void 0 && textSearch.record.specifier === "@deepseek-ai/dsh-util-text-search" && textSearch.imported === "TextSearchIndex") {
              this.usedShims.add("textSearch");
              const args2 = callArguments(value).map((argument) => this.lowerExpr(env, argument)).join(", ");
              return `(new (globalThis.__npTextSearchIndex)(${args2}))`;
            }
            const cls = this.resolveClass(env.module, callee.value);
            if (cls !== void 0) {
              this.classCode(cls);
              const args2 = callArguments(value).map((argument) => this.lowerExpr(env, argument)).join(", ");
              return `(new (${this.loweredClassReference(cls)})(${args2}))`;
            }
          }
          throw env.module.source.error(
            `constructor '${callee.type === "Identifier" ? String(callee.value) : callee.type}' is not available in the native runtime`,
            value.span.start
          );
        }
        if (callee.value === "AbortController") this.usedShims.add("AbortController");
        this.markShim(callee.value);
        const args = callArguments(value).map((argument) => this.lowerExpr(env, argument)).join(", ");
        return `(new ${callee.value}(${args}))`;
      }
      case "UpdateExpression": {
        const argument = unwrapTs(value.argument);
        const operator = String(value.operator);
        const delta = operator === "++" ? 1 : -1;
        const prefix = value.prefix === true;
        if (isIdentifier(argument)) {
          const name = argument.value;
          const key = this.keyOf(env, name);
          const letSlot = env.letSlots?.get(key);
          if (letSlot !== void 0) {
            const next = `ctx.local(${letSlot.slot}) + (${delta})`;
            if (prefix) return `ctx.setLocal(${letSlot.slot}, ${next})`;
            return `(function () { var __old = ctx.local(${letSlot.slot}); ctx.setLocal(${letSlot.slot}, __old + (${delta})); return __old; })()`;
          }
          if (env.jsLocals.has(name) || env.jsLocals.has(key)) {
            return prefix ? `(${operator}${name})` : `(${name}${operator})`;
          }
          const ref = env.refs.get(key);
          if (ref !== void 0) return this.refIncrementCode(ref.slot, "current", delta, prefix);
        }
        if (argument.type === "MemberExpression") {
          const object = unwrapTs(argument.object);
          const property = propertyName(argument);
          const ref = isIdentifier(object) ? env.refs.get(this.keyOf(env, object.value)) : void 0;
          if (ref !== void 0 && property !== void 0) return this.refIncrementCode(ref.slot, property, delta, prefix);
        }
        const target = this.lowerExpr(env, argument);
        const updated = `(${target} = ${target} + (${delta}))`;
        return prefix ? updated : `(${updated}, ${target} - (${delta}))`;
      }
      case "AwaitExpression":
        this.notes.push("await lowered to its value (native bridge calls are synchronous; promise rejections become throws)");
        this.noteApproximation("await-sync", "await lowered to its value (native bridge calls are synchronous)");
        return this.lowerExpr(env, value.argument);
      case "SequenceExpression":
      case "TaggedTemplateExpression":
        throw env.module.source.error(`expression '${value.type}' is not lowered (ES5 render subset)`, value.span.start);
      default:
        throw env.module.source.error(`expression '${value.type}' is not supported by the render lowering`, value.span.start);
    }
  }
  /**
   * Lower `a?.b` / `f?.()` / `a?.b?.c` to ES5 guards. Each link is evaluated
   * through a function parameter so the receiver is not evaluated twice.
   */
  lowerOptionalChain(env, node) {
    const base = unwrapTs(node.base);
    if (base.type === "MemberExpression") {
      const object = this.lowerExpr(env, base.object);
      const propertyWrapper = base.property?.type === "Computed";
      const computed = base.computed === true || propertyWrapper;
      if (computed) {
        const propertyNode = propertyWrapper ? base.property.expression : base.property;
        if (!isNode(propertyNode)) {
          throw env.module.source.error("optional computed access needs an expression", base.span.start);
        }
        const property = this.lowerExpr(env, propertyNode);
        return `(function (o) { return o == null ? void 0 : o[${property}]; })(${object})`;
      }
      const name = propertyName(base);
      if (name === void 0) throw env.module.source.error("unsupported optional member access", base.span.start);
      return `(function (o) { return o == null ? void 0 : o.${name}; })(${object})`;
    }
    if (base.type === "CallExpression") {
      const args = callArguments(base).map((argument) => this.lowerExpr(env, argument)).join(", ");
      const calleeNode = unwrapTs(base.callee);
      if (calleeNode.type === "MemberExpression") {
        const method = propertyName(calleeNode);
        const receiver = calleeNode.computed === true ? void 0 : this.lowerExpr(env, calleeNode.object);
        if (method !== void 0 && receiver !== void 0) {
          return `(function (o) { return o == null ? void 0 : o.${method}(${args}); })(${receiver})`;
        }
      }
      const callee = this.lowerExpr(env, base.callee);
      return `(function (f) { return f == null ? void 0 : f(${args}); })(${callee})`;
    }
    return `(function (v) { return v == null ? void 0 : v; })(${this.lowerExpr(env, base)})`;
  }
  /** Storage key for a source name (custom-hook inlining renames its locals). */
  keyOf(env, name) {
    return env.alias.get(name) ?? name;
  }
  lowerIdentifier(env, node) {
    const name = String(node.value ?? "");
    const key = this.keyOf(env, name);
    const binding = env.paramBindings.get(name);
    if (binding !== void 0) return binding;
    if (env.eventParam !== null && env.eventParam === name) return env.eventValueExpr;
    if (env.jsLocals.has(name)) return name;
    const propName = env.propsNames.get(name);
    if (propName !== void 0) {
      if (propName === "t") return "ctx.t";
      return `ctx.props.${propName}`;
    }
    if (name === "props" && env.propsParam !== null) return "ctx.props";
    if (env.states.has(key)) return `ctx.state(${env.states.get(key).slot})`;
    const setter = env.setters.get(key);
    if (setter !== void 0) return setter.callbackSlot === void 0 ? `function (__value) { return ctx.setState(${setter.slot}, __value); }` : `ctx.state(${setter.callbackSlot}).current.callback`;
    if (env.refs.has(key)) return `ctx.state(${env.refs.get(key).slot})`;
    if (env.contexts.has(key)) throw env.module.source.error(`context value '${name}' cannot be read in v0`, node.span.start);
    const memo = env.memos.get(key);
    if (memo !== void 0) return this.lowerExpr(env, memo.body);
    const codeLocal = env.codeLocals.get(key);
    if (codeLocal !== void 0) return codeLocal;
    const local = env.locals.get(key);
    if (local !== void 0) {
      const init = unwrapTs(local.init);
      if (isFunctionNode(init)) return this.lowerFunctionValueGuarded(env, init, name, node.span.start);
      return this.lowerExpr(env, local.init);
    }
    if (env.itemNames !== null) {
      if (name === env.itemNames.item) return "ctx.item";
      if (name === env.itemNames.index) return "ctx.index";
    }
    const itemBinding = env.itemBindings?.get(this.keyOf(env, name));
    if (itemBinding !== void 0) return itemBinding;
    const moduleVar = this.moduleVarFor(env.module, name);
    if (moduleVar !== void 0) return `globalThis.__npv[${JSON.stringify(moduleVar)}]`;
    const cls = this.resolveClass(env.module, name);
    if (cls !== void 0) {
      this.classCode(cls);
      return this.loweredClassReference(cls);
    }
    const moduleConst = this.lowerModuleConst(env.module, name, node.span.start);
    if (moduleConst !== void 0) return moduleConst;
    const fn = this.resolveLocalFunction(env.module, name);
    if (fn !== void 0) return this.lowerFunctionValueGuarded({ ...env, module: fn.module }, fn.node, name, node.span.start);
    if (GLOBAL_ALLOWLIST.has(name)) {
      if (name === "process") this.usedShims.add("process");
      this.markShim(name);
      return name;
    }
    if (HOST_VALUE_WHITELIST.has(name) || /^(host|owner)[A-Z_]/.test(name)) {
      this.noteApproximation("host-value-dropped", `${this.rel(env.module.file)}: host/owner value '${name}' replaced with undefined`);
      return "undefined";
    }
    throw env.module.source.error(`'${name}' is not a render value (props, state, local const, module const, ctx.t or a global)`, node.span.start);
  }
  /** Record which native-environment stub the generated logic.js needs for a global. */
  markShim(name) {
    if (DOM_GLOBALS.has(name)) this.usedShims.add("dom");
    else if (TIMER_GLOBALS.has(name)) this.usedShims.add("timers");
    else if (OBSERVER_GLOBALS.has(name)) this.usedShims.add("observers");
    else if (name === "Intl") this.usedShims.add("intl");
    else if (name === "URLSearchParams" || name === "URL") this.usedShims.add("url");
    else if (name === "queueMicrotask") this.usedShims.add("microtask");
    else if (name === "matchMedia") this.usedShims.add("matchmedia");
    else if (name === "Temporal") this.usedShims.add("temporal");
  }
  /** Lower a function used as a value, refusing recursion (which has no ES5 closure equivalent here). */
  lowerFunctionValueGuarded(env, fn, name, at) {
    const guardKey = `${env.module.file}#${fn.span.start}`;
    if (this.loweringFunctionValues.has(guardKey)) {
      throw env.module.source.error(
        `function '${name}' is recursive; recursive function values are not lowered in v0`,
        at
      );
    }
    this.loweringFunctionValues.add(guardKey);
    try {
      return `(${this.lowerFunctionValue(env, fn)})`;
    } finally {
      this.loweringFunctionValues.delete(guardKey);
    }
  }
  // --------------------------------------------------------------- classes
  loweredClassReference(entry) {
    return `globalThis.__npc[${JSON.stringify(entry.id)}]`;
  }
  resolveClass(module2, name) {
    let resolved = this.resolveExported(module2, name);
    if (resolved === void 0) {
      const binding = this.importBinding(module2, name);
      if (binding !== void 0) {
        const target = this.resolveValueModule(module2, binding);
        if (target !== void 0) resolved = this.resolveExported(target, binding.imported);
      }
    }
    if (resolved === void 0 || resolved.entry.kind !== "class") return void 0;
    const key = `${resolved.module.file}#class#${resolved.entry.node.span.start}`;
    const existing = this.loweredClasses.get(key);
    if (existing !== void 0) return existing;
    const entry = { id: `cls${++this.classCounter}`, module: resolved.module, name, node: resolved.entry.node, deps: [] };
    this.loweredClasses.set(key, entry);
    return entry;
  }
  privateNameFor(env, name) {
    if (env.classId === void 0) throw new CompileError("private class member used outside a lowered class");
    return `__p${env.classId}_${name}`;
  }
  /** A class member key: identifier, private name or literal; computed keys are rejected. */
  classMemberKey(env, keyNode) {
    if (!isNode(keyNode)) throw new CompileError("class member needs a static key");
    if (keyNode.type === "Identifier") return String(keyNode.value);
    if (keyNode.type === "PrivateName") return this.privateNameFor(env, String(keyNode.value));
    if (keyNode.type === "StringLiteral" || keyNode.type === "NumericLiteral") return String(keyNode.value);
    throw env.module.source.error(`class member key '${keyNode.type}' is not lowered`, keyNode.span.start);
  }
  /**
   * Lower one workspace/local class to an ES5 constructor + prototype methods.
   * Constructor fields, parameter properties, `extends` (incl. Error), private
   * members and static members are supported; accessors/static blocks are not.
   */
  classCode(entry) {
    if (entry.code !== void 0) return entry.code;
    if (entry.generating === true) return "";
    entry.generating = true;
    const node = entry.node;
    const module2 = entry.module;
    const members = node.body ?? [];
    const classEnv = {
      ...this.moduleEnv(module2),
      thisCode: "__self",
      classId: entry.id,
      className: entry.name,
      inHandler: true
    };
    const superNode = node.superClass;
    let parentCode = "null";
    let parentIsError = false;
    if (isNode(superNode)) {
      const parentValue = unwrapTs(superNode);
      if (isIdentifier(parentValue) && ["Error", "TypeError", "RangeError"].includes(parentValue.value)) {
        parentCode = parentValue.value;
        parentIsError = true;
      } else if (isIdentifier(parentValue)) {
        const parent = this.resolveClass(module2, parentValue.value);
        if (parent === void 0) {
          throw module2.source.error(`class '${entry.name}' extends '${parentValue.value}', which is not a lowered class`, parentValue.span.start);
        }
        parentCode = this.loweredClassReference(parent);
        entry.deps.push(parent.id);
        this.classCode(parent);
      } else {
        throw module2.source.error(`class '${entry.name}' extends an expression; only a class name or Error is lowered`, parentValue.span.start);
      }
    }
    classEnv.classParent = { code: parentCode, isError: parentIsError };
    const constructor = members.find((member) => member.type === "Constructor");
    const methods = members.filter((member) => member.type === "ClassMethod" || member.type === "PrivateMethod");
    const properties = members.filter((member) => member.type === "ClassProperty" || member.type === "PrivateProperty");
    for (const member of members) {
      if (member.type === "StaticBlock") throw module2.source.error("static blocks are not lowered in classes", member.span.start);
    }
    const functionName = `__cls_${entry.id}`;
    const lines = [];
    lines.push(`globalThis.__npc = globalThis.__npc || {};`);
    lines.push(`(function () {`);
    lines.push(`  var __parent = ${parentCode};`);
    const ctorParams = [];
    const paramProps = [];
    const paramPatterns = [];
    const initLines = [];
    let ctorBody = [];
    let superCallArgs = null;
    let superArgNodes = [];
    if (constructor !== void 0) {
      for (const raw of constructor.params ?? []) {
        let param = unwrapTs(raw);
        if (param.type === "Parameter" && isNode(param.pat)) param = unwrapTs(param.pat);
        if (param.type === "TsParameterProperty") {
          const inner = unwrapTs(param.param);
          if (!isIdentifier(inner)) throw module2.source.error("parameter properties must be identifiers", inner.span.start);
          ctorParams.push(inner.value);
          paramProps.push(`__self.${inner.value} = ${inner.value};`);
          continue;
        }
        if (!isIdentifier(param)) {
          const temp = `__p${ctorParams.length}`;
          ctorParams.push(temp);
          paramPatterns.push({ pattern: param, temp });
          continue;
        }
        ctorParams.push(param.value);
      }
      const body = constructor.body;
      if (isNode(body) && body.type === "BlockStatement") {
        const remaining = [];
        for (const statement of body.stmts ?? []) {
          const expression = statement.type === "ExpressionStatement" ? unwrapTs(statement.expression) : void 0;
          if (superCallArgs === null && expression !== void 0 && expression.type === "CallExpression" && unwrapTs(expression.callee).type === "Super") {
            superCallArgs = [];
            superArgNodes = callArguments(expression);
            continue;
          }
          remaining.push(statement);
        }
        ctorBody = remaining;
      }
    } else {
      if (isNode(superNode)) superCallArgs = ["arguments"];
    }
    if (!isNode(superNode) && superCallArgs !== null) {
      throw module2.source.error(`class '${entry.name}' calls super() but does not extend a class`, node.span.start);
    }
    if (isNode(superNode) && superCallArgs === null) superCallArgs = [];
    const ctorEnv = { ...classEnv, jsLocals: new Set(ctorParams), eventParam: null, inHandler: true };
    for (const entryPattern of paramPatterns) {
      this.destructureParameterLines(ctorEnv, entryPattern.pattern, entryPattern.temp, paramProps);
    }
    if (superCallArgs !== null && superArgNodes.length > 0) {
      superCallArgs = superArgNodes.map((argument) => this.lowerExpr(ctorEnv, argument));
    }
    for (const property of properties) {
      if (property.isStatic === true) continue;
      const key = this.classMemberKey(ctorEnv, property.key);
      const value = property.value;
      const code = isNode(value) ? this.lowerExpr(ctorEnv, value) : "undefined";
      initLines.push(`__self.${key} = ${code};`);
    }
    lines.push(`  function ${functionName}(${ctorParams.join(", ")}) {`);
    lines.push(`    var __self = this;`);
    if (superCallArgs !== null && parentCode !== "null") {
      if (parentIsError) {
        lines.push(superCallArgs.length > 0 ? `    __self.message = ${superCallArgs[0]};` : "");
      } else {
        lines.push(superCallArgs[0] === "arguments" ? `    __parent.apply(__self, arguments);` : `    __parent.call(__self${superCallArgs.length === 0 ? "" : `, ${superCallArgs.join(", ")}`});`);
      }
    }
    for (const line of paramProps) lines.push(`    ${line}`);
    for (const line of initLines) lines.push(`    ${line}`);
    const bodyCode = ctorBody.length === 0 ? "" : this.lowerStatements(ctorEnv, ctorBody, `constructor of ${entry.name}`);
    if (bodyCode !== "") lines.push(indent(bodyCode, 4));
    lines.push(`  }`);
    if (parentCode !== "null") {
      lines.push(`  ${functionName}.prototype = Object.create(__parent.prototype);`);
      lines.push(`  ${functionName}.prototype.constructor = ${functionName};`);
    }
    const accessors = /* @__PURE__ */ new Map();
    for (const method of methods) {
      if (method.kind !== "getter" && method.kind !== "setter") continue;
      const key = this.classMemberKey(classEnv, method.key);
      const isStatic = method.isStatic === true;
      const groupKey = `${isStatic ? "static" : "instance"}:${key}`;
      const group = accessors.get(groupKey) ?? { key, isStatic };
      const fnRecord = method.function;
      const fnNode = fnRecord === void 0 ? void 0 : {
        type: "FunctionExpression",
        span: method.span,
        params: fnRecord.params,
        body: fnRecord.body
      };
      if (fnNode === void 0) throw module2.source.error("malformed class accessor", method.span.start);
      if (method.kind === "getter") group.get = fnNode;
      else group.set = fnNode;
      accessors.set(groupKey, group);
    }
    for (const group of accessors.values()) {
      const accessorCode = (fnNode, params) => {
        const accessorEnv = { ...classEnv, jsLocals: new Set(params === "" ? [] : [params]), eventParam: null, inHandler: true };
        const body = fnNode.body;
        let bodyCode2 = "";
        if (isNode(body) && body.type === "BlockStatement") {
          bodyCode2 = this.lowerStatements(accessorEnv, body.stmts ?? [], `accessor ${entry.name}.${group.key}`);
        } else if (isNode(body)) {
          bodyCode2 = `return ${this.lowerExpr(accessorEnv, body)};`;
        }
        return `function (${params}) {
  var __self = this;
${indent(bodyCode2, 2)}
}`;
      };
      const descriptor = ["configurable: true"];
      if (group.get !== void 0) descriptor.push(`get: ${accessorCode(group.get, "")}`);
      if (group.set !== void 0) descriptor.push(`set: ${accessorCode(group.set, "value")}`);
      const target = group.isStatic ? functionName : `${functionName}.prototype`;
      lines.push(`  Object.defineProperty(${target}, ${JSON.stringify(group.key)}, { ${descriptor.join(", ")} });`);
    }
    for (const method of methods) {
      if (method.kind === "getter" || method.kind === "setter") continue;
      const key = this.classMemberKey(classEnv, method.key);
      const fnRecord = method.function;
      const fn = fnRecord === void 0 ? void 0 : {
        type: "FunctionExpression",
        span: method.span,
        params: fnRecord.params,
        body: fnRecord.body
      };
      if (fn === void 0) throw module2.source.error("malformed class method", method.span.start);
      const params = [];
      for (const raw of functionParams(fn)) {
        const param = unwrapTs(raw);
        if (!isIdentifier(param)) throw module2.source.error("class method parameters must be identifiers", param.span.start);
        params.push(param.value);
      }
      const methodEnv = { ...classEnv, jsLocals: new Set(params), eventParam: null, inHandler: true };
      const body = fn.body;
      let methodBody = "";
      if (isNode(body) && body.type === "BlockStatement") {
        methodBody = this.lowerStatements(methodEnv, body.stmts ?? [], `method ${entry.name}.${key}`);
      } else if (isNode(body)) {
        methodBody = `return ${this.lowerExpr(methodEnv, body)};`;
      }
      const target = method.isStatic === true ? `${functionName}.${key}` : `${functionName}.prototype.${key}`;
      lines.push(`  ${target} = function (${params.join(", ")}) {`);
      lines.push(`    var __self = this;`);
      if (methodBody !== "") lines.push(indent(methodBody, 4));
      lines.push(`  };`);
    }
    for (const property of properties) {
      if (property.isStatic !== true) continue;
      const key = this.classMemberKey(classEnv, property.key);
      const value = property.value;
      const code = isNode(value) ? this.lowerExpr({ ...classEnv, thisCode: functionName }, value) : "undefined";
      lines.push(`  ${functionName}.${key} = ${code};`);
    }
    lines.push(`  globalThis.__npc[${JSON.stringify(entry.id)}] = ${functionName};`);
    lines.push(`})();`);
    entry.code = lines.join("\n");
    entry.generating = false;
    return entry.code;
  }
  /** Storage id for a module-level mutable binding (`let`/`var`), or undefined. */
  moduleVarFor(module2, name) {
    const resolved = this.resolveExported(module2, name);
    if (resolved === void 0) return void 0;
    const entry = resolved.entry;
    if (entry.kind !== "variable") return void 0;
    if (entry.declarationKind !== "let" && entry.declarationKind !== "var") return void 0;
    const key = `${resolved.module.file}#var#${name}`;
    const existing = this.moduleVars.get(key);
    if (existing !== void 0) return existing.id;
    const id = `v${++this.moduleVarCounter}`;
    this.moduleVars.set(key, { id, module: resolved.module, name, init: entry.init });
    return id;
  }
  /** Inline a module-level constant (literal or pure expression) into an expression. */
  lowerModuleConst(module2, name, at) {
    const cacheKey = `${module2.file}#const#${name}`;
    const cached = this.moduleConstCache.get(cacheKey);
    if (cached !== void 0) return cached;
    const declaration = module2.declarations.get(name);
    if (declaration === void 0) {
      const binding = this.importBinding(module2, name);
      if (binding === void 0) return void 0;
      const target = this.resolveValueModule(module2, binding);
      if (target === void 0) return void 0;
      const resolved = this.resolveExported(target, binding.imported);
      if (resolved === void 0 || resolved.entry.kind !== "variable" || resolved.entry.init === null) return void 0;
      const env2 = this.moduleEnv(resolved.module);
      this.moduleConstCache.set(cacheKey, "\0pending");
      const code2 = this.lowerExpr(env2, resolved.entry.init);
      this.moduleConstCache.set(cacheKey, code2);
      return code2;
    }
    if (declaration.kind !== "variable" || declaration.init === null) return void 0;
    const env = this.moduleEnv(module2);
    this.moduleConstCache.set(cacheKey, "\0pending");
    const code = this.lowerExpr(env, declaration.init);
    this.moduleConstCache.set(cacheKey, code);
    void at;
    return code;
  }
  moduleEnv(module2) {
    return {
      module: module2,
      name: "<module>",
      compId: "comp0",
      propsParam: null,
      propsNames: /* @__PURE__ */ new Map(),
      states: /* @__PURE__ */ new Map(),
      setters: /* @__PURE__ */ new Map(),
      refs: /* @__PURE__ */ new Map(),
      memos: /* @__PURE__ */ new Map(),
      contexts: /* @__PURE__ */ new Map(),
      locals: /* @__PURE__ */ new Map(),
      hooks: [],
      slotCount: 0,
      itemNames: null,
      eventParam: null,
      eventValueExpr: "ev",
      inHandler: false,
      jsLocals: /* @__PURE__ */ new Set(),
      codeLocals: /* @__PURE__ */ new Map(),
      jsxLocals: /* @__PURE__ */ new Map(),
      paramBindings: /* @__PURE__ */ new Map(),
      alias: /* @__PURE__ */ new Map(),
      propsAliases: /* @__PURE__ */ new Set(),
      ownerActions: /* @__PURE__ */ new Map()
    };
  }
  /**
   * Lower an inline function *value* (an argument of an array method, a
   * Promise continuation, 鈥? to an ES5 function expression. The body keeps the
   * same ctx lowering as handlers; parameters shadow outer names.
   */
  lowerFunctionValue(env, fn) {
    const params = functionParams(fn);
    const names = [];
    const preamble = [];
    const scoped = { ...env, inHandler: true, effect: false, jsLocals: new Set(env.jsLocals) };
    params.forEach((param, index) => {
      const value = unwrapTs(param);
      if (isIdentifier(value)) {
        names.push(value.value);
        scoped.jsLocals.add(value.value);
        return;
      }
      const temp = `__p${index}`;
      names.push(temp);
      this.destructureParameterLines(scoped, value, temp, preamble);
    });
    const body = fn.body;
    if (!isNode(body)) throw env.module.source.error("inline function needs a body", fn.span.start);
    const prefix = preamble.length === 0 ? "" : `${preamble.join("\n")}
`;
    if (body.type === "BlockStatement") {
      const code = this.lowerStatements(scoped, body.stmts ?? [], "inline function");
      return `function (${names.join(", ")}) {
${indent(prefix + code)}
}`;
    }
    return `function (${names.join(", ")}) {
${indent(`${prefix}return ${this.lowerExpr(scoped, body)};`)}
}`;
  }
  /** Lines binding the names of a destructured parameter from a positional value. */
  destructureParameterLines(env, pattern, code, lines) {
    const value = unwrapTs(pattern);
    if (isIdentifier(value)) {
      env.jsLocals.add(value.value);
      lines.push(`var ${value.value} = ${code};`);
      return;
    }
    if (value.type === "ObjectPattern") {
      for (const property of value.properties ?? []) {
        if (property.type === "AssignmentPatternProperty") {
          const key = property.key;
          const field = isNode(key) && typeof key.value === "string" ? key.value : void 0;
          if (field === void 0) throw env.module.source.error("destructured parameters need static keys", property.span?.start ?? 0);
          env.jsLocals.add(field);
          lines.push(`var ${field} = (${code})[${JSON.stringify(field)}];`);
          continue;
        }
        if (property.type === "KeyValuePatternProperty") {
          const key = property.key;
          const field = isNode(key) && typeof key.value === "string" ? key.value : void 0;
          const local = unwrapTs(property.value);
          if (field === void 0 || !isIdentifier(local)) throw env.module.source.error("destructuring supports {name} / {name: local} #5", property.span?.start ?? 0);
          env.jsLocals.add(local.value);
          lines.push(`var ${local.value} = (${code})[${JSON.stringify(field)}];`);
          continue;
        }
        throw env.module.source.error("unsupported parameter destructuring pattern", property.span?.start ?? 0);
      }
      return;
    }
    if (value.type === "ArrayPattern") {
      const elements = value.elements ?? [];
      elements.forEach((element, index) => {
        if (!isNode(element)) return;
        this.destructureParameterLines(env, element, `(${code})[${index}]`, lines);
      });
      return;
    }
    throw env.module.source.error(`parameter pattern '${value.type}' is not lowered`, value.span.start);
  }
  lowerTemplate(env, node) {
    const quasis = node.quasis ?? [];
    const expressions = node.expressions ?? [];
    let code = "";
    quasis.forEach((quasi, index) => {
      const cooked = quasi.cooked ?? quasi.raw;
      code += ` + ${JSON.stringify(cooked ?? "")}`;
      const expression = expressions[index];
      if (expression !== void 0) code += ` + ${this.lowerExpr(env, expression)}`;
    });
    return `(${code.replace(/^ \+ /, "")})`;
  }
  /** Walk member/optional chains down to the root identifier, if any. */
  rootIdentifierOf(node) {
    let current = unwrapTs(node);
    for (let depth = 0; depth < 16; depth += 1) {
      if (current.type === "MemberExpression") {
        const object = current.object;
        if (!isNode(object)) return void 0;
        current = unwrapTs(object);
        continue;
      }
      if (current.type === "OptionalChaining") {
        const base = current.base;
        if (!isNode(base)) return void 0;
        current = unwrapTs(base);
        continue;
      }
      break;
    }
    return isIdentifier(current) ? current : void 0;
  }
  lowerMember(env, node) {
    if (node.type === "SuperPropExpression") {
      if (env.classParent === void 0) throw env.module.source.error("super used outside a lowered class method", node.span.start);
      const property2 = node.property;
      const name2 = property2?.type === "PrivateName" ? this.privateNameFor(env, String(property2.value)) : isNode(property2) && typeof property2.value === "string" ? String(property2.value) : void 0;
      if (name2 === void 0) throw env.module.source.error("unsupported super member access", node.span.start);
      return `${env.classParent.code}.prototype.${name2}`;
    }
    const object = unwrapTs(node.object);
    const rawProperty = node.property;
    const memberName = rawProperty?.type === "Identifier" ? String(rawProperty.value) : void 0;
    if (memberName === "current" && isIdentifier(object) && env.handleRefs?.has(this.keyOf(env, object.value))) {
      throw env.module.source.error(
        `'${object.value}.current' is not available: element refs are native handles (ctx.ref) with focus/blur/scrollIntoView/rect`,
        node.span.start
      );
    }
    if (object.type === "Super") {
      if (env.classParent === void 0) throw env.module.source.error("super used outside a lowered class method", node.span.start);
      const name2 = rawProperty?.type === "PrivateName" ? this.privateNameFor(env, String(rawProperty.value)) : propertyName(node);
      if (name2 === void 0) throw env.module.source.error("unsupported super member access", node.span.start);
      return `${env.classParent.code}.prototype.${name2}`;
    }
    if (rawProperty?.type === "PrivateName") {
      return `${this.lowerExpr(env, object)}.${this.privateNameFor(env, String(rawProperty.value))}`;
    }
    const computedWrapper = rawProperty?.type === "Computed" ? rawProperty : void 0;
    const property = computedWrapper === void 0 ? rawProperty : computedWrapper.expression;
    const computed = node.computed === true || computedWrapper !== void 0;
    if (isIdentifier(object) && object.value === "props" && env.propsParam !== null && !computed && isNode(property)) {
      const name2 = propertyName(node);
      if (name2 === "t") return "ctx.t";
      if (name2 !== void 0) return `ctx.props.${name2}`;
    }
    if (computed) {
      if (!isNode(property)) throw env.module.source.error("computed member access needs an expression", node.span.start);
      return `${this.lowerExpr(env, object)}[${this.lowerExpr(env, property)}]`;
    }
    const name = propertyName(node);
    if (name === void 0) throw env.module.source.error("unsupported member access", node.span.start);
    if (isIdentifier(object) && object.value === "css") {
      throw env.module.source.error("css.<class> is only lowered in className (one static style per node)", node.span.start);
    }
    if (isIdentifier(object) && env.refs.has(this.keyOf(env, object.value))) {
      return `ctx.state(${env.refs.get(this.keyOf(env, object.value)).slot}).${name}`;
    }
    return `${this.lowerExpr(env, object)}.${name}`;
  }
  lowerCall(env, node) {
    const args = callArguments(node);
    const callee = unwrapTs(node.callee);
    if (callee.type === "Super") {
      throw env.module.source.error("super() is only lowered as the first call of a derived class constructor", callee.span.start);
    }
    if (callee.type === "SuperPropExpression") {
      if (env.classParent === void 0) throw env.module.source.error("super used outside a lowered class method", callee.span.start);
      const property = callee.property;
      const name = property?.type === "PrivateName" ? this.privateNameFor(env, String(property.value)) : isNode(property) && typeof property.value === "string" ? String(property.value) : void 0;
      if (name === void 0) throw env.module.source.error("unsupported super method call", callee.span.start);
      return `${env.classParent.code}.prototype.${name}.call(${env.thisCode ?? "this"}${args.length === 0 ? "" : `, ${args.map((arg) => this.lowerExpr(env, arg)).join(", ")}`})`;
    }
    const injected = this.injectedHookOf(env, node);
    if (injected !== void 0) {
      return this.injectedHookCode(env, injected.name, injected.selector, injected.at, injected.args);
    }
    const storeCall = this.storeSeatCallOf(env, node, args);
    if (storeCall !== void 0) return storeCall;
    if (isIdentifier(callee)) {
      const name = callee.value;
      if (name === "t") return `ctx.t(${args.map((arg) => this.lowerExpr(env, arg)).join(", ")})`;
      const setter = env.setters.get(this.keyOf(env, name));
      if (setter !== void 0) {
        if (!env.inHandler) {
          throw env.module.source.error(`state setter '${name}' is only callable inside an event handler or effect`, callee.span.start);
        }
        if (args.length !== 1) throw env.module.source.error(`state setter '${name}' takes exactly one argument`, callee.span.start);
        return `ctx.setState(${setter.slot}, ${this.lowerExpr(env, args[0])})`;
      }
      const paramCode = env.paramBindings.get(this.keyOf(env, name));
      if (paramCode !== void 0) {
        return `(${paramCode})(${args.map((arg) => this.lowerExpr(env, arg)).join(", ")})`;
      }
      const local = env.locals.get(this.keyOf(env, name));
      if (local !== void 0 && isFunctionNode(unwrapTs(local.init))) {
        return this.inlineLocalFunction(env, unwrapTs(local.init), args, callee.span.start);
      }
      const declaration = env.module.declarations.get(name) ?? env.module.exports.get(name);
      if (declaration !== void 0 && declaration.kind === "function") {
        return this.inlineLocalFunction(env, declaration.node, args, callee.span.start);
      }
      const binding = this.importBinding(env.module, name);
      if (binding !== void 0 && binding.record.specifier !== "react") {
        const target = this.resolveValueModule(env.module, binding);
        if (target !== void 0) {
          const exported = this.resolveExported(target, binding.imported);
          const fn = exported === void 0 ? void 0 : this.functionOfExport(exported, binding.imported);
          if (fn !== void 0) {
            return this.inlineLocalFunction({ ...env, module: fn.module }, fn.node, args, callee.span.start, env);
          }
        }
      }
      if (binding !== void 0 && binding.record.specifier === "react") {
        throw env.module.source.error(`React API '${name}' is not lowered in render expressions`, callee.span.start);
      }
      const ownerCallback = this.ownerCallbackOf(env, callee);
      if (ownerCallback !== void 0) return this.hostCallCode(env, ownerCallback, args, callee.span.start);
      const ownerAction = env.ownerActions.get(this.keyOf(env, name));
      if (ownerAction !== void 0) return this.hostCallMethod(env, ownerAction, args, callee.span.start);
      if (GLOBAL_ALLOWLIST.has(name)) {
        this.markShim(name);
        return `${name}(${args.map((arg) => this.lowerExpr(env, arg)).join(", ")})`;
      }
      if (env.jsLocals.has(name)) {
        return `${name}(${args.map((arg) => this.lowerExpr(env, arg)).join(", ")})`;
      }
      const codeLocalCall = env.codeLocals.get(this.keyOf(env, name));
      if (codeLocalCall !== void 0) {
        return `(${codeLocalCall})(${args.map((arg) => this.lowerExpr(env, arg)).join(", ")})`;
      }
      if (HOST_CALL_WHITELIST.has(name)) {
        this.noteApproximation("host-call-dropped", `${this.rel(env.module.file)}: host/owner call '${name}' replaced with undefined`);
        return "undefined";
      }
      throw env.module.source.error(`function '${name}' is not a lowered helper (t, local pure functions and globals only)`, callee.span.start);
    }
    if (callee.type === "MemberExpression") {
      const object = unwrapTs(callee.object);
      const rawProperty = callee.property;
      if (object.type === "Super") {
        if (env.classParent === void 0) throw env.module.source.error("super used outside a lowered class method", callee.span.start);
        const name = rawProperty?.type === "PrivateName" ? this.privateNameFor(env, String(rawProperty.value)) : propertyName(callee);
        if (name === void 0) throw env.module.source.error("unsupported super method call", callee.span.start);
        return `${env.classParent.code}.prototype.${name}.call(${env.thisCode ?? "this"}${args.length === 0 ? "" : `, ${args.map((arg) => this.lowerExpr(env, arg)).join(", ")}`})`;
      }
      let method = propertyName(callee);
      if (method === void 0 && rawProperty?.type === "PrivateName") {
        method = this.privateNameFor(env, String(rawProperty.value));
      }
      const dataPath = this.ownerPathOf(env, object);
      if (dataPath !== void 0 && dataPath !== "props" && method !== void 0 && ["split", "replace", "replaceAll", "trim", "toLowerCase", "toUpperCase", "slice", "substring", "includes", "startsWith", "endsWith", "map", "filter", "find", "some", "every", "join", "at"].includes(method)) {
        return `${this.lowerExpr(env, object)}.${method}(${args.map((arg) => this.lowerExpr(env, arg)).join(", ")})`;
      }
      const ownerCallback = this.ownerCallbackOf(env, callee);
      if (ownerCallback !== void 0) return this.hostCallCode(env, ownerCallback, args, callee.span.start);
      const ownerPath = this.ownerPathOf(env, callee);
      if (ownerPath === "props.t") {
        return `ctx.t(${args.map((arg) => this.lowerExpr(env, arg)).join(", ")})`;
      }
      if (ownerPath !== void 0 && ownerPath !== "props" && !/^use[A-Z]/.test(method ?? "")) {
        return this.hostCallMethod(env, ownerPath, args, callee.span.start);
      }
      if (isIdentifier(object) && this.isPropsObject(env, object)) {
        if (method === "t") {
          return `ctx.t(${args.map((arg) => this.lowerExpr(env, arg)).join(", ")})`;
        }
        throw env.module.source.error(
          `'${method ?? "<computed>"}' is read from the owner props and called; only direct owner callbacks (props.save(), props.edit()) are bridged`,
          callee.span.start
        );
      }
      if (method === void 0) throw env.module.source.error("computed method calls are not supported", callee.span.start);
      if (isIdentifier(object) && object.value === "Intl") this.usedShims.add("intl");
      const receiver = this.isOwnerCallbackCall(env, object) ? `Promise.resolve(${this.lowerExpr(env, object)})` : this.lowerExpr(env, object);
      return `${receiver}.${method}(${args.map((arg) => this.lowerExpr(env, arg)).join(", ")})`;
    }
    throw env.module.source.error(`call target '${callee.type}' is not lowered`, callee.span.start);
  }
  isOwnerCallbackCall(env, node) {
    const value = unwrapTs(node);
    if (value.type !== "CallExpression") return false;
    return this.ownerCallbackOf(env, unwrapTs(value.callee)) !== void 0;
  }
  inlineLocalFunction(env, fn, args, at, callerEnv = env) {
    const guardKey = `${env.module.file}#${fn.span.start}`;
    if (this.loweringFunctionValues.has(guardKey)) {
      throw env.module.source.error("recursive helper calls are not lowered in v0", at);
    }
    this.loweringFunctionValues.add(guardKey);
    try {
      return this.inlineLocalFunctionBody(env, fn, args, at, callerEnv);
    } finally {
      this.loweringFunctionValues.delete(guardKey);
    }
  }
  inlineLocalFunctionBody(env, fn, args, at, callerEnv) {
    const params = functionParams(fn);
    const bindings = new Map(env.paramBindings);
    const scoped = {
      ...env,
      paramBindings: bindings,
      inHandler: true,
      effect: false,
      jsLocals: new Set(env.jsLocals),
      propsAliases: new Set(env.propsAliases)
    };
    params.forEach((param, index) => {
      const arg = args[index];
      const code = arg === void 0 ? "undefined" : this.lowerExpr(callerEnv, arg);
      this.bindPatternToCode(callerEnv, param, code, bindings);
      const value = unwrapTs(param);
      if (isIdentifier(value) && code === "ctx.props") scoped.propsAliases.add(value.value);
    });
    const expressionBody = functionExpressionBody(fn);
    if (expressionBody !== null) return this.lowerExpr(scoped, expressionBody);
    const body = fn.body;
    if (isNode(body) && body.type === "BlockStatement") {
      const statements = body.stmts ?? [];
      const lowered = this.lowerStatements(scoped, statements, "inlined helper");
      return `(function(){ ${lowered} })()`;
    }
    void at;
    throw env.module.source.error("inlined helper must return an expression", fn.span.start);
  }
  /** `ref.current++` / `++ref.current` as a state-slot update that returns the value. */
  refIncrementCode(slot, property, delta, prefix) {
    const step = delta > 0 ? "+ 1" : "- 1";
    if (prefix) {
      return `(function () { var o = ctx.state(${slot}) || {}; var r = {}; for (var k in o) { r[k] = o[k]; } r.${property} = (r.${property} || 0) ${step}; ctx.setState(${slot}, r); return r.${property}; })()`;
    }
    return `(function () { var o = ctx.state(${slot}) || {}; var v = o.${property} || 0; var r = {}; for (var k in o) { r[k] = o[k]; } r.${property} = v ${step}; ctx.setState(${slot}, r); return v; })()`;
  }
  lowerUnary(env, node) {
    const operator = String(node.operator);
    const argument = unwrapTs(node.argument);
    if (operator === "typeof") return `(typeof ${this.lowerExpr(env, argument)})`;
    if (operator === "void") return `(void ${this.lowerExpr(env, argument)})`;
    return `(${operator}${this.lowerExpr(env, argument)})`;
  }
  lowerObject(env, node) {
    const parts = [];
    for (const property of node.properties ?? []) {
      if (property.type === "SpreadElement" || property.type === "SpreadAssignment") {
        const spread = jsxSpreadExpression(property);
        if (spread === void 0) throw env.module.source.error("spread property needs an expression", property.span?.start ?? 0);
        parts.push(`...${this.lowerExpr(env, spread)}`);
        continue;
      }
      if (property.type === "KeyValueProperty") {
        const key = property.key;
        const keyName = isNode(key) && typeof key.value === "string" ? key.value : void 0;
        if (keyName === void 0) throw env.module.source.error("computed object keys are not supported", property.span?.start ?? 0);
        const propertyValue = unwrapTs(property.value);
        if (propertyValue.type === "JSXElement" || propertyValue.type === "JSXFragment") {
          throw env.module.source.error(`JSX in object property '${keyName}' has no IR representation`, propertyValue.span.start);
        }
        parts.push(`${JSON.stringify(keyName)}: ${this.lowerExpr(env, propertyValue)}`);
        continue;
      }
      if (property.type === "Identifier") {
        parts.push(`${String(property.value)}: ${this.lowerIdentifier(env, property)}`);
        continue;
      }
      throw env.module.source.error(`object property '${property.type}' is not supported`, property.span?.start ?? 0);
    }
    return `{${parts.join(", ")}}`;
  }
  lowerAssignment(env, node) {
    const left = unwrapTs(node.left);
    const operator = String(node.operator);
    const key = isIdentifier(left) ? this.keyOf(env, left.value) : void 0;
    if (key !== void 0) {
      const letSlot = env.letSlots?.get(key);
      if (letSlot !== void 0) {
        const current = `ctx.local(${letSlot.slot})`;
        const value = this.lowerExpr(env, node.right);
        if (operator === "=") return `ctx.setLocal(${letSlot.slot}, ${value})`;
        if (operator === "+=" || operator === "-=") {
          return `ctx.setLocal(${letSlot.slot}, ${current} ${operator.slice(0, 1)} ${value})`;
        }
        throw env.module.source.error(`let assignment operator '${operator}' is not lowered (use =, +=, -=)`, left.span.start);
      }
    }
    if (key !== void 0 && env.jsLocals.has(key)) {
      return `${key} ${operator} ${this.lowerExpr(env, node.right)}`;
    }
    if (key !== void 0 && env.states.has(key)) {
      throw env.module.source.error(`assign to state '${left.value}' directly; use its setter (ctx.setState)`, left.span.start);
    }
    if (key !== void 0) {
      const moduleVar = this.moduleVarFor(env.module, String(left.value));
      if (moduleVar !== void 0) {
        return `globalThis.__npv[${JSON.stringify(moduleVar)}] ${operator} ${this.lowerExpr(env, node.right)}`;
      }
    }
    if (left.type === "MemberExpression") {
      const object = unwrapTs(left.object);
      const rawProperty = left.property;
      const property = rawProperty?.type === "PrivateName" ? this.privateNameFor(env, String(rawProperty.value)) : propertyName(left);
      const refSlot = isIdentifier(object) ? env.refs.get(this.keyOf(env, object.value)) : void 0;
      if (isIdentifier(object) && env.handleRefs?.has(this.keyOf(env, object.value))) {
        throw env.module.source.error(
          `'${object.value}.current' is not available: element refs are native handles (ctx.ref) with no mutable .current`,
          left.span.start
        );
      }
      if (refSlot !== void 0) {
        if (property === void 0) throw env.module.source.error("ref assignment needs a static field name", left.span.start);
        if (operator !== "=" && operator !== "+=" && operator !== "-=") {
          throw env.module.source.error(`ref assignment with operator '${operator}' is not lowered`, left.span.start);
        }
        const value = this.lowerExpr(env, node.right);
        const assignment = operator === "=" ? `r.${property} = ${value}` : `r.${property} = (r.${property} || 0) ${operator.slice(0, 1)} ${value}`;
        return `ctx.setState(${refSlot.slot}, (function (o) { var r = {}; for (var k in (o || {})) { r[k] = o[k]; } ${assignment}; return r; })(ctx.state(${refSlot.slot})))`;
      }
      if (object.type === "ThisExpression") {
        if (property === void 0) throw env.module.source.error("unsupported this member write", left.span.start);
        return `${this.lowerExpr(env, object)}.${property} ${operator} ${this.lowerExpr(env, node.right)}`;
      }
      const root2 = this.rootIdentifierOf(left);
      if (root2 !== void 0) {
        const rootKey = this.keyOf(env, root2.value);
        const localRoot = env.jsLocals.has(root2.value) || env.jsLocals.has(rootKey) || env.codeLocals.has(rootKey) || env.paramBindings.has(root2.value);
        if (localRoot) {
          const objectCode = this.lowerExpr(env, left.object);
          const mutableDraft = env.paramBindings.has(root2.value) && objectCode.startsWith("ctx.props.draft");
          if (mutableDraft || !objectCode.startsWith("ctx.props") && !objectCode.startsWith("ctx.state(")) {
            const computedWrapper = left.property?.type === "Computed";
            const computed = left.computed === true || computedWrapper;
            const propertyNode = computedWrapper ? left.property.expression : left.property;
            let access;
            if (computed) {
              if (!isNode(propertyNode)) throw env.module.source.error("computed member write needs an expression", left.span.start);
              access = `[${this.lowerExpr(env, propertyNode)}]`;
            } else {
              if (property === void 0) throw env.module.source.error("unsupported member write", left.span.start);
              access = `.${property}`;
            }
            return `${objectCode}${access} ${operator} ${this.lowerExpr(env, node.right)}`;
          }
        }
      }
      const nestedRefRoot = object.type === "MemberExpression" ? this.rootIdentifierOf(object) : void 0;
      if (nestedRefRoot !== void 0 && env.refs.has(this.keyOf(env, nestedRefRoot.value))) {
        this.noteApproximation("ref-nested-write", `${this.rel(env.module.file)}: ref.current.<field> write dropped (no DOM)`);
        return "0";
      }
      throw env.module.source.error("assignment to object members is not lowered (only refs and handler/helper locals support member writes)", left.span.start);
    }
    throw env.module.source.error(`assignment to '${left.type}' is not lowered`, left.span.start);
  }
  // --------------------------------------------------------------- handlers
  /** Compile a function body into an `__np.hN(ctx, ev)` handler. */
  compileHandler(env, body, eventParam, label, valueExpr = "ev") {
    const scoped = {
      ...env,
      eventParam,
      eventValueExpr: valueExpr,
      inHandler: true,
      effect: label.startsWith("effect"),
      jsLocals: new Set(env.jsLocals)
    };
    const statements = body.stmts ?? [];
    const code = this.lowerStatements(scoped, statements, label);
    return this.addHandler(`function (ctx, ev, evt2) {
  ${HANDLER_PROLOGUE}
${indent(code)}
}`);
  }
  /**
   * A callback prop whose value is the owner's own callback: the event handler
   * forwards it to the host bridge (`props.save` 鈥?. `onChange` handlers receive
   * the control's `value`; the other mapped events receive no arguments.
   */
  callbackEventHandler(env, prop, eventName, at) {
    const location = env.module.source.location(at);
    this.deferredHostCalls.push({
      method: `props.${prop}`,
      file: this.rel(env.module.file),
      line: location.line
    });
    this.notes.push(`${this.rel(env.module.file)}:${location.line}: callback prop mapped to '${eventName}' -> ctx.hostCall("props.${prop}")`);
    const payload = eventName === "onChange" ? "[ev.value]" : "[]";
    const code = `function (ctx, ev, evt2) {
  ${HANDLER_PROLOGUE}
  if (typeof ctx.props[${JSON.stringify(prop)}] === 'function') return ctx.props[${JSON.stringify(prop)}].apply(ctx.props, ${payload});
  ${this.declaredOwnerCallbacks.has(prop) ? "throw new Error(" + JSON.stringify("declared owner callback is unavailable: " + prop) + ");" : ""}
  var __r = ctx.hostCall(${JSON.stringify(`props.${prop}`)}, JSON.stringify(${payload}));
  try { return JSON.parse(__r); } catch (__e) { return __r; }
}`;
    return this.addHandler(code);
  }
  /** `onEdit={(text) => 鈥` compiles like an onChange handler; `onSave={props.save}` bridges to the host. */
  mappedCallbackHandler(env, rawValue, eventName, at) {
    return this.eventAttributeHandler(env, rawValue, eventName, at);
  }
  /** An event attribute value: inline handler, a local function value (`useCallback`), or an owner callback forwarded through the host bridge. */
  eventAttributeHandler(env, rawValue, eventName, at) {
    if (rawValue.type !== "JSXExpressionContainer") {
      throw env.module.source.error(`event '${eventName}' needs a handler function`, at);
    }
    const expression = rawValue.expression;
    if (!isNode(expression)) throw env.module.source.error(`event '${eventName}' is empty`, at);
    const value = unwrapTs(expression);
    if (isFunctionNode(value)) return this.compileEventAttribute(env, rawValue, at, eventName);
    if (isIdentifier(value) && this.localFunctionNode(env, value.value) !== void 0) {
      return this.compileEventAttribute(env, rawValue, at, eventName);
    }
    if (isIdentifier(value) && env.codeLocals.has(this.keyOf(env, value.value))) {
      const callback = this.lowerIdentifier(env, value);
      return this.addHandler(`function (ctx, ev, evt2) {
  ${HANDLER_PROLOGUE}
  return (${callback})(ev);
}`);
    }
    const owner = this.ownerCallbackOf(env, value);
    if (owner !== void 0) return this.callbackEventHandler(env, owner, eventName, at);
    throw env.module.source.error(
      `event handler '${value.type}' is not lowered (inline function, local function value or owner callback required)`,
      value.span.start
    );
  }
  /** An inline function bound to a local name (`const fn = () => 鈥 or `useCallback`) or a module function. */
  localFunctionNode(env, name) {
    const local = env.locals.get(this.keyOf(env, name));
    if (local !== void 0 && isFunctionNode(unwrapTs(local.init))) return unwrapTs(local.init);
    const declaration = env.module.declarations.get(name);
    if (declaration !== void 0 && declaration.kind === "function") return declaration.node;
    return void 0;
  }
  /** Add the names of every function-scope local (including later declarations) to jsLocals. */
  hoistLocalNames(statements, env) {
    const visit = (node) => {
      if (!isNode(node)) return;
      switch (node.type) {
        case "VariableDeclaration":
          for (const item of node.declarations ?? []) {
            const id = item.id;
            if (!isNode(id)) continue;
            walk(id, (binding) => {
              if (binding.type === "Identifier" && typeof binding.value === "string") env.jsLocals.add(binding.value);
            });
          }
          return;
        case "FunctionDeclaration": {
          const name = node.identifier;
          if (isNode(name) && typeof name.value === "string") env.jsLocals.add(name.value);
          return;
        }
        case "BlockStatement":
          for (const child of node.stmts ?? []) visit(child);
          return;
        case "IfStatement":
          visit(node.consequent);
          visit(node.alternate);
          return;
        case "ForStatement":
        case "ForOfStatement":
        case "ForInStatement":
        case "WhileStatement":
        case "DoWhileStatement":
          visit(node.body);
          return;
        case "TryStatement":
          visit(node.block);
          visit(node.handler);
          visit(node.finalizer);
          return;
        case "CatchClause": {
          const param = node.param;
          if (isNode(param)) {
            walk(param, (binding) => {
              if (binding.type === "Identifier" && typeof binding.value === "string") env.jsLocals.add(binding.value);
            });
          }
          visit(node.body);
          return;
        }
        case "SwitchStatement":
          for (const branch of node.cases ?? []) {
            for (const statement of branch.consequent ?? []) visit(statement);
          }
          return;
        default:
          return;
      }
    };
    for (const statement of statements) visit(statement);
  }
  lowerStatements(env, statements, label) {
    this.hoistLocalNames(statements, env);
    const lines = [];
    for (const statement of statements) {
      switch (statement.type) {
        case "EmptyStatement":
          break;
        case "VariableDeclaration": {
          const kind = String(statement.kind ?? "var") === "const" ? "var" : String(statement.kind ?? "var");
          for (const item of statement.declarations ?? []) {
            const id = unwrapTs(item.id);
            const init = item.init;
            const code = isNode(init) ? this.lowerExpr(env, init) : "undefined";
            if (isIdentifier(id)) {
              env.jsLocals.add(id.value);
              lines.push(`${kind} ${id.value} = ${code};`);
              continue;
            }
            if (id.type === "ObjectPattern" || id.type === "ArrayPattern") {
              const temp = `__d${this.tempCounter++}`;
              lines.push(`var ${temp} = ${code};`);
              if (id.type === "ObjectPattern") {
                for (const property of id.properties ?? []) {
                  if (property.type === "RestElement") {
                    const argument = unwrapTs(property.argument);
                    if (isIdentifier(argument)) {
                      env.jsLocals.add(argument.value);
                      lines.push(`var ${argument.value} = (function (o) { var r = {}; for (var k in o) { r[k] = o[k]; } return r; })(${temp});`);
                      continue;
                    }
                  }
                  if (property.type === "AssignmentPatternProperty") {
                    const key = property.key;
                    const field = isNode(key) && typeof key.value === "string" ? key.value : void 0;
                    if (field === void 0) throw env.module.source.error("destructured handler locals need static names", property.span?.start ?? 0);
                    env.jsLocals.add(field);
                    lines.push(`var ${field} = ${temp}[${JSON.stringify(field)}];`);
                    continue;
                  }
                  if (property.type === "KeyValuePatternProperty") {
                    const key = property.key;
                    const field = isNode(key) && typeof key.value === "string" ? key.value : void 0;
                    const valueNode = unwrapTs(property.value);
                    const local = valueNode.type === "AssignmentPattern" && isNode(valueNode.left) ? unwrapTs(valueNode.left) : valueNode;
                    if (field === void 0 || !isIdentifier(local)) throw env.module.source.error(`destructuring supports {name} / {name: local} #6 (${property.type}/${local.type})`, property.span?.start ?? 0);
                    env.jsLocals.add(local.value);
                    lines.push(`var ${local.value} = ${temp}[${JSON.stringify(field)}];`);
                    continue;
                  }
                  throw env.module.source.error("unsupported destructuring pattern in a handler local", property.span?.start ?? 0);
                }
                continue;
              }
              const elements = id.elements ?? [];
              elements.forEach((element, index) => {
                if (!isNode(element)) return;
                const local = unwrapTs(element);
                if (local.type === "RestElement") {
                  const argument = unwrapTs(local.argument);
                  if (isIdentifier(argument)) {
                    env.jsLocals.add(argument.value);
                    lines.push(`var ${argument.value} = ${temp}.slice(${index});`);
                    return;
                  }
                }
                if (!isIdentifier(local)) throw env.module.source.error("array destructuring supports identifiers only", local.span.start);
                env.jsLocals.add(local.value);
                lines.push(`var ${local.value} = ${temp}[${index}];`);
              });
              continue;
            }
            throw env.module.source.error("handler locals must be identifiers or destructuring patterns", id.span.start);
          }
          break;
        }
        case "SwitchStatement": {
          const discriminant = this.lowerExpr(env, statement.discriminant);
          const cases = statement.cases ?? [];
          const parts = [];
          for (const branch of cases) {
            const test = branch.test;
            const head = isNode(test) ? `case ${this.lowerExpr(env, unwrapTs(test))}:` : "default:";
            const body = this.lowerStatements(env, branch.consequent ?? [], label);
            parts.push(`${head}
${indent(body)}
${indent("break;")}`);
          }
          lines.push(`switch (${discriminant}) {
${parts.join("\n")}
}`);
          break;
        }
        case "ExpressionStatement": {
          const expression = unwrapTs(statement.expression);
          lines.push(`${this.lowerExpr(env, expression)};`);
          break;
        }
        case "IfStatement": {
          const test = this.lowerExpr(env, statement.test);
          const consequent = this.singleStatementBlock(env, statement.consequent, label);
          const alternate = statement.alternate === void 0 || statement.alternate === null ? "" : ` else {
${indent(this.singleStatementBlock(env, statement.alternate, label))}
}`;
          lines.push(`if (${test}) {
${indent(consequent)}
}${alternate}`);
          break;
        }
        case "WhileStatement": {
          const test = this.lowerExpr(env, statement.test);
          const body = this.singleStatementBlock(env, statement.body, label);
          lines.push(`while (${test}) {
${indent(body)}
}`);
          break;
        }
        case "DoWhileStatement": {
          const body = this.singleStatementBlock(env, statement.body, label);
          const test = this.lowerExpr(env, statement.test);
          lines.push(`do {
${indent(body)}
} while (${test});`);
          break;
        }
        case "ForStatement": {
          const init = statement.init;
          let initCode = "";
          if (isNode(init)) {
            if (init.type === "VariableDeclaration") {
              const kind = String(init.kind ?? "var") === "const" ? "var" : String(init.kind ?? "var");
              const parts = [];
              for (const item of init.declarations ?? []) {
                const id = unwrapTs(item.id);
                if (!isIdentifier(id)) throw env.module.source.error("for-loop initializers must be identifiers", id.span.start);
                env.jsLocals.add(id.value);
                const value = isNode(item.init) ? this.lowerExpr(env, item.init) : "undefined";
                parts.push(`${id.value} = ${value}`);
              }
              initCode = `${kind} ${parts.join(", ")}`;
            } else {
              initCode = this.lowerExpr(env, init);
            }
          }
          const test = isNode(statement.test) ? this.lowerExpr(env, statement.test) : "";
          const update = isNode(statement.update) ? this.lowerExpr(env, statement.update) : "";
          const body = this.singleStatementBlock(env, statement.body, label);
          lines.push(`for (${initCode}; ${test}; ${update}) {
${indent(body)}
}`);
          break;
        }
        case "ForOfStatement": {
          const left = unwrapTs(statement.left);
          let name;
          let pattern;
          if (left.type === "VariableDeclaration") {
            const item = (left.declarations ?? [])[0];
            const id = item === void 0 ? void 0 : unwrapTs(item.id);
            if (id !== void 0 && isIdentifier(id)) name = id.value;
            else if (id !== void 0) pattern = id;
          } else if (isIdentifier(left)) {
            name = left.value;
          }
          if (name === void 0 && pattern === void 0) throw env.module.source.error("for...of needs an identifier or destructuring binding", statement.span.start);
          const binding = name ?? `__i${this.tempCounter++}`;
          const bindingLines = [];
          if (pattern !== void 0) this.destructureParameterLines(env, pattern, binding, bindingLines);
          env.jsLocals.add(binding);
          const right = this.lowerExpr(env, statement.right);
          const body = this.singleStatementBlock(env, statement.body, label);
          const prefix = bindingLines.length === 0 ? "" : `${bindingLines.join("\n")}
`;
          lines.push(`for (var ${binding} of ${right}) {
${indent(prefix + body)}
}`);
          break;
        }
        case "ForInStatement": {
          const left = unwrapTs(statement.left);
          let name;
          if (left.type === "VariableDeclaration") {
            const item = (left.declarations ?? [])[0];
            const id = item === void 0 ? void 0 : unwrapTs(item.id);
            if (id !== void 0 && isIdentifier(id)) name = id.value;
          } else if (isIdentifier(left)) {
            name = left.value;
          }
          if (name === void 0) throw env.module.source.error("for...in needs a single identifier binding", statement.span.start);
          env.jsLocals.add(name);
          const right = this.lowerExpr(env, statement.right);
          const body = this.singleStatementBlock(env, statement.body, label);
          lines.push(`for (var ${name} in ${right}) {
${indent(body)}
}`);
          break;
        }
        case "ReturnStatement": {
          const argument = statement.argument;
          const value = isNode(argument) ? this.lowerExpr(env, argument) : "undefined";
          if (env.effect === true) {
            lines.push(
              `var __cleanup = ${value};
if (typeof __cleanup === 'function' && ctx.onCleanup) { ctx.onCleanup(__cleanup); }
return __cleanup;`
            );
          } else {
            lines.push(`return ${value};`);
          }
          break;
        }
        case "ContinueStatement":
          lines.push("continue;");
          break;
        case "BreakStatement":
          lines.push("break;");
          break;
        case "ThrowStatement": {
          const argument = statement.argument;
          lines.push(isNode(argument) ? `throw ${this.lowerExpr(env, argument)};` : "throw undefined;");
          break;
        }
        case "TryStatement": {
          const block = statement.block;
          const tryBody = isNode(block) && block.type === "BlockStatement" ? this.lowerStatements({ ...env, jsLocals: new Set(env.jsLocals) }, block.stmts ?? [], label) : "";
          let catchCode = "";
          const handler = statement.handler;
          if (isNode(handler)) {
            const param = handler.param;
            let binding = "";
            if (isNode(param)) {
              const pattern = unwrapTs(param);
              if (isIdentifier(pattern)) {
                env.jsLocals.add(pattern.value);
                binding = `var ${pattern.value} = __err;
`;
              } else {
                const bindingLines = [];
                this.destructureParameterLines(env, pattern, "__err", bindingLines);
                binding = `${bindingLines.join("\n")}
`;
              }
            }
            const handlerBody = handler.body;
            const body = isNode(handlerBody) && handlerBody.type === "BlockStatement" ? this.lowerStatements({ ...env, jsLocals: new Set(env.jsLocals) }, handlerBody.stmts ?? [], label) : "";
            catchCode = ` catch (__err) {
${indent(binding + body)}
}`;
          }
          let finallyCode = "";
          const finalizer = statement.finalizer;
          if (isNode(finalizer) && finalizer.type === "BlockStatement") {
            const body = this.lowerStatements({ ...env, jsLocals: new Set(env.jsLocals) }, finalizer.stmts ?? [], label);
            finallyCode = ` finally {
${indent(body)}
}`;
          }
          lines.push(`try {
${indent(tryBody)}
}${catchCode}${finallyCode}`);
          break;
        }
        case "FunctionDeclaration": {
          const nameNode = statement.identifier;
          const name = isNode(nameNode) && typeof nameNode.value === "string" ? nameNode.value : void 0;
          if (name === void 0) throw env.module.source.error("function declarations need a name", statement.span.start);
          env.jsLocals.add(name);
          lines.push(`var ${name} = ${this.lowerFunctionValue(env, statement)};`);
          break;
        }
        case "BlockStatement": {
          lines.push(`{
${indent(this.lowerStatements(env, statement.stmts ?? [], label))}
}`);
          break;
        }
        case "TsTypeAliasDeclaration":
        case "TsInterfaceDeclaration":
          break;
        default:
          throw env.module.source.error(`'${statement.type}' is not supported in a ${label} body (ES5, no async/await)`, statement.span.start);
      }
    }
    return lines.join("\n");
  }
  singleStatementBlock(env, node, label) {
    if (!isNode(node)) return "";
    const value = unwrapTs(node);
    if (value.type === "BlockStatement") return this.lowerStatements(env, value.stmts ?? [], label);
    return this.lowerStatements(env, [value], label);
  }
  // ------------------------------------------------------------------- JSX
  compileJsx(env, node) {
    const value = unwrapTs(node);
    if (value.type === "JSXFragment") {
      const children = value.children ?? [];
      const compiled = this.compileJsxChildren(env, children);
      if (compiled.length === 0) {
        throw env.module.source.error("a JSX fragment needs at least one child", value.span.start);
      }
      return compiled.length === 1 ? compiled[0] : this.addNode({ kind: "fragment", children: compiled });
    }
    if (value.type !== "JSXElement") throw env.module.source.error(`expected JSX, got '${value.type}'`, value.span.start);
    const opening = value.opening;
    if (!isNode(opening)) throw env.module.source.error("malformed JSX element", value.span.start);
    const nameNode = opening.name;
    if (!isNode(nameNode)) throw env.module.source.error("malformed JSX element name", value.span.start);
    const name = this.jsxName(nameNode);
    if (name.startsWith("svg") && name !== "svg" && !ELEMENT_TAGS.includes(name)) {
      throw env.module.source.error(`SVG element '${name}' is not lowered (only svg/path/use)`, nameNode.span.start);
    }
    const isIntrinsic = /^[a-z]/.test(name);
    if (!isIntrinsic) return this.compileComponentElement(env, value, opening, name);
    if (!ELEMENT_TAGS.includes(name)) {
      const alias = TAG_ALIASES[name];
      if (alias === void 0) {
        this.unsupportedTags.add(name);
        throw env.module.source.error(`tag '${name}' is not supported (whitelist: ${ELEMENT_TAGS.join(" ")})`, nameNode.span.start);
      }
      const location = env.module.source.location(nameNode.span.start);
      this.tagAliases.push({ from: name, to: alias, file: this.rel(env.module.file), line: location.line });
      this.notes.push(
        `${this.rel(env.module.file)}:${location.line}: tag <${name}> lowered to <${alias}> (no native control of its own; style comes from its class)`
      );
      return this.compileIntrinsicElement(env, value, opening, alias);
    }
    return this.compileIntrinsicElement(env, value, opening, name);
  }
  jsxName(nameNode) {
    if (nameNode.type === "Identifier") return String(nameNode.value);
    if (nameNode.type === "JSXMemberExpression" || nameNode.type === "JSXNamespacedName") {
      throw new CompileError("member/namespaced JSX names are not lowered");
    }
    throw new CompileError(`unsupported JSX name '${nameNode.type}'`);
  }
  compileIntrinsicElement(env, element, opening, tag) {
    const attributes = this.lowerAttributes(env, opening.attributes ?? [], false);
    const children = this.compileJsxChildren(env, element.children ?? []);
    if (tag === "use") {
      const href = attributes.props.href;
      if (typeof href !== "string" || !href.startsWith("#")) {
        throw env.module.source.error('<use> needs a static href="#icon-name" to become an svgUse node', opening.span.start);
      }
      return this.addNode({
        kind: "svgUse",
        icon: href.slice(1),
        ...attributes.styleId === void 0 ? {} : { style: attributes.styleId }
      });
    }
    const props = attributes.props;
    const node = {
      kind: "element",
      tag,
      ...attributes.styleId === void 0 ? {} : { style: attributes.styleId },
      ...attributes.anchorNameExpr === void 0 ? {} : { anchorNameExpr: attributes.anchorNameExpr },
      ...attributes.positionAnchorExpr === void 0 ? {} : { positionAnchorExpr: attributes.positionAnchorExpr },
      ...children.length === 0 ? {} : { children },
      ...Object.keys(attributes.events).length === 0 ? {} : { events: attributes.events },
      ...Object.keys(props).length === 0 ? {} : { props },
      ...attributes.keyValue === void 0 ? {} : { key: attributes.keyValue },
      ...attributes.keyExpr === void 0 ? {} : { keyExpr: attributes.keyExpr },
      ...attributes.refCallback === void 0 ? {} : { refCallback: attributes.refCallback }
    };
    const nodeId = this.addNode(node);
    if (attributes.refRequested) {
      const stored = this.nodes.get(nodeId);
      if (stored !== void 0 && stored.kind === "element") stored.ref = nodeId;
    }
    return nodeId;
  }
  /** True when the component comes from the native primitives package. */
  isPrimitiveComponent(env, name) {
    const binding = this.importBinding(env.module, name);
    return binding !== void 0 && binding.record.specifier.includes("ui-primitives");
  }
  /** Lower a component prop value recursively, allowing `{node}` placeholders. */
  lowerPropsValue(env, node, depth = 0) {
    if (depth > 64) throw env.module.source.error("nested prop value is deeper than 64 levels", node.span.start);
    const value = unwrapTs(node);
    if (isLiteralNode(value)) return literalToProp(value);
    if (isIdentifier(value) && value.value === "undefined") return null;
    if (value.type === "JSXElement" || value.type === "JSXFragment") {
      const id = this.compileJsx(env, value);
      const location = env.module.source.location(value.span.start);
      this.deferredReactNodes.push({ kind: "node", component: env.compId, file: this.rel(env.module.file), line: location.line });
      this.notes.push(`${this.rel(env.module.file)}:${location.line}: nested JSX prop lowered to node ${id}`);
      return { node: id };
    }
    if (value.type === "ObjectExpression") {
      const out = {};
      for (const property of value.properties ?? []) {
        if (property.type === "KeyValueProperty") {
          const key = property.key;
          const keyName = isNode(key) && typeof key.value === "string" ? key.value : void 0;
          if (keyName === void 0) throw env.module.source.error("nested prop keys must be static strings", property.span?.start ?? 0);
          out[keyName] = this.lowerPropsValue(env, property.value, depth + 1);
          continue;
        }
        if (property.type === "Identifier") {
          out[String(property.value)] = { expr: this.addExpr(this.lowerIdentifier(env, property)) };
          continue;
        }
        throw env.module.source.error(`nested prop object property '${property.type}' is not lowered`, property.span?.start ?? 0);
      }
      return out;
    }
    if (value.type === "ArrayExpression") {
      return (value.elements ?? []).map((element) => isNode(element) ? this.lowerPropsValue(env, element, depth + 1) : null);
    }
    return { expr: this.addExpr(this.lowerExpr(env, value)) };
  }
  compileComponentElement(env, element, opening, name) {
    if (name === "Fragment") {
      const binding = this.importBinding(env.module, name);
      if (binding !== void 0 && binding.record.specifier === "react" && binding.imported === "Fragment") {
        const children2 = this.compileJsxChildren(env, element.children ?? []);
        if (children2.length === 0) throw env.module.source.error("Fragment needs at least one child", opening.span.start);
        return children2.length === 1 ? children2[0] : this.addNode({ kind: "fragment", children: children2 });
      }
    }
    const factoryLocal = env.factoryLocals?.get(this.keyOf(env, name));
    if (factoryLocal !== void 0) {
      const attributes2 = this.lowerAttributes(env, opening.attributes ?? [], true, name);
      if (Object.keys(attributes2.events).length > 0 || attributes2.styleId !== void 0) {
        throw env.module.source.error(
          `factory local component '${name}' cannot take events or className at the element; put them on the component's root node`,
          opening.span.start
        );
      }
      const children2 = this.compileJsxChildren(env, element.children ?? []);
      if (children2.length > 0) {
        throw env.module.source.error(`factory local component '${name}' cannot take JSX children`, opening.span.start);
      }
      const node2 = {
        kind: "slot",
        name: `factory:${factoryLocal}`,
        ...Object.keys(attributes2.props).length === 0 ? {} : { props: attributes2.props },
        ...attributes2.spreads.length === 0 ? {} : { spreads: attributes2.spreads },
        ...attributes2.keyValue === void 0 ? {} : { key: attributes2.keyValue },
        ...attributes2.keyExpr === void 0 ? {} : { keyExpr: attributes2.keyExpr }
      };
      return this.addNode(node2);
    }
    const iconName = this.iconPrimitiveName(env.module, name);
    if (iconName !== void 0) {
      const attributes2 = this.lowerAttributes(env, opening.attributes ?? [], false, iconName);
      const children2 = this.compileJsxChildren(env, element.children ?? []);
      if (children2.length > 0) throw env.module.source.error(`icon '${name}' must not have children`, opening.span.start);
      if (Object.keys(attributes2.events).length > 0) {
        throw env.module.source.error(`icon '${name}' cannot take event handlers (svgUse has no events)`, opening.span.start);
      }
      const node2 = {
        kind: "svgUse",
        icon: iconName,
        ...attributes2.styleId === void 0 ? {} : { style: attributes2.styleId },
        ...Object.keys(attributes2.props).length === 0 ? {} : { props: attributes2.props },
        ...attributes2.keyValue === void 0 ? {} : { key: attributes2.keyValue },
        ...attributes2.keyExpr === void 0 ? {} : { keyExpr: attributes2.keyExpr }
      };
      return this.addNode(node2);
    }
    const renderHelper = this.resolveLocalRenderHelper(env, name);
    if (renderHelper !== void 0) {
      const attributes2 = opening.attributes ?? [];
      const children2 = this.compileJsxChildren(env, element.children ?? []);
      if (children2.length > 0) {
        throw env.module.source.error(
          `inline component '${name}' cannot take JSX children (IR v0 has no children prop for inlined functions)`,
          opening.span.start
        );
      }
      const codes = /* @__PURE__ */ new Map();
      for (const attribute of attributes2) {
        const attributeStart = attribute.span?.start ?? opening.span.start;
        if (attribute.type !== "JSXAttribute") {
          throw env.module.source.error(`inline component '${name}' supports only static JSX attributes`, attributeStart);
        }
        const attributeName = isNode(attribute.name) && typeof attribute.name.value === "string" ? String(attribute.name.value) : void 0;
        if (attributeName === void 0) throw env.module.source.error(`inline component '${name}' has an unsupported attribute`, attributeStart);
        const rawValue = attribute.value;
        if (!isNode(rawValue)) {
          codes.set(attributeName, "true");
          continue;
        }
        if (rawValue.type === "StringLiteral") {
          codes.set(attributeName, JSON.stringify(String(rawValue.value ?? "")));
          continue;
        }
        if (rawValue.type !== "JSXExpressionContainer") {
          throw env.module.source.error(`inline component '${name}' attribute '${attributeName}' needs a string or {expression}`, attributeStart);
        }
        const expression = rawValue.expression;
        if (!isNode(expression) || expression.type === "JSXEmptyExpression") {
          throw env.module.source.error(`inline component '${name}' attribute '${attributeName}' is empty`, attributeStart);
        }
        codes.set(attributeName, this.lowerExpr(env, unwrapTs(expression)));
      }
      const params = functionParams(renderHelper.node);
      const bindings = new Map(env.paramBindings);
      const first = params[0] === void 0 ? void 0 : unwrapTs(params[0]);
      if (first !== void 0 && isIdentifier(first)) {
        const entries = [];
        for (const [key, code] of codes) entries.push(`${JSON.stringify(key)}: ${code}`);
        bindings.set(first.value, `({${entries.join(", ")}})`);
      } else if (first !== void 0 && first.type === "ObjectPattern") {
        for (const property of first.properties ?? []) {
          if (property.type === "AssignmentPatternProperty") {
            const key = property.key;
            const propName = isNode(key) && typeof key.value === "string" ? key.value : void 0;
            if (propName === void 0) throw env.module.source.error("inline component destructured keys must be static names", property.span?.start ?? 0);
            const fallback = isNode(property.value) ? this.lowerExpr(env, unwrapTs(property.value)) : "undefined";
            bindings.set(propName, codes.get(propName) ?? fallback);
            continue;
          }
          if (property.type === "KeyValuePatternProperty") {
            const key = property.key;
            const propName = isNode(key) && typeof key.value === "string" ? key.value : void 0;
            const local = unwrapTs(property.value);
            if (propName === void 0 || !isIdentifier(local)) throw env.module.source.error("inline component destructuring supports {name} / {name: local}", property.span?.start ?? 0);
            bindings.set(local.value, codes.get(propName) ?? "undefined");
            continue;
          }
          if (property.type === "RestElement") {
            const argument = unwrapTs(property.argument);
            if (!isIdentifier(argument)) throw env.module.source.error("inline component rest needs an identifier binding", property.span?.start ?? 0);
            const entries = [];
            for (const [key, code] of codes) entries.push(`${JSON.stringify(key)}: ${code}`);
            bindings.set(argument.value, `({${entries.join(", ")}})`);
            continue;
          }
          throw env.module.source.error("inline component destructuring supports only {name} / {name: local}", property.span?.start ?? 0);
        }
      }
      return this.compileFunctionRender(env, renderHelper, bindings, opening.span.start);
    }
    if (env.propsNames.get(name) === "SessionProvider") {
      let target = "undefined";
      let empty;
      for (const attribute of opening.attributes ?? []) {
        if (attribute.type !== "JSXAttribute") throw env.module.source.error("SessionProvider attributes must be explicit", attribute.span.start);
        const key = String(attribute.name.value);
        const value = attribute.value;
        if (key === "key") continue;
        if (key !== "session" && key !== "empty") throw env.module.source.error("unknown SessionProvider attribute " + key, attribute.span.start);
        if (value?.type !== "JSXExpressionContainer" || !isNode(value.expression)) throw env.module.source.error("SessionProvider needs an expression for " + key, attribute.span.start);
        const expression = unwrapTs(value.expression);
        if (key === "session") target = this.lowerExpr(env, expression);
        else {
          if (!isFunctionNode(expression)) throw env.module.source.error("SessionProvider empty needs a render callback", attribute.span.start);
          empty = this.compileFunctionRender(env, { module: env.module, node: expression }, new Map(env.paramBindings), attribute.span.start);
        }
      }
      const content = this.compileJsxChildren(env, element.children ?? []);
      const ready = content.length === 0 ? this.addNode({ kind: "text", value: "" }) : content.length === 1 ? content[0] : this.addNode({ kind: "fragment", children: content });
      return this.addNode({ kind: "sessionArea", expr: this.addExpr("ctx.__sessionArea(" + target + ")"), children: empty === void 0 ? [ready] : [ready, empty] });
    }
    if (/^[A-Z]/.test(name) && env.propsNames.has(name)) {
      const children2 = this.compileJsxChildren(env, element.children ?? []);
      if (children2.length !== 1) {
        throw env.module.source.error(
          `provider component '${name}' must wrap exactly one child so its content can be rendered (IR v0 has no provider node)`,
          opening.span.start
        );
      }
      const location = env.module.source.location(opening.span.start);
      this.providerPassthrough.push({ name, file: this.rel(env.module.file), line: location.line });
      this.notes.push(
        `${this.rel(env.module.file)}:${location.line}: provider '${name}' lowered to its child (React context is not modelled)`
      );
      return children2[0];
    }
    const ref = this.componentFor(env.module, name, opening.span.start, false);
    const primitiveProps = this.isPrimitiveComponent(env, name) && this.options.reactNodeProps === true;
    const attributes = this.lowerAttributes(primitiveProps ? { ...env, allowNodeProps: true } : env, opening.attributes ?? [], true, ref, this.isPrimitiveComponent(env, name));
    const children = this.compileJsxChildren(env, element.children ?? []);
    const node = {
      kind: "component",
      ref,
      ...Object.keys(attributes.props).length === 0 ? {} : { props: attributes.props },
      ...attributes.spreads.length === 0 ? {} : { spreads: attributes.spreads },
      ...children.length === 0 ? {} : { children },
      ...attributes.styleId === void 0 ? {} : { style: attributes.styleId },
      ...attributes.anchorNameExpr === void 0 ? {} : { anchorNameExpr: attributes.anchorNameExpr },
      ...attributes.positionAnchorExpr === void 0 ? {} : { positionAnchorExpr: attributes.positionAnchorExpr },
      ...attributes.refCallback === void 0 ? {} : { refCallback: attributes.refCallback },
      ...Object.keys(attributes.events).length === 0 ? {} : { events: attributes.events },
      ...attributes.keyValue === void 0 ? {} : { key: attributes.keyValue },
      ...attributes.keyExpr === void 0 ? {} : { keyExpr: attributes.keyExpr }
    };
    return this.addNode(node);
  }
  /**
   * `IconChevronDownOutlineRegular` 鈫?`chevron-down-outline-regular`, the name
   * np-primitives uses for `assets/official` artwork. Only primitives icon
   * imports are rewritten; a local component called `IconX` stays a component.
   */
  iconPrimitiveName(module2, localName) {
    const binding = this.importBinding(module2, localName);
    if (binding === void 0 || binding.record.specifier !== "@deepseek-ai/dsh-client-ui-primitives") return void 0;
    const imported = binding.imported;
    if (!/^Icon[A-Z]/.test(imported)) return void 0;
    const stem = imported.slice(4);
    return stem.replace(/([a-z0-9])([A-Z])/g, "$1-$2").replace(/([A-Z]+)([A-Z][a-z])/g, "$1-$2").toLowerCase();
  }
  lowerAttributes(env, attributes, forComponent, componentLabel = "component", nativeRef = false) {
    const props = {};
    const spreads = [];
    const events = {};
    let styleId;
    let anchorNameExpr;
    let positionAnchorExpr;
    let keyValue;
    let keyExpr;
    let refRequested = false;
    let refCallback;
    for (const attribute of attributes) {
      if (attribute.type === "SpreadElement") {
        const spreadAt = attribute.span?.start ?? 0;
        if (!forComponent) {
          const location = env.module.source.location(spreadAt);
          this.notes.push(`${this.rel(env.module.file)}:${location.line}: spread attributes on DOM elements dropped (IR v0 has static props only)`);
          this.noteApproximation("spread-dropped", `${this.rel(env.module.file)}:${location.line}: DOM spread`);
          continue;
        }
        const spread = jsxSpreadExpression(attribute);
        if (spread === void 0) throw env.module.source.error("spread attribute needs an expression", spreadAt);
        spreads.push(this.addExpr(this.lowerExpr(env, spread)));
        continue;
      }
      if (attribute.type === "JSXAttribute") {
        const nameNode = attribute.name;
        if (!isNode(nameNode) || attribute.name === void 0) throw env.module.source.error("malformed JSX attribute", attribute.span.start);
        const attributeName = nameNode.type === "Identifier" ? String(nameNode.value) : String(nameNode.value ?? "");
        const rawValue = attribute.value;
        if (attributeName.startsWith("on")) {
          if (!EVENT_NAMES.includes(attributeName)) {
            const mapped = CALLBACK_PROP_EVENTS[componentLabel]?.[attributeName];
            if (forComponent && mapped !== void 0) {
              if (!isNode(rawValue)) throw env.module.source.error(`callback prop '${attributeName}' needs a handler`, attribute.span.start);
              if (events[mapped] !== void 0) {
                throw env.module.source.error(
                  `both '${attributeName}' and another prop map to event '${mapped}' on '${componentLabel}'; only one handler per node event is supported`,
                  attribute.span.start
                );
              }
              events[mapped] = this.mappedCallbackHandler(env, rawValue, mapped, attribute.span.start);
              continue;
            }
            if (forComponent) {
              const location = env.module.source.location(attribute.span.start);
              this.deferredCallbackProps.push({
                name: attributeName,
                component: componentLabel,
                file: this.rel(env.module.file),
                line: location.line
              });
              this.notes.push(`${this.rel(env.module.file)}:${location.line}: callback prop '${attributeName}' on '${componentLabel}' omitted (no event mapping; recorded in coverage)`);
              continue;
            }
            const droppable = ["onError", "onLoad", "onSubmit", "onInput", "onScroll", "onMouseDown", "onMouseUp", "onMouseEnter", "onMouseLeave", "onPointerDownCapture", "onPointerUpCapture", "onPointerMove", "onPointerDown", "onPointerUp", "onContextMenu", "onFocusCapture", "onBlurCapture", "onKeyDownCapture", "onKeyUp", "onKeyPress", "onWheel", "onDragStart", "onDragOver", "onDrop"];
            if (droppable.includes(attributeName)) {
              const location = env.module.source.location(attribute.span.start);
              this.notes.push(`${this.rel(env.module.file)}:${location.line}: event '${attributeName}' has no native dispatch; dropped (recorded in coverage)`);
              this.noteApproximation("event-dropped", `${this.rel(env.module.file)}:${location.line}: ${attributeName}`);
              continue;
            }
            throw env.module.source.error(
              `event '${attributeName}' is not dispatchable by the native runtime (allowed: ${EVENT_NAMES.join(" ")})`,
              attribute.span.start
            );
          }
          const eventName = attributeName;
          if (!isNode(rawValue)) {
            throw env.module.source.error(`event '${attributeName}' needs a handler function`, attribute.span.start);
          }
          events[eventName] = this.eventAttributeHandler(env, rawValue, eventName, attribute.span.start);
          continue;
        }
        if (attributeName === "className") {
          if (!isNode(rawValue)) throw env.module.source.error("className needs a value", attribute.span.start);
          styleId = this.resolveClassName(env, rawValue, attribute.span.start);
          continue;
        }
        if (attributeName === "style") {
          const expression = isNode(rawValue) && rawValue.type === "JSXExpressionContainer" ? unwrapTs(rawValue.expression) : void 0;
          if (!isNode(expression) || expression.type !== "ObjectExpression") throw env.module.source.error("style supports only an object with anchorName or positionAnchor expressions", attribute.span.start);
          for (const property of expression.properties ?? []) {
            const key = property.type === "KeyValueProperty" ? property.key : property;
            const name = typeof key.value === "string" ? key.value : "";
            if (name !== "anchorName" && name !== "positionAnchor") throw env.module.source.error("style only lowers anchorName and positionAnchor", property.span.start);
            const value = property.type === "KeyValueProperty" ? unwrapTs(property.value) : property;
            const expr = this.addExpr(this.lowerExpr(env, value));
            if (name === "anchorName") anchorNameExpr = expr;
            else positionAnchorExpr = expr;
          }
          continue;
        }
        if (attributeName === "key") {
          if (isNode(rawValue) && rawValue.type === "StringLiteral") {
            keyValue = String(rawValue.value);
            continue;
          }
          if (isNode(rawValue) && rawValue.type === "NumericLiteral") {
            keyValue = String(rawValue.value);
            continue;
          }
          if (isNode(rawValue) && rawValue.type === "JSXExpressionContainer") {
            const expression = rawValue.expression;
            if (isNode(expression) && expression.type !== "JSXEmptyExpression") {
              keyExpr = this.addExpr(this.lowerExpr(env, unwrapTs(expression)));
              continue;
            }
          }
          this.notes.push(
            `${this.rel(env.module.file)}:${env.module.source.location(attribute.span.start).line}: key needs a string literal, number literal or {expression}; omitted and recorded in coverage`
          );
          continue;
        }
        if (attributeName === "ref") {
          if (forComponent && !nativeRef) {
            throw env.module.source.error(
              "ref on a component cannot be sunk to the element it renders at compile time; put ref on the element explicitly",
              attribute.span.start
            );
          }
          if (!isNode(rawValue)) throw env.module.source.error("ref needs a value", attribute.span.start);
          const expression = rawValue.type === "JSXExpressionContainer" ? unwrapTs(rawValue.expression) : unwrapTs(rawValue);
          if (isFunctionNode(expression)) {
            const params = functionParams(expression);
            const paramNode = params[0] === void 0 ? void 0 : unwrapTs(params[0]);
            const paramName = paramNode !== void 0 && isIdentifier(paramNode) ? paramNode.value : "el";
            const body = functionExpressionBody(expression);
            if (body === null) throw env.module.source.error("ref callback needs a body", attribute.span.start);
            refCallback = this.compileHandler(env, body, paramName, "ref callback", "ev.ref");
            continue;
          }
          if (isIdentifier(expression)) {
            if (env.itemNames !== null) {
              throw env.module.source.error("ref inside a list template has no per-item handle in IR v0", attribute.span.start);
            }
            const key = this.keyOf(env, expression.value);
            if (nativeRef) {
              const ref = env.refs.get(key);
              if (ref === void 0) throw env.module.source.error("native primitive ref must be a useRef binding", attribute.span.start);
              refCallback = this.addHandler(`function (ctx, ev) { return ctx.setState(${ref.slot}, { current: ev.mounted === false ? null : ev.ref }); }`);
              continue;
            }
            env.handleRefs ??= /* @__PURE__ */ new Set();
            env.handleRefs.add(key);
            refRequested = true;
            continue;
          }
          throw env.module.source.error("ref must be a callback function or an identifier handle", attribute.span.start);
        }
        const propValue = this.attributeValue(env, rawValue, attribute.span.start, attributeName, forComponent);
        props[attributeName] = propValue;
        continue;
      }
      throw env.module.source.error(`JSX attribute '${attribute.type}' is not supported`, attribute.span.start);
    }
    return {
      props,
      spreads,
      events,
      ...styleId === void 0 ? {} : { styleId },
      ...anchorNameExpr === void 0 ? {} : { anchorNameExpr },
      ...positionAnchorExpr === void 0 ? {} : { positionAnchorExpr },
      ...keyValue === void 0 ? {} : { keyValue },
      ...keyExpr === void 0 ? {} : { keyExpr },
      ...refRequested ? { refRequested: true } : {},
      ...refCallback === void 0 ? {} : { refCallback }
    };
  }
  attributeValue(env, rawValue, at, name, allowNode = false) {
    if (!isNode(rawValue)) return true;
    if (rawValue.type === "StringLiteral") return String(rawValue.value ?? "");
    if (rawValue.type !== "JSXExpressionContainer") {
      throw env.module.source.error(`attribute '${name}' needs a string literal or {expression}`, at);
    }
    const expression = rawValue.expression;
    if (!isNode(expression)) return true;
    if (expression.type === "JSXEmptyExpression") throw env.module.source.error(`attribute '${name}' has an empty expression`, at);
    const value = unwrapTs(expression);
    if (isLiteralNode(value)) return literalToProp(value);
    if (value.type === "JSXElement" || value.type === "JSXFragment") {
      if (!allowNode) {
        throw env.module.source.error(
          `JSX in attribute '${name}' on a DOM element has no IR v0 representation; pass it to a component prop instead`,
          value.span.start
        );
      }
      const nodeId = this.compileJsx(env, value);
      const location = env.module.source.location(at);
      this.deferredReactNodes.push({ kind: "node", component: env.compId, file: this.rel(env.module.file), line: location.line });
      this.notes.push(
        `${this.rel(env.module.file)}:${location.line}: JSX prop '${name}' lowered to node ${nodeId} (runtime materialises it for the primitive)`
      );
      return { node: nodeId };
    }
    if (isIdentifier(value)) {
      const bound = env.jsxLocals.get(this.keyOf(env, value.value));
      if (bound !== void 0) return { node: bound };
    }
    if (env.allowNodeProps === true && (value.type === "ObjectExpression" || value.type === "ArrayExpression")) {
      return this.lowerPropsValue(env, value);
    }
    return { expr: this.addExpr(this.lowerExpr(env, value)) };
  }
  compileEventAttribute(env, rawValue, at, eventName) {
    let fn;
    if (rawValue.type === "JSXExpressionContainer") {
      const expression = rawValue.expression;
      if (!isNode(expression)) throw env.module.source.error("event handler expression is empty", at);
      const value = unwrapTs(expression);
      if (isFunctionNode(value)) fn = value;
      else if (isIdentifier(value)) {
        fn = this.localFunctionNode(env, value.value);
        if (fn === void 0) {
          throw env.module.source.error(`event handler '${value.value}' must be an inline function or a local function declaration`, value.span.start);
        }
      } else {
        throw env.module.source.error(`event handler '${value.type}' is not lowered (inline function required)`, value.span.start);
      }
    } else {
      throw env.module.source.error("event handlers must be written as {() => ...} expressions", at);
    }
    const body = fn.body;
    if (!isNode(body) || body.type !== "BlockStatement") {
      const concise = functionExpressionBody(fn);
      if (concise === null) throw env.module.source.error("event handler needs a block or expression body", fn.span.start);
      const scoped = { ...env, eventParam: null, eventValueExpr: "ev", inHandler: true, jsLocals: new Set(env.jsLocals) };
      const code = this.lowerExpr(scoped, concise);
      return this.addHandler(`function (ctx, ev, evt2) {
  ${HANDLER_PROLOGUE}
  ${code};
}`);
    }
    const params = functionParams(fn);
    const eventParam = params.length > 0 ? this.bindingName(unwrapTs(params[0])) : null;
    const wantsEvent = eventParam === "event" || eventParam === "e" || eventParam === "ev";
    const valueExpr = eventName === "onChange" && eventParam !== null && !wantsEvent ? "ev.value" : "ev";
    return this.compileHandler(env, body, eventParam, "event handler", valueExpr);
  }
  /** Resolve a static `className` expression to one style id (CSS Modules only). */
  resolveClassName(env, rawValue, at) {
    let value = rawValue.type === "JSXExpressionContainer" ? unwrapTs(rawValue.expression) : unwrapTs(rawValue);
    if (value.type === "ConditionalExpression") {
      const consequent = unwrapTs(value.consequent);
      const alternate = value.alternate;
      const isNothing = (node) => node === void 0 || isIdentifier(node) && node.value === "undefined" || node.type === "NullLiteral";
      value = isNothing(consequent) && isNode(alternate) ? unwrapTs(alternate) : consequent;
      this.noteApproximation("className-conditional", `${this.rel(env.module.file)}: conditional className kept its non-empty branch`);
    }
    if ((value.type === "LogicalExpression" || value.type === "BinaryExpression") && ["&&", "||"].includes(String(value.operator))) {
      value = unwrapTs(value.right);
      this.noteApproximation("className-conditional", `${this.rel(env.module.file)}: conditional className kept its class branch`);
    }
    if (value.type === "StringLiteral") {
      throw env.module.source.error(`className "${String(value.value)}" is a global class; only CSS Modules classes (css.x) are lowered`, value.span.start);
    }
    const classes = [];
    if (value.type === "CallExpression") {
      const callee = unwrapTs(value.callee);
      const binding = isIdentifier(callee) ? this.importBinding(env.module, callee.value) : void 0;
      if (isIdentifier(callee) && (binding?.record.specifier === "clsx" || callee.value === "clsx")) {
        const conditional = [];
        const collect = (node, isConditional) => {
          const entry = unwrapTs(node);
          if (entry.type === "MemberExpression") {
            classes.push(this.classReference(env, entry));
            conditional.push(isConditional);
            return;
          }
          if ((entry.type === "LogicalExpression" || entry.type === "BinaryExpression") && ["&&", "||"].includes(String(entry.operator))) {
            collect(entry.right, true);
            return;
          }
          if (entry.type === "ConditionalExpression") {
            collect(entry.consequent, true);
            collect(entry.alternate, true);
            return;
          }
          throw env.module.source.error("clsx() arguments must be css.<class> members (optionally behind && / ternary)", entry.span.start);
        };
        for (const argument of callArguments(value)) collect(argument, false);
        if (conditional.some(Boolean)) {
          this.notes.push(`${this.rel(env.module.file)}: clsx() conditional classes merged unconditionally (IR v0 has one style per node)`);
          this.noteApproximation("clsx-conditional-merge", `${this.rel(env.module.file)}: clsx() conditional classes merged unconditionally`);
        }
      } else {
        throw env.module.source.error("className call is not a css.<class> reference", value.span.start);
      }
    }
    if (classes.length > 0) {
      if (classes.length === 1) {
        const styleId = classes[0].module.classes.get(classes[0].className);
        if (styleId === void 0) {
          this.noteApproximation("unknown-css-class", `${this.rel(env.module.file)}: class '${classes[0].className}' has no rule; empty style`);
          const id = `s${this.styleCounter++}`;
          this.styles.set(id, {});
          this.classNamesByStyle.set(id, /* @__PURE__ */ new Set([classes[0].className]));
          return id;
        }
        return styleId;
      }
      const merged2 = {};
      for (const entry of classes) {
        const styleId = entry.module.classes.get(entry.className);
        if (styleId === void 0) {
          this.noteApproximation("unknown-css-class", `${this.rel(env.module.file)}: class '${entry.className}' has no rule; skipped`);
          continue;
        }
        mergeStyle(merged2, this.styles.get(styleId));
      }
      const composedId2 = `s${this.styleCounter++}`;
      this.styles.set(composedId2, merged2);
      this.classNamesByStyle.set(composedId2, new Set(classes.map((entry) => entry.className)));
      return composedId2;
    }
    if (value.type === "TemplateLiteral") {
      const quasis = value.quasis ?? [];
      const expressions = value.expressions ?? [];
      for (const quasi of quasis) {
        const text = String(quasi.cooked ?? quasi.raw ?? "").trim();
        if (text !== "") {
          throw env.module.source.error(`className template literal contains non-class text '${text}'`, value.span.start);
        }
      }
      for (const expression of expressions) {
        classes.push(this.classReference(env, unwrapTs(expression)));
      }
    } else if (value.type === "Identifier") {
      throw env.module.source.error(`className '${value.value}' must be a css.<class> member or template of them`, at);
    } else {
      classes.push(this.classReference(env, value));
    }
    if (classes.length === 0) throw env.module.source.error("className resolved to no class", at);
    const primary = classes[0];
    if (classes.length === 1) {
      const styleId = primary.module.classes.get(primary.className);
      if (styleId === void 0) {
        this.noteApproximation("unknown-css-class", `${this.rel(env.module.file)}: class '${primary.className}' has no rule; empty style`);
        const id = `s${this.styleCounter++}`;
        this.styles.set(id, {});
        this.classNamesByStyle.set(id, /* @__PURE__ */ new Set([primary.className]));
        return id;
      }
      return styleId;
    }
    const merged = {};
    for (const entry of classes) {
      const styleId = entry.module.classes.get(entry.className);
      if (styleId === void 0) {
        this.noteApproximation("unknown-css-class", `${this.rel(env.module.file)}: class '${entry.className}' has no rule; skipped`);
        continue;
      }
      mergeStyle(merged, this.styles.get(styleId));
    }
    const composedId = `s${this.styleCounter++}`;
    this.styles.set(composedId, merged);
    this.classNamesByStyle.set(composedId, new Set(classes.map((entry) => entry.className)));
    return composedId;
  }
  classReference(env, node) {
    if (node.type !== "MemberExpression") {
      throw env.module.source.error("className supports only css.<class> references", node.span.start);
    }
    const object = unwrapTs(node.object);
    let className = propertyName(node);
    if (className === void 0) {
      const property = node.property;
      const expression = property?.type === "Computed" ? property.expression : property;
      if (isNode(expression)) {
        const value = unwrapTs(expression);
        if (value.type === "StringLiteral" || value.type === "NumericLiteral") {
          className = String(value.value);
        } else if (value.type === "TemplateLiteral" && (value.expressions ?? []).length === 0) {
          const quasis = value.quasis ?? [];
          className = String(quasis[0]?.cooked ?? quasis[0]?.raw ?? "");
        } else {
          try {
            const code = this.lowerExpr(env, value);
            const literal = /^"([^"]*)"$/.exec(code) ?? /^'([^']*)'$/.exec(code);
            if (literal !== null) className = literal[1];
          } catch {
            className = void 0;
          }
        }
      }
    }
    if (!isIdentifier(object) || className === void 0) {
      throw env.module.source.error("className supports only css.<class> references", node.span.start);
    }
    const binding = this.importBinding(env.module, object.value);
    if (binding === void 0 || !binding.record.specifier.endsWith(".module.css")) {
      throw env.module.source.error(`'${object.value}' is not a CSS Modules import`, object.span.start);
    }
    const css = this.cssModuleFor(env.module, binding.record.specifier, object.span.start);
    return { module: css.module, className };
  }
  compileJsxChildren(env, children) {
    const result = [];
    for (const child of children) {
      if (child.type === "JSXText") {
        const text = normalizeJsxText(String(child.value ?? ""));
        if (text !== "") result.push(this.addText(text));
        continue;
      }
      if (child.type === "JSXElement" || child.type === "JSXFragment") {
        result.push(this.compileJsx(env, child));
        continue;
      }
      if (child.type === "JSXExpressionContainer") {
        const expression = child.expression;
        if (!isNode(expression) || expression.type === "JSXEmptyExpression") continue;
        this.compileChildExpression(env, unwrapTs(expression), result);
        continue;
      }
      throw env.module.source.error(`JSX child '${child.type}' is not supported`, child.span.start);
    }
    return result;
  }
  compileChildExpression(env, expression, result) {
    if (expression.type === "NumericLiteral") {
      result.push(this.addText(String(literalValue(expression))));
      return;
    }
    if (expression.type === "TemplateLiteral") {
      const expressions = expression.expressions ?? [];
      if (expressions.length === 0) {
        const quasis = expression.quasis ?? [];
        result.push(this.addText(String(quasis[0]?.cooked ?? quasis[0]?.raw ?? "")));
        return;
      }
      result.push(this.addNode({ kind: "text", expr: this.addExpr(this.lowerExpr(env, expression)) }));
      return;
    }
    if (expression.type === "CallExpression") {
      const callee = unwrapTs(expression.callee);
      if (callee.type === "MemberExpression" && propertyName(callee) === "map") {
        result.push(this.compileList(env, expression, callee));
        return;
      }
    }
    result.push(this.compileRenderValue(env, expression));
  }
  /** Kept for callers that need the old "nothing or element" branch rule. */
  emptyForBranch(env, branch, at) {
    if (branch.type === "NullLiteral") return null;
    if (branch.type === "BooleanLiteral" && branch.value === false) return null;
    if (branch.type === "Identifier" && branch.value === "undefined") return null;
    throw env.module.source.error(
      "a conditional JSX child needs an element or null in each branch (text branches become dynamic text instead)",
      at
    );
  }
  compileList(env, call, callee) {
    const args = callArguments(call);
    let callback = args.length > 0 ? unwrapTs(args[0]) : void 0;
    if (callback !== void 0 && !isFunctionNode(callback) && isIdentifier(callback)) {
      const helper = this.resolveLocalFunction(env.module, callback.value);
      if (helper !== void 0) {
        let candidate = helper.node;
        if (candidate.type === "VariableDeclaration") {
          const declaration = (candidate.declarations ?? [])[0];
          const init = declaration?.init;
          if (isNode(init)) candidate = unwrapTs(init);
        }
        if (isFunctionNode(candidate)) callback = candidate;
      }
    }
    if (callback === void 0 || !isFunctionNode(callback)) {
      const itemsExprFallback = this.lowerExpr(env, callee.object);
      this.noteApproximation("list-callback-dropped", `${this.rel(env.module.file)}: items.map callback could not be inlined; list items render empty`);
      return this.addNode({ kind: "list", expr: this.addList(this.addListCode(itemsExprFallback)), children: [this.addText("")] });
    }
    const params = functionParams(callback);
    if (params.length === 0) throw env.module.source.error("items.map callback needs an item parameter", callback.span.start);
    const first = unwrapTs(params[0]);
    const itemBindings = /* @__PURE__ */ new Map();
    let itemName = "item";
    if (isIdentifier(first)) itemName = first.value;
    else if (first.type === "ArrayPattern") {
      for (const [index, element] of (first.elements ?? []).entries()) {
        if (!isNode(element)) continue;
        const local = unwrapTs(element);
        if (local.type === "RestElement") {
          const argument = unwrapTs(local.argument);
          if (isIdentifier(argument)) itemBindings.set(this.keyOf(env, argument.value), `ctx.item.slice(${index})`);
          continue;
        }
        if (isIdentifier(local)) itemBindings.set(this.keyOf(env, local.value), `ctx.item[${index}]`);
      }
    } else if (first.type === "ObjectPattern") {
      for (const property of first.properties ?? []) {
        if (property.type !== "KeyValuePatternProperty" && property.type !== "Property") continue;
        const key = property.key;
        const value = unwrapTs(property.value);
        if (!isNode(key) || !isIdentifier(value)) continue;
        itemBindings.set(this.keyOf(env, value.value), `ctx.item[${JSON.stringify(String(key.value))}]`);
      }
    } else {
      throw env.module.source.error("items.map callback item must be an identifier or destructuring pattern", first.span.start);
    }
    const indexNode = params[1] === void 0 ? void 0 : unwrapTs(params[1]);
    const indexName = indexNode !== void 0 && isIdentifier(indexNode) ? indexNode.value : "index";
    const body = functionExpressionBody(callback);
    if (body === null) {
      const itemsExprFallback = this.lowerExpr(env, callee.object);
      this.noteApproximation("list-callback-dropped", `${this.rel(env.module.file)}: items.map block-body callback not inlined; list items render empty`);
      return this.addNode({ kind: "list", expr: this.addList(this.addListCode(itemsExprFallback)), children: [this.addText("")] });
    }
    const bodyValue = unwrapTs(body);
    if (bodyValue.type !== "JSXElement" && bodyValue.type !== "JSXFragment") {
      const itemsExprFallback = this.lowerExpr(env, callee.object);
      this.noteApproximation("list-callback-dropped", `${this.rel(env.module.file)}: items.map callback does not return JSX; list items render empty`);
      return this.addNode({ kind: "list", expr: this.addList(this.addListCode(itemsExprFallback)), children: [this.addText("")] });
    }
    const itemsExpr = this.lowerExpr(env, callee.object);
    const itemEnv = { ...env, itemNames: { item: itemName, index: indexName }, itemBindings };
    const itemRoot = this.compileJsx(itemEnv, bodyValue);
    return this.addNode({ kind: "list", expr: this.addList(this.addListCode(itemsExpr)), children: [itemRoot], item: "item", index: "index" });
  }
  addListCode(code) {
    return `function (ctx) { return ${code}; }`;
  }
  // ----------------------------------------------------------------- output
  /**
   * Resolve `currentColor` markers against the color the element inherits.
   *
   * IR v0 styles are per CSS class, not per element, so the inherited color is
   * taken from the nearest styled ancestor in the compiled IR tree; a class with
   * no styled ancestor inherits the host document's text color, which the theme
   * snapshot carries as `--dsw-alias-label-primary`. When the same class is used
   * under ancestors with different colors the style cannot carry both values,
   * so the compile fails at the declaration instead of picking one.
   */
  resolveCurrentColors() {
    const rootColor = this.rootTextColor();
    const usages = /* @__PURE__ */ new Map();
    const parentOf = /* @__PURE__ */ new Map();
    for (const [nodeId, node] of this.nodes) {
      const styleId = node.style;
      if (styleId !== void 0) {
        const list2 = usages.get(styleId) ?? [];
        list2.push(nodeId);
        usages.set(styleId, list2);
      }
      for (const child of node.children ?? []) parentOf.set(child, nodeId);
    }
    for (const [styleId, style] of this.styles) {
      const markers = [];
      collectCurrentColorMarkers(style, markers, true);
      if (markers.length === 0) continue;
      const at = parseCurrentColorMarker(markers[0]) ?? { file: "<style>", line: 1, column: 1 };
      const ownColor = typeof style.color === "string" && !isCurrentColorMarker(style.color) ? style.color : void 0;
      const context = ownColor ?? this.inheritedColorFor(styleId, usages.get(styleId) ?? [], parentOf, rootColor, at);
      replaceCurrentColorMarkers(style, context, false);
      for (const patch of Object.values(style.states ?? {})) {
        if (patch === void 0) continue;
        const patchColor = typeof patch.color === "string" && !isCurrentColorMarker(patch.color) ? patch.color : void 0;
        replaceCurrentColorMarkers(patch, patchColor ?? context, false);
      }
    }
  }
  /** The host document's text color: what a plugin root inherits when no ancestor sets `color`. */
  rootTextColor() {
    try {
      return this.resolver.color("var(--dsw-alias-label-primary)", { file: "<theme>", line: 1, column: 1 });
    } catch {
      return void 0;
    }
  }
  inheritedColorFor(styleId, usages, parentOf, rootColor, at) {
    const resolveOne = (nodeId) => {
      let cursor = parentOf.get(nodeId);
      while (cursor !== void 0) {
        const parentStyleId = this.nodes.get(cursor)?.style;
        if (parentStyleId !== void 0) {
          const parentColor = this.styles.get(parentStyleId)?.color;
          if (typeof parentColor === "string" && !isCurrentColorMarker(parentColor)) return parentColor;
        }
        cursor = parentOf.get(cursor);
      }
      return rootColor;
    };
    const colors = /* @__PURE__ */ new Set();
    for (const nodeId of usages) {
      const color = resolveOne(nodeId);
      if (color === void 0) {
        throw new CompileError(
          "currentColor has no inherited color here: no ancestor style sets color and the theme snapshot has no --dsw-alias-label-primary root text color",
          [at]
        );
      }
      colors.add(color);
    }
    if (colors.size === 0) {
      if (rootColor === void 0) {
        throw new CompileError(
          "currentColor has no inherited color here: the class is never used and the theme snapshot has no --dsw-alias-label-primary root text color",
          [at]
        );
      }
      return rootColor;
    }
    if (colors.size > 1) {
      throw new CompileError(
        `currentColor resolves to different inherited colors (${[...colors].join(", ")}) for class '${this.styleClassNames.get(styleId) ?? styleId}'; set an explicit color on this class`,
        [at]
      );
    }
    return [...colors][0];
  }
  /**
   * Layout constraints the runtime imposes beyond IR schema validation:
   * `position:absolute` targets the direct parent's padding box (not the
   * nearest positioned ancestor), and `display:contents` drops the element's
   * own style box. Fix the direct parent when possible, otherwise fail loudly.
   */
  finalizeLayout() {
    if (this.layoutFinalized) return;
    this.layoutFinalized = true;
    const nodes = this.nodes;
    const parents = /* @__PURE__ */ new Map();
    const link = (parent, children) => {
      if (!Array.isArray(children)) return;
      for (const child of children) if (typeof child === "string") parents.set(child, parent);
    };
    for (const [id, node] of nodes) {
      if ("children" in node) link(id, node.children);
    }
    const transparent = /* @__PURE__ */ new Set(["conditional", "list", "fragment", "slot"]);
    const nearestMaterialParent = (id) => {
      let current = parents.get(id);
      while (current !== void 0) {
        const node = nodes.get(current);
        if (node === void 0) return void 0;
        if (!transparent.has(node.kind)) return current;
        current = parents.get(current);
      }
      return void 0;
    };
    const styleOf = (id) => {
      if (id === void 0) return void 0;
      const node = nodes.get(id);
      if (node === void 0 || node.kind !== "element" || node.style === void 0) return void 0;
      return this.styles.get(node.style);
    };
    const cloneStyle = (style) => {
      const copy = style === void 0 ? {} : structuredClone(style);
      const id = `s${this.styleCounter++}`;
      this.styles.set(id, copy);
      return id;
    };
    const noteOnce = (message) => {
      if (!this.notes.includes(message)) this.notes.push(message);
    };
    for (const [id, node] of nodes) {
      if (node.kind !== "element" || node.style === void 0) continue;
      const style = this.styles.get(node.style);
      if (style?.display !== "contents") continue;
      const childIds = node.children ?? [];
      if (node.events !== void 0 && Object.keys(node.events).length > 0) {
        if (childIds.length !== 1) {
          this.noteApproximation("contents-events-dropped", `${this.pkgName}: display:contents events dropped (${childIds.length} children)`);
          node.events = void 0;
        } else {
          const child2 = nodes.get(childIds[0]);
          if (child2 === void 0 || child2.kind !== "element") {
            throw new CompileError(`display:contents events can only move to a single element child (style ${node.style})`, []);
          }
          child2.events = { ...child2.events ?? {}, ...node.events };
          node.events = void 0;
          noteOnce("display:contents events moved to its single child (runtime drops the contents box)");
        }
      }
      const extras = Object.keys(style).filter((key) => key !== "display");
      if (extras.length === 0) continue;
      if (childIds.length !== 1) {
        throw new CompileError(
          `display:contents node '${this.styleClassNames.get(node.style) ?? node.style}' carries styles but has ${childIds.length} children; move the styles to a child (runtime ignores the contents box)`,
          []
        );
      }
      const child = nodes.get(childIds[0]);
      if (child === void 0 || child.kind !== "element") {
        throw new CompileError(`display:contents styles can only move to a single element child (style ${node.style})`, []);
      }
      const merged = cloneStyle(child.style === void 0 ? void 0 : this.styles.get(child.style));
      const mergedStyle = this.styles.get(merged);
      for (const key of extras) {
        if (mergedStyle[key] === void 0) {
          mergedStyle[key] = structuredClone(style[key]);
        }
      }
      child.style = merged;
      const contentsOnly = { display: "contents" };
      node.style = cloneStyle(contentsOnly);
      noteOnce(`display:contents style dropped its own box; ${extras.join(", ")} moved to its single child`);
      void id;
    }
    const positioned = (style) => style?.position !== void 0 && style.position.kind !== "static";
    for (const [id, node] of nodes) {
      if (node.kind !== "element" || node.style === void 0) continue;
      if (this.styles.get(node.style)?.position?.kind !== "absolute") continue;
      const parentId = nearestMaterialParent(id);
      if (parentId === void 0) {
        throw new CompileError(`position:absolute node '${this.styleClassNames.get(node.style) ?? node.style}' has no IR parent to position against`, []);
      }
      const parentNode = nodes.get(parentId);
      if (parentNode === void 0 || parentNode.kind === "component" || parentNode.kind === "slot") {
        throw new CompileError(
          `position:absolute node '${this.styleClassNames.get(node.style) ?? node.style}' sits at a component boundary; the runtime would position it against the parent component, not the intended ancestor`,
          []
        );
      }
      let ancestor = parentId;
      let positionedAncestor;
      while (ancestor !== void 0) {
        const current = nodes.get(ancestor);
        if (current === void 0 || current.kind === "component") break;
        if (current.kind === "element" && positioned(styleOf(ancestor))) {
          positionedAncestor = ancestor;
          break;
        }
        ancestor = parents.get(ancestor);
      }
      const parentStyle = parentNode.kind === "element" && parentNode.style !== void 0 ? this.styles.get(parentNode.style) : void 0;
      if (positionedAncestor === parentId) continue;
      if (positionedAncestor !== void 0) {
        throw new CompileError(
          `position:absolute node '${this.styleClassNames.get(node.style) ?? node.style}' has containing block '${this.styleClassNames.get(nodes.get(positionedAncestor).style ?? "") ?? positionedAncestor}' above its direct parent; runtime positions against the direct parent, so this layout is not lowered`,
          []
        );
      }
      const relativeStyle = cloneStyle(parentStyle);
      const relative = this.styles.get(relativeStyle);
      relative.position = { kind: "relative" };
      parentNode.style = relativeStyle;
      noteOnce(`added position:relative to the direct parent of an absolute node (runtime containing block is the parent padding box)`);
    }
  }
  categorizeCssNote(note) {
    if (/inline-block/.test(note)) this.noteApproximation("inline-block-to-inline", note);
    if (/display '.*grid'|grid placement/.test(note)) this.noteApproximation("grid-1d-flex", note);
    if (/visibility:/.test(note)) this.noteApproximation("visibility-hidden-opacity", note);
    if (/border[- ]style/.test(note)) this.noteApproximation("border-style-solid", note);
    if (/has no IR v0 field; dropped|lowered to color|background 'none'/.test(note)) this.noteApproximation("css-dropped", note);
    if (/structural pseudo-class/.test(note)) this.noteApproximation("structural-pseudo-ignored", note);
  }
  /** Record a lowering approximation: category, occurrence count, detail samples. */
  noteApproximation(kind, detail) {
    const entry = this.approximations.get(kind) ?? { count: 0, details: /* @__PURE__ */ new Set() };
    entry.count += 1;
    if (entry.details.size < 8) entry.details.add(detail);
    this.approximations.set(kind, entry);
  }
  approximations = /* @__PURE__ */ new Map();
  /**
   * Resolve descendant/child/sibling/attribute/`:global()` selectors against the
   * static IR tree. Matching rules merge into the matched node's style in
   * specificity + source order; a rule matching no node is a compile error.
   */
  applyStructuralSelectors() {
    if (this.structuralRules.length === 0) return;
    const nodes = this.nodes;
    const parents = /* @__PURE__ */ new Map();
    for (const [id, node] of nodes) {
      if ("children" in node && Array.isArray(node.children)) {
        for (const child of node.children) {
          if (typeof child === "string") parents.set(child, id);
        }
      }
    }
    const transparent = /* @__PURE__ */ new Set(["conditional", "list", "fragment", "slot"]);
    const materialParent = (id) => {
      let current = parents.get(id);
      while (current !== void 0) {
        const node = nodes.get(current);
        if (node === void 0) return void 0;
        if (!transparent.has(node.kind)) return current;
        current = parents.get(current);
      }
      return void 0;
    };
    const siblingCache = /* @__PURE__ */ new Map();
    const materialChildren = (id) => {
      const cached = siblingCache.get(id);
      if (cached !== void 0) return cached;
      const out = [];
      const visit = (children) => {
        if (!Array.isArray(children)) return;
        for (const child of children) {
          if (typeof child !== "string") continue;
          const node2 = nodes.get(child);
          if (node2 === void 0) continue;
          if (transparent.has(node2.kind) && "children" in node2) visit(node2.children);
          else out.push(child);
        }
      };
      const node = nodes.get(id);
      if (node !== void 0 && "children" in node) visit(node.children);
      siblingCache.set(id, out);
      return out;
    };
    const classesOf = (id) => {
      const node = nodes.get(id);
      if (node === void 0 || node.kind !== "element" || node.style === void 0) return /* @__PURE__ */ new Set();
      return this.classNamesByStyle.get(node.style) ?? /* @__PURE__ */ new Set();
    };
    const matchCompound = (id, compound) => {
      const node = nodes.get(id);
      if (node === void 0 || node.kind !== "element") return false;
      if (compound.tag !== void 0 && compound.tag !== "*" && node.tag.toLowerCase() !== compound.tag) return false;
      if (compound.classes.length > 0) {
        const names = classesOf(id);
        for (const name of compound.classes) if (!names.has(name)) return false;
      }
      for (const attr of compound.attrs) {
        const value = node.props?.[attr.name];
        if (value === void 0) return false;
        if (attr.op === void 0) continue;
        const text = typeof value === "string" ? value : String(value);
        if (attr.op === "=" && text !== attr.value) return false;
        if (attr.op === "~=" && !text.split(/\s+/).includes(attr.value ?? "")) return false;
        if (attr.op === "^=" && !text.startsWith(attr.value ?? "")) return false;
        if (attr.op === "$=" && !text.endsWith(attr.value ?? "")) return false;
        if (attr.op === "*=" && !text.includes(attr.value ?? "")) return false;
        if (attr.op === "|=" && !(text === attr.value || text.startsWith(`${attr.value}-`))) return false;
      }
      for (const negated of compound.nots) if (matchCompound(id, negated)) return false;
      for (const hasCompound of compound.has) {
        let found = false;
        const visit = (children) => {
          if (found || !Array.isArray(children)) return;
          for (const child of children) {
            if (typeof child !== "string") continue;
            const childNode = nodes.get(child);
            if (childNode === void 0) continue;
            if (childNode.kind === "element" && matchCompound(child, hasCompound)) {
              found = true;
              return;
            }
            if ("children" in childNode) visit(childNode.children);
          }
        };
        const node2 = nodes.get(id);
        if (node2 !== void 0 && "children" in node2) visit(node2.children);
        if (!found) return false;
      }
      if (compound.structural.length > 0) {
        const parent = materialParent(id);
        const siblings = parent === void 0 ? [] : materialChildren(parent);
        const index = siblings.indexOf(id);
        for (const pseudo of compound.structural) {
          if (pseudo.name === "first-child" && index !== 0) return false;
          if (pseudo.name === "last-child" && index !== siblings.length - 1) return false;
          if (pseudo.name === "only-child" && (siblings.length !== 1 || index !== 0)) return false;
          if (pseudo.name === "nth-child" && !nthMatches(pseudo.arg ?? "", index)) return false;
          if (pseudo.name === "empty") {
            const children = node.kind === "element" ? node.children ?? [] : [];
            const hasContent = children.some((child) => {
              const childNode = nodes.get(child);
              return childNode !== void 0 && !(childNode.kind === "text" && String(childNode.value ?? "").trim() === "");
            });
            if (hasContent) return false;
          }
        }
      }
      for (const name of compound.pseudos) {
        if (!["hover", "focus", "focus-visible", "active", "disabled"].includes(name)) return false;
      }
      return true;
    };
    const matchStep = (id, steps, index, ancestorOnly = false) => {
      const step = steps[index];
      if (!matchCompound(id, step.compound)) return false;
      if (index === 0) return true;
      const combinator = step.combinator;
      if (combinator === ">") {
        const parent = materialParent(id);
        return parent !== void 0 && matchStep(parent, steps, index - 1);
      }
      if (combinator === " ") {
        let ancestor = materialParent(id);
        while (ancestor !== void 0) {
          if (matchStep(ancestor, steps, index - 1)) return true;
          ancestor = materialParent(ancestor);
        }
        return false;
      }
      if (combinator === "+" || combinator === "~") {
        const parent = materialParent(id);
        if (parent === void 0) return false;
        const siblings = materialChildren(parent);
        const position = siblings.indexOf(id);
        if (position <= 0) return false;
        if (combinator === "+") return matchStep(siblings[position - 1], steps, index - 1);
        for (let previous = position - 1; previous >= 0; previous -= 1) {
          if (matchStep(siblings[previous], steps, index - 1)) return true;
        }
        return false;
      }
      void ancestorOnly;
      return false;
    };
    const annotated = this.structuralRules.map((rule2) => {
      const cleaned = stripGlobal(rule2.selector);
      const global = cleaned !== rule2.selector;
      return { rule: rule2, steps: parseSelectorSteps(cleaned), global };
    });
    const matched = /* @__PURE__ */ new Map();
    for (const entry of annotated) {
      const unsupportedSyntax = entry.steps.flatMap((step) => step.compound.unsupported);
      if (unsupportedSyntax.length > 0) {
        throw new CompileError(
          `selector '${entry.rule.selector}' uses unsupported selector syntax ${[...new Set(unsupportedSyntax)].join(", ")}`,
          [{ file: entry.rule.file, line: entry.rule.line, column: entry.rule.column }]
        );
      }
      let count = 0;
      for (const id of nodes.keys()) {
        if (!matchStep(id, entry.steps, entry.steps.length - 1)) continue;
        count += 1;
        const list2 = matched.get(id) ?? [];
        list2.push({ rule: entry.rule, specificity: specificityOf(entry.steps) });
        matched.set(id, list2);
      }
      if (count === 0) {
        this.noteApproximation("unused-selector", `${this.rel(entry.rule.file)}: selector '${entry.rule.selector}' matched no node; skipped`);
        continue;
      }
      if (entry.global) {
        this.notes.push(`selector '${entry.rule.selector}': :global() ancestor condition treated as satisfied (no html root in IR)`);
        this.noteApproximation("global-selector", `:global() treated as satisfied: ${entry.rule.selector}`);
      }
    }
    for (const [id, list2] of matched) {
      const node = nodes.get(id);
      if (node === void 0 || node.kind !== "element") continue;
      const style = this.styles.get(node.style ?? "") === void 0 ? {} : structuredClone(this.styles.get(node.style));
      list2.sort((a, b) => a.specificity - b.specificity || a.rule.order - b.rule.order);
      for (const entry of list2) {
        if (entry.rule.media !== void 0) {
          const media = style.media ??= {};
          const patch = media[entry.rule.media] ?? {};
          mergeStyle(patch, entry.rule.patch);
          media[entry.rule.media] = patch;
        } else if (entry.rule.state !== void 0) {
          const states = style.states ??= {};
          const patch = states[entry.rule.state] ?? {};
          mergeStyle(patch, entry.rule.patch);
          states[entry.rule.state] = patch;
        } else {
          mergeStyle(style, entry.rule.patch);
        }
      }
      const newId = `s${this.styleCounter++}`;
      this.styles.set(newId, style);
      node.style = newId;
    }
    this.noteApproximation(
      "structural-selector",
      `${this.structuralRules.length} structural selector(s) matched over the static IR tree; conditional/list branches treated as simultaneously present`
    );
  }
  layoutFinalized = false;
  compile() {
    this.collectSlots();
    this.resolveCurrentColors();
    const slots = this.slots.map((slot) => ({
      name: slot.name,
      component: slot.component,
      ...slot.id === void 0 ? {} : { id: slot.id },
      ...slot.title === void 0 ? {} : { title: slot.title },
      ...slot.icon === void 0 ? {} : { icon: slot.icon },
      ...slot.order === void 0 ? {} : { order: slot.order },
      ...slot.key === void 0 ? {} : { key: slot.key },
      ...slot.priority === void 0 ? {} : { priority: slot.priority },
      ...slot.select === void 0 ? {} : { select: slot.select },
      ...slot.children === void 0 ? {} : { children: slot.children },
      ...slot.store === void 0 ? {} : { store: slot.store },
      ...slot.locale === void 0 ? {} : { locale: slot.locale },
      ...slot.inject === void 0 ? {} : { inject: slot.inject },
      ...slot.registrant === void 0 ? {} : { registrant: slot.registrant },
      ...slot.label === void 0 ? {} : { label: slot.label },
      ...slot.labelExpr === void 0 ? {} : { labelExpr: slot.labelExpr }
    }));
    const root2 = slots.length > 0 ? this.components.get(slots[0].component).render : void 0;
    this.applyStructuralSelectors();
    this.finalizeLayout();
    const factories = this.factories.flatMap((factory) => factory.slotSpecs === void 0 ? [] : [{
      name: factory.name,
      component: factory.component,
      scope: factory.scope,
      ...factory.locale === void 0 ? {} : { locale: factory.locale },
      slots: factory.slotSpecs
    }]);
    const ir = {
      version: IR_VERSION,
      plugin: {
        name: this.pkgName,
        entry: "logic.js",
        ...root2 === void 0 ? {} : { root: root2 },
        ...this.pluginInject.length === 0 ? {} : { inject: [...this.pluginInject] }
      },
      styles: Object.fromEntries(this.styles),
      components: Object.fromEntries(this.components),
      nodes: Object.fromEntries(this.nodes),
      slots,
      ...factories.length === 0 ? {} : { factories },
      ...Object.keys(this.localeDictionaries).length === 0 ? {} : { locale: this.localeDictionaries },
      ...this.breakpointsByName.size === 0 ? {} : { breakpoints: Object.fromEntries(this.breakpointsByName) }
    };
    const logic = this.emitLogic();
    const logicIds = {
      exprs: new Set(this.exprs.keys()),
      handlers: new Set(this.handlers.keys()),
      lists: new Set(this.lists.keys()),
      selectors: new Set(this.selectors.keys())
    };
    const problems = validate(ir, logicIds);
    if (problems.length > 0) {
      throw new CompileError(`internal IR validation failed:
  - ${problems.join("\n  - ")}`);
    }
    const coverage = this.emitCoverage();
    return { ir, logic, coverage, warnings: [...this.warnings] };
  }
  emitLogic() {
    const functions = [];
    functions.push(`globalThis.__np = globalThis.__np || {};`);
    if (this.usedShims.has("process")) {
      functions.push("// Build-time process.env reads: the native runtime has no build metadata.");
      functions.push(`if (typeof globalThis.process === 'undefined') { globalThis.process = { env: {}, platform: 'native', versions: {} }; }`);
    }
    if (this.usedShims.has("AbortController")) {
      functions.push(`// AbortController stub: native scans are synchronous, so abort() only flips the flag.`);
      functions.push(`if (typeof globalThis.AbortController === 'undefined') {`);
      functions.push(`  globalThis.AbortController = function AbortController() {`);
      functions.push(`    this.signal = { aborted: false, reason: undefined, onabort: null,`);
      functions.push(`      addEventListener: function () {}, removeEventListener: function () {} };`);
      functions.push(`  };`);
      functions.push(`  globalThis.AbortController.prototype.abort = function abort() {`);
      functions.push(`    this.signal.aborted = true;`);
      functions.push(`  };`);
      functions.push(`}`);
    }
    if (this.usedShims.has("dom")) {
      functions.push('// Native environment stub: browser DOM queries answer "no DOM" (see coverage.notes).');
      functions.push(`if (typeof globalThis.document === 'undefined') {`);
      functions.push(`  var __style = {`);
      functions.push(`    getPropertyValue: function () { return ''; }, setProperty: function () {}, removeProperty: function () {},`);
      functions.push(`    getPropertyPriority: function () { return ''; }`);
      functions.push(`  };`);
      functions.push(`  var __el = {`);
      functions.push(`    hasAttribute: function () { return false; }, getAttribute: function () { return null; },`);
      functions.push(`    setAttribute: function () {}, removeAttribute: function () {},`);
      functions.push(`    toggleAttribute: function () { return false; }, hasAttributeNS: function () { return false; },`);
      functions.push(`    addEventListener: function () {}, removeEventListener: function () {},`);
      functions.push(`    closest: function () { return null; }, contains: function () { return false; },`);
      functions.push(`    focus: function () {}, blur: function () {}, click: function () {},`);
      functions.push(`    appendChild: function () {}, removeChild: function () {}, insertBefore: function () {},`);
      functions.push(`    querySelector: function () { return null; }, querySelectorAll: function () { return []; },`);
      functions.push(`    getBoundingClientRect: function () { return { x: 0, y: 0, width: 0, height: 0, top: 0, left: 0, right: 0, bottom: 0 }; },`);
      functions.push(`    style: __style, dataset: {}, textContent: '', className: '', innerText: '', value: '',`);
      functions.push(`    checked: false, disabled: false, parentElement: null, parentNode: null, firstChild: null,`);
      functions.push(`    nextElementSibling: null, children: [], childNodes: [],`);
      functions.push(`    classList: { add: function () {}, remove: function () {}, toggle: function () {}, contains: function () { return false; } }`);
      functions.push(`  };`);
      functions.push(`  var __doc = { documentElement: __el, body: __el, activeElement: null,`);
      functions.push(`    addEventListener: function () {}, removeEventListener: function () {},`);
      functions.push(`    querySelector: function () { return null; }, querySelectorAll: function () { return []; },`);
      functions.push(`    createElement: function () { return __el; }, createElementNS: function () { return __el; },`);
      functions.push(`    createTextNode: function () { return __el; }, getElementById: function () { return null; } };`);
      functions.push(`  globalThis.document = __doc;`);
      functions.push(`  globalThis.window = { innerWidth: 0, innerHeight: 0, devicePixelRatio: 1, document: __doc,`);
      functions.push(`    addEventListener: function () {}, removeEventListener: function () {},`);
      functions.push(`    matchMedia: function () { return { matches: false, addEventListener: function () {}, removeEventListener: function () {}, addListener: function () {}, removeListener: function () {} }; },`);
      functions.push(`    setTimeout: function () { return 0; }, clearTimeout: function () {}, setInterval: function () { return 0; }, clearInterval: function () {},`);
      functions.push(`    location: { href: '', protocol: 'native:', hostname: '' }, getComputedStyle: function () { return __style; } };`);
      functions.push(`  globalThis.getComputedStyle = function () { return __style; };`);
      functions.push(`  globalThis.navigator = { userAgent: '', platform: 'native', maxTouchPoints: 0, language: 'en-US', languages: ['en-US'] };`);
      functions.push(`  globalThis.Element = function Element() {};`);
      functions.push(`  globalThis.HTMLElement = function HTMLElement() {};`);
      functions.push(`  globalThis.Node = function Node() {};`);
      functions.push(`}`);
    }
    if (this.usedShims.has("intl")) {
      functions.push("// Minimal Intl stub: DateTimeFormat/NumberFormat subset, locale fixed to zh-CN or en-US.");
      functions.push("// Differences from ICU are recorded in coverage.notes (no calendars, time zones, or CLDR data).");
      functions.push(`if (typeof globalThis.Intl === 'undefined' || typeof globalThis.Intl.DateTimeFormat === 'undefined') {`);
      functions.push(`  var __pad = function (n) { return (n < 10 ? '0' : '') + n; };`);
      functions.push(`  var __isZh = function (locale) { return typeof locale === 'string' && locale.toLowerCase().indexOf('zh') === 0; };`);
      functions.push(`  var __asDate = function (value) { return value instanceof Date ? value : new Date(value === undefined ? Date.now() : value); };`);
      functions.push(`  var __dateParts = function (date, options) {`);
      functions.push(`    var o = options || {}; var parts = [];`);
      functions.push(`    if (o.year) parts.push({ type: 'year', value: String(date.getFullYear()) });`);
      functions.push(`    if (o.month) parts.push({ type: 'month', value: __pad(date.getMonth() + 1) });`);
      functions.push(`    if (o.day) parts.push({ type: 'day', value: __pad(date.getDate()) });`);
      functions.push(`    if (o.hour) parts.push({ type: 'hour', value: __pad(date.getHours()) });`);
      functions.push(`    if (o.minute) parts.push({ type: 'minute', value: __pad(date.getMinutes()) });`);
      functions.push(`    if (o.second) parts.push({ type: 'second', value: __pad(date.getSeconds()) });`);
      functions.push(`    return parts;`);
      functions.push(`  };`);
      functions.push(`  var DateTimeFormat = function (locale, options) {`);
      functions.push(`    if (!(this instanceof DateTimeFormat)) return new DateTimeFormat(locale, options);`);
      functions.push(`    this.__locale = locale; this.__options = options || {};`);
      functions.push(`  };`);
      functions.push(`  DateTimeFormat.prototype.formatToParts = function (value) { return __dateParts(__asDate(value), this.__options); };`);
      functions.push(`  DateTimeFormat.prototype.format = function (value) {`);
      functions.push(`    var parts = this.formatToParts(value); var zh = __isZh(this.__locale);`);
      functions.push(`    if (this.__options.dateStyle || !this.__options.year && !this.__options.month && !this.__options.day && !this.__options.hour) {`);
      functions.push(`      return __asDate(value).toISOString().slice(0, 10);`);
      functions.push(`    }`);
      functions.push(`    var by = function (type) { for (var i = 0; i < parts.length; i += 1) { if (parts[i].type === type) return parts[i].value; } return undefined; };`);
      functions.push(`    var dateText = zh ? (by('year') || '') + '/' + (by('month') || '') + '/' + (by('day') || '')`);
      functions.push(`      : (by('month') || '') + '/' + (by('day') || '') + '/' + (by('year') || '');`);
      functions.push(`    var timeText = (by('hour') || '00') + ':' + (by('minute') || '00');`);
      functions.push(`    if (by('second') !== undefined) timeText += ':' + by('second');`);
      functions.push(`    var hasDate = by('year') !== undefined || by('month') !== undefined || by('day') !== undefined;`);
      functions.push(`    var hasTime = by('hour') !== undefined || by('minute') !== undefined || by('second') !== undefined;`);
      functions.push(`    if (hasDate && !hasTime) return dateText;`);
      functions.push(`    if (!hasDate && hasTime) return timeText;`);
      functions.push(`    return dateText + ' ' + timeText;`);
      functions.push(`  };`);
      functions.push(`  DateTimeFormat.prototype.formatRange = function (start, end) { return this.format(start) + ' – ' + this.format(end); };`);
      functions.push(`  DateTimeFormat.prototype.resolvedOptions = function () { return { locale: __isZh(this.__locale) ? 'zh-CN' : 'en-US', timeZone: 'local' }; };`);
      functions.push(`  var NumberFormat = function (locale, options) {`);
      functions.push(`    if (!(this instanceof NumberFormat)) return new NumberFormat(locale, options);`);
      functions.push(`    this.__locale = locale; this.__options = options || {};`);
      functions.push(`  };`);
      functions.push(`  NumberFormat.prototype.format = function (value) {`);
      functions.push(`    var o = this.__options; var n = Number(value);`);
      functions.push(`    if (!isFinite(n)) return String(value);`);
      functions.push(`    var digits = o.maximumFractionDigits === undefined ? 3 : o.maximumFractionDigits;`);
      functions.push(`    var minDigits = o.minimumFractionDigits === undefined ? 0 : o.minimumFractionDigits;`);
      functions.push(`    if (o.style === 'percent') n = n * 100;`);
      functions.push(`    var text = n.toFixed(digits);`);
      functions.push(`    var dot = text.indexOf('.');`);
      functions.push(`    if (dot !== -1) { while (text.length - dot - 1 > minDigits && text.charAt(text.length - 1) === '0') text = text.slice(0, -1); }`);
      functions.push(`    if (text.charAt(text.length - 1) === '.') text = text.slice(0, -1);`);
      functions.push(`    var negative = text.charAt(0) === '-'; if (negative) text = text.slice(1);`);
      functions.push(`    var intPart = text; var frac = ''; var point = text.indexOf('.');`);
      functions.push(`    if (point !== -1) { intPart = text.slice(0, point); frac = text.slice(point); }`);
      functions.push(`    var grouped = ''; for (var i = 0; i < intPart.length; i += 1) { grouped += intPart.charAt(i); var left = intPart.length - i - 1; if (left > 0 && left % 3 === 0) grouped += ','; }`);
      functions.push(`    var out = grouped + frac;`);
      functions.push(`    if (o.style === 'percent') out += '%';`);
      functions.push(`    if (o.style === 'currency') out = (o.currency === 'CNY' ? '¥' : '$') + out;`);
      functions.push(`    return (negative ? '-' : '') + out;`);
      functions.push(`  };`);
      functions.push(`  NumberFormat.prototype.formatToParts = function (value) { return [{ type: 'literal', value: this.format(value) }]; };`);
      functions.push(`  NumberFormat.prototype.resolvedOptions = function () { return { locale: __isZh(this.__locale) ? 'zh-CN' : 'en-US' }; };`);
      functions.push(`  var Segmenter = function (locale, options) {`);
      functions.push(`    if (!(this instanceof Segmenter)) return new Segmenter(locale, options);`);
      functions.push(`    this.__granularity = (options || {}).granularity || 'grapheme';`);
      functions.push(`  };`);
      functions.push(`  Segmenter.prototype.segment = function (input) {`);
      functions.push(`    var text = String(input); var out = []; var index = 0;`);
      functions.push(`    if (this.__granularity === 'word') {`);
      functions.push(`      var words = text.match(/\\S+|\\s+/g) || [];`);
      functions.push(`      for (var w = 0; w < words.length; w += 1) { out.push({ segment: words[w], index: index, input: text, isWordLike: !/^\\s+$/.test(words[w]) }); index += words[w].length; }`);
      functions.push(`    } else {`);
      functions.push(`      for (var i = 0; i < text.length; i += 1) { out.push({ segment: text.charAt(i), index: i, input: text }); }`);
      functions.push(`    }`);
      functions.push(`    out[Symbol.iterator] = function () { return this.slice()[Symbol.iterator](); };`);
      functions.push(`    return out;`);
      functions.push(`  };`);
      if (this.usedShims.has("intlCollator")) {
        functions.push(`  var Collator = function (locale, options) {`);
        functions.push(`    if (!(this instanceof Collator)) return new Collator(locale, options);`);
        functions.push(`    this.__locale = locale; this.__options = options || {};`);
        functions.push(`  };`);
        functions.push(`  Collator.prototype.compare = function (left, right) {`);
        functions.push(`    var a = String(left === undefined || left === null ? '' : left);`);
        functions.push(`    var b = String(right === undefined || right === null ? '' : right);`);
        functions.push(`    var an = a.toLowerCase(); var bn = b.toLowerCase();`);
        functions.push(`    if (this.__options.numeric) {`);
        functions.push(`      var ax = an.match(/\\d+|\\D+/g) || []; var bx = bn.match(/\\d+|\\D+/g) || [];`);
        functions.push(`      for (var i = 0; i < ax.length && i < bx.length; i += 1) {`);
        functions.push(`        if (/^\\d/.test(ax[i]) && /^\\d/.test(bx[i])) { var d = Number(ax[i]) - Number(bx[i]); if (d !== 0) return d < 0 ? -1 : 1; continue; }`);
        functions.push(`        if (ax[i] !== bx[i]) return ax[i] < bx[i] ? -1 : 1;`);
        functions.push(`      }`);
        functions.push(`      return ax.length === bx.length ? 0 : (ax.length < bx.length ? -1 : 1);`);
        functions.push(`    }`);
        functions.push(`    return an === bn ? 0 : (an < bn ? -1 : 1);`);
        functions.push(`  };`);
        functions.push(`  Collator.prototype.resolvedOptions = function () { return { locale: __isZh(this.__locale) ? 'zh-CN' : 'en-US' }; };`);
      }
      functions.push(`  globalThis.Intl = { DateTimeFormat: DateTimeFormat, NumberFormat: NumberFormat, Segmenter: Segmenter${this.usedShims.has("intlCollator") ? ", Collator: Collator" : ""} };`);
      functions.push(`}`);
    }
    if (this.usedShims.has("timers")) {
      functions.push("// Native runtime has no timer loop: timer registrations are inert (see coverage.notes).");
      functions.push(`if (typeof globalThis.setTimeout === 'undefined') {`);
      functions.push(`  globalThis.setTimeout = function () { return 0; }; globalThis.clearTimeout = function () {};`);
      functions.push(`  globalThis.setInterval = function () { return 0; }; globalThis.clearInterval = function () {};`);
      functions.push(`  globalThis.requestAnimationFrame = function () { return 0; }; globalThis.cancelAnimationFrame = function () {};`);
      functions.push(`}`);
    }
    if (this.usedShims.has("microtask")) {
      functions.push("// queueMicrotask runs synchronously in the native runtime.");
      functions.push(`if (typeof globalThis.queueMicrotask === 'undefined') { globalThis.queueMicrotask = function (callback) { callback(); }; }`);
    }
    if (this.usedShims.has("matchmedia")) {
      functions.push("// matchMedia stub: no media query is active at compile time.");
      functions.push(`if (typeof globalThis.matchMedia === 'undefined') {`);
      functions.push(`  globalThis.matchMedia = function (query) { return { matches: false, media: String(query), onchange: null, addEventListener: function () {}, removeEventListener: function () {}, addListener: function () {}, removeListener: function () {} }; };`);
      functions.push(`}`);
      functions.push(`if (globalThis.window !== undefined && typeof globalThis.window.matchMedia === 'undefined') { globalThis.window.matchMedia = globalThis.matchMedia; }`);
    }
    if (this.usedShims.has("observers")) {
      functions.push("// Native runtime has no observation loop: observers never call back (see coverage.notes).");
      functions.push(`if (typeof globalThis.IntersectionObserver === 'undefined') {`);
      functions.push(`  var __observer = function () { this.observe = function () {}; this.unobserve = function () {}; this.disconnect = function () {}; this.takeRecords = function () { return []; }; };`);
      functions.push(`  globalThis.IntersectionObserver = __observer; globalThis.ResizeObserver = __observer; globalThis.MutationObserver = __observer;`);
      functions.push(`}`);
    }
    if (this.usedShims.has("url")) {
      functions.push("// Minimal URLSearchParams shim: query-string subset (get/set/has/append/delete/toString).");
      functions.push(`if (typeof globalThis.URLSearchParams === 'undefined') {`);
      functions.push(`  globalThis.URLSearchParams = function URLSearchParams(init) {`);
      functions.push(`    this.__pairs = [];`);
      functions.push(`    if (typeof init === 'string') {`);
      functions.push(`      var text = init.charAt(0) === '?' ? init.slice(1) : init;`);
      functions.push(`      if (text !== '') {`);
      functions.push(`        var parts = text.split('&');`);
      functions.push(`        for (var i = 0; i < parts.length; i += 1) {`);
      functions.push(`          var eq = parts[i].indexOf('=');`);
      functions.push(`          var key = eq === -1 ? parts[i] : parts[i].slice(0, eq);`);
      functions.push(`          var value = eq === -1 ? '' : parts[i].slice(eq + 1);`);
      functions.push(`          try { this.append(decodeURIComponent(key.replace(/\\+/g, ' ')), decodeURIComponent(value.replace(/\\+/g, ' '))); } catch (e) { this.append(key, value); }`);
      functions.push(`        }`);
      functions.push(`      }`);
      functions.push(`    } else if (init !== undefined && init !== null) {`);
      functions.push(`      for (var p = 0; p < init.length; p += 1) this.append(init[p][0], init[p][1]);`);
      functions.push(`    }`);
      functions.push(`  };`);
      functions.push(`  globalThis.URLSearchParams.prototype.append = function (key, value) { this.__pairs.push([String(key), String(value)]); };`);
      functions.push(`  globalThis.URLSearchParams.prototype.get = function (key) { for (var i = 0; i < this.__pairs.length; i += 1) { if (this.__pairs[i][0] === String(key)) return this.__pairs[i][1]; } return null; };`);
      functions.push(`  globalThis.URLSearchParams.prototype.has = function (key) { return this.get(key) !== null; };`);
      functions.push(`  globalThis.URLSearchParams.prototype.set = function (key, value) { this['delete'](key); this.append(key, value); };`);
      functions.push(`  globalThis.URLSearchParams.prototype['delete'] = function (key) { this.__pairs = this.__pairs.filter(function (pair) { return pair[0] !== String(key); }); };`);
      functions.push(`  globalThis.URLSearchParams.prototype.toString = function () { return this.__pairs.map(function (pair) { return encodeURIComponent(pair[0]) + '=' + encodeURIComponent(pair[1]); }).join('&'); };`);
      functions.push(`}`);
      functions.push(`if (typeof globalThis.URL === 'undefined') {`);
      functions.push(`  globalThis.URL = function URL(value, base) {`);
      functions.push(`    var text = String(value);`);
      functions.push(`    if (base !== undefined) { try { text = new globalThis.URL(base).href.replace(/\\/?$/, '/') + text; } catch (e) {} }`);
      functions.push(`    var match = /^([a-z][a-z0-9+.-]*:)\\/\\/([^/?#]*)([^?#]*)(\\?[^#]*)?(#.*)?$/i.exec(text);`);
      functions.push(`    if (match === null) throw new TypeError('Invalid URL');`);
      functions.push(`    this.protocol = match[1]; this.host = match[2]; this.hostname = match[2].replace(/:\\d+$/, '');`);
      functions.push(`    this.pathname = match[3] || '/'; this.search = match[4] || ''; this.hash = match[5] || '';`);
      functions.push(`    this.origin = this.protocol + '//' + this.host; this.href = text;`);
      functions.push(`    this.searchParams = new globalThis.URLSearchParams(this.search);`);
      functions.push(`  };`);
      functions.push(`  globalThis.URL.canParse = function (value) { try { new globalThis.URL(value); return true; } catch (e) { return false; } };`);
      functions.push(`}`);
    }
    if (this.usedShims.has("textSearch")) {
      functions.push("// TextSearchIndex shim: substring/subsequence matching only (no fuzzysort scoring; see coverage.notes).");
      functions.push(`if (typeof globalThis.__npTextSearchIndex === 'undefined') {`);
      functions.push(`  globalThis.__npTextSearchIndex = function TextSearchIndex(items, keys) {`);
      functions.push(`    this.__items = items; this.__keys = keys;`);
      functions.push(`  };`);
      functions.push(`  globalThis.__npTextSearchIndex.prototype.update = function (items, keys) { return new globalThis.__npTextSearchIndex(items, keys); };`);
      functions.push(`  globalThis.__npTextSearchIndex.prototype.search = function (query) {`);
      functions.push(`    var terms = String(query === undefined ? '' : query).trim().toLowerCase().split(/\\s+/);`);
      functions.push(`    var filtered = [];`);
      functions.push(`    for (var i = 0; i < terms.length; i += 1) { if (terms[i] !== '') filtered.push(terms[i]); }`);
      functions.push(`    if (filtered.length === 0) return this.__items;`);
      functions.push(`    var ranked = [];`);
      functions.push(`    for (var index = 0; index < this.__items.length; index += 1) {`);
      functions.push(`      var keys = this.__keys(this.__items[index]) || {};`);
      functions.push(`      var fuzzy = (keys.fuzzy || []).filter(function (v) { return typeof v === 'string'; }).map(function (v) { return v.toLowerCase(); });`);
      functions.push(`      var substring = (keys.substring || []).filter(function (v) { return typeof v === 'string'; }).map(function (v) { return v.toLowerCase(); });`);
      functions.push(`      var score = 0; var matched = true;`);
      functions.push(`      for (var t = 0; t < filtered.length; t += 1) {`);
      functions.push(`        var term = filtered[t]; var best = 0;`);
      functions.push(`        for (var f = 0; f < fuzzy.length; f += 1) {`);
      functions.push(`          if (fuzzy[f].indexOf(term) === 0) best = Math.max(best, 4);`);
      functions.push(`          else if (fuzzy[f].indexOf(term) !== -1) best = Math.max(best, 3);`);
      functions.push(`          else { var at = 0; var ok = true; for (var c = 0; c < term.length; c += 1) { at = fuzzy[f].indexOf(term.charAt(c), at); if (at === -1) { ok = false; break; } at += 1; } if (ok) best = Math.max(best, 2); }`);
      functions.push(`        }`);
      functions.push(`        for (var s = 0; s < substring.length; s += 1) { if (substring[s].indexOf(term) !== -1) best = Math.max(best, 1); }`);
      functions.push(`        if (best === 0) { matched = false; break; }`);
      functions.push(`        score += best;`);
      functions.push(`      }`);
      functions.push(`      if (matched) ranked.push({ index: index, score: score });`);
      functions.push(`    }`);
      functions.push(`    ranked.sort(function (a, b) { return b.score - a.score || a.index - b.index; });`);
      functions.push(`    var out = []; for (var r = 0; r < ranked.length; r += 1) out.push(this.__items[ranked[r].index]);`);
      functions.push(`    return out;`);
      functions.push(`  };`);
      functions.push(`}`);
    }
    if (this.usedShims.has("temporal")) {
      functions.push("// Temporal shim: UTC-only Instant/PlainDate/PlainDateTime subset (no DST/time-zone database).");
      functions.push(`if (typeof globalThis.Temporal === 'undefined') {`);
      functions.push(`  var __iso = function (date) { return date.toISOString(); };`);
      functions.push(`  var __plainDate = function (year, month, day) {`);
      functions.push(`    if (!(this instanceof __plainDate)) return new __plainDate(year, month, day);`);
      functions.push(`    this.year = year; this.month = month; this.day = day;`);
      functions.push(`  };`);
      functions.push(`  __plainDate.prototype.toString = function () { return String(this.year).padStart(4, '0') + '-' + String(this.month).padStart(2, '0') + '-' + String(this.day).padStart(2, '0'); };`);
      functions.push(`  __plainDate.prototype.equals = function (other) { return other && this.year === other.year && this.month === other.month && this.day === other.day; };`);
      functions.push(`  __plainDate.prototype.toPlainDateTime = function (time) {`);
      functions.push(`    var t = time || {}; return new __plainDateTime(this.year, this.month, this.day, t.hour || 0, t.minute || 0, t.second || 0, 0);`);
      functions.push(`  };`);
      functions.push(`  __plainDate.compare = function (left, right) { if (left.year !== right.year) return left.year < right.year ? -1 : 1; if (left.month !== right.month) return left.month < right.month ? -1 : 1; if (left.day !== right.day) return left.day < right.day ? -1 : 1; return 0; };`);
      functions.push(`  var __plainDateTime = function (year, month, day, hour, minute, second, millisecond) {`);
      functions.push(`    if (!(this instanceof __plainDateTime)) return new __plainDateTime(year, month, day, hour, minute, second, millisecond);`);
      functions.push(`    this.year = year; this.month = month; this.day = day; this.hour = hour || 0; this.minute = minute || 0; this.second = second || 0; this.millisecond = millisecond || 0;`);
      functions.push(`  };`);
      functions.push(`  __plainDateTime.from = function (value) {`);
      functions.push(`    if (value instanceof __plainDateTime) return value;`);
      functions.push(`    if (typeof value === 'string') {`);
      functions.push(`      var m = /^(\\d{4})-(\\d{2})-(\\d{2})(?:[T ](\\d{2}):(\\d{2})(?::(\\d{2}))?)?/.exec(value);`);
      functions.push(`      if (m !== null) return new __plainDateTime(Number(m[1]), Number(m[2]), Number(m[3]), Number(m[4] || 0), Number(m[5] || 0), Number(m[6] || 0), 0);`);
      functions.push(`      throw new RangeError('invalid PlainDateTime: ' + value);`);
      functions.push(`    }`);
      functions.push(`    return new __plainDateTime(value.year, value.month, value.day, value.hour, value.minute, value.second, value.millisecond);`);
      functions.push(`  };`);
      functions.push(`  __plainDateTime.prototype.toString = function () { return new Date(Date.UTC(this.year, this.month - 1, this.day, this.hour, this.minute, this.second, this.millisecond)).toISOString(); };`);
      functions.push(`  __plainDateTime.prototype.equals = function (other) { return other !== undefined && other !== null && this.toString() === other.toString(); };`);
      functions.push(`  __plainDateTime.prototype.toPlainDateTime = function () { return this; };`);
      functions.push(`  __plainDateTime.prototype.toZonedDateTime = function () { return new __zonedDateTime(Date.UTC(this.year, this.month - 1, this.day, this.hour, this.minute, this.second, this.millisecond)); };`);
      functions.push(`  __plainDateTime.prototype.toZonedDateTimeISO = function () { return this.toZonedDateTime(); };`);
      functions.push(`  __plainDateTime.prototype.toPlainDate = function () { return new __plainDate(this.year, this.month, this.day); };`);
      functions.push(`  var __zonedDateTime = function (epochMilliseconds) { this.epochMilliseconds = epochMilliseconds; this.offsetNanoseconds = 0; };`);
      functions.push(`  __zonedDateTime.prototype.toPlainDateTime = function () { var d = new Date(this.epochMilliseconds); return new __plainDateTime(d.getUTCFullYear(), d.getUTCMonth() + 1, d.getUTCDate(), d.getUTCHours(), d.getUTCMinutes(), d.getUTCSeconds(), d.getUTCMilliseconds()); };`);
      functions.push(`  __zonedDateTime.prototype.toPlainDate = function () { return this.toPlainDateTime().toPlainDate(); };`);
      functions.push(`  __zonedDateTime.prototype.toString = function () { return __iso(new Date(this.epochMilliseconds)); };`);
      functions.push(`  var __instant = function (epochMilliseconds) { this.epochMilliseconds = epochMilliseconds; };`);
      functions.push(`  __instant.fromEpochMilliseconds = function (ms) { return new __instant(Number(ms)); };`);
      functions.push(`  __instant.prototype.toZonedDateTimeISO = function () { return new __zonedDateTime(this.epochMilliseconds); };`);
      functions.push(`  __instant.prototype.toString = function () { return __iso(new Date(this.epochMilliseconds)); };`);
      functions.push(`  globalThis.Temporal = {`);
      functions.push(`    Instant: { fromEpochMilliseconds: __instant.fromEpochMilliseconds },`);
      functions.push(`    PlainDate: __plainDate, PlainDateTime: __plainDateTime`);
      functions.push(`  };`);
      functions.push(`}`);
    }
    functions.push(`globalThis.__np.apply = function apply(ctx) {`);
    functions.push(`  // Slot discovery at runtime: the host calls apply() with a minimal ctx`);
    functions.push(`  // { slots.register(options, component) }, collects ctx.__slots, then mounts`);
    functions.push(`  // the named components from plugin.ir.json. ir.slots is the same list.`);
    functions.push(...this.nativeApplyReplayLines());
    for (const slot of this.slots) {
      const options = { name: slot.name };
      if (slot.id !== void 0) options.id = slot.id;
      if (slot.title !== void 0) options.title = slot.title;
      if (slot.icon !== void 0) options.icon = slot.icon;
      if (slot.order !== void 0) options.order = slot.order;
      if (slot.key !== void 0) options.key = slot.key;
      if (slot.priority !== void 0) options.priority = slot.priority;
      if (slot.locale !== void 0) options.locale = slot.locale;
      if (slot.registrant !== void 0) options.registrant = slot.registrant;
      if (slot.children !== void 0) options.children = slot.children;
      if (slot.inject !== void 0) options.inject = slot.inject;
      const replayOptions = slot.injectCode === void 0 ? JSON.stringify(options) : "Object.assign(" + JSON.stringify(options) + ", {inject: " + slot.injectCode + "})";
      functions.push(`  ctx.slots.register(${replayOptions}, ${JSON.stringify(slot.component)});`);
    }
    for (const factory of this.factories) {
      const options = { name: factory.name };
      if (factory.scope !== void 0) options.scope = factory.scope;
      if (factory.locale !== void 0) options.locale = factory.locale;
      if (factory.slots !== void 0) options.slots = factory.slots;
      functions.push(`  ctx.slots.registerFactory(${JSON.stringify(options)}, ${JSON.stringify(factory.component)});`);
    }
    for (const store of this.stores) {
      const options = { name: store.name };
      if (store.init !== void 0) options.init = store.init;
      if (Object.keys(store.actions).length > 0) options.actions = store.actions;
      functions.push(`  ctx.defineStore(${JSON.stringify(options)});`);
    }
    functions.push(`};`);
    if (this.loweredClasses.size > 0) {
      functions.push("// Lowered classes (ES5 constructors + prototype methods).");
      let pending = true;
      while (pending) {
        pending = false;
        for (const entry of this.loweredClasses.values()) {
          if (entry.code !== void 0) continue;
          this.classCode(entry);
          pending = true;
        }
      }
      const byId = new Map([...this.loweredClasses.values()].map((entry) => [entry.id, entry]));
      const emitted = /* @__PURE__ */ new Set();
      const emitOne = (entry) => {
        if (emitted.has(entry.id)) return;
        emitted.add(entry.id);
        for (const dep of entry.deps) {
          const parent = byId.get(dep);
          if (parent !== void 0) emitOne(parent);
        }
        if (entry.code !== void 0) functions.push(entry.code);
      };
      for (const entry of this.loweredClasses.values()) emitOne(entry);
    }
    if (this.moduleVars.size > 0) {
      functions.push("// Module-level let/var state shared by handlers and expressions.");
      functions.push("globalThis.__npv = globalThis.__npv || {};");
      for (const entry of this.moduleVars.values()) {
        functions.push(`globalThis.__npv[${JSON.stringify(entry.id)}] = undefined;`);
      }
      for (const entry of this.moduleVars.values()) {
        if (entry.init === null) continue;
        const code = this.lowerExpr(this.moduleEnv(entry.module), entry.init);
        functions.push(`globalThis.__npv[${JSON.stringify(entry.id)}] = ${code};`);
      }
    }
    for (const [id, code] of this.exprs) functions.push(`globalThis.__np[${JSON.stringify(id)}] = function (ctx) { return ${code.replace(/^\s+|\s+$/g, "")}; };`);
    for (const [id, code] of this.lists) functions.push(`globalThis.__np[${JSON.stringify(id)}] = ${code};`);
    for (const [id, code] of this.handlers) functions.push(`globalThis.__np[${JSON.stringify(id)}] = ${code};`);
    for (const [id, code] of this.selectors) {
      functions.push(`globalThis.__np[${JSON.stringify(id)}] = function (owner) { var ctx = { props: owner }; return ${code.replace(/^\s+|\s+$/g, "")}; };`);
    }
    for (const [id, code] of this.actionFns) {
      functions.push(`globalThis.__np[${JSON.stringify(id)}] = function (ctx) {
${indent(code)}
};`);
    }
    const header = [
      "/* Generated by @mygo/native-plugin-compiler - do not edit. */",
      "/* IR v0 logic module for the MyGo native runtime (goja, ES5). */",
      "/* Contract: __np.apply(ctx), __np.eN(ctx), __np.hN(ctx, ev) | __np.hN(ctx, eventName, ev), __np.lN(ctx).",
      "   ctx: state(slot), setState(slot, v), setStyle(nodeId, style), t(text), props, item, index, log, hostCall.",
      "   apply ctx: slots.register(options, component) records into ctx.__slots.",
      "   selectors: __np.sN(owner) returns the chain entry key or null; owner is the render-site props bag.",
      "   ctx.t: locale text lookup; ir.slots[].locale names the dictionary namespace (runtime loads it). */"
    ].join("\n");
    return `${header}
${functions.join("\n")}
`;
  }
  /** Paths in generated artifacts are relative to the package root (portable goldens). */
  rel(file) {
    return import_node_path3.default.relative(this.pkgDir, file).replace(/\\/g, "/");
  }
  emitCoverage() {
    const stylesheets = [...this.cssModules.values()].map((binding) => ({
      file: this.rel(binding.file),
      classes: binding.module.classes.size,
      breakpoints: binding.module.breakpoints
    }));
    return {
      plugin: this.pkgName,
      theme: this.options.theme,
      supported: {
        tags: [...ELEMENT_TAGS],
        cssProperties: [
          "display",
          "flex-direction",
          "align-items",
          "align-self",
          "justify-content",
          "flex-wrap",
          "gap (one value, or row/column values via gap/rowGap/columnGap)",
          "padding",
          "padding-top",
          "padding-right",
          "padding-bottom",
          "padding-left",
          "padding-block",
          "padding-inline",
          "margin",
          "margin-top",
          "margin-right",
          "margin-bottom",
          "margin-left",
          "margin-block",
          "margin-inline",
          "width",
          "height",
          "min-width",
          "min-height",
          "max-width",
          "max-height",
          "box-sizing (border-box is the native default; content-box sizes are converted)",
          "flex",
          "flex-grow",
          "flex-shrink",
          "flex-basis",
          "border",
          "border-top",
          "border-right",
          "border-bottom",
          "border-left",
          "border-width",
          "border-color",
          "border-style",
          "border-{top,right,bottom,left}-{width,color}",
          "border-radius",
          "background",
          "background-color",
          "color",
          "currentColor (resolved to the inherited color)",
          "background-image linear-gradient(...) (CSS angle + 2..32 stops, over a background color)",
          "box-shadow (one layer, outer or inset)",
          "font-size",
          "font-weight",
          "font-family",
          "line-height",
          "letter-spacing",
          "em/rem/ch lengths (16px root)",
          "opacity",
          "overflow",
          "overflow-x/overflow-y (same value)",
          "cursor",
          "text-align",
          "white-space",
          "text-overflow",
          "text-transform"
        ],
        cssStates: ["hover", "focus", "focus-visible", "active", "disabled"],
        hooks: [
          "useState (JSON literal init, or initExpr evaluated by the runtime)",
          "useEffect",
          "useLayoutEffect (lowered as useEffect)",
          "useMemo",
          "useRef (state slot holding {current})",
          "useCallback (owner-local memoized function; Object.is dependencies)",
          "useId (compile-time constant id)",
          "useSyncExternalStore (value = getSnapshot(); subscription deferred)",
          "custom hooks defined in the package (body inlined into the caller)",
          "inject-face hooks useXxx(selector) (ctx.props.__hooks.<name>)",
          "useContext (rejected: no React context)"
        ],
        events: [...EVENT_NAMES],
        nodeKinds: ["element", "text", "component", "svgUse", "conditional", "list", "slot"],
        logicContext: ["ctx.props", "ctx.state(slot)", "ctx.setState(slot, value)", "ctx.t(text)", "ctx.item", "ctx.index", "ctx.__slots (apply only)"]
      },
      unsupported: {
        tags: [...this.unsupportedTags],
        cssProperties: [
          "multiple box-shadow layers (MyGo paints one outer and one inner shadow per element)",
          "radial-gradient / conic-gradient (IR v0 carries a linear gradient only)",
          "gradient stop positions in px or mixed units (they need the rendered gradient length)",
          "position/top/right/bottom/left/inset",
          "transform",
          "transition",
          "animation",
          "@keyframes",
          "outline/outline-offset",
          "z-index",
          "url() images",
          "CSS custom properties in class blocks",
          "@media with declarations",
          "@supports",
          "@container",
          "@position-try",
          "vendor-prefixed properties",
          "descendant/child/attribute/:not()/:first-child selectors",
          ":global()"
        ],
        hooks: [...this.unsupportedHooks],
        modules: [
          "value imports from other @deepseek-ai/* packages (services, stores, react runtime)",
          "the package apply() service wiring (only slot registrations are replayed by __np.apply)"
        ],
        propForms: [
          "owner callback props passed to components (functions are not JSON data; IR v0 has no host binding)",
          "render-time style={{...}} (dynamic styles only via ctx.setStyle from a handler)",
          "ref on a non-primitive component (not sinkable to the element it renders)",
          "children prop / ReactNode-valued props",
          "JSX spread on DOM elements"
        ]
      },
      compiled: {
        entry: this.rel(this.entryFile),
        components: [...this.components.keys()].map((id) => ({
          id,
          name: this.componentNames.get(id)?.name ?? "",
          file: this.rel(this.componentNames.get(id)?.file ?? ""),
          line: this.componentNames.get(id)?.line ?? 0
        })),
        slots: this.slots.map((slot) => ({
          name: slot.name,
          component: slot.component,
          ...slot.id === void 0 ? {} : { id: slot.id },
          ...slot.title === void 0 ? {} : { title: slot.title },
          ...slot.icon === void 0 ? {} : { icon: slot.icon },
          ...slot.order === void 0 ? {} : { order: slot.order },
          ...slot.key === void 0 ? {} : { key: slot.key },
          ...slot.priority === void 0 ? {} : { priority: slot.priority },
          ...slot.select === void 0 ? {} : { select: slot.select },
          ...slot.locale === void 0 ? {} : { locale: slot.locale },
          ...slot.children === void 0 ? {} : { children: Object.keys(slot.children) },
          ...slot.store === void 0 ? {} : { store: slot.store },
          ...slot.inject === void 0 ? {} : { inject: slot.inject },
          file: slot.file,
          line: slot.line
        })),
        stylesheets,
        modulesRead: [...this.compiledFiles].map((file) => this.rel(file)),
        tagAliases: this.tagAliases,
        skippedRegistrations: this.skippedRegistrations,
        factories: this.factories,
        stores: this.stores,
        locales: this.localeCoverage
      },
      notes: [
        ...this.notes,
        ...this.usedShims.has("dom") ? ['native environment stub: document/window/Element queries answer "no DOM" (layout sizes are 0, attributes absent)'] : [],
        ...this.usedShims.has("timers") ? ["native runtime has no timer loop: setTimeout/setInterval registrations are inert"] : [],
        ...this.usedShims.has("observers") ? ["native runtime has no observation loop: Intersection/Resize/Mutation observers never call back"] : [],
        ...this.usedShims.has("process") ? ["process.env is empty: build-time metadata branches render their absent-value path"] : [],
        ...this.usedShims.has("AbortController") ? ["AbortController is a synchronous stub: abort() flips signal.aborted only"] : [],
        ...this.usedShims.has("intl") ? ["minimal Intl shim: DateTimeFormat/NumberFormat/Segmenter subset, locale fixed to zh-CN/en-US, no ICU calendars/time zones/CLDR patterns"] : [],
        ...this.usedShims.has("intlCollator") ? ["minimal Intl.Collator shim: case- and number-aware string order, no locale collation tailoring (a level may order differently from ICU for non-ASCII names)"] : [],
        ...this.usedShims.has("url") ? ["minimal URLSearchParams shim: query-string subset (get/set/has/append/delete/toString)"] : [],
        ...this.usedShims.has("textSearch") ? ["TextSearchIndex shim: substring/subsequence tiers only (no fuzzysort scoring), used by workspace search helpers"] : [],
        ...this.usedShims.has("temporal") ? ["minimal Temporal shim: UTC-only Instant/PlainDate/PlainDateTime subset; no DST or time-zone database (offsetNanoseconds is 0)"] : []
      ],
      breakpoints: [...this.breakpoints],
      deferred: {
        injectHooks: this.deferredInjectHooks,
        callbackProps: this.deferredCallbackProps,
        hostCalls: this.deferredHostCalls,
        stateInits: this.deferredStateInits,
        functionProps: this.deferredFunctionProps,
        inlinedHooks: this.inlinedHooks,
        providers: this.providerPassthrough,
        reactNodes: this.deferredReactNodes,
        classes: [...this.loweredClasses.values()].map((entry) => ({
          name: entry.name,
          file: this.rel(entry.module.file),
          line: entry.module.source.location(entry.node.span.start).line
        })),
        shims: [...this.usedShims].sort(),
        slotSeats: this.deferredSlotSeats,
        localeNamespaces: this.deferredLocaleNamespaces,
        applySideEffects: this.deferredApplySideEffects,
        approximations: [...this.approximations].map(([kind, entry]) => ({
          kind,
          count: entry.count,
          details: [...entry.details],
          packages: [this.pkgName],
          impact: LAYOUT_APPROXIMATIONS.has(kind) ? "layout" : "decorative"
        }))
      },
      apply: {
        role: "static-replay",
        registrations: this.slots.map((slot) => ({
          name: slot.name,
          component: slot.component,
          ...slot.id === void 0 ? {} : { id: slot.id },
          ...slot.key === void 0 ? {} : { key: slot.key },
          ...slot.children === void 0 ? {} : { children: Object.keys(slot.children) },
          file: slot.file,
          line: slot.line
        }))
      }
    };
  }
};
function isLiteralNode(node) {
  return ["StringLiteral", "NumericLiteral", "BooleanLiteral", "NullLiteral"].includes(unwrapTs(node).type);
}
function isFunctionLike(node) {
  return isFunctionNode(node) || node.type === "GeneratorFunction" || node.type === "AsyncFunction" || typeof node.params !== "undefined" && isNode(node.body);
}
function literalToProp(node) {
  const value = unwrapTs(node);
  switch (value.type) {
    case "StringLiteral":
      return String(value.value ?? "");
    case "NumericLiteral":
      return Number(value.value);
    case "BooleanLiteral":
      return value.value === true;
    case "NullLiteral":
      return null;
    default:
      throw new CompileError(`not a literal: ${value.type}`);
  }
}
function normalizeJsxText(text) {
  const lines = text.split(/\r?\n/);
  const kept = [];
  for (const line of lines) {
    const trimmed = line.replace(/^\s+|\s+$/g, "");
    if (trimmed === "") continue;
    kept.push(trimmed);
  }
  return kept.join(" ");
}
function collectCurrentColorMarkers(value, found, includeStates) {
  if (typeof value === "string") {
    if (isCurrentColorMarker(value)) found.push(value);
    return;
  }
  if (Array.isArray(value)) {
    for (const item of value) collectCurrentColorMarkers(item, found, includeStates);
    return;
  }
  if (value === null || typeof value !== "object") return;
  for (const [key, child] of Object.entries(value)) {
    if (!includeStates && key === "states") continue;
    collectCurrentColorMarkers(child, found, includeStates);
  }
}
function replaceCurrentColorMarkers(value, color, includeStates) {
  if (value === null || typeof value !== "object") return;
  const record = value;
  for (const [key, child] of Object.entries(record)) {
    if (!includeStates && key === "states") continue;
    if (typeof child === "string" && isCurrentColorMarker(child)) {
      record[key] = color;
      continue;
    }
    replaceCurrentColorMarkers(child, color, includeStates);
  }
}
var HOST_CALL_WHITELIST = /* @__PURE__ */ new Set([
  "hostCall",
  "ownerCall",
  "emit",
  "dispatch",
  "navigate",
  "openExternal",
  "copyText",
  "notify",
  "toast",
  "open",
  "close",
  "focus",
  "blur",
  "scrollIntoView",
  "execute"
]);
var HOST_VALUE_WHITELIST = /* @__PURE__ */ new Set(["host", "owner", "hostApi", "ownerApi", "bridge"]);
var LAYOUT_APPROXIMATIONS = /* @__PURE__ */ new Set([
  "structural-selector",
  "global-selector",
  "percent-branch-dropped",
  "grid-1d-flex",
  "container-query-unit",
  "inline-block-to-inline",
  "className-conditional",
  "clsx-conditional-merge",
  "css-dropped",
  "jsx-in-object-dropped",
  "list-callback-dropped",
  "spread-dropped",
  "unknown-css-class",
  "object-rest-shallow",
  "matchmedia-stub",
  "display-contents-downshift",
  "position-parent-relative",
  "border-style-solid",
  "visibility-hidden-opacity"
]);
function stripGlobal(selector) {
  let result = selector;
  for (; ; ) {
    const start = result.indexOf(":global(");
    if (start === -1) return result.trim();
    let depth = 0;
    let end = -1;
    for (let index = start + ":global(".length - 1; index < result.length; index += 1) {
      const char = result[index];
      if (char === "(") depth += 1;
      else if (char === ")") {
        depth -= 1;
        if (depth === 0) {
          end = index;
          break;
        }
      }
    }
    if (end === -1) return result.slice(0, start).trim();
    result = `${result.slice(0, start)} ${result.slice(end + 1)}`;
  }
}
function parseSelectorSteps(selector) {
  const trimmed = selector.trim();
  if (trimmed === "") return [{ compound: { classes: [], attrs: [], pseudos: [], structural: [], nots: [], has: [], unsupported: [] }, combinator: " " }];
  const tokens = [];
  let buffer = "";
  let depth = 0;
  let quote;
  const flush = () => {
    const value = buffer.trim();
    if (value !== "") tokens.push(value);
    buffer = "";
  };
  for (const char of trimmed) {
    if (quote !== void 0) {
      buffer += char;
      if (char === quote) quote = void 0;
      continue;
    }
    if (char === '"' || char === "'") {
      quote = char;
      buffer += char;
      continue;
    }
    if (char === "(" || char === "[") depth += 1;
    else if (char === ")" || char === "]") depth -= 1;
    if (depth === 0 && (char === ">" || char === "+" || char === "~")) {
      flush();
      tokens.push(char);
      continue;
    }
    if (depth === 0 && /\s/.test(char)) {
      flush();
      continue;
    }
    buffer += char;
  }
  flush();
  const steps = [];
  let combinator = " ";
  for (const token of tokens) {
    if (token === ">" || token === "+" || token === "~") {
      combinator = token;
      continue;
    }
    steps.push({ compound: parseSelectorCompound(token), combinator });
    combinator = " ";
  }
  if (steps.length === 0) return [{ compound: { classes: [], attrs: [], pseudos: [], structural: [], nots: [], has: [], unsupported: [] }, combinator: " " }];
  steps[0].combinator = " ";
  return steps;
}
function parseSelectorCompound(text) {
  const compound = { classes: [], attrs: [], pseudos: [], structural: [], nots: [], has: [], unsupported: [] };
  let index = 0;
  const readBalanced = (start) => {
    let depth = 0;
    for (let cursor = start; cursor < text.length; cursor += 1) {
      const char = text[cursor];
      if (char === "(") depth += 1;
      else if (char === ")") {
        depth -= 1;
        if (depth === 0) return text.slice(start + 1, cursor);
      }
    }
    return text.slice(start + 1);
  };
  while (index < text.length) {
    const char = text[index];
    if (char === "*") {
      index += 1;
      continue;
    }
    if (char === ".") {
      const match = /^\.([A-Za-z_][A-Za-z0-9_-]*)/.exec(text.slice(index));
      if (match === null) {
        index += 1;
        continue;
      }
      compound.classes.push(match[1]);
      index += match[0].length;
      continue;
    }
    if (char === "#") {
      const match = /^#([A-Za-z0-9_-]+)/.exec(text.slice(index));
      if (match === null) {
        index += 1;
        continue;
      }
      compound.attrs.push({ name: "id", op: "=", value: match[1] });
      index += match[0].length;
      continue;
    }
    if (char === "[") {
      const end = text.indexOf("]", index);
      if (end === -1) break;
      const match = /^\s*([A-Za-z0-9_-]+)\s*(?:([~|^$*]?=)\s*["']?([^"'\]]*)["']?)?\s*$/.exec(text.slice(index + 1, end));
      if (match !== null) {
        compound.attrs.push({ name: match[1], ...match[2] === void 0 ? {} : { op: match[2], value: match[3] ?? "" } });
      }
      index = end + 1;
      continue;
    }
    if (char === ":") {
      if (text[index + 1] === ":") {
        compound.unsupported.push("pseudo-element");
        index += 2;
        continue;
      }
      const match = /^:([a-z-]+)/.exec(text.slice(index));
      if (match === null) {
        index += 1;
        continue;
      }
      const name = match[1];
      let cursor = index + match[0].length;
      let arg;
      if (text[cursor] === "(") {
        arg = readBalanced(cursor);
        cursor = text.indexOf(")", cursor) + 1;
      }
      if (name === "not") compound.nots.push(parseSelectorCompound(arg ?? ""));
      else if (name === "has") compound.has.push(parseSelectorCompound(arg ?? ""));
      else if (["hover", "focus", "focus-visible", "active", "disabled"].includes(name)) compound.pseudos.push(name);
      else if (name === "enabled") {
      } else if (["first-child", "last-child", "only-child", "nth-child", "empty"].includes(name)) compound.structural.push({ name, ...arg === void 0 ? {} : { arg } });
      else compound.unsupported.push(`:${name}${arg === void 0 ? "" : "(...)"}`);
      index = cursor;
      continue;
    }
    if (/[A-Za-z_]/.test(char)) {
      const match = /^[A-Za-z][A-Za-z0-9_-]*/.exec(text.slice(index));
      if (match !== null) {
        compound.tag = match[0].toLowerCase();
        index += match[0].length;
        continue;
      }
    }
    index += 1;
  }
  return compound;
}
function specificityOf(steps) {
  let value = 0;
  for (const step of steps) {
    value += 10 * (step.compound.classes.length + step.compound.attrs.length + step.compound.pseudos.length + step.compound.structural.length);
    if (step.compound.tag !== void 0) value += 1;
  }
  return value;
}
function nthMatches(arg, index) {
  const text = arg.trim().toLowerCase();
  if (text === "odd") return index % 2 === 0;
  if (text === "even") return index % 2 === 1;
  if (/^\d+$/.test(text)) return index === Number(text) - 1;
  const match = /^([+-]?\d*)n(?:([+-]\d+))?$/.exec(text);
  if (match === null) return false;
  const a = match[1] === "" || match[1] === "+" ? 1 : match[1] === "-" ? -1 : Number(match[1]);
  const b = match[2] === void 0 ? 0 : Number(match[2]);
  for (let n = 0; n < 100; n += 1) {
    const value = a * n + b;
    if (value === index + 1) return true;
    if (a > 0 && value > index + 1) break;
  }
  return false;
}
function mergeStyle(target, source) {
  for (const [key, value] of Object.entries(source)) {
    if (key === "states") {
      const states = target.states ??= {};
      for (const [state, patch] of Object.entries(value)) {
        states[state] = { ...states[state] ?? {}, ...patch };
      }
      continue;
    }
    target[key] = value;
  }
}
function indent(code, spaces = 2) {
  const prefix = " ".repeat(spaces);
  return code.split("\n").map((line) => line === "" ? line : `${prefix}${line}`).join("\n");
}
function compilePackage(pkgDir, options) {
  return new PackageCompiler(pkgDir, options).compile();
}

// tools/native-plugin-compiler/src/cli.ts
var USAGE = `usage:
  node dist/cli.js compile <pkgDir> -o <outDir> [--theme dark|light] [--strict] [--apply-effects fail|report]
  node dist/cli.js validate <plugin.ir.json>

compile writes <outDir>/plugin.ir.json, <outDir>/logic.js and <outDir>/coverage.json.
validate checks one IR v0 document against the frozen schema (exit 1 on problems).
Strict mode is on by default; there is no silent fallback.
--apply-effects fail (default) stops at an apply() side effect the native replay cannot express;
--apply-effects report records the same findings in coverage.deferred.applySideEffects instead, for
fixtures that exist to prove the render surface (explicit opt-in, never silent).`;
function parseArgs(argv) {
  const [command, ...rest] = argv;
  if (command === "--help" || command === "-h" || command === void 0) {
    console.log(USAGE);
    process.exit(command === void 0 ? 2 : 0);
  }
  if (command !== "compile") {
    console.error(`unknown command '${command}'
${USAGE}`);
    process.exit(2);
  }
  let packageDir;
  let outDir;
  let theme = "dark";
  let strict = true;
  let includeComponents;
  let reactNodeProps = false;
  let applyEffects = "fail";
  for (let index = 0; index < rest.length; index += 1) {
    const arg = rest[index];
    if (arg === "-o" || arg === "--out") {
      outDir = rest[++index];
      if (outDir === void 0) throw new CompileError("-o needs a directory");
      continue;
    }
    if (arg === "--theme") {
      const value = rest[++index];
      if (value !== "dark" && value !== "light") throw new CompileError("--theme must be dark or light");
      theme = value;
      continue;
    }
    if (arg === "--strict") {
      strict = true;
      continue;
    }
    if (arg === "--no-strict") throw new CompileError("strict mode is mandatory: unsupported tags/CSS/hooks must fail the compile (no silent fallback)");
    if (arg === "--include-components") {
      const value = rest[++index];
      if (value === void 0) throw new CompileError("--include-components needs a comma-separated list of component names");
      includeComponents = value.split(",").map((name) => name.trim()).filter(Boolean);
      continue;
    }
    if (arg === "--react-node-props") {
      reactNodeProps = true;
      continue;
    }
    if (arg === "--apply-effects") {
      const value = rest[++index];
      if (value !== "fail" && value !== "report") throw new CompileError("--apply-effects must be fail or report");
      applyEffects = value;
      continue;
    }
    if (arg.startsWith("-")) throw new CompileError(`unknown option '${arg}'`);
    if (packageDir === void 0) {
      packageDir = arg;
      continue;
    }
    throw new CompileError(`unexpected argument '${arg}'`);
  }
  if (packageDir === void 0) throw new CompileError(`missing <pkgDir>
${USAGE}`);
  if (outDir === void 0) throw new CompileError(`missing -o <outDir>
${USAGE}`);
  return { packageDir, outDir, theme, strict, ...includeComponents === void 0 ? {} : { includeComponents }, ...reactNodeProps ? { reactNodeProps: true } : {}, applyEffects };
}
function main() {
  try {
    const argv = process.argv.slice(2);
    if (argv[0] === "validate") {
      const file = argv[1];
      if (file === void 0) throw new CompileError(`validate needs an IR file
${USAGE}`);
      const ir = JSON.parse(import_node_fs4.default.readFileSync(file, "utf8"));
      const problems = validate(ir);
      if (problems.length > 0) {
        for (const problem of problems) console.error(`invalid: ${problem}`);
        process.exit(1);
      }
      console.error(`valid: ${import_node_path4.default.relative(process.cwd(), file)}`);
      return;
    }
    const options = parseArgs(argv);
    const result = compilePackage(options.packageDir, {
      theme: options.theme,
      ...options.includeComponents === void 0 ? {} : { includeComponents: options.includeComponents },
      ...options.reactNodeProps === true ? { reactNodeProps: true } : {},
      applyEffects: options.applyEffects
    });
    import_node_fs4.default.mkdirSync(options.outDir, { recursive: true });
    import_node_fs4.default.writeFileSync(import_node_path4.default.join(options.outDir, "plugin.ir.json"), `${JSON.stringify(result.ir, null, 2)}
`, "utf8");
    import_node_fs4.default.writeFileSync(import_node_path4.default.join(options.outDir, "logic.js"), result.logic, "utf8");
    import_node_fs4.default.writeFileSync(import_node_path4.default.join(options.outDir, "coverage.json"), `${JSON.stringify(result.coverage, null, 2)}
`, "utf8");
    for (const warning of result.warnings) console.error(`warning: ${warning}`);
    for (const note of result.coverage.notes) console.error(`note: ${note}`);
    const componentCount = Object.keys(result.ir.components).length;
    const nodeCount = Object.keys(result.ir.nodes).length;
    console.error(
      `compiled ${result.ir.plugin.name}: ${componentCount} component(s), ${nodeCount} node(s), ${Object.keys(result.ir.styles).length} style(s), ${result.ir.slots.length} slot(s) 鈫?${import_node_path4.default.relative(process.cwd(), options.outDir)}`
    );
  } catch (error) {
    if (error instanceof CompileError) {
      console.error(error.format());
      process.exit(1);
    }
    if (error instanceof Error) {
      console.error(`error: ${error.stack ?? error.message}`);
      process.exit(1);
    }
    console.error(`error: ${String(error)}`);
    process.exit(1);
  }
}
main();
