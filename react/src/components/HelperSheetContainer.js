import React from 'react'
import { Grid } from '@mui/material'
import { makeStyles } from 'tss-react/mui'


const useStyles = makeStyles()(theme => ({
    emptyReplacementContainer: {
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
    },
    emptyReplacement: {
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.grey[50],
        padding: 20,
        borderRadius: 0
    },
}))


function HelperSheetContainer({children, containerStyle}) {
    const { classes } = useStyles();
    return (
        <Grid className={classes.emptyReplacementContainer} style={containerStyle}>
            <Grid className={classes.emptyReplacement}>
                {children}
            </Grid>
        </Grid>
    )
}

export default HelperSheetContainer