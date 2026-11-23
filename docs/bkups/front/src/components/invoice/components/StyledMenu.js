import { withStyles } from '../../../material/withStyles.compat'
import Menu from '@mui/material/Menu'

const StyledMenu = withStyles(() => {
    return {
        list: {
            paddingBottom: 0,
        },
    }
})(Menu)


export default StyledMenu