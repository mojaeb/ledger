import React from 'react'
import { makeStyles } from 'tss-react/mui'


const useStyles = makeStyles()(theme => ({
    container: {
        backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.grey[50],
        padding: 10,
        display: 'flex',
        flexDirection: 'row',
        borderRadius: theme.shape.borderRadius,
        alignItems: 'center',
        '& p': {
            all: 'unset',
            margin: '0 5px',
        },
        '& span': {
            all: 'unset',
            fontWeight: 'bold',
            margin: '0 5px',
            color: theme.palette.primary.main
        }
    }
}))



function BackdropGreyBox({ children, style }) {
    const { classes } = useStyles()
    return (
        <div className={classes.container} style={style}>
            {children}
        </div>
    )
}

export default BackdropGreyBox