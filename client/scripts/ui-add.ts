import { execFileSync } from 'node:child_process'
import { readdirSync, readFileSync, renameSync, writeFileSync } from 'node:fs'
import { basename, dirname, extname, join } from 'node:path'

const uiDir = join(process.cwd(), 'src/shared/ui')

execFileSync('pnpm', ['exec', 'shadcn-vue', 'add', ...process.argv.slice(2)], {
  stdio: 'inherit',
})

const toKebab = (name: string) =>
  name
    .replace(/([a-z0-9])([A-Z])/g, '$1-$2')
    .replace(/([A-Z])([A-Z][a-z])/g, '$1-$2')
    .toLowerCase()

const listFiles = (dir: string): string[] =>
  readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name)
    return entry.isDirectory() ? listFiles(path) : [path]
  })

const renamed = new Map<string, string>()

for (const file of listFiles(uiDir)) {
  const ext = extname(file)
  if (ext !== '.vue' && ext !== '.ts') continue
  const stem = basename(file, ext)
  const kebab = toKebab(stem)
  if (stem === kebab) continue
  renameSync(file, join(dirname(file), kebab + ext))
  renamed.set(stem, kebab)
}

if (renamed.size > 0) {
  const pattern = new RegExp(
    `(['"][^'"]*/)(${[...renamed.keys()].join('|')})(\\.vue|\\.ts)?(['"])`,
    'g',
  )
  for (const file of listFiles(uiDir)) {
    const source = readFileSync(file, 'utf8')
    const updated = source.replace(
      pattern,
      (_, prefix: string, stem: string, ext = '', quote: string) =>
        `${prefix}${renamed.get(stem)}${ext}${quote}`,
    )
    if (updated !== source) writeFileSync(file, updated)
  }
  console.log(`renamed ${renamed.size} files to kebab-case`)
}
