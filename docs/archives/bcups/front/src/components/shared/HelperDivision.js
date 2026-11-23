import React from 'react'
import HeightIcon from '@mui/icons-material/Height'
import Typography from '@mui/material/Typography'
import { makeStyles } from 'tss-react/mui'
import { alpha } from '@mui/material'

const useHelperStyles = makeStyles()(theme => ({
    container: {
        padding: 10,
        display: 'flex',
        flexDirection: 'row',
        alignItems: 'center'
    },
    softColoredIcon: {
        padding: 14,
        marginRight: 15,
        lineHeight: 0,
        borderRadius: '100%',
        color: theme.palette.primary.main,
        backgroundColor: alpha(theme.palette.primary.main, .2)
    },
    softColoredIconSmall: {
        padding: 8,
        marginRight: 8,
        lineHeight: 0,
        borderRadius: '100%',
        color: theme.palette.primary.main,
        backgroundColor: alpha(theme.palette.primary.main, .2)
    },
    helperTitle: {
        fontSiz: 15
    },
    helperDescription: {
        fontSize: 12,
        color: theme.palette.grey[600]
    }
}))


function HelperDivision({ title, description, icon, size}) {
    const { classes } = useHelperStyles()
    return (
        <div className={classes.container}>
            <div className={ size === "small" ? classes.softColoredIconSmall : classes.softColoredIcon}>{icon}</div>
            <div>
                <Typography className={classes.helperTitle}>{title}</Typography>
                <Typography className={classes.helperDescription}>{description}</Typography>
            </div>
        </div>
    )
}

export default HelperDivision