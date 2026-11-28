// Journal evidence for native Team navigation. Transcript text can predate a
// click, so a continuation must bind a new human prompt to its own finished turn.
export const teamLeadProbePrefix = '原生 Team 返回主会话后续写'
export function teamLeadProbeReply(prompt) {
  const marker = prompt.startsWith(teamLeadProbePrefix + ' ') ? prompt.slice(teamLeadProbePrefix.length + 1) : ''
  return /^[a-f\d]{8}(?:-[a-f\d]{4}){3}-[a-f\d]{12}$/.test(marker)
    ? `已在原主会话处理新消息：${marker}。` : null
}

const textContent = message => (message?.content ?? []).filter(block => block.type === 'text').map(block => block.text).join('\n')

export function journalSettled(events) {
  const boundary = events.findLast(event => event.type === 'turn/start' || event.type === 'turn/end')
  return boundary?.type === 'turn/end' && boundary.data?.reason?.kind === 'completed'
}

export function conversationSettled(tree) {
  return tree.some(node => node.role === 'status' && node.label === 'DSH 已连接') &&
    tree.some(node => node.role === 'button' && node.label === '发送消息 · Ctrl+Enter') &&
    !tree.some(node => node.role === 'button' && node.label === '中断当前会话')
}

export function completedPromptTurn(events, { afterSeq, prompt, reply }) {
  const human = events.find(event => event.seq > afterSeq && event.type === 'user/message' &&
    event.data?.source?.kind === 'user' && textContent(event.data) === prompt)
  if (!human) return false
  // The SDK records turn/start before the human message is appended.
  const start = events.findLast(event => event.seq < human.seq && event.type === 'turn/start')
  if (!start || start.seq <= afterSeq) return false
  const assistant = events.find(event => event.seq > human.seq && event.type === 'assistant/message' &&
    event.data?.turn === start.data.turn && event.data.interrupted !== true &&
    typeof event.data.message?.id === 'string' && textContent(event.data.message) === reply)
  if (!assistant) return false
  const end = events.find(event => event.seq > assistant.seq && event.type === 'turn/end' && event.data?.turn === start.data.turn)
  if (end?.data?.reason?.kind !== 'completed' || !journalSettled(events)) return false
  return { turn: start.data.turn, startSeq: start.seq, promptSeq: human.seq, assistantSeq: assistant.seq, assistantID: assistant.data.message.id, endSeq: end.seq }
}
