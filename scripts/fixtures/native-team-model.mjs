// Local Anthropic fixture; only the real SDK performs Team operations and
// writes the roster, task board and conversation journals.
import { createServer } from 'node:http'
import { writeFile } from 'node:fs/promises'
import { Readable } from 'node:stream'
import { scheduleCompletion } from './native-schedule-model.mjs'
import { teamLeadProbeReply } from './native-team-evidence.mjs'
import { planProbePrefix, planProbeReply } from './admin-acceptance-evidence.mjs'

const trigger = '原生 Team 联调验收'
const childPrompt = '原生 Team 子会话首次验收'
const followup = '原生 Team 子会话继续'
const spawnID = 'toolu_native_team_spawn'
const taskID = 'toolu_native_team_task'
// Background-jobs acceptance: the trigger is independent of the Team stages and
// only starts a job when the platform shell tool exposes the job-backed
// `run_in_background` field; otherwise it answers with a skip marker so the
// round-two stage records the environment gap instead of failing.
const jobTrigger = '后台任务面板验收'
const jobCallID = 'toolu_native_team_job'
const jobShell = process.platform === 'win32' ? 'pwsh' : 'bash'
const jobCommand = process.platform === 'win32'
  ? "Write-Output 'qa-rightbar-job-output'; Start-Sleep -Seconds 30"
  : 'echo qa-rightbar-job-output && sleep 30'
const [portFile, upstream] = process.argv.slice(2)
if (!portFile || upstream && !/^http:\/\/127\.0\.0\.1:[1-9]\d{0,4}$/.test(upstream)) {
  throw new Error('Usage: node native-team-model.mjs <fresh port file> [other loopback model origin]')
}

function completion(payload) {
  const value = payload.messages?.at(-1)?.content
  const content = typeof value === 'string' ? [{ type: 'text', text: value }] : Array.isArray(value) ? value : []
  const text = content.filter(block => block.type === 'text').map(block => block.text).join('\n')
  const result = content.find(block => block.type === 'tool_result' && (block.tool_use_id === spawnID || block.tool_use_id === taskID || block.tool_use_id === jobCallID))
  const title = text.startsWith('Generate the session title from this JSON array of human messages:')
  if (title && [trigger, childPrompt, followup].some(marker => text.includes(marker))) return { text: '原生团队验收' }
  // Plan mode queues its own "user switched plan mode" notice ahead of the
  // probe, and the SDK may merge both into one text block without a newline.
  // Find the probe anywhere, then use its whole line for the fixed reply.
  const history = (payload.messages ?? []).flatMap(message => {
    const value = message.content
    if (typeof value === 'string') return [value]
    return Array.isArray(value) ? value.filter(block => block?.type === 'text').map(block => block.text) : []
  }).join('\n')
  const planIndex = history.lastIndexOf(planProbePrefix + ' ')
  const planPrompt = planIndex >= 0 ? history.slice(planIndex).split('\n')[0].trim() : undefined
  if (!title && planPrompt) return { text: planProbeReply(planPrompt) }
  const leadReply = content.filter(block => block.type === 'text').map(block => teamLeadProbeReply(block.text.trim())).find(Boolean)
  if (leadReply) return { text: leadReply }
  if (text.includes(followup)) return { text: '已收到原生子会话续写。' }
  if (text.includes(childPrompt)) return { text: '成员 native-proof 已完成首次回复。' }
  const call = (id, name, input) => payload.tools?.some(tool => tool.name === name && tool.input_schema)
    ? { id, name, input }
    : { text: `原生 Team 夹具失败：官方 SDK 未提供 ${name}。` }
  if (result) {
    if (result.tool_use_id === jobCallID) {
      if (!result.is_error) return { text: '后台任务已启动。' }
      const detail = (Array.isArray(result.content) ? result.content : [])
        .filter(block => block.type === 'text').map(block => block.text).join(' ').trim()
      return { text: `后台任务验收失败：${detail || 'bash 后台调用未执行成功。'}` }
    }
    if (result.is_error) return { text: `原生 Team 夹具失败：${result.tool_use_id} 未执行成功。` }
    return result.tool_use_id === spawnID
      ? call(taskID, 'team_task_create', { subject: '核对原生 Team 菜单', description: '打开成员会话、续写，然后返回主会话。' })
      : { text: '已创建原生成员和共享任务。' }
  }
  // The plan-mode stage leaves its "user switched plan mode" notice queued as a
  // user message ahead of the next prompt, so the fixture's prompt is the end of
  // the merged text rather than its start. A title request carries no tools.
  if ((payload.tools?.length ?? 0) > 0 && text.trimEnd().endsWith(jobTrigger)) {
    const shell = payload.tools.find(tool => tool.name === jobShell)
    if (!shell?.input_schema?.properties) {
      return { text: `后台任务验收跳过：运行时没有 job 服务（模型请求未提供 ${jobShell} 工具）。` }
    }
    if (!Object.hasOwn(shell.input_schema.properties, 'run_in_background')) {
      return { text: `后台任务验收跳过：运行时没有 job 服务（${jobShell} 未暴露 run_in_background）。` }
    }
    return {
      id: jobCallID, name: jobShell,
      input: { command: jobCommand, description: '启动后台任务验收快照', run_in_background: true },
    }
  }
  if (text.trimStart().startsWith(trigger)) {
    return call(spawnID, 'spawn_teammate', { name: 'native-proof', description: '原生 UI 验收成员', context: 'fresh', prompt: childPrompt })
  }
  return null
}

