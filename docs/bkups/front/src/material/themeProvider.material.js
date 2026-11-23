import React, { useMemo } from 'react'
import { useSelector } from 'react-redux'
import { CacheProvider } from '@emotion/react'
import createCache from '@emotion/cache'
import rtlPlugin from 'stylis-plugin-rtl'
import { prefixer } from 'stylis'
import { ThemeProvider } from '@mui/material/styles'
import CssBaseline from '@mui/material/CssBaseline'
import generalTheme from './themes/general.theme'

const rtlCache = createCache({
  key: 'muirtl',
  stylisPlugins: [prefixer, rtlPlugin],
})

const ltrCache = createCache({
  key: 'muiltr',
})

export default function CustomThemeProvider({ children }) {
  const { displayDirection, darkMode, fontSize } = useSelector((state) => state.view)
  const direction = displayDirection ? 'ltr' : 'rtl'
  const theme = useMemo(
    () => generalTheme(displayDirection, darkMode ? 'dark' : 'light', fontSize),
    [displayDirection, darkMode, fontSize],
  )
  const cache = direction === 'rtl' ? rtlCache : ltrCache

  document.body.style.direction = direction

  return (
    <CacheProvider value={cache}>
      <ThemeProvider theme={theme}>
        <CssBaseline />
        {children}
      </ThemeProvider>
    </CacheProvider>
  )
}
