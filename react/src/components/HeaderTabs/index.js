import React from 'react'
import { animated, useTransition } from 'react-spring'
import ButtonBase from '@mui/material/ButtonBase'
import { Add, Close } from '@mui/icons-material'
import { makeStyles } from 'tss-react/mui'
import { alpha } from '@mui/material'


const useStyles = makeStyles()(theme => ({
    tabContainer: {
        display: 'flex',
        flexDirection: 'row',
        alignItems: 'center',
    },
    tabItem: {
        borderRadius: theme.shape.borderRadius,
        marginBottom: 0,
        borderBottomLeftRadius: 0,
        borderBottomRightRadius: 0,
        // backgroundColor: alpha(theme.palette.grey['400'], 0.1),
        color: theme.palette.grey['400'],
        padding: 7,
        paddingLeft: 14,
        paddingRight: 17,
        overflow: 'hidden',
        whiteSpace: 'nowrap',
        marginTop: 15,
        marginLeft: 5,
        marginRight: 5,
        position: 'relative',
        transition: '50ms',
        cursor: 'pointer',
        '&:hover': {
            backgroundColor: theme.palette.mode === 'dark' ? (
                alpha(theme.palette.grey[700], 0.5)
            ) : (
                alpha(theme.palette.primary.main, 0.2)
            ),
        },
    },
    selectedTabItem: {
        backgroundColor: theme.palette.mode === 'dark' ? (
            alpha(theme.palette.grey[700], 0.5)
        ) : (
            alpha(theme.palette.primary.main, 0.2)
        ),
        color: theme.palette.mode === 'dark' ? theme.palette.grey[200] : theme.palette.primary.main,
        boxShadow: `0px 2px 12px ${theme.palette.mode === 'dark' ? (
            alpha(theme.palette.grey[700], 0.5)
        ) : (
            alpha(theme.palette.primary.main, 0.2)
        )}`,
    },
    verticalDivider: {
        backgroundColor: theme.palette.mode === "dark" ? theme.palette.grey[700] : theme.palette.grey[300],
        height: 20,
        marginTop: 20,
        marginBottom: 5,
        width: 1,
    },
    addButtonContainer: {
        marginTop: 15,
        marginLeft: 8,
        marginRight: 8,
    },
    addButton: {
        padding: 2,
        borderRadius: theme.shape.borderRadius,
        backgroundColor: alpha(theme.palette.primary.main, 0.1),
        '&:disabled': {
            backgroundColor: theme.palette.grey[200],
            color: theme.palette.grey[200],
        },
    },
    closeButtonContainer: {
        position: 'absolute',
        right: 0,
        top: 0,
        bottom: 0,
        display: 'flex',
        paddingRight: 15,
        marginTop: 15,
        alignItems: 'center',
    },
    closeButton: {
        backgroundColor: theme.palette.mode === 'dark' ? (
            alpha(theme.palette.grey[700], 0.5)
        ) : (
            alpha(theme.palette.primary.main, 0.2)
        ),
        padding: 1,
        borderRadius: 3,

    },
}))


export default function HeaderTabs({ items, onAdd, onRemove, onClick, limit, disableAddButton }) {
    const { classes } = useStyles()
    const transitions = useTransition(items, item => item.key, {
        config: { delay: -100 },
        initial: { width: 190, opacity: 1, paddingLeft: 14, paddingRight: 17, marginLeft: 5, marginRight: 5 },
        from: { width: 0, opacity: 0, paddingLeft: 0, paddingRight: 0, marginLeft: 0, marginRight: 0 },
        enter: { width: 190, opacity: 1, paddingLeft: 14, paddingRight: 17, marginLeft: 5, marginRight: 5 },
        leave: { width: 0, opacity: 0, paddingLeft: 0, paddingRight: 0, marginLeft: 0, marginRight: 0 },
    })
    return (
        <div className={classes.tabContainer}>
            {transitions.map(({ item, props: { paddingRight, paddingLeft, marginRight, marginLeft, ...props }, key }, index) =>
                <div autoFocus={true} style={{ display: 'flex' }} key={key}>
                    {index ? (
                        <div style={{ width: 0, height: '100%', position: 'relative' }}>
                            <animated.div className={classes.verticalDivider}
                                          style={{ opacity: props.opacity, position: 'absolute' }}/>
                        </div>
                    ) : null}

                    <animated.div style={{ ...props, position: 'relative', overflow: 'hidden' }}>
                        <div
                            onClick={() => onClick(item)}
                            className={[classes.tabItem, item.selected ? classes.selectedTabItem : null].join(' ')}
                            style={{ paddingLeft, paddingRight, marginLeft, marginRight, userSelect: 'none' }}
                        >
                            {item.title}
                        </div>
                        <div className={classes.closeButtonContainer}>
                            <ButtonBase className={classes.closeButton} onClick={(e) => onRemove(item)}>
                                <Close color={'primary'} fontSize={'small'} style={{ fontSize: 15 }}/>
                            </ButtonBase>
                        </div>
                    </animated.div>
                </div>,
            )}
            <div className={classes.addButtonContainer}>
                <ButtonBase disabled={limit === items.length} disableRipple={disableAddButton} className={classes.addButton} onClick={!disableAddButton ? onAdd : null}>
                    <Add fontSize={'small'} color={limit === items.length ? 'disabled' : 'primary'}/>
                </ButtonBase>
            </div>
        </div>
    )
}
