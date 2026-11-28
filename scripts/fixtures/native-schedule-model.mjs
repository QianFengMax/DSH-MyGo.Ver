// The loopback model only requests the installed tool. The real SDK owns
// task creation, session binding, persistence and the returned schedule id.
export const scheduleFixture = Object.freeze({
  trigger: '原生定时任务工具验收',
  callID: 'toolu_native_schedule_create',
  complete: '已通过 SDK 创建定时任务。',
  failure: '原生定时任务夹具失败：',
  title: '核对发布记录',
  prompt: '核对 release-note.md 的发布状态，并汇报结论。',
  everySeconds: 3600,
})

export const scheduleCreateInput = Object.freeze({
  title: scheduleFixture.title,
  prompt: scheduleFixture.prompt,
  every_seconds: scheduleFixture.everySeconds,
})

export function scheduleCompletion(payload) {
  const message = payload.messages?.at(-1)
  if (message?.role !== 'user') return null
  const content = typeof message.content === 'string'
    ? [{ type: 'text', text: message.content }]
    : Array.isArray(message.content) ? message.content : []
  const text = content.filter(block => block.type === 'text').map(block => block.text).join('\n')
  if (!payload.tools?.length && text.startsWith('Generate the session title from this JSON array of human messages:') && text.includes(scheduleFixture.trigger)) {
    return { text: '发布记录提醒验收' }
  }
  const result = content.find(block => block.type === 'tool_result' && block.tool_use_id === scheduleFixture.callID)
  const failed = detail => ({ text: scheduleFixture.failure + detail })
  if (result) {
    if (result.is_error) return failed('schedule_create 执行失败。')
    try {
      const rendered = typeof result.content === 'string' ? result.content
        : result.content.filter(block => block.type === 'text').map(block => block.text).join('\n')
      const record = JSON.parse(rendered)
      if (typeof record.id !== 'string' || !record.id || record.title !== scheduleFixture.title ||
          record.prompt !== scheduleFixture.prompt || record.kind !== 'every' ||
          record.everySeconds !== scheduleFixture.everySeconds || record.deliveryMode !== 'host') {
        return failed('SDK 未返回预期的已创建任务。')
      }
      return { text: scheduleFixture.complete }
    } catch {
      return failed('SDK 返回的创建结果不是可读取的任务记录。')
    }
  }
  if (!text.trimStart().startsWith(scheduleFixture.trigger)) return null
  const tool = payload.tools?.find(candidate => candidate.name === 'schedule_create')
  const schema = tool?.input_schema
  if (schema?.type !== 'object' || schema.properties?.title?.type !== 'string' ||
      schema.properties?.prompt?.type !== 'string' ||
      !['number', 'integer'].includes(schema.properties?.every_seconds?.type) ||
      !schema.required?.includes('title') || !schema.required?.includes('prompt') ||
      schema.required.some(name => !Object.hasOwn(scheduleCreateInput, name))) {
    return failed('官方 SDK 未提供兼容的 schedule_create 工具。')
  }
  return { id: scheduleFixture.callID, name: tool.name, input: { ...scheduleCreateInput } }
}
