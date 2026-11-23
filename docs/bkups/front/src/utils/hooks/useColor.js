import { useTheme } from '@mui/material'
import { THEME_TYPES } from '../enums'


export default function useColor() {
    const theme = useTheme();
    const {primary, grey} = theme.palette
    const {darkType} = THEME_TYPES;
    const primaryColor = {
        '100': theme.palette.mode === darkType ? grey[400] : primary.main,
        '400': theme.palette.mode === darkType ? grey[400] : primary.main,
        '500': theme.palette.mode === darkType ? grey[400] : primary.main,
        '700': theme.palette.mode === darkType ? grey[400] : primary.main,
    }
    return [primaryColor]
}