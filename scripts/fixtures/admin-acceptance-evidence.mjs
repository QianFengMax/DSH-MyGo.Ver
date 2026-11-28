// Shared acceptance predicates. UI copy alone never proves a Host mutation.
// Every predicate answers with either the evidence it read or a concrete
// expected/actual failure; none of them treats an error, an empty result or a
// client-side acknowledgement as success.
import assert from 'node:assert/strict'

export const planProbePrefix = '原生计划状态验收'
export function planProbeReply(prompt) {
  if (!prompt.startsWith(planProbePrefix + ' ')) return null
  return '已确认计划状态：' + prompt.slice(planProbePrefix.length + 1) + '。\n原样复制第二行：中文 clipboard 🧪 <>&'
}

export function textContent(message) {
  return (message?.content ?? []).filter(block => block.type === 'text').map(block => block.text).join('\n')
}

// The journal tail that decides whether a /plan click really committed. A
// rejected command leaves command/done kind="error" plus its Host text; a click
// that never reached the Host leaves no command/run at all. Both are failures,
// and the message must carry what was actually written.
export function planCommandDiagnostics(events, { afterSeq, args }) {
  const inputs = Array.isArray(args) ? args : [args]
  const runs = events.filter(event => event.seq > afterSeq && event.type === 'command/run' && event.data?.name === 'plan')
  if (!runs.length) {
    return `expected a /plan command/run after seq ${afterSeq}; actual: no plan command in ${events.length} events (last seq ${events.at(-1)?.seq ?? 'none'})`
  }
  const run = runs.find(event => inputs.includes(event.data.args?.trim()))
  if (!run) return `expected /plan args ${JSON.stringify(inputs)}; actual: ${JSON.stringify(runs.map(event => event.data.args ?? null))}`
  const done = events.find(event => event.seq > run.seq && event.type === 'command/done' && event.data?.commandId === run.data.commandId)
  if (!done) return `expected command/done for ${run.data.commandId}; actual: still running`
  return `expected command/done kind "success"; actual: kind ${JSON.stringify(done.data.kind)} text ${JSON.stringify(done.data.text ?? '')}`
}

export function planCommandEvidence(events, { afterSeq, args }) {
  const inputs = Array.isArray(args) ? args : [args]
  const run = events.find(event => event.seq > afterSeq && event.type === 'command/run' &&
    event.data?.name === 'plan' && inputs.includes(event.data.args?.trim()))
  if (!run) return false
  assert.ok(typeof run.data.commandId === 'string' && run.data.commandId.length > 0, 'Host /plan command has a durable identity')
  const done = events.find(event => event.seq > run.seq && event.type === 'command/done' && event.data?.commandId === run.data.commandId)
  if (!done) return false
  assert.equal(done.data.kind, 'success', 'Host /plan command failed: ' + planCommandDiagnostics(events, { afterSeq, args }))
  return { runSeq: run.seq, doneSeq: done.seq, commandId: run.data.commandId, args: run.data.args ?? '' }
}

export function planModeEvidence(events, { afterSeq, active }) {
  const mode = events.find(event => event.seq > afterSeq && event.type === 'plan/mode' && event.data?.active === active)
  return mode ? { seq: mode.seq, active } : false
}

export function assertFeedbackSaved(outcome, events, { afterSeq, sessionID, messageID, text, category }) {
  assert.equal(outcome?.ok, true, 'feedback save rejected: ' + (outcome?.copy ?? 'no acknowledgement'))
  const event = events.find(event => event.seq > afterSeq && (messageID
    ? event.type === 'feedback/message-put' && event.data?.sessionId === sessionID &&
      event.data.item?.messageId === messageID && event.data.item.rating === 'positive' &&
      event.data.item.note === text && event.data.item.category === category && typeof event.data.item.version === 'string' && event.data.item.version.length > 0
    : event.type === 'feedback/record' && event.data?.text === text && event.data.category === category))
  assert.ok(event, 'feedback acknowledgement has no matching fresh persisted Host event')
  return { seq: event.seq, type: event.type, messageID }
}

// The last persisted write for one message, not the first: a later retraction
// or conflicting put means the submitted content is no longer what the Host
// stores, so a readback that only finds the first event would still pass.
export function feedbackFinalState(events, { afterSeq, sessionID, messageID }) {
  assert.ok(typeof messageID === 'string' && messageID, 'feedback readback requires the targeted assistant message id')
  const writes = events.filter(event => event.seq > afterSeq && (event.type === 'feedback/message-put'
    ? event.data?.sessionId === sessionID && event.data.item?.messageId === messageID
    : event.type === 'feedback/message-delete' && event.data?.sessionId === sessionID && event.data.messageId === messageID))
  if (!writes.length) return false
  const last = writes.at(-1)
  return last.type === 'feedback/message-delete'
    ? { seq: last.seq, deleted: true }
    : { seq: last.seq, deleted: false, item: last.data.item }
}

