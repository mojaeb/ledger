import { createTheme } from '@mui/material/styles'
import { green } from '@mui/material/colors'
import { teal } from '@mui/material/colors'
import { red } from '@mui/material/colors'
//import blue from '@mui/material/colors'


export const primaryColor = teal


const lightTheme = direction => {
    const theme = createTheme({
        palette: {
            primary: primaryColor,
            // secondary: blue,
            success: green,
            error: red,
            lightPrimary: primaryColor[50],
            // in light theme primary theme and in dark theme is grey
            forBothTheme: primaryColor[60],
            // mode: 'light',
            help: green[200],
        },
        // shape: {
        //     borderRadius: 1
        // },
        direction: direction ? 'ltr' : 'rtl',
        typography: {
            fontFamily: [ direction? 'VazirFD': 'VazirFD'],
            // htmlFontSize: 18,
        },

        overrides: {
            MuiCssBaseline: {
                '@global': {
                    '::-webkit-scrollbar': {
                        width: 8,
                        height: 8
                    },
                    '::-webkit-scrollbar-track': {
                        background: '#e2e2e2'
                    },
                    '::-webkit-scrollbar-thumb': {
                        background: primaryColor['500'],
                    },
                    '::-webkit-scrollbar-thumb:hover': {
                        background: primaryColor['700'],
                    },
                    '::-moz-selection': { /* Code for Firefox */
                        color: '#fff',
                        background: primaryColor['500'],
                    },
                    '::selection': {
                        color: '#fff',
                        background: primaryColor['500'],
                    }
                },
            },
            MuiTypography: {
                root: {

                }
            },
            MuiButton: {
                sizeSmall: {
                    padding: '3px 10px',
                    minWidth: 56,
                }
            },
            MuiIconButton: {
                sizeSmall: {
                    margin: 2
                },
            },
            MuiAutocomplete: {
                popupIndicator: {
                    padding: 0
                },
                clearIndicator: {
                    padding: 2
                },
                option: {
                    fontSize: 14,
                },
                groupLabel: {
                    fontSize: 16,
                    color: '#000'
                },
                loading: {
                    fontSize: 14,
                }
            },
            MuiOutlinedInput: {
                input: {
                    fontSize: 14,
                    padding: '6px 8px'
                },
                root: {
                    fontSize: 14,
                },
                adornedEnd: {
                    paddingRight: '5px !important'
                },
                adornedStart: {
                    paddingLeft: '5px !important'
                },
                notchedOutline: {
                    borderColor: 'rgb(33 33 33 / 16%)'
                }
            },
            MuiInputLabel: {
                root: {
                    fontSize: '0.8rem'
                }
            },
            MuiListItemIcon: {
                root: {
                    minWidth: 40,
                }
            },
            MuiSelect: {
                outlined: {
                    padding: '10.5px',
                }
            }
        }

    })

    theme.props = {
        MuiTextField: {
            variant: 'outlined',
            size: 'small',
        },
        MuiSelect: {
            variant: 'outlined',
        }
    }

    return theme
}



export default lightTheme
