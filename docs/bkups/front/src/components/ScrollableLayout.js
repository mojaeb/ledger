import React from 'react'
import { makeStyles } from 'tss-react/mui'
import { makeStyleWithToolbarHeight } from '../utils/styleGenerators'


const useStyles = makeStyles()(theme => ({
    container : {},
    withMarginTop: makeStyleWithToolbarHeight(theme.mixins.toolbar, "minHeight", "height", (value) => `calc(100vh - ${value}px)`)
}))
function ScrollableLayout({children, style, className}) {
    const { classes } = useStyles();
    return (
        <div
            style={style}
            className={[
                classes.container,
                classes.withMarginTop,
                className].join(" ")
            }
        >
            {children}
        </div>
    )
}

export default ScrollableLayout