import assert from 'node:assert/strict'

// This helper drives only native controls. It reads the inert profile patch and
// the preset viewer's text; preset YAML is never loaded as executable content.
export async function checkNativePreferences(ctx) {
  const { click, waitFor, waitText, drive, nodes, label, actionable, readYAML,
    profilePatch, eventually, desktop, screenshot, setStage } = ctx
  const profile = ns => (readYAML(profilePatch) ?? []).find(entry => entry.id === ns)?.config
  const persisted = async (ns, field, expected) => {
    await eventually(() => profile(ns)?.[field] === expected,
      `exact SDK ${ns}.${field} persisted as ${JSON.stringify(expected)}`, desktop())
    assert.equal(profile(ns)[field], expected, `${ns}.${field} exact persisted value`)
  }
  const unwrapKey = node => typeof node.key === 'string' ? node.key.replace(/^\{(.*)\}$/, '$1') : node.key
  const staleElement = error => /no_element|stale/i.test(String(error?.message ?? error))
  async function scrollToCurrentControl(node) {
    const expectedKey = unwrapKey(node)
    const matches = candidate => candidate.role === node.role && candidate.label === node.label &&
      (expectedKey === undefined || unwrapKey(candidate) === expectedKey) && actionable(candidate)
    const description = `${node.role} ${node.label ?? expectedKey}`
    let current = await waitFor(matches, `current ${description} control`)
    if (current.actions?.includes('scrollIntoView')) {
      try {
        drive('act', `id=${current.id}`, 'scrollIntoView', '--settle', '--timeout', '3s')
      } catch (error) {
        if (!staleElement(error)) throw error
      }
      current = await waitFor(matches, `current ${description} control after scrolling`)
    }
    return current
  }
  async function press(node) {
    const current = await scrollToCurrentControl(node)
    if (current.role?.startsWith('menuItem')) {
      assert.ok(current.actions?.includes('press'), `menu item ${current.label ?? current.key} must expose the press action`)
      drive('press', `id=${current.id}`, '--settle', '--timeout', '3s')
    } else {
      drive('click', `id=${current.id}`, '--settle', '--timeout', '3s')
    }
  }
  async function choose(title, option, ns, field, value) {
    await click(title)
    await waitFor(node => node.role === 'listItem' && node.label === option && actionable(node), `${title} option ${option}`)
    await click(option)
    await persisted(ns, field, value)
  }
  async function stepFont(control, expected) {
    const arrow = await waitFor(node => label(control, 'button')(node) && actionable(node), `font stepper ${control}`)
    const current = await scrollToCurrentControl(arrow)
    // Stepper arrows are transparent until the pointer enters their box.
    drive('pointer', 'move', `id=${current.id}`, '--settle', '--timeout', '3s')
    await click(control)
    await persisted('ui-theme', 'fontSize', expected)
  }
  async function choosePermission(id) {
    await click('权限')
    // Names originate in the live catalog. Use the observed option label rather
    // than inventing a Chinese translation of its durable preset identifier.
    const names = id === 'read-only'
      ? /(?:read[\s-]+only|只读|仅可查看)/i
      : id === 'workspace-write'
        ? /(?:workspace[\s-]+write|工作区内修改|工作区写入)/i
        : /(?:full[\s-]+access|完全访问|完全权限)/i
    const option = await waitFor(node => node.role === 'listItem' && actionable(node) &&
      (unwrapKey(node) === id || names.test(node.label ?? '')), `live permission catalog option ${id}`)
    assert.equal(typeof option.label, 'string', `${id} catalog supplies its rendered name`)
    assert.ok(option.label.length > 0, `${id} catalog name is non-empty`)
    await click(option.label)
    await persisted('permission', 'defaultPreset', id)
  }
  async function chooseDefaultPreset(id) {
    // AgentPresetSection.tsx:118-127: the card itself is the control; its
    // accessible name is the selection action plus the preset's display name.
    const display = { standard: '标准模式', ptc: 'PTC 模式', minimal: '极简模式', cordis: '创造模式' }[id] ?? id
    const card = await waitFor(node => node.role === 'button' && actionable(node) &&
      [(`设为新任务默认: ${display}`), (`新任务默认: ${display}`), (`Set as new task default: ${display}`)]
        .includes(node.label ?? ''), `new-task default preset card ${id}`)
    await press(card)
    await persisted('agent-preset-registry', 'selectedDefault', id)
  }

  setStage('native General font and exact persisted preferences')
  await waitFor(label('字号大小'), 'General typography row')
  await stepFont('增大字号', 15)
  await stepFont('减小字号', 14)
  await choose('工作步骤展示', '详细', 'ui-chat', 'transcriptView', 'detailed')
  await choose('工作步骤展示', '标准', 'ui-chat', 'transcriptView', 'standard')
  await choose('性能与用量', '简洁', 'ui-chat', 'performanceUsage', 'compact')
  await choose('性能与用量', '详细', 'ui-chat', 'performanceUsage', 'detailed')
  await choose('繁忙时的发送行为', '插话发送', 'ui-conversation', 'busyEnter', 'steer')
  await choose('繁忙时的发送行为', '排队发送', 'ui-conversation', 'busyEnter', 'queue')
  await choosePermission('read-only')
  await choosePermission('workspace-write')
  screenshot('设置-通用-原生偏好回读')

  setStage('native Agent preset read-only composition')
  await click('Agent 预设')
  // The official preset page groups its cards as builtInGroup 「内置」 and
  // customGroup 「自定义」 (packages/client/ui-agent-preset/src/client/locales.ts),
  // not the 「可用预设」 label our first pass invented.
  waitText('内置')
  // The viewer trigger is the official per-card ghost control labelled
  // 「查看配置: <name>」 (AgentPresetSection.tsx:150-156); the modal title is
  // 「查看配置 · <name>」 and its body is the read-only declaration.
  await click('查看配置: 标准模式')
  const composition = await waitFor(node => label('预设插件组成：标准模式', 'textField')(node) &&
    typeof node.value === 'string' && node.value.trim().length > 0, 'official standard preset read-only plugin composition')
  assert.ok(composition.states?.includes('readOnly'), 'preset composition reports the native readOnly state')
  assert.ok(!composition.actions?.includes('setValue'), 'preset composition does not expose an editing action')
  assert.match(composition.value, /@deepseek-ai\/[a-z0-9][a-z0-9-]+/, 'viewer contains actual official plugin identifiers')
  screenshot('设置-Agent预设-只读组成')
  await click('关闭')
  await eventually(() => !nodes().some(node => label('预设插件组成：标准模式', 'textField')(node)), 'preset composition viewer is dismissed')

  setStage('native Agent preset default exact persistence and restore')
  await chooseDefaultPreset('minimal')
  await chooseDefaultPreset('standard')
  screenshot('设置-Agent预设-默认值回读')

  setStage('native built-in plugin inventory page')
  await click('内置插件')
  await waitFor(label('查看内置部署的插件列表'), 'official built-in plugins intro')
  await waitFor(label('搜索插件', 'textField'), 'inventory search field')
  screenshot('设置-内置插件')

  await click('通用设置')
  await waitFor(label('外观'), 'General page restored for caller')
  assert.equal(profile('ui-theme').fontSize, 14, 'font restored to 14')
  assert.equal(profile('ui-chat').transcriptView, 'standard', 'work details restored to standard')
  assert.equal(profile('ui-chat').performanceUsage, 'detailed', 'usage restored to detailed')
  assert.equal(profile('ui-conversation').busyEnter, 'queue', 'busy Enter restored to queue')
  assert.equal(profile('permission').defaultPreset, 'workspace-write', 'future-session permission is workspace-write')
  assert.equal(profile('agent-preset-registry').selectedDefault, 'standard', 'future-session preset restored to standard')
}
