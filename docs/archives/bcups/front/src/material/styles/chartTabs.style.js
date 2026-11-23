import { makeStyles } from 'tss-react/mui'

const useStyles = makeStyles()(theme => ({
    Tab_container: {
        borderBottom: "1px solid rgba(0, 0, 0, 0.12)",
        position: 'sticky',
        background: theme.palette.background.paper,
        top: 0,
        zIndex: 1,
    },
    item: {
        padding: 10,
        backgroundColor: theme.palette.primary,
    },

    accountItem: {
        margin: 7,
        // padding:10,
    },
    childItemID: {
        padding: 10,
        flexGrow: 1,
        paddingRight: 20,
    },
    childItemName: {
        padding: 10,
        flexGrow: 6,
    },
    childItemDescription: {
        padding: 10,
        flexGrow: 6,
    },
    textFormat: {
        display: "flex",
    },
    listIconOverride: {
        minWidth: 35
    },
    fab: {
        position: 'absolute',
        bottom: theme.spacing(2),
        right: theme.direction !== "rtl" ? theme.spacing(4) : 'auto',
        left: theme.direction === "rtl" ? theme.spacing(4) : 'auto',
    }
}))

export default useStyles