export function assertFeedbackReadback(events, { afterSeq, sessionID, messageID, text, category }) {
  const final = feedbackFinalState(events, { afterSeq, sessionID, messageID })
  assert.ok(final, 'feedback readback found no persisted Host write for the targeted message')
  assert.equal(final.deleted, false, 'feedback readback found a later retraction; the submitted content is no longer stored')
  assert.deepEqual(
    { note: final.item?.note, category: final.item?.category, rating: final.item?.rating },
    { note: text, category, rating: 'positive' },
    'feedback readback does not match the submitted content: expected ' + JSON.stringify({ note: text, category, rating: 'positive' }) +
      ' actual ' + JSON.stringify({ note: final.item?.note, category: final.item?.category, rating: final.item?.rating }),
  )
  assert.ok(typeof final.item?.version === 'string' && final.item.version.length > 0, 'feedback readback has no durable version')
  return final
}

export function sessionFeedbackFinalState(events, { afterSeq }) {
  const writes = events.filter(event => event.seq > afterSeq && event.type === 'feedback/record')
  return writes.length ? { seq: writes.at(-1).seq, record: writes.at(-1).data } : false
}

export function assertSessionFeedbackReadback(events, { afterSeq, text, category }) {
  const final = sessionFeedbackFinalState(events, { afterSeq })
  assert.ok(final, 'session feedback readback found no persisted Host write')
  assert.deepEqual({ text: final.record?.text, category: final.record?.category }, { text, category },
    'session feedback readback does not match the submitted content: expected ' + JSON.stringify({ text, category }) +
      ' actual ' + JSON.stringify({ text: final.record?.text, category: final.record?.category }))
  return final
}

export function scheduleDeliveryEvidence(task, events, { taskID, sessionID, afterSeq, prompt, scheduledAt }) {
  if (!task?.lastDelivery) return false
  assert.equal(task.record?.id, taskID, 'delivery belongs to the created task')
  assert.equal(task.sessionId, sessionID, 'delivery retains the original conversation binding')
  const receipt = task.lastDelivery
  assert.equal(receipt.scheduledAt, scheduledAt, 'receipt acknowledges the committed due occurrence')
  assert.ok(Number.isFinite(Date.parse(receipt.deliveredAt)) && Date.parse(receipt.deliveredAt) >= Date.parse(scheduledAt), 'receipt has an actual delivery time after its due time')
  assert.equal(typeof receipt.messageId, 'string', 'receipt identifies the persisted reminder')
  assert.ok(receipt.messageId.length > 0, 'receipt message identity is nonempty')
  if (receipt.targetSessionId !== undefined) assert.equal(receipt.targetSessionId, sessionID, 'receipt targets the creating conversation')
  const history = task.deliveryHistory?.records?.find(item => item.messageId === receipt.messageId)
  if (!history) return false
  assert.equal(history.scheduledAt, receipt.scheduledAt, 'history and receipt acknowledge the same occurrence')
  assert.equal(history.deliveredAt, receipt.deliveredAt, 'history and receipt agree on the actual delivery')
  assert.equal(history.prompt, prompt, 'history retains the delivered prompt')
  // The reminder itself is the delivery proof: the SDK injects the due
  // occurrence as a user message whose source is the schedule domain
  // (MessageSourceMap schedule: { kind: 'schedule' }), so the receipt, the
  // retained history and that persisted message must all agree.
  const message = events.find(event => event.seq > afterSeq && event.type === 'user/message' &&
    event.data?.id === receipt.messageId && event.data.source?.kind === 'schedule' && textContent(event.data).includes(prompt))
  return message
    ? { messageID: receipt.messageId, messageSeq: message.seq, scheduledAt, deliveredAt: receipt.deliveredAt }
    : false
}

export function assertAccountInterrupted(before, after) {
  assert.equal(before.running, 1, 'account request was running before confirmation')
  assert.equal(after.logouts, before.logouts + 1, 'confirmation revoked exactly one account grant')
  assert.equal(after.running, 0, 'sign-out closed the in-flight account request')
  assert.equal(after.interrupted, before.interrupted + 1, 'the held response observed cancellation before its normal end')
  return true
}

// The native evidence recorded after the confirmed sign-out. A logout count on
// the fixture alone never proves the window moved to its signed-out state.
export function assertSignedOutAccountUI(evidence) {
  assert.equal(evidence?.phase, 'signed-out-menu', 'sign-out UI evidence must be recorded after the native state transition')
  const nodes = Array.isArray(evidence.nodes) ? evidence.nodes : []
  const labels = nodes.map(node => node.label)
  const signIn = nodes.find(node => node.role === 'button' && node.label === '登录')
  assert.ok(signIn, 'signed-out account menu must expose the 登录 control; actual labels: ' + JSON.stringify(labels))
  assert.equal(nodes.some(node => node.label === '退出登录'), false, 'signed-out account menu must not still offer 退出登录; actual labels: ' + JSON.stringify(labels))
  assert.equal(nodes.some(node => node.label === '账号选项'), true, 'signed-out menu evidence must include the open 账号选项 popup; actual labels: ' + JSON.stringify(labels))
  return { signIn: signIn.label, labels }
}

export function assertCopiedText(actual, expected, sentinel) {
  assert.equal(typeof expected, 'string')
  assert.ok(expected.length > 0 && expected !== sentinel, 'copy expectation is a nonempty source distinct from the seeded clipboard')
  assert.equal(actual, expected, 'copied text survives a native clipboard paste roundtrip without truncation or substitution')
  return true
}
