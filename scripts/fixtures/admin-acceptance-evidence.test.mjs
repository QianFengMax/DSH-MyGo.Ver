import assert from 'node:assert/strict'
import test from 'node:test'
import {
  assertAccountInterrupted, assertCopiedText, assertFeedbackReadback, assertFeedbackSaved,
  assertSessionFeedbackReadback, assertSignedOutAccountUI, feedbackFinalState,
  planCommandDiagnostics, planCommandEvidence, planModeEvidence, scheduleDeliveryEvidence,
} from './admin-acceptance-evidence.mjs'

// These are adversarial checks of the acceptance predicates, not GUI PASSes.
// DSH_QA_BREAK poisons the positive control so the corresponding acceptance
// must exit nonzero. Restore by unsetting it, without touching product code.
const broken = process.env.DSH_QA_BREAK
assert.ok(!broken || new Set([
  'feedback-save-rejected', 'feedback-not-persisted', 'feedback-later-retraction', 'feedback-empty',
  'plan-error', 'plan-optimistic-only', 'schedule-not-delivered', 'schedule-no-host-message',
  'account-request-not-interrupted', 'account-still-signed-in',
  'copied-text-noop', 'copied-text-truncated',
]).has(broken), 'Unknown DSH_QA_BREAK mutation: ' + broken)
const event = (seq, type, data) => ({ seq, type, data })
const acknowledged = { ok: true, copy: '感谢你的反馈' }
const messageExpected = { afterSeq: 10, sessionID: 'session-a', messageID: 'assistant-a', text: 'roundtrip feedback', category: 'task-result' }
const messageSaved = event(11, 'feedback/message-put', {
  sessionId: 'session-a', item: { messageId: 'assistant-a', rating: 'positive', note: messageExpected.text, category: messageExpected.category, version: 'version-a' },
})
const sessionExpected = { afterSeq: 10, sessionID: 'session-a', text: 'session remark', category: 'other' }
const sessionSaved = event(11, 'feedback/record', { text: sessionExpected.text, category: 'other' })

for (const [target, expected, saved] of [['message', messageExpected, messageSaved], ['session', sessionExpected, sessionSaved]]) {
  test(target + ' feedback: restored save succeeds; rejection must fail acceptance', () => {
    const outcome = broken === 'feedback-save-rejected' ? { ok: false, copy: '反馈保存失败' } : acknowledged
    assertFeedbackSaved(outcome, broken === 'feedback-not-persisted' ? [] : [saved], expected)
    for (const copy of ['反馈保存失败', '这条反馈已在别处改动，已显示最新状态', '描述太长，请缩短后再提交']) {
      assert.throws(() => assertFeedbackSaved({ ok: false, copy }, [saved], expected), /feedback save rejected/)
    }
  })
  test(target + ' feedback: toast, stale or wrong persisted payload never proves a save', () => {
    for (const events of [[], [{ ...saved, seq: 10 }], [{ ...saved, data: {} }]]) {
      assert.throws(() => assertFeedbackSaved(acknowledged, events, expected), /no matching fresh persisted Host event/)
    }
  })
}

test('message feedback cannot save against another assistant or conversation', () => {
  for (const patch of [{ sessionId: 'other' }, { item: { ...messageSaved.data.item, messageId: 'wrong' } },
    { item: { ...messageSaved.data.item, note: 'lost user note' } }, { item: { ...messageSaved.data.item, rating: 'negative' } }]) {
    assert.throws(() => assertFeedbackSaved(acknowledged, [{ ...messageSaved, data: { ...messageSaved.data, ...patch } }], messageExpected))
  }
})

// A readback asks what the Host stores NOW, so the final write decides. A later
// retraction or a conflicting put must fail even though the first put matched.
test('message feedback readback: the final persisted write must still be the submitted content', () => {
  const readback = broken === 'feedback-empty' ? [] : [messageSaved]
  assertFeedbackReadback(readback, messageExpected)
  const retracted = [...readback, event(12, 'feedback/message-delete', { sessionId: 'session-a', messageId: 'assistant-a' })]
  // The poison hides the retraction behind another message id, so an acceptance
  // that only looked at the first put would still pass.
  const undetected = broken === 'feedback-later-retraction'
    ? [...readback, event(12, 'feedback/message-delete', { sessionId: 'session-a', messageId: 'other-message' })]
    : retracted
  assert.throws(() => assertFeedbackReadback(undetected, messageExpected), /later retraction/)
  const overwritten = [...readback, event(12, 'feedback/message-put', {
    sessionId: 'session-a', item: { ...messageSaved.data.item, note: 'other text', version: 'version-b' },
  })]
  assert.throws(() => assertFeedbackReadback(overwritten, messageExpected), /does not match the submitted content/)
  assert.throws(() => assertFeedbackReadback([], messageExpected), /no persisted Host write/)
  assert.throws(() => assertFeedbackReadback([{ ...messageSaved, seq: 10 }], messageExpected), /no persisted Host write/)
  assert.throws(() => assertFeedbackReadback([{ ...messageSaved, data: { ...messageSaved.data, item: { ...messageSaved.data.item, version: '' } } }], messageExpected), /durable version/)
  assert.deepEqual(feedbackFinalState(retracted, { afterSeq: 10, sessionID: 'session-a', messageID: 'assistant-a' }), { seq: 12, deleted: true })
})

