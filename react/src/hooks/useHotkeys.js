import { useEffect, useRef } from 'react'

/**
 * Keyboard shortcuts for data-entry screens (Holoo / Sepidar / Mahak style).
 *
 * usage:
 *   useHotkeys({
 *     'F2': save,            // also 'Ctrl+S'
 *     'Ctrl+S': save,
 *     'F7': addRow,
 *     'Alt+N': addRow,
 *   })
 *
 * Key syntax: optional modifiers (Ctrl, Alt, Shift) joined with "+", followed by KeyboardEvent.key
 * (case-insensitive), e.g. "Ctrl+S", "F2", "Insert", "Alt+N".
 * Handlers are read through a ref so they can safely close over fresh state on every render.
 * A handler returning `false` lets the browser default run (the event is not swallowed).
 */
const normalize = (combo) => {
  const parts = combo.split('+').map((p) => p.trim().toLowerCase())
  const key = parts.pop()
  return {
    key,
    ctrl: parts.includes('ctrl') || parts.includes('cmd'),
    alt: parts.includes('alt'),
    shift: parts.includes('shift'),
  }
}

export default function useHotkeys(map, { enabled = true } = {}) {
  const ref = useRef(map)
  ref.current = map

  useEffect(() => {
    if (!enabled) return undefined
    const onKeyDown = (e) => {
      if (e.defaultPrevented || e.isComposing) return
      const pressed = (e.key || '').toLowerCase()
      const entries = Object.entries(ref.current || {})
      for (let i = 0; i < entries.length; i += 1) {
        const [combo, handler] = entries[i]
        if (typeof handler !== 'function') continue
        const c = normalize(combo)
        if (
          c.key === pressed &&
          c.ctrl === (e.ctrlKey || e.metaKey) &&
          c.alt === e.altKey &&
          c.shift === e.shiftKey
        ) {
          const result = handler(e)
          if (result !== false) e.preventDefault()
          return
        }
      }
    }
    document.addEventListener('keydown', onKeyDown)
    return () => document.removeEventListener('keydown', onKeyDown)
  }, [enabled])
}
