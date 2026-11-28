import assert from 'node:assert/strict'
import { randomUUID } from 'node:crypto'
import { createDurableReader } from './durable-session-events.mjs'
import { completedPromptTurn } from './native-team-evidence.mjs'
import {
  assertCopiedText, assertFeedbackReadback, assertFeedbackSaved, assertSessionFeedbackReadback,
  planCommandDiagnostics, planCommandEvidence, planModeEvidence, planProbePrefix, planProbeReply, textContent,
} from './admin-acceptance-evidence.mjs'
import { existsSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'

// Round-two acceptance stages combine native UI observations with canonical
// SDK journal evidence. Copy or optimistic controls alone never prove success.
//
// Mounted from scripts/test-admin-desktop.mjs:
//   - checkNativeRoundTwo runs after the Team fixture (checkPopulatedTeam): it
//     first closes the Team fixture's leftover tool-output preview. Review and
//     Session-panel checks precede the new plan probes so they retain the Team
//     turn they inspect. Plan on/off each run a model probe to commit the Host
//     state; clipboard and feedback then use that finalized assistant response.
//     The account flow starts its own Session.
//   - checkNativeSettingsPages runs after checkPlugins, from the Plugins page:
//     the four official settings pages are plugin-manager `plugins.item` rows
//     (内置插件配置 cards), not settings navigation entries.

// FeedbackDialog.tsx:23-32 (order) + locales.ts:13-19 (zh labels).
const feedbackCategories = [
  '任务结果',
  '指令理解与遵循',
  '产品功能与交互',
  '稳定性和速度',
  '资源使用与费用',
  '安全隐私与权限',
  '其他',
]
// locales.ts:20-24: the acknowledgement and the three rejection copies.
const feedbackAcknowledged = '感谢你的反馈'
const feedbackFailures = new Set([
  '反馈保存失败',
  '这条反馈已在别处改动，已显示最新状态',
  '描述太长，请缩短后再提交',
])
const feedbackServicePackage = runtime => path.join(runtime, 'node_modules', '@deepseek-ai', 'dsh-message-feedback', 'package.json')

// The background-jobs stage requires a job-backed platform shell. A missing
// service is recorded as unimplemented and fails the acceptance run.
const backgroundJobTrigger = '后台任务面板验收'
// The standard agent preset mounts the platform shell tool, not both: `pwsh`
// on Windows and `bash` elsewhere (native profile cordis.patch.yml). The job
// command speaks that tool's dialect and its output carries the same marker.
const backgroundJobShell = process.platform === 'win32' ? 'pwsh' : 'bash'
const backgroundJobCommand = process.platform === 'win32'
  ? "Write-Output 'qa-rightbar-job-output'; Start-Sleep -Seconds 30"
  : 'echo qa-rightbar-job-output && sleep 30'
const backgroundJobOutput = 'qa-rightbar-job-output'
const jobServicePackages = ['dsh-api-job-controller', 'dsh-tool-jobs']

function backgroundJobProbes(runtime) {
  return ['dsh-api-job-controller', 'dsh-tool-jobs', 'dsh-jobs', 'dsh-jobs-local'].map(name => {
    const file = path.join(runtime, 'node_modules', '@deepseek-ai', name, 'package.json')
    if (!existsSync(file)) return { package: name, installed: false, version: null }
    try {
      return { package: name, installed: true, version: JSON.parse(readFileSync(file, 'utf8')).version }
    } catch {
      return { package: name, installed: true, version: null }
    }
  })
}

function recordBackgroundJobs(state, value) {
  writeFileSync(path.join(state, 'background-jobs-stage.json'), `${JSON.stringify({ capturedAt: new Date().toISOString(), ...value }, null, 2)}\n`)
}

function boundsOverlap(a, b) {
  return Boolean(a && b && a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height)
}

// Close the Session panel with a real pointer press. A failure names whether the
// floating panel covered the toggle (the geometry regression this stage guards),
// or whether the toggle itself was unreachable for another reason.
async function closeSessionPanelWithPointer(ctx) {
  const { nodes, click, eventually, desktop } = ctx
  const toggle = nodes().find(node => node.label === '隐藏会话面板')
  const panel = nodes().find(node => node.key === 'session-panel' || node.key === 'session-panel-docked')
  try {
    await click('隐藏会话面板')
  } catch (error) {
    const cause = !toggle ? 'the toggle is missing from the accessibility tree'
      : !panel ? 'the open overlay is missing from the accessibility tree'
      : boundsOverlap(toggle.bounds, panel.bounds) ? 'the overlay box covers the toggle (floating-panel geometry regression)'
      : 'the toggle is not covered by the overlay; the element itself is not clickable'
    throw new Error(`session panel pointer close failed: ${cause}; toggle=${JSON.stringify(toggle?.bounds)} panel=${JSON.stringify(panel?.bounds)}; ${error.message}`)
  }
  await eventually(() => !nodes().some(node => node.key === 'session-panel' || node.key === 'session-panel-docked'), 'session panel is hidden by its pointer press', desktop(), 10_000)
}

const isField = name => node => node.role === 'textField' && node.label === name
const isText = name => node => node.role === 'text' && node.label === name
const isButton = (name, role = 'button') => node => node.role === role && node.label === name
const isPlanChip = node => node.role === 'button' && node.label === '计划'
const isFeedbackDialog = node => node.role === 'dialog' && node.label === '提交反馈'
const settingsDialog = node => node.role === 'dialog' && node.label === '设置'

function ratingButtons(nodes) {
  return nodes.filter(node => node.role === 'button' && (node.label === '好的回答' || node.label === '有问题的回答'))
}

// The shared dialog's two official outcomes: a committed item closes the card
// and raises 感谢你的反馈 (FeedbackDialog.tsx:67-85, locales.ts:20); a rejected
// one keeps the card open with the code's copy (locales.ts:21-24).
function feedbackOutcome(tree) {
  const open = tree.find(isFeedbackDialog)
  const toast = tree.find(isText(feedbackAcknowledged))
  const failure = tree.find(node => node.role === 'text' && feedbackFailures.has(node.label))
  if (failure) return { ok: false, copy: failure.label }
  if (open) return false
  return toast ? { ok: true, copy: toast.label } : false
}

function categoryChips(tree, within, dialog) {
  return within(tree, node => node.id === dialog.id)
    .filter(node => node.role === 'button' && feedbackCategories.includes(node.label))
}

async function withTempFile(file, contents, body) {
  writeFileSync(file, contents)
  try {
    return await body()
  } finally {
    rmSync(file, { force: true })
  }
}

export async function checkNativeRoundTwo(ctx) {
  const { nodes, key, click, eventually, desktop } = ctx
  // The Team fixture leaves a tool-output preview open over the conversation;
  // the round-two stages assert the plain conversation view's header.
  if (nodes().some(node => node.role === 'dialog')) {
    await key('Escape')
    let closeFailure = null
    if (nodes().some(node => node.role === 'dialog')) {
      // Escape may have closed it first; a real failure to close is reported by
      // the assertion below, together with the click's own error.
      try { await click('关闭预览') } catch (error) { closeFailure = error }
    }
    try {
      await eventually(() => !nodes().some(node => node.role === 'dialog'), 'conversation dialogs closed before the round-two stages', desktop(), 10_000)
    } catch (error) {
      throw new Error(`${error.message}; 关闭预览 ${closeFailure ? 'failed: ' + closeFailure.message : 'was not offered or already dismissed'}`)
    }
  } else {
    await eventually(() => !nodes().some(node => node.role === 'dialog'), 'conversation dialogs closed before the round-two stages', desktop(), 10_000)
  }
  await checkNativeReviewTab(ctx)
  await checkNativeSessionPanel(ctx)
  const plan = await checkNativePlanMode(ctx)
  await checkNativeCopiedText(ctx, plan.reply)
  await checkNativeFeedback(ctx)
  await checkNativeBackgroundJobs(ctx)
  await checkNativeDocumentPreview(ctx)
}

// PlanModeControl.tsx:19-69 + PlanModeControl.module.css:9-24: a 28px chip in
// the composer's left control group. The effective state is the Host's `plan`
// projection (`pending ? !active : active`), never client optimism; a failed
// `/plan` execution appears as the chip's error line instead of silence.
function roundTwoJournal(ctx) {
  const sessionID = ctx.savedProject()?.sessionId
  assert.ok(sessionID, 'round-two acceptance requires the active persisted SDK session')
  const reader = createDurableReader(ctx.runtime, path.join(ctx.state, 'runtimes', ctx.projectDigest, 'sessions'))
  return { sessionID, read() {
    assert.equal(ctx.savedProject()?.sessionId, sessionID, 'acceptance remains in the same SDK session')
    try { return reader.readSession(sessionID) } catch (error) {
      if (error?.code === 'ENOENT' || error?.code === 'DURABLE_SESSION_INCOMPLETE') return false
      throw error
    }
  } }
}

export async function checkNativePlanMode(ctx) {
  const { nodes, actionable, waitFor, click, fill, key, eventually, desktop, setStage } = ctx
  setStage('composer plan chip commits true Host success on and off')
  const journal = roundTwoJournal(ctx)
  const initial = await eventually(() => journal.read(), 'persisted session before /plan', desktop())
  const chip = await waitFor(node => isPlanChip(node) && actionable(node), 'enabled composer plan chip')
  assert.equal(chip.bounds.height, 28, 'plan chip is the official 28px control')
  assert.equal(chip.description, '开启计划模式（/plan）', 'an idle composer plan chip explains that a press turns plan mode on')

  // The chip state alone is optimistic: the Host projection is built from the
  // click, so a failed /plan still flips the chip. Success therefore means the
  // journal's command/run + command/done(kind success) and the committed
  // plan/mode event, and a failure must name what the Host actually wrote.
  const observeCommand = async (afterSeq, args) => {
    let session = false
    try {
      return await eventually(() => {
        const tree = nodes()
        const failure = tree.find(node => node.role === 'text' && (node.label === '退出计划模式失败' || /^未知命令：\/plan/.test(node.label ?? '') || /^执行 \/plan 失败/.test(node.label ?? '')))
        assert.ok(!failure, 'plan true-success path failed: ' + failure?.label)
        session = journal.read()
        return session && planCommandEvidence(session.events, { afterSeq, args })
      }, 'fresh successful Host /plan ' + JSON.stringify(args) + ' command', desktop(), 20_000)
    } catch (error) {
      let readFailure = ''
      try { session = journal.read() } catch (readError) { readFailure = '; journal read failed: ' + readError.message }
      const currentChip = nodes().find(isPlanChip)
      throw new Error(error.message +
        '; expected: a successful Host /plan ' + JSON.stringify(args) +
        '; actual: ' + planCommandDiagnostics(session?.events ?? [], { afterSeq, args }) + readFailure +
        '; chip=' + JSON.stringify({ description: currentChip?.description ?? null, states: currentChip?.states ?? [] }))
    }
  }
  const commitMode = async (active, afterSeq) => {
    const prompt = planProbePrefix + ' ' + (active ? 'on ' : 'off ') + randomUUID()
    const reply = planProbeReply(prompt)
    await fill('消息', prompt)
    key('Ctrl+Enter')
    try {
      return await eventually(() => {
        const session = journal.read()
        if (!session) return false
        const mode = planModeEvidence(session.events, { afterSeq, active })
        const turn = completedPromptTurn(session.events, { afterSeq, prompt, reply })
        return mode && turn ? { ...turn, mode, reply, lastSeq: session.lastSeq } : false
      }, 'plan/mode=' + active + ' and completed model probe persisted by the Host', desktop(), 45_000)
    } catch (error) {
      const session = journal.read()
      const modes = (session?.events ?? []).filter(event => event.seq > afterSeq && event.type === 'plan/mode').map(event => event.data)
      const lastAssistant = (session?.events ?? []).filter(event => event.type === 'assistant/message').at(-1)
      throw new Error(error.message +
        '; expected: plan/mode active=' + active + ' and a completed turn replying ' + JSON.stringify(reply) +
        '; actual plan/mode=' + JSON.stringify(modes) +
        ' last assistant=' + JSON.stringify(lastAssistant ? textContent(lastAssistant.data?.message) : null))
    }
  }

  await click('计划')
  const entered = await observeCommand(initial.lastSeq, ['', 'on'])
  await waitFor(node => isPlanChip(node) && node.description === '计划模式已开启 — 点击关闭（/plan off）', 'Host-selected plan mode')
  await waitFor(isText('描述你的任务以生成计划'), 'plan-mode composer placeholder')
  const on = await commitMode(true, initial.lastSeq)
  await click('计划')
  const left = await observeCommand(on.lastSeq, 'off')
  await waitFor(node => isPlanChip(node) && node.description === '开启计划模式（/plan）', 'Host-selected ordinary mode')
  const off = await commitMode(false, on.lastSeq)
  await eventually(() => !nodes().some(isText('描述你的任务以生成计划')), 'ordinary composer placeholder after /plan off', desktop(), 5_000)
  writeFileSync(path.join(ctx.state, 'plan-stage.json'), JSON.stringify({ sessionID: journal.sessionID, entered, on, left, off }, null, 2) + '\n', 'utf8')
  return off
}

export async function checkNativeCopiedText(ctx, expected) {
  const { nodes, waitFor, fill, key, drive, eventually, desktop, setStage } = ctx
  setStage('assistant copied text survives a native clipboard roundtrip')
  const field = await waitFor(isField('消息'), 'composer before clipboard roundtrip')
  const draft = field.value ?? ''
  const sentinel = 'qa-clipboard-stale-' + randomUUID()
  try {
    await fill('消息', sentinel)
    key('Ctrl+L'); key('Ctrl+A'); key('Ctrl+C')
    await fill('消息', '')
    const like = nodes().filter(isButton('好的回答')).at(-1)
    assert.ok(like, 'latest assistant action row exists for the copied response')
    if (like.actions?.includes('scrollIntoView')) drive('act', 'id=' + like.id, 'scrollIntoView', '--settle', '--timeout', '3s')
    const currentLike = nodes().filter(isButton('好的回答')).at(-1)
    const copy = nodes().find(node => isButton('复制')(node) && Math.abs(node.bounds.y - currentLike.bounds.y) < 3 && node.bounds.x < currentLike.bounds.x)
    assert.ok(copy, 'copy control belongs to the latest assistant action row')
    drive('click', 'id=' + copy.id, '--settle', '--timeout', '3s')
    // Clipboard writes can complete asynchronously. Re-paste only while the
    // deliberately seeded old value is still visible; wrong new text fails.
    let pasted
    const deadline = Date.now() + 10_000
    do {
      await fill('消息', '')
      key('Ctrl+L'); key('Ctrl+V')
      pasted = await eventually(() => nodes().find(node => isField('消息')(node) && node.value)?.value, 'clipboard text pasted back into the native composer', desktop(), 10_000)
      if (pasted !== sentinel) break
      await delay(100)
    } while (Date.now() < deadline)
    assertCopiedText(pasted, expected, sentinel)
    writeFileSync(path.join(ctx.state, 'clipboard-stage.json'), JSON.stringify({ expected, pasted, matched: true }, null, 2) + '\n', 'utf8')
  } finally {
    await fill('消息', draft)
  }
}

// MessageFeedbackActions.tsx:26-27 gates the Like/Dislike pair on the Host
// access to `messageFeedback/put`; :85-112 draws two 28x28 buttons in the
// assistant icon row. FeedbackDialog.tsx:23-32 + locales.ts:13-19 are the seven
// category chips; :88-125 is the 488px card, its 116px detail field and the
// full-width 44px submit button.
export async function checkNativeFeedback(ctx) {
  const { runtime, nodes, within, waitFor, click, fill, drive, eventually, desktop, setStage } = ctx
  setStage('assistant message feedback actions and the shared dialog')

  assert.ok(existsSync(feedbackServicePackage(runtime)), 'message feedback acceptance is unimplemented: installed SDK has no message-feedback service')
  const journal = roundTwoJournal(ctx)
  const beforeMessage = await eventually(() => journal.read(), 'persisted session before message feedback', desktop())
  const assistant = beforeMessage.events.findLast(event => event.type === 'assistant/message' && textContent(event.data?.message))
  const messageID = assistant?.data?.message?.id
  assert.ok(messageID, 'message feedback targets a durable assistant UUID')
  const messageText = 'qa-harness 消息反馈验收 ' + randomUUID()

  const buttons = await eventually(() => {
    const current = ratingButtons(nodes())
    return current.some(node => node.label === '好的回答') && current.some(node => node.label === '有问题的回答') ? current : false
  }, 'assistant Like/Dislike action pair', desktop(), 20_000)
  for (const button of buttons) {
    assert.equal(button.bounds.width, 28, `${button.label} is the official 28px control`)
    assert.equal(button.bounds.height, 28, `${button.label} is the official 28px control`)
  }

  const like = buttons.filter(node => node.label === '好的回答').at(-1)
  if (like.actions?.includes('scrollIntoView')) drive('act', `id=${like.id}`, 'scrollIntoView', '--settle', '--timeout', '3s')
  drive('click', `id=${like.id}`, '--settle', '--timeout', '3s')

  const dialog = await waitFor(isFeedbackDialog, 'shared feedback dialog')
  const chips = categoryChips(nodes(), within, dialog)
  assert.deepEqual(chips.map(node => node.label), feedbackCategories, 'the dialog renders the seven official category chips in order')
  for (const chip of chips) assert.equal(chip.bounds.height, 28, `category chip ${chip.label} is the official 28px control`)
  const detail = await waitFor(node => isField('反馈详情')(node), 'feedback detail field', node => node.id === dialog.id)
  assert.equal(detail.bounds.height, 116, 'feedback detail field keeps the official 116px minimum height')
  const submit = await waitFor(node => isButton('提交')(node) && node.role === 'button', 'feedback submit control', node => node.id === dialog.id)
  assert.equal(submit.bounds.height, 44, 'feedback submit control is the official full-width 44px button')

  await click('任务结果', node => node.id === dialog.id)
  await fill('反馈详情', messageText, node => node.id === dialog.id)
  await click('提交', node => node.id === dialog.id)
  const outcome = await eventually(() => feedbackOutcome(nodes()), 'shared feedback dialog settles as recorded or rejected', desktop(), 15_000)
  assert.equal(outcome.ok, true, 'message feedback save rejected: ' + outcome.copy)
  const messageSaved = await eventually(() => {
    const session = journal.read()
    return session?.events.some(event => event.seq > beforeMessage.lastSeq && event.type === 'feedback/message-put') ? session : false
  }, 'message feedback persisted by the Host', desktop(), 15_000)
  assert.equal(outcome.copy, feedbackAcknowledged, 'a recorded message feedback shows the official acknowledgement; actual: ' + JSON.stringify(outcome.copy))
  const messageEvidence = assertFeedbackSaved(outcome, messageSaved.events, {
    afterSeq: beforeMessage.lastSeq, sessionID: journal.sessionID, messageID, text: messageText, category: 'task-result',
  })
  // A toast plus a fresh put is a request, not a readback. Read the journal
  // again from disk and require the message's FINAL stored item to still carry
  // the submitted note/category/rating and a durable version.
  const messageReread = await eventually(() => journal.read(), 'journal re-read after the message feedback acknowledgement', desktop(), 15_000)
  const messageReadback = assertFeedbackReadback(messageReread.events, {
    afterSeq: beforeMessage.lastSeq, sessionID: journal.sessionID, messageID, text: messageText, category: 'task-result',
  })
  assert.ok(messageReread.lastSeq >= messageEvidence.seq, 'message feedback readback covers the acknowledged write')
  await waitFor(isButton('取消标记'), 'committed message rating swaps the control to its retract label')
  assert.equal(nodes().some(node => node.role === 'text' && feedbackFailures.has(node.label)), false, 'a recorded submission raises no failure copy')
  ctx.setStage('message feedback recorded and read back from the SDK journal')

  // The Session target must independently persist its own successful record.
  setStage('session feedback through the shared dialog')
  const beforeSession = await eventually(() => journal.read(), 'journal before session feedback', desktop())
  const sessionText = 'qa-harness 会话反馈验收 ' + randomUUID()
  await click('更多操作')
  await waitFor(node => isButton('反馈')(node), 'session feedback menu entry')
  await click('反馈')
  const sessionDialog = await waitFor(isFeedbackDialog, 'session feedback dialog')
  assert.deepEqual(categoryChips(nodes(), within, sessionDialog).map(node => node.label), feedbackCategories, 'the session target uses the same seven chips')
  await click('其他', node => node.id === sessionDialog.id)
  await fill('反馈详情', sessionText, node => node.id === sessionDialog.id)
  await click('提交', node => node.id === sessionDialog.id)
  const sessionOutcome = await eventually(() => feedbackOutcome(nodes()), 'session feedback settles as recorded or rejected', desktop(), 15_000)
  assert.equal(sessionOutcome.ok, true, 'session feedback save rejected: ' + sessionOutcome.copy)
  assert.equal(sessionOutcome.copy, feedbackAcknowledged, 'a recorded session feedback shows the official acknowledgement')
  const sessionSaved = await eventually(() => {
    const session = journal.read()
    return session?.events.some(event => event.seq > beforeSession.lastSeq && event.type === 'feedback/record') ? session : false
  }, 'session feedback persisted by the Host', desktop(), 15_000)
  const sessionEvidence = assertFeedbackSaved(sessionOutcome, sessionSaved.events, {
    afterSeq: beforeSession.lastSeq, sessionID: journal.sessionID, text: sessionText, category: 'other',
  })
  const sessionReread = await eventually(() => journal.read(), 'journal re-read after the session feedback acknowledgement', desktop(), 15_000)
  const sessionReadback = assertSessionFeedbackReadback(sessionReread.events, {
    afterSeq: beforeSession.lastSeq, text: sessionText, category: 'other',
  })
  assert.ok(sessionReread.lastSeq >= sessionEvidence.seq, 'session feedback readback covers the acknowledged write')
  // The earlier message record must survive the second target's write.
  assertFeedbackReadback(sessionReread.events, {
    afterSeq: beforeMessage.lastSeq, sessionID: journal.sessionID, messageID, text: messageText, category: 'task-result',
  })
  writeFileSync(path.join(ctx.state, 'feedback-stage.json'), JSON.stringify({
    sessionID: journal.sessionID, messageEvidence, messageReadback, sessionEvidence, sessionReadback,
  }, null, 2) + '\n', 'utf8')
  await eventually(() => !nodes().some(isFeedbackDialog), 'the shared feedback dialog is dismissed after the session target', desktop(), 5_000)
}

// ReviewTab.tsx:69-165 + ReviewTab.module.css:1-27: the conversation's 改动 tab
// opens one Turn's changed files behind a 28px file selector, the +N/−N counts
// and the three 28x28 tools; the body is the recorded turn-start/turn-end diff
// (FileDiff). review.title is 第 {turn} 轮改动 (ui-deliverables/locales.ts:45).
export async function checkNativeReviewTab(ctx) {
  const { nodes, waitFor, click, key, eventually, desktop, setStage } = ctx
  setStage('review tab over a recorded file diff')

  const tab = await waitFor(node => isButton('改动')(node) && node.actions?.includes('press'), 'conversation Changes tab')
  await click('改动')
  const turnLabel = await waitFor(node => node.role === 'button' && /^第 \d+ 轮改动$/u.test(node.label ?? ''), 'review turn selector')
  assert.equal(turnLabel.bounds.height, 28, 'review turn selector is the official 28px control')
  const fileSelector = await waitFor(node => node.role === 'button' && node.label === 'release-note.md', 'review file selector')
  assert.equal(fileSelector.bounds.height, 28, 'review file selector is the official 28px control')

  const added = await waitFor(node => node.role === 'text' && /^\+\d+$/u.test(node.label ?? ''), 'review added-line count')
  const removed = await waitFor(node => node.role === 'text' && /^[−-]\d+$/u.test(node.label ?? ''), 'review removed-line count')
  assert.ok(Number(added.label.slice(1)) > 0, 'review reports a positive added-line count')
  assert.ok(Number(removed.label.slice(1)) > 0, 'review reports a positive removed-line count')
  // The diff body carries both sides of the seeded edit (old draft, new release
  // state), so the counts describe a real comparison rather than bookkeeping.
  await waitFor(node => node.role === 'deletion' && node.label === '版本状态：草稿', 'review diff old line')
  await waitFor(node => node.role === 'insertion' && node.label === '版本状态：可发布', 'review diff new line')

  // The file list is the selector's menu: every changed file appears with its
  // own counts (ReviewTab.tsx:135-154).
  await click('release-note.md')
  await waitFor(node => node.role === 'button' && node.label === 'release-note.md' && node.bounds?.y > fileSelector.bounds.y + 20, 'review file list row')
  await key('Escape')
  await eventually(() => nodes().filter(node => node.role === 'button' && node.label === 'release-note.md').length === 1, 'review file list closes', desktop(), 5_000)

  await click('对话')
  await waitFor(node => node.role === 'textField' && node.label === '消息', 'conversation composer after leaving the review tab')
}

// ui-session-panel/README.zh.md:28 the toggle is the session header's first
// utility button and its accessible name says show/hide; :53 the built-in
// sections are 环境 (order 0) and 后台任务 (order 300); :55 the environment
// section's working-directory row. ui-jobs/README.zh.md:28: the background-jobs
// section renders nothing until the Session has at least one job, and the panel
// hides it together with its title. The Host roster is wired through
// internal/app/official_jobs_panel.go's jobsFromRuntime, so an empty Session shows the
// official empty state (no section at all) rather than the old "not wired" note.
export async function checkNativeSessionPanel(ctx) {
  const { nodes, label, actionable, waitFor, click, eventually, desktop, project, setStage } = ctx
  setStage('session panel environment and background-jobs sections')

  const toggle = await waitFor(node => (node.label === '显示会话面板' || node.label === '隐藏会话面板') && actionable(node), 'session panel toggle')
  assert.equal(toggle.bounds.width, 28, 'session panel toggle is the official 28px header button')
  assert.equal(toggle.bounds.height, 28, 'session panel toggle is the official 28px header button')
  await click('显示会话面板')

  const panel = await eventually(() => nodes().find(node => node.key === 'session-panel' || node.key === 'session-panel-docked'), 'session panel body', desktop(), 10_000)
  assert.equal(panel.label, '会话面板', 'the open panel exposes the official Session panel name')
  await waitFor(label('环境', 'text'), 'environment section title')
  const row = await waitFor(node => node.role === 'button' && typeof node.label === 'string' &&
    node.label.startsWith('工作目录') && node.label.includes(path.basename(project)), 'environment working-directory row')
  assert.match(row.label, /^工作目录\n/, 'the environment row shows its label and then the workspace path')
  // The roster is served but this Session has no job: ui-jobs/README.zh.md:28
  // hides the section with its title, so no empty pane and no stale wiring note.
  assert.equal(nodes().some(node => node.role === 'text' && node.label === '后台任务'), false, 'a Session with no job hides the background-jobs section and its title')
  assert.equal(nodes().some(node => node.role === 'text' && (node.label ?? '').startsWith('后台任务名册未接入')), false, 'the wired job roster no longer reports a missing job.list stream')

  // The official overlay closes on the same toggle (README.zh.md:28,39). The
  // panel must not cover the header utilities row, so this is a real pointer
  // press on the toggle, not a keyboard/accessibility shortcut.
  await closeSessionPanelWithPointer(ctx)
  await waitFor(node => isButton('显示会话面板')(node) && actionable(node), 'session panel toggle returns to its show state')
}

// ui-jobs/README.zh.md:12,28,30,32,36,42 + JobsSection.module.css:84-97,234-242:
// the section renders only once the Session has a job; one row is a 28px line
// whose whole press area expands the retained-output panel. The roster is the
// Host's `job.list` stream behind internal/app/official_jobs_panel.go's jobsFromRuntime, so
// the stage first asks the local model fixture for one `bash` call with
// `run_in_background`, then reads that job back through the panel. A runtime
// that composes no job service fails with the probed package evidence.
export async function checkNativeBackgroundJobs(ctx) {
  const { runtime, state, nodes, label, actionable, waitFor, click, drive, key, eventually, desktop, setStage } = ctx
  setStage('background jobs row and its expanded output panel')
  const probes = backgroundJobProbes(runtime)
  const missing = probes.filter(entry => !entry.installed && jobServicePackages.includes(entry.package))
  if (missing.length) {
    const reason = `installed runtime serves no job service (missing ${missing.map(entry => entry.package).join(', ')})`
    recordBackgroundJobs(state, { status: 'unimplemented', reason, shell: backgroundJobShell, probes })
    throw new Error('background jobs acceptance is unimplemented: ' + reason)
  }
  const capture = name => {
    try {
      writeFileSync(path.join(state, `background-jobs-${name}.txt`), drive('snapshot', '--full'))
      writeFileSync(path.join(state, `background-jobs-${name}.json`), drive('snapshot', '--json'))
    } catch (error) {
      writeFileSync(path.join(state, `background-jobs-${name}.txt`), `snapshot failed: ${error.message}\n`)
    }
  }
  capture('before-turn')

  // The fixture model answers this trigger with one background bash call, or a
  // skip marker when the installed bash tool exposes no job-backed schema.
  key('Ctrl+L')
  await waitFor(node => node.key === 'conversation-model-selector', 'conversation composer before the background-job fixture turn')
  drive('type', backgroundJobTrigger, '--settle', '--timeout', '3s')
  key('Ctrl+Enter')
  capture('after-send')
  let outcome
  try {
    outcome = await eventually(() => {
      const tree = nodes()
      const skip = tree.find(node => node.role === 'text' && (node.label ?? '').startsWith('后台任务验收跳过'))
      if (skip) return { kind: 'skip', copy: skip.label }
      const failure = tree.find(node => node.role === 'text' && (node.label ?? '').startsWith('后台任务验收失败'))
      if (failure) return { kind: 'error', copy: failure.label }
      return tree.some(node => node.role === 'text' && node.label === '后台任务已启动。') ? { kind: 'ready' } : false
    }, 'background-job fixture turn settles', desktop(), 45_000)
  } catch (error) {
    capture('timeout')
    throw new Error(`${error.message}; dialog=${nodes().some(node => node.role === 'dialog')} hero=${nodes().some(node => node.label === '探索未至之境')}`)
  }
  if (outcome.kind === 'skip') {
    recordBackgroundJobs(state, { status: 'unimplemented', reason: outcome.copy, shell: backgroundJobShell, probes })
    throw new Error('background jobs acceptance is unimplemented: ' + outcome.copy)
  }
  assert.equal(outcome.kind, 'ready', `background-job fixture turn did not start a job: ${outcome.copy}`)

  await click('显示会话面板')
  await waitFor(label('后台任务', 'text'), 'background-jobs section title', undefined, 20_000)
  const row = await waitFor(node => node.role === 'button' && node.label === backgroundJobCommand && actionable(node), 'background job row from the Host roster', undefined, 20_000)
  assert.equal(row.bounds.height, 28, 'a background-job row is the official 28px line')

  drive('click', `id=${row.id}`, '--settle', '--timeout', '3s')
  await waitFor(node => node.role === 'text' && (node.label ?? '').includes(backgroundJobOutput), 'retained output inside the expanded job panel', undefined, 20_000)
  recordBackgroundJobs(state, {
    status: 'passed', trigger: backgroundJobTrigger, shell: backgroundJobShell,
    command: backgroundJobCommand, output: backgroundJobOutput,
    rowHeight: row.bounds.height, probes,
  })
  console.log(`PASS background jobs: row ${backgroundJobCommand} and its output panel`)

  await closeSessionPanelWithPointer(ctx)
  await waitFor(node => isButton('显示会话面板')(node) && actionable(node), 'session panel toggle returns to its show state after the background-job stage')
}

// ui-sidebar-documentpreview/src/client/definition.ts:20-46: the text tab's
// title is the opened file's basename and it claims workspace files at the
// fallback band; README.zh.md:36: the body keeps a path header with 自动换行 and
// 重新读取文件, renders Markdown, and shows the select-a-file empty state when
// no file is open.
export async function checkNativeDocumentPreview(ctx) {
  const { nodes, label, actionable, waitFor, click, key, eventually, desktop, project, setStage } = ctx
  setStage('document preview tab over a temporary workspace file')
  const file = path.join(project, 'qa-round-two-preview.md')

  await withTempFile(file, '# 临时预览\n\n右侧栏文档预览应显示这段内容。\n', async () => {
    if (!nodes().some(node => isButton('文档预览')(node))) key('Ctrl+Alt+B')
    await waitFor(node => isButton('文档预览')(node) && actionable(node), 'right sidebar tab strip', undefined, 15_000)
    await click('文档预览')
    await waitFor(label('在「文件」标签页里选择一个文件，这里会显示它的内容。', 'text'), 'document preview empty state')

    await click('文件')
    const entry = await waitFor(node => node.role === 'button' && node.label === 'qa-round-two-preview.md', 'temporary workspace file in the files tab')
    assert.equal(entry.role, 'button', 'the files tab lists the temporary file')
    await click('qa-round-two-preview.md')
    await eventually(() => nodes().some(node => isButton('qa-round-two-preview.md')(node)), 'document tab chip adopts the opened file basename', desktop(), 10_000)
    await click('qa-round-two-preview.md')

    await waitFor(node => node.role === 'heading' && node.label === '临时预览', 'Markdown heading in the document preview')
    await waitFor(label('右侧栏文档预览应显示这段内容。', 'text'), 'Markdown body text in the document preview')
    await waitFor(node => isButton('自动换行')(node), 'document preview wrap control')
    await waitFor(node => isButton('重新读取文件')(node), 'document preview reload control')

    await click('收起右侧边栏')
    await eventually(() => !nodes().some(node => isButton('文档预览')(node)), 'right sidebar collapses after the document preview', desktop(), 10_000)
  })
}

// The four contributed settings pages are plugin-manager `plugins.item` rows,
// not settings navigation entries: the settings modal hides them
// (packages/mygo-ui/sections.go:33-42 keeps DialogHidden), while the Plugins
// page's 内置插件配置 group renders one card per served registration
// (internal/app/official_plugins_home.go:267-301, key plugin-config/<id>) and opens the same
// settings page over the page (internal/app/official_plugins_home.go:209-237). The official
// registrations are ui-settings-subagent/src/client/index.ts:85-92 (order 10),
// ui-settings-web-search:72-73 (20), ui-settings-agent-loop:47-48 (30) and
// ui-settings-shell:44-53 (40). The overlay omits a contributed page's own
// title because its navigation already names the page (SettingsForm.tsx:3-5;
// internal/app/official_settings_pages.go:44-51), so the title assertion is the card's row
// name before the overlay opens.
const settingsPages = [
  {
    id: 'subagent',
    card: '子智能体',
    description: '设置子智能体的递归层级、数量和模型。',
    fields: ['最大递归深度', '子智能体并行数量上限'],
    // ui-settings-subagent/src/client/index.ts:56-92 + locales.ts:75.
    number: { field: '最大递归深度', ns: 'subagent', config: 'maxDepth', step: 1, fallback: 2 },
  },
  {
    id: 'web-search',
    card: '网页搜索与获取',
    description: '选择网页搜索与网页获取使用的提供方。',
    fields: ['网页搜索提供方', '网页获取提供方', '单次请求最多搜索次数'],
    // ui-settings-web-search/src/client/index.ts:48-75 + WebSearchCard.tsx:
    // 56-133 + locales.ts:77-79. The composed defaults are DeepSeek 服务端搜索
    // and 本机直接获取 (node_modules/@deepseek-ai/dsh-base/cordis.patch.yml web row).
    providers: [['网页搜索提供方', 'DeepSeek 服务端搜索'], ['网页获取提供方', '本机直接获取']],
    number: { field: '单次请求最多搜索次数', ns: 'web-search-deepseek', config: 'maxUses', step: 1, fallback: 6 },
  },
  {
    id: 'agent-loop',
    card: 'Agent 循环',
    description: '控制 Agent 派发工具调用的方式。',
    fields: ['并行工具调用数'],
    // ui-settings-agent-loop/src/client/index.ts:41-49 + AgentLoopCard.tsx:26-38 + locales.ts:31.
    number: { field: '并行工具调用数', ns: 'agent-loop', config: 'maxParallelToolCalls', step: 1, fallback: 2 },
  },
  {
    id: 'shell',
    card: '终端',
    description: '限制每条命令最多能跑多久、最多输出多少内容。',
    fields: ['命令超时（毫秒）', '单流输出上限（字节）'],
    // ui-settings-shell/src/client/index.ts:44-53 + ShellCard.tsx:27-52 + locales.ts:34-37.
    number: { field: '命令超时（毫秒）', ns: 'pwsh-sandbox', config: 'timeoutMs', step: 1000, fallback: 180000 },
  },
]

export async function checkNativeSettingsPages(ctx) {
  const { nodes, actionable, waitFor, click, fill, drive, key, eventually, desktop, readYAML, profilePatch, setStage } = ctx
  setStage('plugin page built-in configuration pages')
  const settings = node => settingsDialog(node)
  const profile = ns => (readYAML(profilePatch) ?? []).find(entry => entry.id === ns)?.config
  const cardFor = page => nodes().find(node => node.role === 'button' && node.key === `plugin-config/${page.id}`)

  // Enter the Plugins page's 内置插件配置 group. checkPlugins leaves the page on
  // its 发现 tab, so choose 已安装 when the market tabs are composed; the config
  // cards belong to the installed list.
  await click('插件')
  await eventually(() => nodes().some(node => node.role === 'button' && node.label === '已安装') ||
    nodes().some(node => node.role === 'button' && node.key === 'plugin-config/subagent'), 'plugin page installed view', desktop(), 20_000)
  if (nodes().some(node => node.role === 'button' && node.label === '已安装')) await click('已安装')
  await waitFor(node => node.role === 'text' && node.label === '内置插件配置', 'built-in plugin configuration group', undefined, 30_000)
  for (const page of settingsPages) {
    await waitFor(node => node.role === 'button' && node.key === `plugin-config/${page.id}` && actionable(node), `${page.card} built-in configuration card`, undefined, 20_000)
  }

  for (const page of settingsPages) {
    let card = await waitFor(node => node.role === 'button' && node.key === `plugin-config/${page.id}`, `${page.card} configuration card`)
    assert.equal(card.label, page.card, `${page.card} card carries the official page name`)
    if (card.actions?.includes('scrollIntoView')) {
      drive('act', `id=${card.id}`, 'scrollIntoView', '--settle', '--timeout', '3s')
      card = await waitFor(node => node.role === 'button' && node.key === `plugin-config/${page.id}`, `${page.card} configuration card after scrolling`)
    }

    // The card opens the shared settings overlay on this page
    // (internal/app/official_plugins_home.go:209-219). The modal's navigation names the page;
    // the contributed page draws only its one-liner and fields.
    drive('click', `id=${card.id}`, '--settle', '--timeout', '3s')
    await waitFor(settings, `${page.card} settings overlay`)
    await waitFor(node => node.role === 'text' && node.label === page.description, `${page.card} page one-liner`, settings)
    for (const field of page.fields) {
      await waitFor(node => node.label === field && (node.role === 'textField' || node.role === 'popUpButton' || node.role === 'text'), `${page.card} field ${field}`, settings)
    }
    for (const [name, expected] of page.providers ?? []) {
      await waitFor(node => node.role === 'popUpButton' && node.label === name && node.value === expected, `${page.card} ${name} reads ${expected}`, settings)
    }

    const { field, ns, config, step, fallback } = page.number
    const control = await waitFor(node => isField(field)(node) && typeof node.value === 'string', `${page.card} ${field} control`, settings)
    const current = Number(control.value)
    const next = Number.isFinite(current) ? current + step : fallback
    await fill(field, String(next), settings)
    await click('保存', settings)
    await waitFor(node => isButton('保存')(node) && node.states?.includes('disabled'), `${page.card} accepted the staged value`, settings)
    await waitFor(node => isText('设置已保存。')(node), `${page.card} save acknowledgement`, settings)
    await eventually(() => profile(ns)?.[config] === next, `exact ${ns}.${config} persisted as ${next}`, desktop(), 20_000)
    assert.equal(profile(ns)[config], next, `${ns}.${config} exact persisted value`)
    await waitFor(node => isField(field)(node) && node.value === String(next), `${field} reads back as ${next}`, settings)

    // 关闭 dismisses the settings shell; the Plugins page is the return
    // destination (internal/app/official_plugins_home.go:221-237).
    await click('关闭', settings)
    await eventually(() => !nodes().some(settings), `${page.card} overlay returns to the Plugins page`, desktop(), 10_000)
    await waitFor(node => node.role === 'button' && node.key === `plugin-config/${page.id}`, `${page.card} card restored after the overlay`, undefined, 15_000)
  }

  key('Ctrl+L')
  await waitFor(node => node.key === 'conversation-model-selector', 'conversation composer after the plugin pages', undefined, 30_000)
}