test('session feedback readback: the last record must still be the submitted text and category', () => {
  if (broken !== 'feedback-empty') assertSessionFeedbackReadback([sessionSaved], sessionExpected)
  assert.throws(() => assertSessionFeedbackReadback([], sessionExpected), /no persisted Host write/)
  assert.throws(() => assertSessionFeedbackReadback([{ ...sessionSaved, seq: 10 }], sessionExpected), /no persisted Host write/)
  assert.throws(() => assertSessionFeedbackReadback([{ ...sessionSaved, data: { text: 'lost', category: 'other' } }], sessionExpected), /does not match the submitted content/)
  assert.throws(() => assertSessionFeedbackReadback([{ ...sessionSaved, data: { text: sessionExpected.text, category: 'task-result' } }], sessionExpected), /does not match the submitted content/)
})

const command = [event(11, 'command/run', { name: 'plan', args: '', commandId: 'command-a' }),
  event(12, 'command/done', { commandId: 'command-a', kind: 'success' }), event(14, 'plan/mode', { active: true })]
test('plan: restored Host command and committed mode succeed', () => {
  const events = structuredClone(command)
  if (broken === 'plan-error') events[1].data.kind = 'error'
  if (broken === 'plan-optimistic-only') events.pop()
  assert.ok(planCommandEvidence(events, { afterSeq: 10, args: '' }), 'plan command must succeed')
  assert.ok(planModeEvidence(events, { afterSeq: 10, active: true }), 'optimistic chip needs a committed plan/mode event')
})
test('plan: error, unrelated completion, stale state and mere pending state fail', () => {
  const failed = structuredClone(command); failed[1].data.kind = 'error'
  assert.throws(() => planCommandEvidence(failed, { afterSeq: 10, args: '' }), /Host \/plan command failed/)
  assert.equal(planCommandEvidence([command[0], { ...command[1], data: { commandId: 'other', kind: 'success' } }], { afterSeq: 10, args: '' }), false)
  assert.equal(planCommandEvidence(command, { afterSeq: 14, args: '' }), false)
  const explicitOn = structuredClone(command); explicitOn[0].data.args = 'on'
  assert.ok(planCommandEvidence(explicitOn, { afterSeq: 10, args: ['', 'on'] }))
  assert.equal(planCommandEvidence(explicitOn, { afterSeq: 10, args: 'off' }), false)
  assert.equal(planModeEvidence(command.slice(0, 2), { afterSeq: 10, active: true }), false)
  assert.equal(planModeEvidence(command, { afterSeq: 14, active: true }), false)
  assert.equal(planModeEvidence(command, { afterSeq: 10, active: false }), false)
  const off = [event(15, 'command/run', { name: 'plan', args: 'off', commandId: 'command-off' }),
    event(16, 'command/done', { commandId: 'command-off', kind: 'success' }), event(17, 'plan/mode', { active: false })]
  assert.ok(planCommandEvidence(off, { afterSeq: 14, args: 'off' }))
  assert.ok(planModeEvidence(off, { afterSeq: 14, active: false }))
  assert.equal(planCommandEvidence(off, { afterSeq: 14, args: '' }), false)
})
test('plan: a failure message carries what the Host actually wrote', () => {
  const failed = structuredClone(command); failed[1].data.kind = 'error'; failed[1].data.text = 'plan mode unavailable'
  assert.throws(() => planCommandEvidence(failed, { afterSeq: 10, args: '' }), /kind "error" text "plan mode unavailable"/)
  assert.match(planCommandDiagnostics([], { afterSeq: 10, args: '' }), /expected a \/plan command\/run after seq 10; actual: no plan command/)
  assert.match(planCommandDiagnostics(command.slice(0, 1), { afterSeq: 10, args: 'off' }),
    /expected \/plan args \["off"\]; actual: \[""\]/)
  assert.match(planCommandDiagnostics(command.slice(0, 1), { afterSeq: 10, args: '' }), /command\/done for command-a; actual: still running/)
})

