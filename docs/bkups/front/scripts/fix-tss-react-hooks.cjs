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

for (const file of walk(root)) {
  let source = fs.readFileSync(file, 'utf8')
  const original = source

  source = source.replace(/makeStyles\(\)\(\)/g, 'makeStyles()')

  source = source.replace(
    /const classes2 = ([A-Za-z0-9_$.]+)\(\)/g,
    'const { classes: classes2 } = $1()',
  )
  source = source.replace(
    /const classes1 = ([A-Za-z0-9_$.]+)\(\)/g,
    'const { classes: classes1 } = $1()',
  )
  source = source.replace(
    /const classes = ([A-Za-z0-9_$.]+)\(\)/g,
    (match, hookName) => {
      if (match.includes('{ classes')) return match
      return `const { classes } = ${hookName}()`
    },
  )

  if (source !== original) {
    fs.writeFileSync(file, source)
  }
}

console.log('tss-react hook fixes applied')
