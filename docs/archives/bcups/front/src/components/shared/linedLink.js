import React from 'react'
import { makeStyles } from 'tss-react/mui'
import { Link } from 'react-router-dom'

const useStyles = makeStyles()(theme => ({
    link: {
        textDecoration: 'none',
        color: theme.palette.text.primary,
        '&:hover': {
            textDecoration: 'underline',
        }
    },

}))


function LinedLink({ children, to }) {
    const { classes } = useStyles()
    return (
        <Link className={classes.link} to={to}>{children}</Link>
    )
}

export default LinedLink