const expectedDelivery = { taskID: 'task-a', sessionID: 'session-a', afterSeq: 10, prompt: 'deliver this reminder', scheduledAt: '2026-11-25T07:00:00.000Z' }
const receipt = { scheduledAt: expectedDelivery.scheduledAt, deliveredAt: '2026-11-25T07:00:00.050Z', messageId: 'reminder-a' }
const task = { sessionId: 'session-a', record: { id: 'task-a' }, lastDelivery: receipt, deliveryHistory: { records: [{ ...receipt, prompt: expectedDelivery.prompt }] } }
const reminder = event(11, 'user/message', { id: 'reminder-a', source: { kind: 'schedule' }, content: [{ type: 'text', text: 'Reminder: ' + expectedDelivery.prompt }] })
test('schedule: restored receipt plus the same actual Host message proves delivery', () => {
  const state = structuredClone(task)
  if (broken === 'schedule-not-delivered') delete state.lastDelivery
  assert.ok(scheduleDeliveryEvidence(state, broken === 'schedule-no-host-message' ? [] : [reminder], expectedDelivery), 'scheduled task was never actually delivered')
})
test('schedule: creation, empty history, receipt alone and unrelated/stale messages fail', () => {
  assert.equal(scheduleDeliveryEvidence({ sessionId: 'session-a', record: { id: 'task-a' } }, [reminder], expectedDelivery), false)
  assert.equal(scheduleDeliveryEvidence({ ...task, deliveryHistory: { records: [] } }, [reminder], expectedDelivery), false)
  assert.equal(scheduleDeliveryEvidence(task, [], expectedDelivery), false)
  for (const events of [[{ ...reminder, seq: 10 }], [{ ...reminder, data: { ...reminder.data, id: 'other' } }],
    [{ ...reminder, data: { ...reminder.data, source: { kind: 'user' } } }], [{ ...reminder, data: { ...reminder.data, content: [] } }]]) {
    assert.equal(scheduleDeliveryEvidence(task, events, expectedDelivery), false)
  }
  assert.throws(() => scheduleDeliveryEvidence({ ...task, sessionId: 'wrong' }, [reminder], expectedDelivery))
  assert.throws(() => scheduleDeliveryEvidence({ ...task, lastDelivery: { ...receipt, scheduledAt: '2026-11-25T06:00:00Z' } }, [reminder], expectedDelivery))
})

const before = { running: 1, interrupted: 0, logouts: 0 }
const after = { running: 0, interrupted: 1, logouts: 1 }
test('account: restored cancellation must produce the transport interruption signal', () => {
  assertAccountInterrupted(before, broken === 'account-request-not-interrupted' ? { ...after, running: 1, interrupted: 0 } : after)
})
test('account: revocation, natural completion and an old interruption never prove cancellation', () => {
  for (const status of [{ ...after, running: 1, interrupted: 0 }, { ...after, interrupted: 0 }, { ...after, logouts: 0 }]) {
    assert.throws(() => assertAccountInterrupted(before, status))
  }
  assert.throws(() => assertAccountInterrupted({ ...before, interrupted: 1 }, after))
})
const signedOutEvidence = {
  phase: 'signed-out-menu',
  nodes: [{ role: 'button', label: '账号菜单' }, { role: 'popup', label: '账号选项' }, { role: 'button', label: '登录' }],
}
test('account: the recorded signed-out menu proves the native state transition', () => {
  const evidence = broken === 'account-still-signed-in'
    ? { ...signedOutEvidence, nodes: [...signedOutEvidence.nodes, { role: 'button', label: '退出登录' }] }
    : signedOutEvidence
  assert.deepEqual(assertSignedOutAccountUI(evidence).labels, ['账号菜单', '账号选项', '登录'])
})
test('account: a logout count, an old phase or a missing 登录 control never proves signed out', () => {
  assert.throws(() => assertSignedOutAccountUI({ ...signedOutEvidence, phase: 'confirmed' }), /recorded after the native state transition/)
  assert.throws(() => assertSignedOutAccountUI({ phase: 'signed-out-menu', nodes: [] }), /must expose the 登录 control/)
  assert.throws(() => assertSignedOutAccountUI({ ...signedOutEvidence, nodes: [{ role: 'button', label: '登录' }, { role: 'button', label: '退出登录' }] }),
    /must not still offer 退出登录/)
  assert.throws(() => assertSignedOutAccountUI({ ...signedOutEvidence, nodes: [{ role: 'button', label: '账号菜单' }, { role: 'button', label: '登录' }] }),
    /open 账号选项 popup/)
  assert.throws(() => assertSignedOutAccountUI(undefined), /recorded after the native state transition/)
})

const copied = '中文 clipboard roundtrip 🧪\nsecond line\n'
const sentinel = 'stale clipboard'
test('clipboard: restored exact native paste roundtrip succeeds', () => {
  assertCopiedText(broken === 'copied-text-noop' ? sentinel : broken === 'copied-text-truncated' ? copied.slice(0, -1) : copied, copied, sentinel)
})
test('clipboard: a success toast, stale content, truncation and substituted text fail', () => {
  for (const actual of ['复制成功', sentinel, copied.slice(0, -1), copied.replace('中文', 'different'), '']) {
    assert.throws(() => assertCopiedText(actual, copied, sentinel))
  }
})
