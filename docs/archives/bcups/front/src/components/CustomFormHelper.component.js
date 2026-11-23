import React from 'react'
import FormHelperText from '@mui/material/FormHelperText'
import { makeStyles } from 'tss-react/mui'

const useStyles = makeStyles()(theme => ({
    helperText: {
        // textAlign :theme.direction === 'rtl'?  'right': 'left'
    }
}))

export default function CustomFormHelper({children}) {
    const { classes } = useStyles();
    return (
        <FormHelperText
            className={classes.helperText}>
            {children}
        </FormHelperText>
    )
}