function reply(res, payload, result) {
  res.writeHead(200, { 'Content-Type': 'text/event-stream', 'Cache-Control': 'no-store' })
  const emit = (type, fields = {}) => res.write(`event: ${type}\ndata: ${JSON.stringify({ type, ...fields })}\n\n`)
  emit('message_start', { message: { id: 'msg_native_team_fixture', type: 'message', role: 'assistant', model: payload.model, content: [], stop_reason: null, stop_sequence: null, usage: { input_tokens: 25, output_tokens: 0 } } })
  emit('content_block_start', { index: 0, content_block: result.name
    ? { type: 'tool_use', id: result.id, name: result.name, input: {} }
    : { type: 'text', text: '' } })
  emit('content_block_delta', { index: 0, delta: result.name
    ? { type: 'input_json_delta', partial_json: JSON.stringify(result.input) }
    : { type: 'text_delta', text: result.text } })
  emit('content_block_stop', { index: 0 })
  emit('message_delta', { delta: { stop_reason: result.name ? 'tool_use' : 'end_turn', stop_sequence: null }, usage: { output_tokens: 16 } })
  emit('message_stop')
  res.end()
}

const server = createServer(async (req, res) => {
  if (req.method !== 'POST' || req.url !== '/v1/messages') return res.writeHead(404).end()
  try {
    const chunks = []
    let size = 0
    for await (const chunk of req) {
      size += chunk.length
      if (size > 4 * 1024 * 1024) return res.writeHead(413).end()
      chunks.push(chunk)
    }
    const body = Buffer.concat(chunks)
    const payload = JSON.parse(body)
    const result = scheduleCompletion(payload) ?? completion(payload)
    if (result || !upstream) return reply(res, payload, result ?? { text: '这段回复来自本机 Team 测试模型。' })
    // Preserve the existing rich/approval fixture without modifying it. Only
    // unrecognized turns go to another explicitly local model, without auth.
    const lifetime = new AbortController()
    res.on('close', () => lifetime.abort())
    const response = await fetch(`${upstream}/v1/messages`, {
      method: 'POST', headers: { 'content-type': 'application/json' }, body, redirect: 'error', signal: lifetime.signal,
    })
    res.writeHead(response.status, { 'content-type': response.headers.get('content-type') ?? 'text/plain' })
    if (!response.body) return res.end()
    Readable.fromWeb(response.body).on('error', () => res.destroy()).pipe(res)
  } catch {
    if (!res.headersSent) res.writeHead(400)
    res.end()
  }
})
server.listen(0, '127.0.0.1', () => writeFile(portFile, String(server.address().port), { flag: 'wx' }).catch(() => {
  console.error('Team fixture could not write its fresh port file')
  server.close()
  process.exitCode = 1
}))
