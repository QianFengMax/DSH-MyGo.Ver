import assert from 'node:assert/strict'
import { randomUUID } from 'node:crypto'
import { existsSync, readFileSync } from 'node:fs'
import { createServer } from 'node:http'
import path from 'node:path'
import { createDurableReader } from './durable-session-events.mjs'
import { completedPromptTurn, conversationSettled, journalSettled, teamLeadProbePrefix, teamLeadProbeReply } from './native-team-evidence.mjs'

export async function startNativeModelDirectory() {
  const state = { requests: 0 }
  const server = createServer((req, res) => {
    if (req.method !== 'GET' || req.url !== '/v1/models') { res.writeHead(404).end(); return }
    state.requests++
    res.writeHead(200, { 'content-type': 'application/json' }).end(JSON.stringify({
      object: 'list', data: [
        { id: 'native-fixture-model', object: 'model', owned_by: 'native-fixture', name: '本机原生模型' },
        { id: 'native-fixture-vision', object: 'model', owned_by: 'native-fixture', name: '本机视觉模型' },
      ], has_more: false,
    }))
  })
  await new Promise((resolve, reject) => { server.once('error', reject); server.listen(0, '127.0.0.1', resolve) })
  return { origin: `http://127.0.0.1:${server.address().port}`, state, close: () => new Promise(resolve => { server.closeAllConnections(); server.close(resolve) }) }
}

