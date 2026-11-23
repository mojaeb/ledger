


export default function greyBackgroundMaker(theme) {
    return {
        backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.grey[50],
        margin: '10px 0',
        padding: 10,
        display: 'flex',
        flexDirection: 'row',
        borderRadius: theme.shape.borderRadius,
        marginTop: 15,
        '& p': {
            margin: '0 20px',
            '& span': {
                fontWeight: 'bold',
                color: theme.palette.primary.main
            }
        }
    }
}