import { createTheme } from '@mui/material/styles'
import { grey, teal } from '@mui/material/colors'
import { green } from '@mui/material/colors'


const primaryColor = teal
const darkTheme = isLtr => {
    return createTheme({
        palette: {
            mode: 'dark',
            primary: primaryColor,
            // secondary: green,
            success: green,
            forBothTheme: green,
            lightPrimary: grey[700],
            // mode: 'light',
            help: green[200],
        },
        typography: {
            fontFamily: [ isLtr? 'Vazir': 'VazirFD']
        },
        direction:  isLtr ? 'ltr' : 'rtl',
        overrides: {
            MuiCssBaseline: {
                '@global': {
                    '::-webkit-scrollbar': {
                        width: 10
                    },
                    '::-webkit-scrollbar-track': {
                        background: grey[700]
                    },
                    '::-webkit-scrollbar-thumb': {
                        background: primaryColor[500],
                    },
                    '::-webkit-scrollbar-thumb:hover': {
                        background: primaryColor[600],
                    },
                    '::-moz-selection': { /* Code for Firefox */
                        color: primaryColor[500],
                        background: primaryColor['500'],
                    },
                    '::selection': {
                        color: grey[700],
                        background: primaryColor['500'],
                    }
                },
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
            inputRoot: {
                padding: '5px !important',
            },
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
        },

    }


    );
}

export default darkTheme