export function nativeAdminFlows(ctx) {
  const { state, projectDigest, profilePatch, credentialsFile, readJSON, readYAML, nodes, within, label, actionable,
    waitFor, waitText, click, fill, key, type, drive, screenshot, savedProject, eventually, runtime, durableSessionRoot,
    desktop: currentDesktop, setStage, modelDirectory } = ctx
  const projectionFile = id => path.join(state, 'runtimes', projectDigest, 'storages', 'session_projcache', 'sessions', `${id}.json`)
  const projection = (id, name) => {
    const file = projectionFile(id)
    if (!existsSync(file)) return undefined
    try { return readJSON(file).record?.rows?.[name]?.val } catch { return undefined }
  }
  const durable = (id, name, predicate, description) => eventually(() => {
    const value = projection(id, name)
    return predicate(value) ? value : false
  }, description, currentDesktop(), 30_000)
  const profile = ns => (readYAML(profilePatch) ?? []).find(entry => entry.id === ns)?.config
  const reader = () => createDurableReader(runtime, durableSessionRoot)
  const journalEvidence = (id, predicate, description, timeout = 45_000) => eventually(() => {
    try { return predicate(reader().readSession(id)) } catch (error) {
      if (error?.code === 'ENOENT' || error?.code === 'DURABLE_SESSION_INCOMPLETE') return false
      throw error
    }
  }, description, currentDesktop(), timeout)
  const settledConversation = (id, description) => journalEvidence(id, session =>
    journalSettled(session.events) && conversationSettled(nodes()) ? session : false, description)
  const durablePermission = (id, preset, description) => eventually(() => {
    try { return reader().readSession(id).latest.permissions?.data?.preset === preset } catch (error) {
      if (error?.code === 'ENOENT' || error?.code === 'DURABLE_SESSION_INCOMPLETE') return false
      throw error
    }
  }, description, currentDesktop(), 30_000)
  const durableAgentPreset = (id, preset) => eventually(() => {
    try { return reader().readSession(id).latest.agentPreset?.data?.agentPreset === preset } catch (error) {
      if (error?.code === 'ENOENT' || error?.code === 'DURABLE_SESSION_INCOMPLETE') return false
      throw error
    }
  }, `exact ${preset} preset persisted in the SDK journal`, currentDesktop(), 30_000)
  const unwrapKey = node => typeof node.key === 'string' ? node.key.replace(/^\{(.*)\}$/, '$1') : node.key
  const staleElement = error => /no_element|stale/i.test(String(error?.message ?? error))
  async function pressNode(node, scope) {
    const expectedKey = unwrapKey(node)
    const matches = candidate => candidate.role === node.role && candidate.label === node.label &&
      (expectedKey === undefined || unwrapKey(candidate) === expectedKey) && actionable(candidate)
    const description = `${node.role} ${node.label ?? expectedKey}`
    let current = await waitFor(matches, `current ${description} control`, scope)
    if (current.actions?.includes('scrollIntoView')) {
      try {
        drive('act', `id=${current.id}`, 'scrollIntoView', '--settle', '--timeout', '3s')
      } catch (error) {
        if (!staleElement(error)) throw error
      }
      current = await waitFor(matches, `current ${description} control after scrolling`, scope)
    }
    if (current.role?.startsWith('menuItem')) {
      assert.ok(current.actions?.includes('press'), `menu item ${current.label ?? current.key} must expose the press action`)
      drive('press', `id=${current.id}`, '--settle', '--timeout', '3s')
    } else {
      drive('click', `id=${current.id}`, '--settle', '--timeout', '3s')
    }
  }
  const waitPermissionLabel = expected => waitFor(node => node.key === 'conversation-permission-selector' && node.label === expected,
    `permission selector displays the selected catalog label ${expected}`)
  async function chooseMenu(triggerKey, itemKey, screenshotName) {
    const trigger = await waitFor(node => node.key === triggerKey && actionable(node), `native ${triggerKey} selector`)
    await pressNode(trigger)
    const match = node => actionable(node) && typeof unwrapKey(node) === 'string' &&
      (typeof itemKey === 'function' ? itemKey(unwrapKey(node)) : unwrapKey(node) === itemKey)
    const entry = await eventually(() => {
      const tree = nodes()
      // MyGo's drawn menus expose a menu container; the settings selects draw
      // their own popover card, where the items are still menuItem* roles and
      // carry their SDK key, but no parent opens as RoleMenu.
      const menu = tree.find(node => node.role === 'menu')
      if (menu) return within(tree, node => node.id === menu.id).find(match)
      return tree.find(node => (node.role ?? '').startsWith('menuItem') && match(node))
    }, `official menu item ${String(itemKey)}`, currentDesktop(), 30_000)
    if (screenshotName) screenshot(screenshotName)
    const selected = { key: unwrapKey(entry), label: entry.label }
    // Scope the re-find to the menu only when the app exposes one; the settings
    // selects draw their own popover card and are scoped to the whole window.
    await pressNode(entry, nodes().some(node => node.role === 'menu') ? (node => node.role === 'menu') : undefined)
    await eventually(() => !nodes().some(node => node.role === 'menu'), `native ${triggerKey} menu dismissed after selection`, currentDesktop())
    if (triggerKey === 'conversation-permission-selector' && selected.key !== 'danger-full-access') await waitPermissionLabel(selected.label)
    return selected
  }
  async function selectModel(provider, model) {
    const prefix = `${provider}/${model}`
    // ModelSelect is a drill-down card (ModelSelect.tsx:547-667): root pane
    // cells, then the provider's model rows (keyed provider/model), then the
    // effort pane. Picking a model submits it with its provider-default effort
    // and closes the card.
    const trigger = await waitFor(node => node.key === 'conversation-model-selector' && actionable(node), 'native conversation-model-selector selector')
    await pressNode(trigger)
    const rootModel = await waitFor(node => node.role === 'button' && (node.label ?? '').startsWith('模型 '), 'model card 模型 row')
    await pressNode(rootModel)
    const row = await waitFor(node => typeof unwrapKey(node) === 'string' &&
      (unwrapKey(node) === prefix || unwrapKey(node).startsWith(prefix + '/')) && actionable(node), `model row ${prefix}`)
    const key = unwrapKey(row)
    screenshot('会话-模型菜单')
    await pressNode(row)
    await eventually(() => !nodes().some(node => typeof unwrapKey(node) === 'string' &&
      unwrapKey(node).startsWith(prefix)), `native conversation-model-selector menu dismissed after ${prefix}`, currentDesktop())
    const parts = key.split('/')
    const expected = { provider, model }
    if (parts.length > 2) expected.reasoningEffort = parts[2]
    const id = savedProject().sessionId
    const reader = () => createDurableReader(runtime, durableSessionRoot)
    await eventually(() => {
      try {
        const session = reader().readSession(id)
        const pending = session.modelSelection?.pending
        // Picking a model row submits its provider-default effort, so the
        // effort is only asserted when the drill-down key named one.
        return pending && pending.provider === provider && pending.model === model &&
          (expected.reasoningEffort === undefined || pending.reasoningEffort === expected.reasoningEffort)
      } catch (error) {
        if (error?.code === 'ENOENT' || error?.code === 'DURABLE_SESSION_INCOMPLETE') return false
        throw error
      }
    }, 'exact SDK durable model selection event', currentDesktop(), 30_000)
    return expected
  }
  async function checkFullAccessGate(sessionID) {
    const gate = label('确认启用完全权限？', 'dialog')
    const previous = await waitFor(node => node.key === 'conversation-permission-selector', 'permission selector before full-access confirmation')
    await chooseMenu('conversation-permission-selector', 'danger-full-access', '会话-完全权限-风险确认')
    await waitFor(gate, 'full-access confirmation dialog')
    const confirm = await waitFor(node => label('启用完全权限', 'button')(node), 'disabled full-access confirmation', gate)
    assert.ok(confirm.states?.includes('disabled'), 'full-access confirmation is disabled before acknowledgement')
    await click('取消', gate)
    await durablePermission(sessionID, 'read-only', 'cancelled full-access keeps read-only durable permission')
    await waitPermissionLabel(previous.label)

    const fullAccess = await chooseMenu('conversation-permission-selector', 'danger-full-access', '会话-完全权限-再次确认')
    await waitFor(gate, 'full-access confirmation reopened')
    await click('我已了解风险，并愿意继续', gate)
    await waitFor(node => label('启用完全权限', 'button')(node) && actionable(node), 'acknowledged full-access confirmation', gate)
    await click('启用完全权限', gate)
    await durablePermission(sessionID, 'danger-full-access', 'acknowledged full-access selection committed by the SDK')
    await waitPermissionLabel(fullAccess.label)
  }
  async function checkSessionSelections(sessionID) {
    setStage('native permission, model and preset selections')
    await chooseMenu('conversation-permission-selector', 'read-only', '会话-权限菜单')
    await durablePermission(sessionID, 'read-only', 'read-only selection committed by the SDK')
    await checkFullAccessGate(sessionID)
    await chooseMenu('conversation-permission-selector', 'workspace-write')
    await durablePermission(sessionID, 'workspace-write', 'workspace-write selection restored in SDK journal')
    await selectModel('deepseek-official', 'deepseek-flash')
    // The session's Agent preset is chosen from the composer's preset seat
    // (ui-agent-preset AgentPresetSeat.tsx); the settings page only manages the
    // new-task default and the read-only composition viewer.
    const selectPreset = async (id, display) => {
      const trigger = await waitFor(node => node.key === 'hero-agent-preset' && actionable(node), 'session Agent preset selector')
      await pressNode(trigger)
      const item = await waitFor(node => (node.role ?? '').startsWith('menuItem') && node.label === display && actionable(node), `preset ${display} menu item`)
      await pressNode(item)
      await durableAgentPreset(sessionID, id)
    }
    await selectPreset('minimal', '极简模式')
    await selectPreset('standard', '标准模式')
    await click('账号菜单')
    await click('设置', label('账号选项', 'popup'))
    await click('Agent 预设')
    await waitFor(label('内置'), 'official preset catalog')
    screenshot('设置-Agent预设-会话')
    await click('关闭')
    waitText('消息')
  }
  async function checkPopulatedTeam(sessionID) {
    setStage('real SDK populated Agent Team')
    assert.equal(savedProject().sessionId, sessionID)
    const createPrompt = '原生 Team 联调验收'
    const createReply = '已创建原生成员和共享任务。'
    const beforeCreate = await journalEvidence(sessionID, session => session, 'lead journal before Team creation')
    key('Ctrl+L'); type(createPrompt); key('Ctrl+Enter')
    await eventually(() => {
      const texts = nodes().map(node => node.label ?? node.value ?? '')
      const failure = texts.find(text => text.includes('原生 Team 夹具失败'))
      if (failure) throw new Error(failure)
      return texts.some(text => text.includes(createReply))
    }, 'real spawn_teammate and team_task_create turn', currentDesktop(), 60_000)
    const createdTurn = await journalEvidence(sessionID, session => completedPromptTurn(session.events, {
      afterSeq: beforeCreate.lastSeq, prompt: createPrompt, reply: createReply,
    }), 'Team creation prompt, assistant and completed turn in the lead journal', 60_000)
    await settledConversation(sessionID, 'Team creation has completed and the native composer has stopped')
    const team = await durable(sessionID, 'agentTeam', value => value?.members?.some(member => member.name === 'native-proof') && value.tasks?.some(task => task.subject === '核对原生 Team 菜单'), 'persisted SDK roster and shared task')
    const childID = team.members.find(member => member.name === 'native-proof').id
    assert.ok(typeof childID === 'string' && childID !== sessionID, 'SDK roster identifies a distinct continuable child session')
    await click('智能体团队')
    const popup = label('智能体团队', 'popup')
    const waitPopupClosed = description => eventually(() => !nodes().some(popup), description, currentDesktop())
    await waitFor(label('核对原生 Team 菜单'), 'real shared task in Team popup', popup)
    const child = await waitFor(node => label('native-proof', 'button')(node) && actionable(node), 'continuable SDK teammate', popup)
    assert.ok(within(nodes(), popup).some(node => label('lead', 'button')(node) && node.states?.includes('disabled')))
    screenshot('团队-成员和共享任务')
    await pressNode(child, popup)
    waitText('成员 native-proof 已完成首次回复。', '45s')
    await settledConversation(childID, 'opened child is complete and the native composer has stopped')
    assert.equal(savedProject().sessionId, sessionID, 'opening a child retains the project lead session')
    const beforeChildPrompt = await journalEvidence(childID, session => session, 'child journal before continuation')
    key('Ctrl+L'); type('原生 Team 子会话继续'); key('Ctrl+Enter')
    waitText('已收到原生子会话续写。', '45s')
    const childTurn = await journalEvidence(childID, session => completedPromptTurn(session.events, {
      afterSeq: beforeChildPrompt.lastSeq, prompt: '原生 Team 子会话继续', reply: '已收到原生子会话续写。',
    }), 'fresh child continuation and completed turn in its own journal')
    await settledConversation(childID, 'child continuation has completed and the native composer has stopped')
    screenshot('团队-子会话续写')
    await click('智能体团队')
    const lead = await waitFor(node => label('lead', 'button')(node) && actionable(node), 'lead return navigation', popup)
    assert.ok(within(nodes(), popup).some(label('native-proof', 'button')))
    const beforeReturn = await journalEvidence(sessionID, session => session, 'lead journal cut before return click')
    await pressNode(lead, popup)
    await waitPopupClosed('Team return closes the child roster popup')
    // A roster row is disabled only for a.sessionID. The workspace's saved
    // lead id is unchanged while viewing a child, so that file alone is no proof.
    await click('智能体团队')
    await waitFor(node => label('lead', 'button')(node) && node.states?.includes('disabled'), 'returned lead is the actual current session', popup)
    const returnedRoster = within(nodes(), popup)
    assert.ok(returnedRoster.some(node => label('native-proof', 'button')(node) && actionable(node)), 'child remains navigable from the restored lead')
    assert.ok(returnedRoster.some(label('核对原生 Team 菜单')), 'restored lead retains the real shared task')
    await click('智能体团队')
    await waitPopupClosed('returned lead roster popup is closed')
    // A subagent-settled notice can start a new lead turn in the background.
    // Wait for its journal boundary AND native status; never reuse createReply.
    const restored = await settledConversation(sessionID, 'returned lead and any child-settled notification turn have stopped')
    assert.ok(restored.lastSeq >= beforeReturn.lastSeq, 'restored journal does not precede the click cut')
    assert.equal(savedProject().sessionId, sessionID, 'return navigation preserves the original project lead')
    const probePrompt = `${teamLeadProbePrefix} ${randomUUID()}`
    const probeReply = teamLeadProbeReply(probePrompt)
    key('Ctrl+L'); type(probePrompt); key('Ctrl+Enter')
    waitText(probeReply, '45s')
    const returnedTurn = await journalEvidence(sessionID, session => completedPromptTurn(session.events, {
      afterSeq: restored.lastSeq, prompt: probePrompt, reply: probeReply,
    }), 'new post-click lead prompt, unique assistant id and completed turn in the original lead journal')
    assert.ok(returnedTurn.startSeq > beforeReturn.lastSeq && returnedTurn.turn > createdTurn.turn, 'return proof comes from a new lead turn after the click')
    await settledConversation(sessionID, 'fresh lead continuation is completed with Send visible and Stop absent')
    const finalChild = await journalEvidence(childID, session => session, 'child journal after the lead continuation')
    assert.equal(finalChild.events.findLast(event => event.type === 'turn/start')?.data.turn, childTurn.turn, 'the return probe did not run in the child')
    assert.equal(savedProject().sessionId, sessionID)
    console.log(`Team return proof: ${JSON.stringify({ leadSessionID: sessionID, childSessionID: childID, clickAfterSeq: beforeReturn.lastSeq, childTurn, returnedTurn })}`)
    screenshot('团队-返回主会话')
  }
  const route = 'mygo-native'
  const credential = 'native-provider-fixture-key'
  const providerConfig = () => profile('llm-pi-ai')?.providers?.[route]
  async function openModels() {
    const account = label('账号选项', 'popup')
    for (let attempt = 0; attempt < 3; attempt++) {
      await click('账号菜单')
      try { await waitFor(account, 'account menu popup', undefined, 8_000); break } catch (error) { if (attempt === 2) throw error }
    }
    await click('设置', account); await click('模型')
    await waitFor(label('添加模型提供商', 'button'), 'native model management page')
  }
  async function checkModelsWrite() {
    setStage('native provider/model creation')
    await openModels()
    await click('添加模型提供商')
    await fill('Provider ID', route)
    await fill('显示名称', '本机模型验收')
    await fill('API 地址', modelDirectory.origin + '/v1')
    await click('API 协议'); await click('openai-completions')
    await fill('API Key', credential)
    await fill('模型 1 ID', 'native-fixture-model')
    await fill('模型 1 名称', '本机原生模型')
    await fill('模型 1 上下文窗口', '262144')
    await fill('模型 1 最大输出 Token', '8192')
    screenshot('设置-模型-新建')
    await click('保存提供商')
    await eventually(() => providerConfig()?.models?.[0]?.id === 'native-fixture-model', 'provider and model stored in official SDK profile', currentDesktop())
    assert.equal(providerConfig().baseURL, modelDirectory.origin + '/v1')
    assert.equal(providerConfig().models[0].contextWindow, 262144)
    assert.equal(providerConfig().models[0].maxTokens, 8192)
    assert.equal(providerConfig().apiKeyEnv, 'MYGO_NATIVE_API_KEY')
    assert.ok(!readFileSync(profilePatch, 'utf8').includes(credential), 'profile contains a reference, never the key')
    await eventually(() => existsSync(credentialsFile) && readFileSync(credentialsFile, 'utf8').includes(credential), 'managed fixture key reached the shared SDK credential store', currentDesktop())
    assert.ok(readFileSync(credentialsFile, 'utf8').includes(credential), 'credential reached the shared SDK credential store')
    await click('编辑提供商 ' + route)
    await waitFor(label('API Key 已设置 · ••••••••'), 'configured credential metadata')
    await click('自定义设置')
    const keyField = await waitFor(label('API 密钥', 'textField'), 'write-only credential field')
    assert.equal(keyField.value ?? '', '', 'reopened editor does not read the stored API key')
    await fill('显示名称', '本机模型已更新')
    await fill('模型 1 上下文窗口', '131072')
    await click('获取可用模型')
    const discovered = await waitFor(label('选择发现模型 native-fixture-vision'), 'SDK-discovered model checkbox', undefined, 30_000)
    await pressNode(discovered)
    await click('添加所选模型')
    await waitFor(label('模型 2 ID', 'textField'), 'discovery adds a structured row')
    assert.ok(modelDirectory.state.requests > 0, 'official discovery reached the loopback model directory')
    await click('保存')
    await eventually(() => providerConfig()?.displayName === '本机模型已更新' && providerConfig()?.models?.length === 2, 'updated provider and discovered model committed to SDK profile', currentDesktop())
    assert.equal(providerConfig().models[0].contextWindow, 131072)
    assert.equal(providerConfig().models[1].id, 'native-fixture-vision')
    assert.equal(providerConfig().apiKeyEnv, 'MYGO_NATIVE_API_KEY')
    screenshot('设置-模型-保存')
    await click('关闭')
  }
  async function checkModelsReadAndRemove() {
    setStage('native provider restart and readback')
    await openModels()
    await click('编辑提供商 ' + route)
    await click('自定义设置')
    for (const [name, expected] of [['显示名称', '本机模型已更新'], ['API 地址', modelDirectory.origin + '/v1'], ['模型 1 ID', 'native-fixture-model'], ['模型 1 上下文窗口', '131072'], ['模型 2 ID', 'native-fixture-vision']]) {
      await waitFor(node => label(name, 'textField')(node) && node.value === expected, `reopened ${name} reads ${expected}`)
    }
    await waitFor(label('API Key 已设置 · ••••••••'), 'credential metadata survived app restart')
    screenshot('设置-模型-重启回读')
    setStage('native provider and managed credential removal')
    await click('删除提供商'); await click('确认删除提供商')
    await eventually(() => !providerConfig(), 'provider removed from SDK user configuration', currentDesktop())
    assert.ok(!readFileSync(credentialsFile, 'utf8').includes(credential), 'owned fixture credential removed with provider')
    screenshot('设置-模型-删除回读')
    await click('关闭')
  }
  async function startAccountRequest({ provider, model, prompt }) {
    const previousID = savedProject()?.sessionId
    key('Ctrl+N')
    await eventually(() => savedProject()?.sessionId && savedProject().sessionId !== previousID, 'fresh SDK account session', currentDesktop(), 30_000)
    await waitFor(node => node.key === 'conversation-model-selector', 'new session composer')
    await selectModel(provider, model)
    key('Ctrl+L'); type(prompt); key('Ctrl+Enter')
  }
  return { checkSessionSelections, checkPopulatedTeam, checkModelsWrite, checkModelsReadAndRemove, startAccountRequest, selectModel }
}
