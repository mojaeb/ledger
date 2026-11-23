import React, { useState } from 'react'
import { makeStyles } from 'tss-react/mui'
import IconButton from '@mui/material/IconButton'
import FileCopyOutlinedIcon from '@mui/icons-material/FileCopyOutlined';
import fd from 'react-copy-to-clipboard'
import { CopyToClipboard } from 'react-copy-to-clipboard/lib/Component'
import useTheme from '@mui/material/styles/useTheme'
const useStyles = makeStyles()(theme => ({
    iconContainer: {
        width: 0,
        overflow: 'hidden',
        transition: '0.5s'
    },
    textContainer: {
        backgroundColor: theme.palette.lightPrimary,
        padding: '4px 10px',
        display: 'inline-block',
        borderRadius: theme.shape.borderRadius,
        transition: '0.5s',
        marginRight: 10,
        fontSize: 15,
        '&:hover i': {
            width: 20,
            overflow: 'hidden'
        }
    }
}))

export default function ColoredBox({children, color, value, copiable, style, textColor}) {
    const { classes } = useStyles()
    const theme = useTheme()
    return (
        <span className={classes.textContainer} style={color ? {backgroundColor: color}: {}}>
            <div style={{display: 'flex', justifyContent: 'center', color: textColor ? theme.palette[textColor].main : '#444' ,...style}}>
                {children}
                {copiable ? (
                    <i className={classes.iconContainer}>
                        <CopyToClipboard text={value}>
                            <IconButton size={"small"}>
                                <FileCopyOutlinedIcon fontSize={'small'} style={{fontSize: 14}}/>
                            </IconButton>
                        </CopyToClipboard>
                    </i>
                ) : null}
            </div>
        </span>
    )
}

ColoredBox.defaultProps = {
    value: ""
}