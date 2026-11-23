import { useTheme } from '@mui/material/styles'

export default function useDir() {
    const theme = useTheme()
    const align = theme.direction !== 'rtl' ? 'right' : 'left';
    const direction = theme.direction;
    return {direction, align}
}