// The Windows shell resolves its per-user folders from %USERPROFILE%: "User
// Shell Folders" keeps "%USERPROFILE%\Desktop", "%USERPROFILE%\Documents" and
// so on, expanded when a folder is asked for. The e2e harnesses point HOME and
// USERPROFILE at a scratch directory so the app writes nothing into the real
// profile — but a scratch profile without those folders makes every shell
// dialog, the app's "打开项目文件夹" picker included, open with Windows'
// "位置不可用" box for <scratch home>\Desktop. Seed what the shell expects.
import { mkdirSync } from 'node:fs'
import path from 'node:path'

// The folders Explorer's own profile has; the dialog's navigation pane and its
// default locations reach for Desktop, Documents and Downloads first.
const profileFolders = [
  'Desktop',
  'Documents',
  'Downloads',
  'Pictures',
  'Music',
  'Videos',
  'Favorites',
  'Links',
  'Contacts',
  'Searches',
  'Saved Games',
  'Templates',
  '3D Objects',
  path.join('AppData', 'Roaming'),
  path.join('AppData', 'Local'),
]

/** Gives the fake profile at home the folders the Windows shell expects. */
export function seedProfile(home) {
  for (const folder of profileFolders) mkdirSync(path.join(home, folder), { recursive: true })
  return home
}
