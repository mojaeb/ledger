const fs = require('fs')
const path = require('path')

const root = path.resolve(__dirname, '..', 'src')
const exts = new Set(['.js', '.jsx'])

function walk(dir, files = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const fullPath = path.join(dir, entry.name)
    if (entry.isDirectory()) walk(fullPath, files)
    else if (exts.has(path.extname(entry.name))) files.push(fullPath)
  }
  return files
}

function relativeImport(fromFile, targetFile) {
  let rel = path.relative(path.dirname(fromFile), targetFile).replace(/\\/g, '/')
  if (!rel.startsWith('.')) rel = `./${rel}`
  return rel.replace(/\.js$/, '')
}

const target = path.resolve(root, 'material', 'withStyles.compat.js')

for (const file of walk(root)) {
  if (file === target) continue
  let source = fs.readFileSync(file, 'utf8')
  if (!source.includes('withStyles')) continue

  const original = source
  const importPath = relativeImport(file, target)

  source = source.replace(
    /import\s+\{\s*([^}]*?)withStyles([^}]*?)\}\s+from\s+['"]tss-react\/mui['"]/g,
    (full, before, after) => {
      const rest = `${before}${after}`.replace(/withStyles,?\s*/g, '').replace(/,\s*,/g, ',').replace(/^,\s*/, '').replace(/,\s*$/, '').trim()
      const withStylesImport = `import { withStyles } from '${importPath}'`
      if (!rest) return withStylesImport
      return `${withStylesImport}\nimport { ${rest} } from 'tss-react/mui'`
    },
  )

  source = source.replace(
    /import withStyles from ['"]@mui\/material\/styles\/withStyles['"]/g,
    `import { withStyles } from '${importPath}'`,
  )

  if (source !== original) {
    fs.writeFileSync(file, source)
  }
}

console.log('withStyles compat imports updated')
