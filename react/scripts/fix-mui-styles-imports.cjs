const fs = require('fs')
const path = require('path')

const root = path.resolve(__dirname, '..', 'src')
const exts = new Set(['.js', '.jsx', '.ts', '.tsx'])

function walk(dir, files = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const fullPath = path.join(dir, entry.name)
    if (entry.isDirectory()) walk(fullPath, files)
    else if (exts.has(path.extname(entry.name))) files.push(fullPath)
  }
  return files
}

function fixFile(source) {
  let out = source

  out = out.replace(
    /import withStyles from ['"]@mui\/material\/styles\/withStyles['"]\s*\n/g,
    "import { withStyles } from 'tss-react/mui'\n",
  )

  out = out.replace(
    /import\s+\{([^}]*)\}\s+from\s+['"]@mui\/material\/styles['"]/g,
    (full, imports) => {
      const parts = imports
        .split(',')
        .map((item) => item.trim())
        .filter(Boolean)
      const keep = []
      const hooks = []
      for (const part of parts) {
        if (part === 'makeStyles' || part === 'withStyles') hooks.push(part)
        else keep.push(part)
      }
      const lines = []
      if (keep.length) lines.push(`import { ${keep.join(', ')} } from '@mui/material/styles'`)
      if (hooks.length) lines.push(`import { ${hooks.join(', ')} } from 'tss-react/mui'`)
      return lines.join('\n')
    },
  )

  out = out.replace(
    /import\s+\{([^}]*)\}\s+from\s+['"]@mui\/material['"]/g,
    (full, imports) => {
      const parts = imports
        .split(',')
        .map((item) => item.trim())
        .filter(Boolean)
      if (!parts.includes('withStyles') && !parts.includes('makeStyles')) return full
      const keep = parts.filter((part) => part !== 'withStyles' && part !== 'makeStyles')
      const hooks = parts.filter((part) => part === 'withStyles' || part === 'makeStyles')
      const lines = []
      if (keep.length) lines.push(`import { ${keep.join(', ')} } from '@mui/material'`)
      if (hooks.length) lines.push(`import { ${hooks.join(', ')} } from 'tss-react/mui'`)
      return lines.join('\n')
    },
  )

  return out
}

let changed = 0
for (const file of walk(root)) {
  const original = fs.readFileSync(file, 'utf8')
  const updated = fixFile(original)
  if (updated !== original) {
    fs.writeFileSync(file, updated)
    changed += 1
  }
}

console.log(`fixed style imports in ${changed} files`)
