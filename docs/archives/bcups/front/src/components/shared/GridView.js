import React, { useState } from 'react'
import { makeStyles } from 'tss-react/mui'
import PropTypes from 'prop-types'

const useStyles = makeStyles()(theme => ({
    container: {
        // height: `calc(100vh - 85px)`,
        display: 'flex',
        flexDirection: 'column',
    },
    fullFluid: {
        height: '100%',
        position: 'absolute',
        top: 0,
        right: 0,
        left: 0,
        bottom: 0,
    },
    scroll: {
        overflowY: 'scroll',
    },
    main: {
        position: 'relative',
    },

}))


function GridView({
    scrollable = false,
    padding = 0,
    style,
    children,
    index = 2,
    targetStyle = null,
    targetClassName,
}) {
    const { classes } = useStyles()
    const [offsetTop, setOffsetTop] = useState(80)
    const target = index - 1

    const handleSetOffsets = ref => {
        if (ref && ref.offsetTop) {
            setOffsetTop(ref.offsetTop)
        }
    }
    return (
        <div
            className={classes.container}
            style={{ height: `calc(100vh - ${offsetTop}px)`, padding: padding, ...style }}
            ref={handleSetOffsets}
        >
            {children.length > 1 ? children.filter(i => i).map((child, index) => (
                <div key={index} className={classes.main} style={{ flex: index === target ? 1 : null }}>
                    {index === target ? (
                        <div
                            className={[classes.fullFluid, scrollable ? classes.scroll : null, targetClassName].join(' ')}
                            style={targetStyle}
                        >
                            {child}
                        </div>
                    ) : child}
                </div>
            )) : (
                <div key={index} className={classes.main} style={{ flex: 1}}>
                    <div
                        className={[classes.fullFluid, scrollable ? classes.scroll : null, targetClassName].join(' ')}
                        style={targetStyle}
                    >
                        {children}
                    </div>
                </div>
            )}
        </div>
    )
}


GridView.propTypes = {
    index: PropTypes.number,
    scrollable: PropTypes.bool,
}


export default GridView