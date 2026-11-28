// Run only while holding the repository's GUI lock. The local model is the only substituted service.
import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { isMainThread, parentPort, Worker, workerData } from 'node:worker_threads'
import { seedProfile } from './fixtures/fake-profile.mjs'
import { createDurableReader } from './fixtures/durable-session-events.mjs'

const promptPrefix = '推荐卡原生验收：'
const titles = { create: 'P12 创建验收', dismiss: 'P12 忽略验收', cancel: 'P12 取消验收', plugin: 'P13 插件验收' }

function textsOf(payload) {
  return (payload.messages ?? []).flatMap(message => typeof message.content === 'string' ? [message.content] :
    (message.content ?? []).filter(block => block.type === 'text').map(block => block.text))
}
function creatorOf(texts) {
  for (const text of texts) {
    const packageMatch = text.match(/"packageName"\s*:\s*("(?:[^"\\]|\\.)*")/u)
    const directoryMatch = text.match(/"directory"\s*:\s*("(?:[^"\\]|\\.)*")/u)
    if (packageMatch && directoryMatch) return { packageName: JSON.parse(packageMatch[1]), directory: JSON.parse(directoryMatch[1]), hold: text.includes(titles.cancel) }
  }
}
async function serveFixture() {
  const server = createServer(async (req, res) => {
    if (req.method !== 'POST' || req.url !== '/v1/messages') { res.writeHead(404).end(); return }
    const chunks = []
    for await (const chunk of req) chunks.push(chunk)
    let payload
    try { payload = JSON.parse(Buffer.concat(chunks)) } catch { res.writeHead(400).end(); return }
    res.writeHead(200, { 'Content-Type': 'text/event-stream', 'Cache-Control': 'no-cache' })
    const emit = (type, fields) => res.write('event: ' + type + '\ndata: ' + JSON.stringify({ type, ...fields }) + '\n\n')
    emit('message_start', { message: { id: 'msg_recommendation_fixture', type: 'message', role: 'assistant', model: payload.model, content: [], stop_reason: null, stop_sequence: null, usage: { input_tokens: 30, output_tokens: 0 } } })
    const block = (value, type = 'text', id) => {
      emit('content_block_start', { index: 0, content_block: type === 'text' ? { type, text: '' } : { type, id, name: value.name, input: {} } })
      emit('content_block_delta', { index: 0, delta: type === 'text' ? { type: 'text_delta', text: value } : { type: 'input_json_delta', partial_json: JSON.stringify(value.input) } })
      emit('content_block_stop', { index: 0 })
    }
    const finish = reason => {
      emit('message_delta', { delta: { stop_reason: reason, stop_sequence: null }, usage: { output_tokens: 120 } })
      emit('message_stop', {})
      res.end()
    }
    const call = (toolName, values, id) => {
      const tool = payload.tools?.find(tool => tool.name === toolName)
      assert.ok(tool, 'Installed runtime did not advertise ' + toolName)
      const schema = tool.input_schema ?? tool.parameters
      const input = Object.fromEntries(Object.entries(values).filter(([key]) => schema?.properties?.[key] !== undefined))
      for (const key of schema?.required ?? []) assert.ok(Object.hasOwn(input, key), 'No fixture value for required ' + toolName + '.' + key)
      block({ name: tool.name, input }, 'tool_use', id)
      finish('tool_use')
    }
    try {
      const texts = textsOf(payload)
      if (!payload.tools?.length) { block('推荐卡验收'); finish('end_turn'); return }
      const creator = creatorOf(texts)
      if (creator) {
        if (creator.hold) { block('等待用户取消创建。'); return }
        assert.match(creator.packageName, /^@dsh-local\/view-[a-f0-9-]{36}$/u)
        const manifest = { name: creator.packageName, version: '1.0.0', type: 'module', exports: { '.': './index.mjs' }, dsh: { bundle: { patch: './cordis.patch.yml' } } }
        const files = [
          ['package.json', JSON.stringify(manifest, null, 2) + '\n'],
          ['cordis.patch.yml', JSON.stringify([{ insert: [{ id: creator.packageName + ':fixture', name: creator.packageName }] }], null, 2) + '\n'],
          ['index.mjs', 'export const name = "recommendation-card-fixture";\nexport function apply(ctx) { ctx.effect(() => () => {}); }\n'],
        ]
        const last = payload.messages?.at(-1)
        const result = Array.isArray(last?.content) ? last.content.find(block => block.type === 'tool_result' && block.tool_use_id?.startsWith('toolu_recommendation_')) : undefined
        if (result?.is_error) throw new Error('Creation tool failed: ' + JSON.stringify(result.content))
        const previous = result ? Number(result.tool_use_id.slice('toolu_recommendation_'.length)) : -1
        const next = previous + 1
        if (next < files.length) {
          const [file, content] = files[next]
          const args = { file_path: path.join(creator.directory, file), content }
          if (payload.tools.some(tool => tool.name === 'write')) call('write', args, 'toolu_recommendation_' + next)
          else call('run_code', { code: 'console.log(await tools.write(' + JSON.stringify(args) + '))', description: 'Write isolated recommendation acceptance package file' }, 'toolu_recommendation_' + next)
        } else if (next === files.length) call('structured_output', { ready: true }, 'toolu_recommendation_' + next)
        else { block('创建文件已写入。'); finish('end_turn') }
        return
      }
      const prompt = [...texts].reverse().find(text => text.includes(promptPrefix))
      assert.ok(prompt, 'Request did not contain a recommendation fixture prompt')
      const mode = Object.keys(titles).find(mode => prompt.includes(promptPrefix + mode))
      assert.ok(mode, 'Unknown recommendation fixture mode')
      const card = mode === 'plugin'
        ? { action: 'enable_official_plugin', title: titles.plugin, brief: '仅从当前官方目录启用这个可选插件。', details: { name: workerData.pluginName } }
        : { action: 'create_personalized_page', title: titles[mode], brief: mode === 'cancel' ? '保持创建任务运行，等待用户从卡片取消。' : '生成一个只注册自身可移除生命周期的验收插件，不读取数据、不联网、不增加独立操作。', details: { slot: 'sidebar-right', initialContent: '# 推荐卡生命周期验收' } }
      block('~~~action-card\n' + JSON.stringify(card) + '\n~~~')
      finish('end_turn')
    } catch (error) {
      writeFileSync(path.join(workerData.testRoot, 'fixture-error.txt'), String(error.stack ?? error))
      block('验收 fixture 失败：' + error.message)
      finish('end_turn')
    }
  })
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve))
  parentPort.postMessage({ port: server.address().port })
}

