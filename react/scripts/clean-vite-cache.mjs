import { rmSync } from 'node:fs'
import { resolve } from 'node:path'

const targets = ['.vite-cache', 'node_modules/.vite']

for (const target of targets) {
  try {
    rmSync(resolve(process.cwd(), target), { recursive: true, force: true })
    console.log(`removed ${target}`)
  } catch (error) {
    console.warn(`could not remove ${target}:`, error.message)
  }
}
