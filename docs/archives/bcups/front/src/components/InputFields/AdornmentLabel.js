import React from 'react'
import { makeStyles } from 'tss-react/mui'
import { alpha, InputAdornment } from '@mui/material'
import ButtonBase from '@mui/material/ButtonBase'

export const useAdornmentStyles = makeStyles()(theme => ({
    endAdornmentLabel: {
        backgroundColor: alpha(theme.palette.primary.main, 0.2),
        borderRadius: theme.shape.borderRadius,
        display: 'flex',
        flexDirection: 'row',
        justifyContent: 'center',
        alignItems: 'center',
        padding: '4px 6px',
        fontSize: 14,
        color: theme.palette.primary.main,
        transition: '200ms',
    },
}))


function AdornmentLabel({ children, disabled, style, position, in: inProp, onClick, adornmentButtonProps, adornmentStyle }) {
    const { classes } = useAdornmentStyles()
    if (!!onClick) {
        return (
            <InputAdornment  position={position} style={adornmentStyle}>
                <ButtonBase
                    disabled={disabled}
                    tabIndex={-1}
                    onClick={onClick}
                    className={classes.endAdornmentLabel}
                    style={{ opacity: inProp && children ? 1 : 0, ...style }}
                    {...adornmentButtonProps}
                >
                    {children}
                </ButtonBase>
            </InputAdornment>
        )
    }
    return (
        <InputAdornment position={position}>
            <div className={classes.endAdornmentLabel}
                 style={{ opacity: inProp && children ? 1 : 0, ...style }}>{children}</div>
        </InputAdornment>
    )
}

AdornmentLabel.defaultProps = {
    position: 'end',
    in: true,
}

export default AdornmentLabel