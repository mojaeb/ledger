import { createTheme } from '@mui/material/styles'

const palette = {
  primary: { main: '#263238' },
  secondary: { main: '#B0BEC5' }
};
const themeName = 'dark';

let theme = createTheme({ palette, themeName });

export default theme
