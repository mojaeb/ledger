import { createTheme, alpha } from '@mui/material/styles'
import { california, kepple, neonBlue, primaryColor, redOrange, stormGrey } from './palette'

export { primaryColor }

const generalTheme = (isLtr, mode, fontSize = 16) => {
  const isLight = mode === 'light'

  return createTheme({
    direction: isLtr ? 'ltr' : 'rtl',
    palette: {
      mode,
      primary: {
        ...neonBlue,
        light: neonBlue[400],
        main: neonBlue[500],
        dark: neonBlue[600],
        contrastText: '#ffffff',
      },
      secondary: {
        ...stormGrey,
        light: stormGrey[400],
        main: stormGrey[600],
        dark: stormGrey[800],
        contrastText: '#ffffff',
      },
      success: {
        light: kepple[400],
        main: kepple[500],
        dark: kepple[600],
        contrastText: '#ffffff',
      },
      error: {
        light: redOrange[400],
        main: redOrange[500],
        dark: redOrange[600],
        contrastText: '#ffffff',
      },
      warning: {
        light: california[400],
        main: california[500],
        dark: california[600],
        contrastText: '#ffffff',
      },
      background: {
        default: isLight ? stormGrey[50] : stormGrey[900],
        paper: isLight ? '#ffffff' : stormGrey[800],
      },
      divider: isLight ? stormGrey[200] : stormGrey[700],
      text: {
        primary: isLight ? stormGrey[900] : stormGrey[50],
        secondary: isLight ? stormGrey[500] : stormGrey[400],
      },
      lightPrimary: isLight ? neonBlue[50] : stormGrey[700],
      forBothTheme: neonBlue[500],
      help: kepple[400],
    },
    shape: {
      borderRadius: 12,
    },
    shadows: [
      'none',
      isLight
        ? '0px 1px 2px rgba(16, 24, 40, 0.05)'
        : '0px 1px 2px rgba(0, 0, 0, 0.4)',
      isLight
        ? '0px 4px 8px -2px rgba(16, 24, 40, 0.08), 0px 2px 4px -2px rgba(16, 24, 40, 0.04)'
        : '0px 4px 8px rgba(0, 0, 0, 0.45)',
      isLight
        ? '0px 12px 16px -4px rgba(16, 24, 40, 0.08), 0px 4px 6px -2px rgba(16, 24, 40, 0.03)'
        : '0px 12px 16px rgba(0, 0, 0, 0.5)',
      ...Array(21).fill(
        isLight
          ? '0px 20px 24px -4px rgba(16, 24, 40, 0.08), 0px 8px 8px -4px rgba(16, 24, 40, 0.03)'
          : '0px 20px 24px rgba(0, 0, 0, 0.55)',
      ),
    ],
    typography: {
      fontFamily: 'VazirFD, Segoe UI, sans-serif',
      fontSize,
      h6: { fontWeight: 600 },
      subtitle1: { fontWeight: 600 },
      button: { textTransform: 'none', fontWeight: 600 },
    },
    components: {
      MuiCssBaseline: {
        styleOverrides: {
          body: {
            backgroundColor: isLight ? stormGrey[50] : stormGrey[900],
          },
          '::-webkit-scrollbar': { width: 8, height: 8 },
          '::-webkit-scrollbar-track': {
            background: isLight ? stormGrey[100] : stormGrey[800],
          },
          '::-webkit-scrollbar-thumb': {
            background: neonBlue[400],
            borderRadius: 8,
          },
          '::-webkit-scrollbar-thumb:hover': {
            background: neonBlue[500],
          },
          '::selection': {
            color: '#fff',
            background: neonBlue[500],
          },
          html: {
            fontSize: fontSize >= 16 ? 16 : 14,
          },
        },
      },
      MuiAppBar: {
        defaultProps: { elevation: 0 },
        styleOverrides: {
          root: {
            borderBottom: `1px solid ${isLight ? stormGrey[200] : stormGrey[700]}`,
            backgroundColor: isLight ? '#ffffff' : stormGrey[800],
            color: isLight ? stormGrey[900] : stormGrey[50],
          },
        },
      },
      MuiDrawer: {
        styleOverrides: {
          paper: {
            borderInlineEnd: `1px solid ${isLight ? stormGrey[200] : stormGrey[700]}`,
            backgroundColor: isLight ? '#ffffff' : stormGrey[800],
            backgroundImage: 'none',
          },
        },
      },
      MuiPaper: {
        defaultProps: { elevation: 0 },
        styleOverrides: {
          root: {
            backgroundImage: 'none',
            border: `1px solid ${isLight ? stormGrey[200] : stormGrey[700]}`,
          },
        },
      },
      MuiButton: {
        styleOverrides: {
          root: {
            borderRadius: 12,
            textTransform: 'none',
            boxShadow: 'none',
            '&:hover': { boxShadow: 'none' },
          },
          containedPrimary: {
            boxShadow: `0 1px 2px ${alpha(neonBlue[500], 0.35)}`,
          },
          sizeSmall: { padding: '6px 16px', minWidth: 56 },
        },
      },
      MuiIconButton: {
        styleOverrides: {
          sizeSmall: { margin: 2 },
        },
      },
      MuiListItemButton: {
        styleOverrides: {
          root: {
            borderRadius: 10,
            margin: '2px 8px',
            paddingInline: 12,
            '&.Mui-selected': {
              backgroundColor: alpha(neonBlue[500], isLight ? 0.12 : 0.22),
              color: neonBlue[600],
              '&:hover': {
                backgroundColor: alpha(neonBlue[500], isLight ? 0.16 : 0.28),
              },
            },
          },
        },
      },
      MuiAutocomplete: {
        styleOverrides: {
          popupIndicator: { padding: 0 },
          clearIndicator: { padding: 2 },
          option: { fontSize: 14 },
          groupLabel: {
            fontSize: 16,
            color: isLight ? stormGrey[900] : stormGrey[50],
          },
          loading: { fontSize: 14 },
        },
      },
      MuiOutlinedInput: {
        styleOverrides: {
          root: {
            borderRadius: 12,
            backgroundColor: isLight ? '#ffffff' : stormGrey[900],
          },
          input: {
            fontSize: '0.875rem',
            padding: '0.625rem 0.75rem',
          },
          notchedOutline: {
            borderColor: isLight ? stormGrey[200] : stormGrey[600],
          },
        },
      },
      MuiInputLabel: {
        styleOverrides: {
          root: { fontSize: '0.9rem' },
        },
      },
      MuiListItemIcon: {
        styleOverrides: {
          root: { minWidth: 40 },
        },
      },
      MuiTextField: {
        defaultProps: {
          variant: 'outlined',
          size: 'small',
        },
      },
      MuiSelect: {
        defaultProps: { variant: 'outlined' },
        styleOverrides: {
          outlined: { padding: '0.656rem' },
        },
      },
      MuiTableCell: {
        styleOverrides: {
          head: {
            fontWeight: 600,
            backgroundColor: isLight ? stormGrey[50] : stormGrey[900],
            color: isLight ? stormGrey[600] : stormGrey[300],
          },
        },
      },
      MuiDialog: {
        styleOverrides: {
          paper: {
            borderRadius: 16,
            border: 'none',
          },
        },
      },
      MuiChip: {
        styleOverrides: {
          root: { borderRadius: 8 },
        },
      },
    },
  })
}

export default generalTheme
