import assert from 'node:assert/strict'
import test from 'node:test'
import { completedPromptTurn, conversationSettled, journalSettled, teamLeadProbePrefix, teamLeadProbeReply } from './native-team-evidence.mjs'

const marker = '08eeb547-dd89-41b8-a903-b60bbe8d4a4e'
const prompt = `${teamLeadProbePrefix} ${marker}`
const reply = teamLeadProbeReply(prompt)
const text = value => [{ type: 'text', text: value }]
const start = (seq, turn) => ({ seq, type: 'turn/start', data: { turn } })
const human = (seq, value, kind = 'user') => ({ seq, type: 'user/message', data: { role: 'user', source: { kind }, content: text(value) } })
const assistant = (seq, turn, value) => ({ seq, type: 'assistant/message', data: { turn, message: { id: `assistant-${seq}`, content: text(value) } } })
const end = (seq, turn, kind = 'completed') => ({ seq, type: 'turn/end', data: { turn, reason: { kind } } })
const oldTurn = [start(1, 3), human(2, '原生 Team 联调验收'), assistant(3, 3, '已创建原生成员和共享任务。'), end(4, 3)]
const probeTurn = [start(8, 5), human(9, prompt), assistant(10, 5, reply), end(11, 5)]
const expected = { afterSeq: 7, prompt, reply }

test('old success text and a new in-flight notification turn cannot prove return completion', () => {
  const snapshot = [...oldTurn, start(5, 4), human(6, 'child finished', 'subagent-settled')]
  assert.equal(journalSettled(snapshot), false)
  assert.equal(completedPromptTurn(snapshot, expected), false)
  assert.equal(completedPromptTurn(oldTurn, expected), false)
})

test('only a new human prompt with a matching assistant and completed turn proves continuation', () => {
  const proof = completedPromptTurn([...oldTurn, ...probeTurn], expected)
  assert.ok(proof)
  assert.equal(proof.turn, 5)
  assert.equal(proof.assistantID, 'assistant-10')
  assert.ok(proof.startSeq > expected.afterSeq && proof.promptSeq < proof.assistantSeq && proof.assistantSeq < proof.endSeq)
  assert.equal(completedPromptTurn(probeTurn, { ...expected, afterSeq: 11 }), false, 'a pre-click response cannot be reused')
})

test('visible reply without its own completed boundary still fails', () => {
  assert.equal(completedPromptTurn(probeTurn.slice(0, -1), expected), false)
  assert.equal(completedPromptTurn([...probeTurn.slice(0, -1), end(11, 5, 'aborted')], expected), false)
  assert.equal(completedPromptTurn([...probeTurn, start(12, 6)], expected), false, 'later running work prevents a stopped-state screenshot')
})

test('a reply from another turn or a background notification cannot impersonate the human probe', () => {
  assert.equal(completedPromptTurn([start(8, 5), human(9, prompt), assistant(10, 4, reply), end(11, 5)], expected), false)
  assert.equal(completedPromptTurn([start(8, 5), human(9, prompt, 'subagent-settled'), assistant(10, 5, reply), end(11, 5)], expected), false)
  assert.equal(completedPromptTurn([start(8, 5), human(9, prompt), { ...probeTurn[2], data: { ...probeTurn[2].data, interrupted: true } }, end(11, 5)], expected), false)
})

test('native stopped-state evidence requires Connected and Send with no Stop button', () => {
  const connected = { role: 'status', label: 'DSH 已连接' }
  const send = { role: 'button', label: '发送消息 · Ctrl+Enter', states: ['disabled'] }
  const stop = { role: 'button', label: '中断当前会话' }
  assert.equal(conversationSettled([connected, send]), true)
  assert.equal(conversationSettled([connected, stop]), false)
  assert.equal(conversationSettled([connected, send, stop]), false)
  assert.equal(conversationSettled([{ role: 'status', label: 'DSH 正在工作' }, send]), false)
})

test('the return response carries the exact unique probe marker', () => {
  assert.ok(reply.includes(marker))
  assert.equal(teamLeadProbeReply('已创建原生成员和共享任务。'), null)
  assert.equal(teamLeadProbeReply(`${prompt} trailing context`), null)
})
