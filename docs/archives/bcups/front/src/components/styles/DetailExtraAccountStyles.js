import { makeStyles } from 'tss-react/mui'

const useDetailExtraAccountStyles = makeStyles()(theme => {
    return {
        header: {
            backgroundColor: theme.palette.mode === "dark" ? theme.palette.grey[800] :theme.palette.primary.main,
            // height: '16vh',
            boxShadow: theme.palette.mode === "dark" ? '1px 3px 7px #00000044': 'unset',
            display: 'flex',
            flexDirection: 'column',
            justifyContent: 'space-between',
            position: 'relative',
        },
        body: {},
        modal: {
            display: 'flex',
            justifyContent: 'center',
            alignItems: 'center',
            outline: "none",
        },

        topSheet: {
            padding: '10px 10px 0',
            color: '#fff',
            display: 'flex',
            flexDirection: 'row-reverse',
            justifyContent: 'flex-start',
        },
        fabIcon: {
            position: 'absolute',
            bottom: 0,
            transform: 'translate(20%, 50%)',
            left: 0
        },
        modalCard: {
            outline: "none",
        },

        accountName: {
            color: '#fff',
            padding: '0px 20px 30px',
            fontSize: 18,
            margin: 0,
            '& span': {
                padding: '2px 5px',
                fontSize: 12,
                display: 'inline-block',
                fontWeight: 'bold',
                backgroundColor: '#00000014',
                borderRadius: 5
            },
        },
        listItem: {
            padding: '8px 0',
            display: 'flex',
            flexDirection: 'row',
            alignItems: 'center',

        },
        balance: {
            flexDirection: 'column',
            textAlign: 'center',
            background: theme.palette.lightPrimary,
            padding: 10,
            marginTop: 10,
            borderRadius: theme.shape.borderRadius
        },
        paperSheet: {
            width: 400,
            overflow: 'hidden',
            // backgroundColor: theme.palette.mode === "dark" ? theme.palette.grey[700] : 'unset'
        }
    }
})


export default useDetailExtraAccountStyles