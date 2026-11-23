import React from "react"
import { makeStyles } from 'tss-react/mui'

const useStyles = makeStyles()(theme => ({
    root: {
        flexGrow: 1,
        backgroundColor: theme.palette.background.default,
        minHeight: '100%',
    },

    toolbar: theme.mixins.toolbar,
    content: {
        flexGrow: 1,
        width: 0,
        overflow: "hidden",
        paddingBottom: 0,
        position: 'relative',
    },
    disableSheet: {
        position: "absolute",
        top: 0,
        bottom: 0,
        left: 0,
        right: 0,
        backgroundColor: `rgba(${theme.palette.mode === "light" ? '255,255,255,0.6' : '99,99,99,0.5'})`
    }
}))

export default function Layout({ children, className, disabled, style }) {
    const { classes } = useStyles()
    return (
        <main className={classes.content}>
            <div className={classes.toolbar} />
            <div className={[classes.root, className].join(' ')} style={style}>
                {children}
                {disabled ? <div className={classes.disableSheet}/> : null}
            </div>
        </main>
    )
}
