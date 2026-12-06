import { createTheme, alpha } from '@mui/material/styles'
import { california, kepple, neonBlue, primaryColor, redOrange, stormGrey } from './palette'

export { primaryColor }

/**
 * Flat design system
 * ------------------
 * - every radius is 0 (theme.shape.borderRadius = 0, per-component overrides and a global safety net)
 * - no shadows at all: depth is expressed with 1px borders and solid fills only
 * - dense, table-like layout inspired by Iranian accounting suites (Mahak / Holoo / Sepidar):
 *   compact inputs, solid header rows, zebra stripes, strong focus outline
 */
const generalTheme = (isLtr, mode, fontSize = 16) => {
  const isLight = mode === 'light'
  const line = isLight ? stormGrey[200] : stormGrey[700]
  const lineStrong = isLight ? stormGrey[300] : stormGrey[600]
  const paper = isLight ? '#ffffff' : stormGrey[800]
  const canvas = isLight ? stormGrey[100] : stormGrey[900]
  const headBg = isLight ? stormGrey[100] : stormGrey[900]
  const stripe = isLight ? alpha(stormGrey[500], 0.04) : alpha('#ffffff', 0.03)
  const hover = alpha(neonBlue[500], isLight ? 0.06 : 0.14)
  const selected = alpha(neonBlue[500], isLight ? 0.12 : 0.24)

  const flat = { borderRadius: 0 }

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
      info: {
        light: neonBlue[300],
        main: neonBlue[500],
        dark: neonBlue[700],
        contrastText: '#ffffff',
      },
      background: {
        default: canvas,
        paper,
      },
      divider: line,
      text: {
        primary: isLight ? stormGrey[900] : stormGrey[50],
        secondary: isLight ? stormGrey[500] : stormGrey[400],
      },
      action: {
        hover,
        selected,
      },
      lightPrimary: isLight ? neonBlue[50] : stormGrey[700],
      forBothTheme: neonBlue[500],
      help: kepple[400],
    },
    shape: {
      borderRadius: 0,
    },
    // flat design: no elevation anywhere
    shadows: Array(25).fill('none'),
    typography: {
      fontFamily: 'VazirFD, Segoe UI, sans-serif',
      fontSize,
      h6: { fontWeight: 700 },
      subtitle1: { fontWeight: 700 },
      button: { textTransform: 'none', fontWeight: 600 },
    },
    components: {
      MuiCssBaseline: {
        styleOverrides: {
          // safety net: also flattens third-party widgets (date pickers, simplebar, notistack, ...)
          '*, *::before, *::after': {
            borderRadius: '0 !important',
            boxShadow: 'none !important',
          },
          body: {
            backgroundColor: canvas,
            // tabular numbers keep amount columns aligned (very important in accounting grids)
            fontVariantNumeric: 'tabular-nums',
          },
          '::-webkit-scrollbar': { width: 10, height: 10 },
          '::-webkit-scrollbar-track': {
            background: isLight ? stormGrey[100] : stormGrey[800],
          },
          '::-webkit-scrollbar-thumb': {
            background: isLight ? stormGrey[300] : stormGrey[600],
            borderRadius: 0,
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
      MuiButtonBase: {
        defaultProps: { disableRipple: true },
      },
      MuiAppBar: {
        defaultProps: { elevation: 0 },
        styleOverrides: {
          root: {
            borderBottom: `1px solid ${line}`,
            backgroundColor: paper,
            color: isLight ? stormGrey[900] : stormGrey[50],
          },
        },
      },
      MuiToolbar: {
        styleOverrides: { root: flat },
      },
      MuiDrawer: {
        styleOverrides: {
          paper: {
            ...flat,
            borderInlineEnd: `1px solid ${line}`,
            backgroundColor: paper,
            backgroundImage: 'none',
          },
        },
      },
      MuiPaper: {
        defaultProps: { elevation: 0, square: true },
        styleOverrides: {
          root: {
            ...flat,
            backgroundImage: 'none',
            border: `1px solid ${line}`,
          },
        },
      },
      MuiCard: {
        defaultProps: { elevation: 0, square: true },
        styleOverrides: { root: { ...flat, border: `1px solid ${line}` } },
      },
      MuiCardHeader: {
        styleOverrides: {
          root: {
            borderBottom: `1px solid ${line}`,
            backgroundColor: headBg,
            padding: '10px 16px',
          },
        },
      },
      MuiButton: {
        defaultProps: { disableElevation: true, disableRipple: true },
        styleOverrides: {
          root: {
            ...flat,
            textTransform: 'none',
            boxShadow: 'none',
            '&:hover': { boxShadow: 'none' },
            '&:active': { boxShadow: 'none' },
            '&.Mui-focusVisible': { outline: `2px solid ${neonBlue[500]}`, outlineOffset: 1 },
          },
          contained: { boxShadow: 'none' },
          containedPrimary: {
            boxShadow: 'none',
            '&:hover': { backgroundColor: neonBlue[600], boxShadow: 'none' },
          },
          outlined: { borderWidth: 1 },
          sizeSmall: { padding: '4px 14px', minWidth: 56 },
        },
      },
      MuiButtonGroup: {
        defaultProps: { disableElevation: true },
        styleOverrides: { root: { ...flat, boxShadow: 'none' } },
      },
      MuiIconButton: {
        styleOverrides: {
          root: {
            ...flat,
            '&:hover': { backgroundColor: hover },
          },
          sizeSmall: { margin: 2 },
        },
      },
      MuiFab: {
        defaultProps: { disableRipple: true },
        styleOverrides: {
          root: { ...flat, boxShadow: 'none', '&:hover': { boxShadow: 'none' } },
          extended: flat,
        },
      },
      MuiToggleButton: {
        styleOverrides: {
          root: {
            ...flat,
            border: `1px solid ${lineStrong}`,
            '&.Mui-selected': { backgroundColor: selected, color: neonBlue[600] },
          },
        },
      },
      MuiToggleButtonGroup: {
        styleOverrides: { root: flat, grouped: flat },
      },
      MuiListItemButton: {
        styleOverrides: {
          root: {
            ...flat,
            margin: 0,
            paddingInline: 12,
            borderInlineStart: '3px solid transparent',
            '&:hover': { backgroundColor: hover },
            '&.Mui-selected': {
              backgroundColor: selected,
              color: isLight ? neonBlue[600] : neonBlue[300],
              borderInlineStartColor: neonBlue[500],
              '&:hover': { backgroundColor: alpha(neonBlue[500], isLight ? 0.16 : 0.3) },
            },
          },
        },
      },
      MuiListItem: { styleOverrides: { root: flat } },
      MuiMenu: {
        styleOverrides: { paper: { ...flat, border: `1px solid ${lineStrong}` } },
      },
      MuiMenuItem: {
        styleOverrides: {
          root: {
            ...flat,
            '&.Mui-selected': { backgroundColor: selected },
          },
        },
      },
      MuiPopover: {
        styleOverrides: { paper: { ...flat, border: `1px solid ${lineStrong}` } },
      },
      MuiAutocomplete: {
        styleOverrides: {
          popupIndicator: { padding: 0 },
          clearIndicator: { padding: 2 },
          paper: { ...flat, border: `1px solid ${lineStrong}` },
          listbox: { padding: 0 },
          option: {
            fontSize: 14,
            borderBottom: `1px solid ${line}`,
            '&[aria-selected="true"]': { backgroundColor: selected },
            '&.Mui-focused': { backgroundColor: hover },
          },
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
            ...flat,
            backgroundColor: isLight ? '#ffffff' : stormGrey[900],
            '&:hover .MuiOutlinedInput-notchedOutline': {
              borderColor: isLight ? stormGrey[400] : stormGrey[400],
            },
            '&.Mui-focused .MuiOutlinedInput-notchedOutline': {
              borderColor: neonBlue[500],
              borderWidth: 2,
            },
            '&.Mui-error .MuiOutlinedInput-notchedOutline': {
              borderColor: redOrange[500],
            },
            '&.Mui-disabled': {
              backgroundColor: isLight ? stormGrey[100] : stormGrey[800],
            },
          },
          input: {
            fontSize: '0.875rem',
            padding: '0.5rem 0.75rem',
          },
          notchedOutline: {
            ...flat,
            borderColor: lineStrong,
          },
        },
      },
      MuiFilledInput: {
        styleOverrides: { root: { ...flat, '&::before, &::after': { display: 'none' } } },
      },
      MuiInputLabel: {
        styleOverrides: {
          root: { fontSize: '0.9rem' },
        },
      },
      MuiFormHelperText: {
        styleOverrides: { root: { marginInline: 2 } },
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
          outlined: { padding: '0.5rem 0.75rem' },
        },
      },
      MuiCheckbox: {
        defaultProps: { disableRipple: true },
        styleOverrides: { root: { ...flat, padding: 6 } },
      },
      MuiRadio: {
        defaultProps: { disableRipple: true },
        styleOverrides: { root: { ...flat, padding: 6 } },
      },
      MuiSwitch: {
        // square flat switch: rectangular track + square thumb
        styleOverrides: {
          root: { ...flat },
          track: { ...flat, opacity: 1, backgroundColor: isLight ? stormGrey[300] : stormGrey[600] },
          thumb: { ...flat, boxShadow: 'none' },
          switchBase: {
            ...flat,
            '&.Mui-checked + .MuiSwitch-track': { opacity: 1 },
          },
        },
      },
      MuiSlider: {
        styleOverrides: { thumb: flat, track: flat, rail: flat },
      },
      MuiTable: {
        defaultProps: { size: 'small' },
        styleOverrides: {
          root: { borderCollapse: 'collapse' },
        },
      },
      MuiTableContainer: {
        styleOverrides: { root: { ...flat } },
      },
      MuiTableHead: {
        styleOverrides: { root: { backgroundColor: headBg } },
      },
      MuiTableRow: {
        styleOverrides: {
          root: {
            '&:nth-of-type(even)': { backgroundColor: stripe },
            '&.MuiTableRow-hover:hover': { backgroundColor: hover },
            '&.Mui-selected, &.Mui-selected:hover': { backgroundColor: selected },
          },
        },
      },
      MuiTableCell: {
        styleOverrides: {
          root: {
            borderBottom: `1px solid ${line}`,
            borderInlineEnd: `1px solid ${line}`,
            '&:last-of-type': { borderInlineEnd: 'none' },
          },
          head: {
            fontWeight: 700,
            backgroundColor: headBg,
            color: isLight ? stormGrey[700] : stormGrey[200],
            borderBottom: `2px solid ${lineStrong}`,
          },
          footer: {
            fontWeight: 700,
            backgroundColor: headBg,
            borderTop: `2px solid ${lineStrong}`,
          },
        },
      },
      MuiTablePagination: {
        styleOverrides: { root: { borderTop: `1px solid ${line}` } },
      },
      MuiPaginationItem: {
        styleOverrides: { root: { ...flat } },
      },
      MuiTabs: {
        styleOverrides: {
          root: { minHeight: 40, borderBottom: `1px solid ${line}` },
          indicator: { height: 3, borderRadius: 0 },
        },
      },
      MuiTab: {
        styleOverrides: {
          root: { ...flat, minHeight: 40, fontWeight: 600 },
        },
      },
      MuiDialog: {
        styleOverrides: {
          paper: {
            ...flat,
            border: `1px solid ${lineStrong}`,
            boxShadow: 'none',
          },
        },
      },
      MuiDialogTitle: {
        styleOverrides: {
          root: {
            padding: '12px 20px',
            fontSize: '1.05rem',
            fontWeight: 700,
            borderBottom: `1px solid ${line}`,
            backgroundColor: headBg,
          },
        },
      },
      MuiDialogActions: {
        styleOverrides: {
          root: {
            padding: '10px 20px',
            borderTop: `1px solid ${line}`,
            backgroundColor: headBg,
          },
        },
      },
      MuiChip: {
        styleOverrides: {
          root: { ...flat, fontWeight: 600 },
          label: flat,
          avatar: flat,
        },
      },
      MuiAvatar: {
        styleOverrides: { root: flat, rounded: flat, circular: flat },
      },
      MuiBadge: {
        styleOverrides: { badge: flat },
      },
      MuiAlert: {
        defaultProps: { variant: 'standard' },
        styleOverrides: {
          root: { ...flat, border: `1px solid ${line}` },
        },
      },
      MuiSnackbarContent: {
        styleOverrides: { root: flat },
      },
      MuiTooltip: {
        styleOverrides: {
          tooltip: { ...flat, backgroundColor: stormGrey[800], fontSize: 12 },
          arrow: { color: stormGrey[800] },
        },
      },
      MuiLinearProgress: {
        styleOverrides: { root: { ...flat, height: 4 }, bar: flat },
      },
      MuiSkeleton: {
        styleOverrides: { root: flat, rounded: flat, circular: flat },
      },
      MuiAccordion: {
        defaultProps: { square: true, disableGutters: true },
        styleOverrides: {
          root: {
            ...flat,
            boxShadow: 'none',
            border: `1px solid ${line}`,
            '&:before': { display: 'none' },
          },
        },
      },
      MuiAccordionSummary: {
        styleOverrides: { root: { backgroundColor: headBg } },
      },
      MuiStepper: { styleOverrides: { root: flat } },
      MuiBreadcrumbs: { styleOverrides: { root: flat } },
      MuiDivider: {
        styleOverrides: { root: { borderColor: line } },
      },
    },
  })
}

export default generalTheme
