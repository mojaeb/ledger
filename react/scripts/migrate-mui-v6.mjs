import fs from 'node:fs'
import path from 'node:path'

const SRC = path.resolve('src')

function walk(dir, files = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name)
    if (entry.isDirectory()) {
      walk(full, files)
    } else if (/\.(js|jsx|ts|tsx)$/.test(entry.name)) {
      files.push(full)
    }
  }
  return files
}

function migrateContent(content) {
  let out = content

  // Package import paths
  out = out.replace(/@material-ui\/icons/g, '@mui/icons-material')
  out = out.replace(/@material-ui\/lab/g, '@mui/lab')
  out = out.replace(/@material-ui\/core\/colors\/(\w+)/g, "@mui/material/colors")
  out = out.replace(/@material-ui\/core/g, '@mui/material')
  out = out.replace(/@material-ui\/styles/g, 'tss-react/mui')

  // Named color imports: `import green from '@mui/material/colors'` -> `{ green }`
  out = out.replace(
    /^import\s+(\w+)\s+from\s+['"]@mui\/material\/colors['"]/gm,
    "import { $1 } from '@mui/material/colors'",
  )

  // Theme API
  out = out.replace(/createMuiTheme/g, 'createTheme')
  out = out.replace(/palette:\s*\{([^}]*?)type:\s*['"](\w+)['"]/gs, (match, before, mode) => {
    return `palette: {${before}mode: '${mode}'`
  })

  // makeStyles -> tss-react (double invoke)
  out = out.replace(
    /import\s+\{\s*makeStyles(?:,\s*createStyles)?\s*\}\s+from\s+['"]@mui\/material\/styles['"]/g,
    "import { makeStyles } from 'tss-react/mui'",
  )
  out = out.replace(
    /import\s+\{\s*makeStyles(?:,\s*createStyles)?\s*\}\s+from\s+['"]tss-react\/mui['"]/g,
    "import { makeStyles } from 'tss-react/mui'",
  )
  out = out.replace(
    /import\s+\{\s*([^}]*?)makeStyles([^}]*?)\}\s+from\s+['"]@mui\/material['"]/g,
    (full, before, after) => {
      const rest = `${before}${after}`.replace(/makeStyles,?\s*/g, '').replace(/,\s*,/g, ',').replace(/^,\s*/, '').replace(/,\s*$/, '')
      const makeStylesImport = "import { makeStyles } from 'tss-react/mui'"
      if (!rest.trim()) {
        return makeStylesImport
      }
      return `${makeStylesImport}\nimport { ${rest} } from '@mui/material'`
    },
  )

  // withStyles from @mui/material -> tss-react
  out = out.replace(
    /import\s+\{\s*withStyles(?:,\s*createStyles)?\s*\}\s+from\s+['"]@mui\/material\/styles['"]/g,
    "import { withStyles } from 'tss-react/mui'",
  )

  // makeStyles( -> makeStyles()(  (avoid double)
  out = out.replace(/makeStyles\(\)\(/g, 'makeStyles()(')
  out = out.replace(/makeStyles\(/g, 'makeStyles()(')

  // useStyles() destructuring for tss-react
  out = out.replace(/const classes = useStyles\(/g, 'const { classes } = useStyles(')
  out = out.replace(/const classes1 = useStyles1\(/g, 'const { classes: classes1 } = useStyles1(')
  out = out.replace(/const classes2 = useStyles2\(/g, 'const { classes: classes2 } = useStyles2(')

  // Grid item -> size prop (v6 Grid2 migration deferred; keep Grid with legacy if needed)
  // Fade/Transition deprecated props
  out = out.replace(/\bTransitionComponent=\{Collapse\}/g, 'slots={{ transition: Collapse }}')

  return out
}

function migrateOverridesToComponents(content) {
  if (!content.includes('overrides:')) {
    return content
  }

  // Only transform theme files – replace overrides key with components + styleOverrides wrapper
  return content.replace(/overrides:\s*\{/g, 'components: {').replace(
    /(Mui[A-Za-z0-9]+):\s*\{/g,
    (match, component) => `${component}: { styleOverrides: {`,
  ).replace(/components:\s*\{\s*styleOverrides:\s*\{\s*styleOverrides:/g, 'components: {')
}

const files = walk(SRC)
let changed = 0

for (const file of files) {
  const original = fs.readFileSync(file, 'utf8')
  let updated = migrateContent(original)
  if (file.includes('material/themes')) {
    updated = migrateOverridesToComponents(updated)
    updated = updated.replace(/type:\s*(['"])?(light|dark)\1/g, "mode: '$2'")
    updated = updated.replace(/theme\.props\s*=\s*\{/g, 'theme.components = { ...theme.components,')
    // Fix defaultProps pattern manually in theme files later
  }
  if (updated !== original) {
    fs.writeFileSync(file, updated)
    changed += 1
  }
}

console.log(`Migrated ${changed} files under ${SRC}`)
