import assert from 'node:assert/strict'
import path from 'node:path'

export async function checkNativeCommands(ctx) {
  const {
    state, project, otherProject, readJSON, nodes, within, label, actionable,
    waitFor, waitText, click, fill, key, drive, screenshot, eventually,
    desktop, setStage, captureOnly = false,
  } = ctx
  const palette = node => node.label === '命令面板' && ['dialog', 'group'].includes(node.role)
  const current = () => readJSON(path.join(state, 'workspace.json')).projects[0]
  const rows = () => within(nodes(), palette).filter(node => node.role === 'button' && actionable(node) && node.label !== '关闭')
  const closed = () => eventually(() => !nodes().some(palette), 'command palette dismissed', desktop())
  const commandKey = node => typeof node.key === 'string' ? node.key.replace(/^\{(.*)\}$/, '$1') : undefined
  const sessionTarget = node => {
    const prefix = 'mygo.session.select:'
    const value = commandKey(node)
    assert.ok(value?.startsWith(prefix), `Native session command is missing its semantic key: ${JSON.stringify(node)}`)
    return value.slice(prefix.length)
  }

  async function open(query = '') {
    key('Ctrl+K')
    await waitFor(palette, 'native command palette')
    await waitFor(node => label('查找命令', 'textField')(node), 'focused native command search', palette)
    if (query) await fill('查找命令', query, palette)
  }

  async function newSession() {
    const before = current().sessionId
    await open('新建会话')
    await waitFor(node => label('新建会话', 'button')(node) && actionable(node), 'registered New Session action', palette)
    key('Enter')
    await closed()
    const id = await eventually(() => {
      const id = current().sessionId
      return typeof id === 'string' && id && id !== before ? id : false
    }, 'palette-created SDK session persisted', desktop(), 45_000)
    await waitText('消息')
    return id
  }

  async function sessions(count) {
    await open('会话 · ')
    await eventually(() => rows().filter(node => node.label.startsWith('会话 · ')).length === count,
      `current project has ${count} native session commands`, desktop(), 30_000)
    return rows().filter(node => node.label.startsWith('会话 · '))
  }

  async function clickSession(id) {
    await sessions(2)
    const node = await waitFor(candidate => candidate.role === 'button' && actionable(candidate) && commandKey(candidate) === `mygo.session.select:${id}`, 'native command for exact SDK session', palette)
    drive('click', `id=${node.id}`, '--settle', '--timeout', '3s')
    await closed()
    await eventually(() => current().sessionId === id, 'clicked session target persisted', desktop(), 30_000)
    await waitText('消息')
    return id
  }

  async function selectProject(target) {
    await open(`项目 · ${path.basename(target)}`)
    await click(`项目 · ${path.basename(target)}`, palette)
    await closed()
    await eventually(() => current().path === target, 'native project selection persisted', desktop(), 45_000)
    await waitText('消息', '47s')
  }

  setStage('command palette capture: same state, query, native size')
  await waitText('消息', '47s')
  await open('新建会话')
  await waitFor(node => label('新建会话', 'button')(node) && actionable(node), 'SDK-backed New Session availability', palette)
  await fill('查找命令', '显示', palette)
  await waitFor(node => label('显示对话', 'button')(node) && actionable(node), 'registered Show Conversation action', palette)
  await waitFor(node => label('显示轨迹', 'button')(node) && actionable(node), 'registered Show Trajectory action', palette)
  assert.deepEqual(rows().map(node => node.label), ['显示对话', '显示轨迹', '显示/隐藏右侧面板'])
  const paletteGeometry = nodes().find(palette)
  screenshot('命令面板-显示')
  key('Escape')
  await closed()
  if (captureOnly) return { project: current().path, query: '显示', windows: drive('windows').trim(), paletteGeometry }

  setStage('command palette: negative search and Enter without a result')
  await open('native-command-no-match-8de9503e')
  await waitFor(label('没有匹配项'), 'native empty command search', palette)
  assert.equal(rows().length, 0)
  key('Enter')
  assert.ok(nodes().some(palette), 'Enter on an empty list must not dismiss or execute')
  screenshot('命令面板-无匹配')
  key('Escape')
  await closed()

  setStage('command palette: native click executes Settings')
  await open('设置')
  await click('设置', palette)
  await closed()
  const settings = node => node.role === 'dialog' && node.label === '设置'
  await waitFor(settings, 'Settings opened by a palette row click')
  await waitFor(label('通用设置'), 'real settings navigation', settings)
  key('Escape')
  await eventually(() => !nodes().some(settings), 'Settings dismissed', desktop())

  setStage('command palette: Enter creates two real SDK sessions')
  const firstID = await newSession()
  const secondID = await newSession()
  assert.notEqual(firstID, secondID)
  screenshot('命令面板-新会话执行')

  setStage('command palette: click, Down+Enter, Down+Up+Enter switch SDK sessions')
  const clickedID = await clickSession(firstID)
  const downRows = await sessions(2)
  assert.deepEqual(downRows.map(sessionTarget).sort(), [firstID, secondID].sort())
  const downTarget = sessionTarget(downRows[1])
  key('Down')
  screenshot('命令面板-会话向下选择')
  key('Enter')
  await closed()
  const downID = await eventually(() => current().sessionId === downTarget ? downTarget : false, 'Down+Enter executes the current second row target', desktop(), 30_000)
  await waitText('消息')
  const upRows = await sessions(2)
  assert.deepEqual(upRows.map(sessionTarget).sort(), [firstID, secondID].sort())
  const upTarget = sessionTarget(upRows[0])
  key('Down')
  key('Up')
  screenshot('命令面板-会话向上选择')
  key('Enter')
  await closed()
  const upID = await eventually(() => current().sessionId === upTarget ? upTarget : false, 'Down+Up+Enter executes the current first row target', desktop(), 30_000)
  await waitText('消息')

  setStage('command palette: dynamic project and session catalog isolation')
  await selectProject(otherProject)
  await open('会话 · ')
  await waitFor(label('没有匹配项'), 'other project has no leaked session commands', palette)
  assert.equal(rows().length, 0)
  key('Escape')
  await closed()
  const otherID = await newSession()
  assert.ok(![firstID, secondID].includes(otherID))
  await selectProject(project)
  await eventually(() => current().sessionId === upID, 'original project restores its selected SDK session', desktop(), 30_000)
  await sessions(2)
  screenshot('命令面板-动态目录')
  key('Escape')
  await closed()
  return { firstID, secondID, clickedID, downID, downTarget, upTarget, upID, otherID, project, otherProject }
}
