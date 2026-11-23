import { alpha } from '@mui/material/styles'
import { makeStyles } from 'tss-react/mui'
import { DRAWER_WIDTH } from '../../utils/enums'

const useStyles = makeStyles()(theme => ({
    nested_list: {
        paddingInlineStart: theme.spacing(3),
        marginInlineStart: theme.spacing(1),
    },
    customLink: {
        textDecoration: 'none',
        color: theme.palette.text.primary,
    },
    root: {
        display: 'flex',
    },
    drawer: {
        [theme.breakpoints.up('sm')]: {
            width: DRAWER_WIDTH,
        },
    },
    toolbar: theme.mixins.toolbar,
    drawerPaper: {
        width: DRAWER_WIDTH,
        overflow: 'unset',
        borderInlineEnd: `1px solid ${theme.palette.divider}`,
    },
    content: {
        flexGrow: 1,
        padding: theme.spacing(3),
    },
    selected: {
        backgroundColor: [alpha(theme.palette.primary.main, theme.palette.mode === 'light' ? 0.12 : 0.22), '!important'].join(' '),
        color: [theme.palette.primary.dark, '!important'].join(' '),
    },
    level_three_tested: {
        paddingLeft: theme.direction === 'ltr' ? theme.spacing(4) : theme.spacing(0),
        paddingRight: theme.direction === 'rtl' ? theme.spacing(4) : theme.spacing(0),
    },
    versionContainer: {
        backgroundColor: theme.palette.mode === 'dark'
            ? alpha(theme.palette.grey[300], 0.1)
            : alpha(theme.palette.primary.main, 0.08),
        borderRadius: theme.shape.borderRadius,
        margin: 10,
        padding: 10,
        color: theme.palette.text.secondary,
        display: 'flex',
        flexDirection: 'row',
        alignItems: 'center',
        justifyContent: 'space-between',
    },
    icon: {
        color: theme.palette.text.secondary,
        minWidth: 36,
    },
    selectedIcon: {
        color: theme.palette.primary.main,
    },
    drawerHeader: {
        padding: theme.spacing(2, 2, 1),
        borderBottom: `1px solid ${theme.palette.divider}`,
        marginBottom: theme.spacing(1),
    },
    drawerTitle: {
        fontWeight: 700,
        fontSize: '0.95rem',
        color: theme.palette.text.primary,
    },
    drawerSubtitle: {
        fontSize: '0.75rem',
        color: theme.palette.text.secondary,
        marginTop: 2,
    },
}))


export default useStyles
