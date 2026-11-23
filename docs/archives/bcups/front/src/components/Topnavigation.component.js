import React, { useState } from 'react'
import { makeStyles } from 'tss-react/mui'
import { AppBar, Button, IconButton, Menu, MenuItem, Toolbar, Typography  } from '@mui/material'
import { AccountCircle } from '@mui/icons-material'
import { useDispatch, useSelector } from 'react-redux'
import { handleDrawerToggle } from '../services/actions/view.action'
import { useTranslation } from 'react-i18next'
import MenuIcon from '@mui/icons-material/Menu'
import { Redirect, useHistory } from 'react-router-dom'
import { alpha } from '@mui/material/styles'
import useEnv from '../utils/useEnv'
import useRouteName from '../utils/hooks/useRouteName'
import { DRAWER_WIDTH } from '../utils/enums'
import CloudIcon from '@mui/icons-material/Cloud'
import useRedirect from '../utils/hooks/useRedirect'


const useStyle = makeStyles()(theme => ({
    appBar: {
        zIndex: theme.zIndex.drawer + 1,
    },
    divider: {
        width: 1,
        height: '50%',
        position: 'absolute',
        top: '25%',
        opacity: 1,
        left: DRAWER_WIDTH,
        backgroundColor: theme.palette.divider,
    },
    menuButton: {
        marginRight: theme.spacing(2),
        [theme.breakpoints.up('sm')]: {
            display: 'none',
        },
    },
    routeNameLabel: {
        backgroundColor: theme.palette.mode === 'light'
            ? alpha(theme.palette.primary.main, 0.08)
            : alpha(theme.palette.primary.main, 0.18),
        color: theme.palette.primary.main,
        fontSize: '0.875rem',
        fontWeight: 600,
        padding: '0.375rem 1rem',
        borderRadius: theme.shape.borderRadius,
    },
    version: {
        backgroundColor: theme.palette.mode === 'light'
            ? alpha(theme.palette.primary.main, 0.1)
            : alpha(theme.palette.primary.main, 0.2),
        color: theme.palette.primary.main,
        borderRadius: theme.shape.borderRadius,
        padding: '2px 8px',
        margin: '0 10px',
        fontSize: '0.75rem',
        fontWeight: 600,
    },
    brandIcon: {
        color: theme.palette.primary.main,
    },
    toolbarDivider: {
        height: 24,
        width: 1,
        backgroundColor: theme.palette.divider,
        margin: '0 10px',
        alignSelf: 'center',
    },
    betaBadge: {
        color: theme.palette.warning.main,
        backgroundColor: alpha(theme.palette.warning.main, 0.12),
        borderRadius: theme.shape.borderRadius,
        padding: '2px 10px',
        fontSize: '0.75rem',
        fontWeight: 600,
        marginInlineEnd: 8,
    },
}))


export default function TopNavigation({ hasDrawer, position, showTenantButton = true, showBookButton = true }) {
    const { classes } = useStyle()
    const redirect = useRedirect()
    const [anchorEl, setAnchorEl] = useState(null)
    const [isRedirect, setRedirect] = useState(false)
    const open = Boolean(anchorEl)
    let history = useHistory()
    const { routeName } = useRouteName()
    const { profileName } = useEnv()
    const handleOpen = event => {
        setAnchorEl(event.currentTarget)
    }
    const { selectedBook, tenant } = useSelector(state => state.view)
    const handleClose = event => {
        setAnchorEl(null)
    }
    const dispatch = useDispatch()
    const { t } = useTranslation()

    function handlerToggle() {
        handleDrawerToggle(dispatch, true)
    }

    function handleGoBooksPage() {
        setRedirect(true)
    }

    function handleSignOut() {
        handleClose()
        redirect('/signout')
    }

    return (
        <AppBar position={position} className={classes.appBar} color="inherit" elevation={0}>
            <Toolbar>
                {hasDrawer === true ? (
                    <IconButton aria-label="open drawer" edge="start" onClick={handlerToggle}
                                className={classes.menuButton}>
                        <MenuIcon/>
                    </IconButton>
                ) : (
                    ''
                )}
                <div style={{ flexGrow: 1, display: 'flex', flexDirection: 'row', alignItems: 'center' }}>
                    <Typography variant="h6" style={{
                        width: DRAWER_WIDTH,
                        fontWeight: 700,
                        display: 'flex',
                        flexDirection: 'row',
                        alignItems: 'center',
                    }}>
                        <CloudIcon className={classes.brandIcon}/> &nbsp; &nbsp;
                        {t(`configs.app-name`)}
                        <Typography
                            component="span"
                            variant={'body2'}
                            className={classes.version}
                        >{import.meta.env.VITE_VERSION}
                        </Typography>
                    </Typography>
                    <div className={classes.divider}/>
                    <Typography className={classes.routeNameLabel}>{routeName}</Typography>
                </div>

                <Typography component="span" className={classes.betaBadge}>
                    نسخه آزمایشی
                </Typography>
                {tenant && showTenantButton ? (
                    <Button onClick={() => {
                        history.push('/businesses')
                    }}>{tenant.name}
                    </Button>
                ) : null}
                <div className={classes.toolbarDivider}/>
                {showBookButton ? (
                    <Button onClick={handleGoBooksPage}>
                        {' '}
                        <Typography variant="body1">
                            {selectedBook.name}
                            {isRedirect ? <Redirect to={'/books'}/> : ''}
                        </Typography>
                    </Button>
                ) : null}
                <div>
                    <IconButton
                        aria-label="account of current user"
                        aria-haspopup="true"
                        aria-controls="menu-bar"
                        onClick={handleOpen}
                    >
                        <AccountCircle/>
                    </IconButton>
                    <Menu id="menu-bar" keepMounted anchorEl={anchorEl}
                          anchorOrigin={{ horizontal: 'right', vertical: 'top' }}
                          transformOrigin={{ horizontal: 'right', vertical: 'top' }} open={open} onClose={handleClose}>
                        <MenuItem onClick={handleClose}>{profileName}</MenuItem>
                        <MenuItem onClick={handleSignOut}>{t('navigation.logout')}</MenuItem>
                    </Menu>
                </div>
            </Toolbar>
        </AppBar>
    )
}