async function runNative() {
  const root = fileURLToPath(new URL('..', import.meta.url))
  const runtime = process.argv[2] ?? process.env.DSH_MYGO_RUNTIME_ROOT
  const driver = path.resolve(process.argv[3] ?? path.join(root, '.research/windows-probe/mygo-automation.exe'))
  const app = path.resolve(process.argv[4] ?? path.join(root, 'dist/DSH-MyGo-automation.exe'))
  const pluginName = process.argv[5] ?? '@dsh-local/not-an-official-recommendation'
  if (!runtime) throw new Error('Usage: node scripts/test-recommendation-cards-desktop.mjs <installed runtime> [driver.exe] [app.exe] [eligible official optional plugin name]')
  for (const file of [driver, app, path.join(runtime, 'node_modules/@deepseek-ai/dsh/lib/profile-boot.js')]) assert.ok(existsSync(file), 'Missing: ' + file)
  const scratch = path.join(root, '.research')
  mkdirSync(scratch, { recursive: true })
  const testRoot = mkdtempSync(path.join(scratch, 'recommendation-cards-e2e-'))
  const state = path.join(testRoot, 'state')
  const project = path.join(testRoot, '推荐卡验收')
  const socket = path.join(testRoot, 'app.sock')
  const environmentKeys = new Set(['PATH', 'PATHEXT', 'SYSTEMROOT', 'WINDIR', 'COMSPEC', 'SYSTEMDRIVE', 'NUMBER_OF_PROCESSORS'])
  const env = {
    ...Object.fromEntries(Object.entries(process.env).filter(([key]) => environmentKeys.has(key.toUpperCase()))),
    TEMP: path.join(testRoot, 'tmp'), TMP: path.join(testRoot, 'tmp'),
    HOME: path.join(testRoot, 'home'), USERPROFILE: path.join(testRoot, 'home'),
    APPDATA: path.join(testRoot, 'appdata'), LOCALAPPDATA: path.join(testRoot, 'cache'),
    MYGO_AUTOMATION: socket, MYGO_AUTOMATION_SESSION: 'recommendations-' + path.basename(testRoot),
    DEEPSEEK_API_KEY: 'recommendation-fixture-not-a-real-key',
  }
  for (const directory of [state, project, env.TEMP, env.HOME, env.APPDATA, env.LOCALAPPDATA]) mkdirSync(directory, { recursive: true })
  seedProfile(env.HOME)
  const evidence = { testRoot, pluginName, stages: [] }
  const worker = new Worker(new URL(import.meta.url), { workerData: { pluginName, testRoot } })
  let desktop, attached = false, reader
  const exited = child => child && (child.exitCode !== null || child.signalCode !== null)
  async function eventually(check, what, timeout = 45000) {
    const deadline = Date.now() + timeout
    while (Date.now() < deadline) {
      if (desktop?.startError) throw desktop.startError
      const value = check()
      if (value) return value
      if (exited(desktop)) throw new Error(what + ': desktop exited with ' + (desktop.exitCode ?? desktop.signalCode))
      await delay(100)
    }
    throw new Error('Timed out: ' + what)
  }
  const driverOut = path.join(testRoot, 'driver.stdout'), driverErr = path.join(testRoot, 'driver.stderr')
  function runDriver(args, timeout = 8000) {
    const stdout = openSync(driverOut, 'w'), stderr = openSync(driverErr, 'w')
    try {
      const result = spawnSync(driver, args, { env, cwd: root, windowsHide: true, timeout, stdio: ['ignore', stdout, stderr] })
      if (result.error) throw result.error
      return { status: result.status, stdout: readFileSync(driverOut, 'utf8'), stderr: readFileSync(driverErr, 'utf8') }
    } finally { closeSync(stdout); closeSync(stderr) }
  }
  function drive(...args) {
    const result = runDriver(args)
    assert.equal(result.status, 0, args.join(' ') + '\n' + result.stderr)
    return result.stdout
  }
  const nodes = () => JSON.parse(drive('snapshot', '--json')).nodes
  const key = chord => drive('key', chord, '--settle', '--timeout', '3s')
  async function click(label) {
    const node = await eventually(() => nodes().find(node => node.label === label && node.actions?.includes('press') && !node.states?.includes('disabled')), label)
    drive('press', 'id=' + node.id, '--settle', '--timeout', '3s')
  }
  function screenshot(name) {
    const file = path.join(testRoot, name + '.png')
    drive('screenshot', file)
    writeFileSync(path.join(testRoot, name + '.tree.json'), JSON.stringify(nodes(), null, 2) + '\n')
    return file
  }
  const projectDigest = createHash('sha256').update(path.normalize(project).toLowerCase()).digest('hex').slice(0, 32)
  const savedSession = () => {
    const file = path.join(state, 'workspace.json')
    return existsSync(file) ? JSON.parse(readFileSync(file, 'utf8')).projects.find(item => path.normalize(item.path).toLowerCase() === path.normalize(project).toLowerCase())?.sessionId : undefined
  }
  function events(sessionID) {
    reader ??= createDurableReader(path.resolve(runtime), path.join(state, 'runtimes', projectDigest, 'sessions'))
    try { return reader.readEvents(sessionID) } catch (error) { if (['ENOENT', 'DURABLE_SESSION_INCOMPLETE'].includes(error.code)) return []; throw error }
  }
  function decisionOf(sessionID, cardID) {
    return events(sessionID).filter(event => (event.type === 'action-cards/decision' || event.type === 'plugin:action-cards/decision' && event.ignorable === true) && event.data?.cardId === cardID).at(-1)?.data
  }
  async function proposal(mode) {
    const previousSessionID = savedSession()
    key('Ctrl+N')
    key('Ctrl+L')
    drive('type', promptPrefix + mode, '--settle', '--timeout', '3s')
    key('Ctrl+Enter')
    await eventually(() => nodes().some(node => node.label === titles[mode]), titles[mode])
    const sessionID = await eventually(() => { const value = savedSession(); return value && value !== previousSessionID && value }, 'persisted new session ID')
    const event = await eventually(() => events(sessionID).find(event => event.type === 'assistant/message' && event.data?.message?.content?.some(block => block.type === 'text' && block.text?.includes(titles[mode]))), 'durable AssistantMessage offering the card')
    const cardID = event.data.message.id
    assert.equal(typeof cardID, 'string')
    assert.notEqual(cardID, String(event.seq), 'Card identity must be AssistantMessage.id, not the transcript sequence')
    assert.equal(decisionOf(sessionID, cardID), undefined, 'A new card has no recorded decision before a click')
    screenshot(mode + '-offered')
    return { sessionID, cardID }
  }
  async function phase(card, expected, name) {
    const decision = await eventually(() => { const value = decisionOf(card.sessionID, card.cardID); return value?.phase === expected && value }, 'recorded ' + expected, 90000)
    assert.equal(decision.action, 'create_personalized_page')
    const copy = { dismissed: '已忽略', creating: '正在后台创建', cancelled: '已取消', installed: '已安装', removed: '已移除' }[expected]
    await eventually(() => nodes().some(node => node.label === copy), 'Go card shows ' + copy)
    evidence.stages.push({ ...card, decision, screenshot: screenshot(name) })
    return decision
  }
  try {
    const { port } = await new Promise((resolve, reject) => { worker.once('message', resolve); worker.once('error', reject) })
    env.DEEPSEEK_BASE_URL = 'http://127.0.0.1:' + port
    const log = openSync(path.join(testRoot, 'desktop.log'), 'a')
    try {
      desktop = spawn(app, ['-runtime', path.resolve(runtime), '-state', state, '-project', project, '-node', process.execPath, '-use-provider-env'], { env, cwd: root, stdio: ['ignore', log, log], windowsHide: false })
      desktop.on('error', error => { desktop.startError = error })
    } finally { closeSync(log) }
    await eventually(() => runDriver(['open', '--socket', socket], 3000).status === 0, 'native automation socket')
    attached = true
    await eventually(() => drive('windows').includes('[content] "DSH-MyGo"'), 'content window')
    await eventually(() => nodes().some(node => node.label?.includes('探索未至之境')), 'connected project', 60000)

    const dismissed = await proposal('dismiss')
    await click('暂不需要')
    await phase(dismissed, 'dismissed', 'creation-dismissed')
    assert.ok(!nodes().some(node => node.label === '创建' && node.actions?.includes('press')), 'Dismissed card does not offer create')

    const cancelled = await proposal('cancel')
    await click('创建')
    await phase(cancelled, 'creating', 'creation-running')
    await click('取消创建')
    await phase(cancelled, 'cancelled', 'creation-cancelled')

    const created = await proposal('create')
    await click('创建')
    const installed = await phase(created, 'installed', 'creation-installed')
    assert.match(installed.data?.bundleName ?? '', /^@dsh-local\/view-[a-f0-9-]{36}$/u)
    const generatedID = installed.data.bundleName.slice('@dsh-local/view-'.length)
    const retained = path.join(project, '.dsh-created-plugins', generatedID, 'package.json')
    assert.ok(existsSync(retained), 'Creation ran the real child tools and retained its source')
    assert.equal(JSON.parse(readFileSync(retained, 'utf8')).name, installed.data.bundleName)
    await click('撤销')
    await phase(created, 'removed', 'creation-removed')
    assert.ok(existsSync(retained), 'Undo retains generated source')
    await click('恢复')
    const restored = await phase(created, 'installed', 'creation-restored')
    assert.equal(restored.data.bundleName, installed.data.bundleName, 'Restore reuses the recorded package identity')

    const plugin = await proposal('plugin')
    if (process.argv[5]) {
      await eventually(() => nodes().some(node => node.label?.startsWith('查看详情：') && node.label !== '查看详情：' + titles.plugin), 'Host describe catalog title')
      await click('启用')
      const decision = await eventually(() => decisionOf(plugin.sessionID, plugin.cardID), 'recorded plugin decision')
      assert.ok(['enabled', 'already-enabled'].includes(decision.phase), 'Real PluginManager must enable the eligible optional bundle: ' + JSON.stringify(decision))
      evidence.stages.push({ ...plugin, decision, screenshot: screenshot('plugin-enabled') })
    } else {
      await eventually(() => nodes().some(node => node.label === '这个插件当前无法启用，请在插件页检查。'), 'real describe refusal for a noncatalog name')
      assert.ok(!nodes().some(node => node.label === '启用' && node.actions?.includes('press')), 'Refused description offers no enable button')
      evidence.stages.push({ ...plugin, refusal: 'unavailable', screenshot: screenshot('plugin-refused') })
      await click('暂不需要')
      const decision = await eventually(() => decisionOf(plugin.sessionID, plugin.cardID), 'recorded plugin dismissal')
      assert.equal(decision.phase, 'dismissed')
      evidence.stages.push({ ...plugin, decision, screenshot: screenshot('plugin-dismissed') })
    }
    key('Ctrl+W')
    await eventually(() => exited(desktop), 'normal desktop exit')
    attached = false
    assert.equal(desktop.exitCode, 0)
    writeFileSync(path.join(testRoot, 'evidence.json'), JSON.stringify(evidence, null, 2) + '\n')
    console.log('PASS recommendation cards: ' + testRoot)
  } catch (error) {
    if (attached && !exited(desktop)) {
      try { screenshot('failure') } catch (captureError) { console.error('Failure capture: ' + captureError.message) }
    }
    console.error('Native recommendation evidence: ' + testRoot)
    throw error
  } finally {
    if (desktop && !exited(desktop)) desktop.kill()
    await worker.terminate()
  }
}

if (isMainThread) await runNative()
else await serveFixture()
