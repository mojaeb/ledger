const fs = require('fs')
const path = require('path')

const root = path.resolve(__dirname, '..', 'src')
const exts = new Set(['.js', '.jsx', '.ts', '.tsx'])

function walk(dir) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const fullPath = path.join(dir, entry.name)
    if (entry.isDirectory()) {
      walk(fullPath)
      continue
    }
    if (!exts.has(path.extname(entry.name))) {
      continue
    }

    let source = fs.readFileSync(fullPath, 'utf8')
    const original = source

    source = source.replace(/\bfade\b/g, 'alpha')
    source = source.replace(/theme\.palette\.type/g, 'theme.palette.mode')
    source = source.replace(/@mui\/material\/styles\/makeStyles/g, 'tss-react/mui')
    source = source.replace(
      /import makeStyles from ['"]tss-react\/mui['"]/g,
      "import { makeStyles } from 'tss-react/mui'",
    )

    if (source !== original) {
      fs.writeFileSync(fullPath, source)
    }
  }
}

walk(root)
console.log('bulk MUI v6 fixes applied')
