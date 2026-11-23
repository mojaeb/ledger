import React from 'react'
import Tab from '@mui/material/Tab'
import { withStyles } from '../../material/withStyles.compat'

const AntTab = withStyles((theme) => ({
    root: {
        fontSize: 15,
        textTransform: 'none',
        minWidth: 72,
        fontWeight: theme.typography.fontWeightRegular,
        marginRight: theme.spacing(4),
        marginLeft: theme.spacing(4),
        '&:hover': {
            color: theme.palette.primary.main,
            opacity: 1,
        },
        '&.Mui-selected': {
            color: theme.palette.primary.main,
            fontWeight: theme.typography.fontWeightBold,
        },
        '&:focus': {
            color: theme.palette.primary.main,
        },
    },
    selected: {},
}))(props => <Tab disableRipple {...props} />)

export default AntTab
