import Tabs from '@mui/material/Tabs'
import { withStyles } from '../../material/withStyles.compat'
import { grey } from '@mui/material/colors'

const AntTabs = withStyles(theme => ({
    root: {
        borderBottom: "1px solid",
        borderBottomColor: theme.palette.mode === "dark" ? grey[700] :  grey[300],
    },
    indicator: {
        backgroundColor: theme.palette.primary.main,
    },
}))(Tabs)

export default AntTabs
