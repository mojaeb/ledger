import { makeStyles } from 'tss-react/mui'

const styles = makeStyles()(() => ({
    fullFluidGridView: {
        paddingBottom: 10,
        paddingLeft: 10,
        paddingRight: 10,
    },
    footer: {
        marginBottom: 10,
        marginLeft: 10,
        marginRight: 10,
    },
    container: {
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
    },
}))

export default styles