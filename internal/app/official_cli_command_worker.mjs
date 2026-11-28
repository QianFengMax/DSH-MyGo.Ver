/** Native carrier for the official Desktop PATH worker and the installed public dsh CLI. */
import { spawn } from 'node:child_process'
import { mkdir, readFile, stat, writeFile } from 'node:fs/promises'
import { dirname, join, isAbsolute } from 'node:path'

const [operation, expected, directory, node, entry, pathWorker] = process.argv.slice(2)
const fail = (code, message) => Object.assign(new Error(message), { code })

// The Windows Desktop launcher has the same quoting and argument forwarding;
// its Electron executable/app.asar carrier is replaced by the configured Node/CLI.
function launcher() {
  const quoted = (value) => {
    if (!isAbsolute(value) || /["\r\n\0]/u.test(value)) throw fail('EINVAL', 'Invalid CLI launcher location.')
    return '"' + value.replaceAll('%', '%%') + '"'
  }
  const prefix = '@echo off\r\nsetlocal DisableDelayedExpansion\r\n'
  const invoke = quoted(node) + ' --expose-internals ' + quoted(entry) + ' %*\r\n'
  if ([...node + entry].every((value) => value.codePointAt(0) <= 127)) return prefix + invoke + 'exit /b %errorlevel%\r\n'
  // cmd.exe decodes batch lines using its current console code page. Switch
  // only for non-ASCII installation paths, then restore the invoking terminal.
  const codepage = '"%SystemRoot%\\System32\\chcp.com"'
  return prefix + 'for /f "tokens=2 delims=:" %%P in (\'' + codepage + '\') do set "_DSH_CLI_CP=%%P"\r\n'
    + codepage + ' 65001 >nul\r\n' + invoke + 'set "_DSH_CLI_EXIT=%errorlevel%"\r\n'
    + codepage + ' %_DSH_CLI_CP% >nul\r\nexit /b %_DSH_CLI_EXIT%\r\n'
}

async function requireInstalledCLI() {
  let pkg
  try { pkg = JSON.parse(await readFile(join(dirname(entry), '..', 'package.json'), 'utf8')) } catch (error) {
    if (error instanceof SyntaxError) throw fail('EINVAL', 'The installed dsh CLI package manifest is invalid.')
    throw error
  }
  if (pkg.name !== '@deepseek-ai/dsh' || pkg.bin?.dsh !== 'lib/bin.js'
    || !(await stat(node)).isFile() || !(await stat(entry)).isFile()) {
    throw fail('ENOENT', 'The installed Node runtime or official @deepseek-ai/dsh lib/bin.js CLI is unavailable.')
  }
}

async function pathOperation() {
  const systemRoot = process.env.SystemRoot ?? process.env.WINDIR
  if (!systemRoot) throw fail('ENOENT', 'Windows system directory is unavailable.')
  const child = spawn(join(systemRoot, 'System32', 'WindowsPowerShell', 'v1.0', 'powershell.exe'),
    ['-NoProfile', '-NonInteractive', '-ExecutionPolicy', 'Bypass', '-File', pathWorker],
    { stdio: ['pipe', 'pipe', 'inherit'], windowsHide: true })
  const chunks = []
  let length = 0
  child.stdout.on('data', (chunk) => {
    length += chunk.length
    if (length > 65536) child.kill()
    else chunks.push(chunk)
  })
  const exited = new Promise((resolve, reject) => {
    child.once('error', reject)
    child.once('close', resolve)
    child.stdin.on('error', reject)
  })
  child.stdin.end(JSON.stringify({ operation, expected, directory }))
  const exitCode = await exited
  if (length > 65536) throw fail('EIO', 'Command-manager output exceeded its limit.')
  const text = Buffer.concat(chunks).toString('utf8').trim()
  if (!text.startsWith('{')) throw fail('EIO', 'Command-manager process failed.')
  const response = JSON.parse(text)
  if (typeof response.ok !== 'boolean') throw fail('EIO', 'Invalid command-manager response.')
  if (response.ok && exitCode !== 0) throw fail('EIO', 'Command-manager process failed.')
  return response
}

try {
  if (process.platform !== 'win32') throw fail('EUNSUPPORTED', 'The npm CLI carrier requires the Windows Desktop PATH worker.')
  if (!['inspect', 'install', 'remove'].includes(operation)) throw fail('EINVAL', 'Invalid command-management operation.')
  if (operation !== 'inspect' && !/^[a-f0-9]{64}$/u.test(expected ?? '')) throw fail('EINVAL', 'Missing command confirmation.')
  if (!isAbsolute(directory) || !isAbsolute(pathWorker)) throw fail('EINVAL', 'Invalid fixed command directory.')
  const command = join(directory, 'dsh.cmd')
  const content = launcher()
  if (operation === 'install') {
    await requireInstalledCLI()
    await mkdir(directory, { recursive: true })
    // This prepares an immutable, runtime-specific packaged launcher. Registry
    // ownership, stale confirmations, PATH ordering and removal stay in the
    // unmodified official command-path.ps1; no other launchers are overwritten.
    try { await writeFile(command, content, { flag: 'wx' }) } catch (error) {
      if (error.code !== 'EEXIST') throw error
      if (await readFile(command, 'utf8') !== content) throw fail('EOWNERSHIP', 'The app-owned CLI launcher changed; it has been preserved.')
    }
  }
  const response = await pathOperation()
  if (response.ok) {
    response.state.target = entry
    if (operation === 'inspect') {
      try {
        response.state.available &&= await readFile(command, 'utf8') === content
        await requireInstalledCLI()
      } catch (error) {
        if (error.code === 'ENOENT' || error.code === 'EINVAL') response.state.available = false
        else throw error
      }
    }
  }
  process.stdout.write(JSON.stringify(response) + '\n')
} catch (error) {
  process.stdout.write(JSON.stringify({ ok: false, code: error.code ?? 'EIO', message: error.message ?? 'Command management failed.' }) + '\n')
}
