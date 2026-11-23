import { Chip } from '@mui/material'
import { withStyles } from '../material/withStyles.compat'

const StyledChip = withStyles((theme) => ({
    root: {
        backgroundColor:theme.palette.mode === 'dark' ? theme.palette.grey[500] :  theme.palette.grey[200],
        height: theme.spacing(3),
        color: theme.palette.mode === 'dark' ? theme.palette.grey['900']: theme.palette.grey[700],
        fontWeight: theme.typography.fontWeightRegular,
        '&:hover, &:focus': {
            backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[400] : theme.palette.lightPrimary,
        },
    },
    deleteIcon: {
        color: theme.palette.mode === 'dark' ? theme.palette.grey['700'] : theme.palette.primary.main,
        // color: theme.palette.mode === 'dark' ? theme.palette.grey['900']:theme.palette.grey[400],
        //margin: theme.direction === "rtl" ? '0 -6px 0 5px' : '0 5px 0 -6px',
        '&:hover, &:focus': {
            color: theme.palette.mode === 'dark' ? theme.palette.grey['600'] : theme.palette.primary.dark,
        }
    }
}))(Chip);
export default StyledChip