import { readFile } from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
const { Context, Logger } = await import(pathToFileURL(path.join(process.argv[2], 'node_modules/@deepseek-ai/cordis/lib/index.js')).href);
const cases = JSON.parse(await readFile(process.argv[3], 'utf8'));
const context = new Context();
const records = [];
let id;
context.logger.exporter({ levels: { default: 3 }, export(message) {
  records.push({ id, type: message.type, message: Logger.format({ colors: false }, message) });
}});
for (const test of cases) {
  id = test.id;
  context.logger[test.method](...Function('return (' + test.args + ')')());
}
await context.fiber.dispose();
console.log(JSON.stringify(records, null, 2));
