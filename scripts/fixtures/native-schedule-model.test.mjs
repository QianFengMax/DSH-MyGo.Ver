import assert from 'node:assert/strict'
import test from 'node:test'
import path from 'node:path'
import { pathToFileURL } from 'node:url'
import { scheduleFixture, scheduleCreateInput, scheduleCompletion } from './native-schedule-model.mjs'

// Read the installed SDK's real registration/schema; the service below is a
// unit-test spy only. GUI E2E checks real tool dispatch and durable storage.
const runtime = process.env.DSH_MYGO_RUNTIME_ROOT
assert.ok(runtime, 'Set DSH_MYGO_RUNTIME_ROOT to the installed SDK for the schedule fixture contract test')
const { apply } = await import(pathToFileURL(path.join(runtime, 'node_modules', '@deepseek-ai', 'dsh-tool-schedule', 'lib', 'index.js')).href)
const definitions = []
const scope = {
  tools: { register: tool => definitions.push(tool) },
  schedule: {},
  inject: (_services, mount) => mount(scope),
}
apply(scope)
const create = definitions.find(tool => tool.name === 'schedule_create')
assert.ok(create, 'Installed SDK registers schedule_create')
const tool = { name: create.name, input_schema: create.parameters }
const request = (content, tools = [tool]) => ({ tools, messages: [{ role: 'user', content }] })
const result = (content, is_error = false) => request([{ type: 'tool_result', tool_use_id: scheduleFixture.callID, content, is_error }])
const created = {
  id: 'schedule-unit-contract', title: scheduleFixture.title, prompt: scheduleFixture.prompt,
  kind: 'every', everySeconds: scheduleFixture.everySeconds,
  scheduledAt: new Date(Date.now() + scheduleFixture.everySeconds * 1000).toISOString(),
}
const view = { ...created, deliveryMode: 'host', state: 'scheduled' }

test('fixture requests a real installed tool and the SDK binds it to the calling session', async () => {
  const call = scheduleCompletion(request(scheduleFixture.trigger))
  assert.deepEqual(call, { id: scheduleFixture.callID, name: 'schedule_create', input: { ...scheduleCreateInput } })
  const calls = []
  const signal = new AbortController().signal
  scope.schedule.create = async (...args) => { calls.push(args); return created }
  const value = await create.execute(call.input, { agent: { options: {}, session: { id: 'session-original', header: {} } }, signal })
  assert.deepEqual(calls, [['session-original', scheduleCreateInput, signal]])
  assert.equal(value.id, created.id)
  assert.equal(value.deliveryMode, 'host')
  assert.deepEqual(scheduleCompletion(result(create.output.render(call.input, value))), { text: scheduleFixture.complete })
})

test('missing tools and a changed parameter contract produce an explicit failure', () => {
  assert.ok(scheduleCompletion(request(scheduleFixture.trigger, [])).text.startsWith(scheduleFixture.failure))
  const incompatible = { name: tool.name, input_schema: { ...tool.input_schema, required: [...tool.input_schema.required, 'delivery'] } }
  assert.ok(scheduleCompletion(request(scheduleFixture.trigger, [incompatible])).text.startsWith(scheduleFixture.failure))
})

test('error or mismatched creation results cannot become a success confirmation', () => {
  for (const candidate of [
    result(JSON.stringify(view), true),
    result(JSON.stringify({ code: 'invalid_rule', message: 'not created' })),
    result(JSON.stringify({ ...view, prompt: 'unexpected prompt' })),
    result(JSON.stringify({ ...view, everySeconds: 60 })),
    result('not JSON'),
  ]) assert.ok(scheduleCompletion(candidate).text.startsWith(scheduleFixture.failure))
  assert.deepEqual(scheduleCompletion(result(JSON.stringify(view))), { text: scheduleFixture.complete })
})

test('title generation and unrelated model turns never create another task', () => {
  const title = `Generate the session title from this JSON array of human messages:\n["${scheduleFixture.trigger}"]`
  assert.deepEqual(scheduleCompletion(request(title, [])), { text: '发布记录提醒验收' })
  assert.equal(scheduleCompletion(request('官方前端复刻验收')), null)
  assert.equal(scheduleCompletion({ tools: [tool], messages: [{ role: 'assistant', content: scheduleFixture.trigger }] }), null)
  assert.equal(scheduleCompletion(request([{ type: 'tool_result', tool_use_id: 'toolu_other', content: JSON.stringify(view) }])), null)
})
