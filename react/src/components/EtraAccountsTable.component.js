import React, { useState } from 'react'
import { makeStyles } from 'tss-react/mui'
import Table from '@mui/material/Table'
import TableBody from '@mui/material/TableBody'
import TableCell from '@mui/material/TableCell'
import TableRow from '@mui/material/TableRow'
import { useTheme } from 'tss-react/mui'
import { useSelector } from 'react-redux'

const useStyles = makeStyles()(theme => ({
    root: {
        width: '100%',
    },
    tableWrapper: {
        overflow: 'auto',
    },
    selected: {
        backgroundColor: [theme.palette.primary.lighter, '!important'].join(' '),
    },
}))

export default function DetailedAccountTable(props) {
    const { classes } = useStyles()
    const theme = useTheme()
    const { extraAccounts } = useSelector(state => state.datas)
    const [page, setPage] = React.useState(0)
    const [selectedAccount, accountSelector] = useState({ name: null, id: null, code: null })
    const [rowsPerPage, setRowsPerPage] = React.useState(10)
    const handleChangePage = (event, newPage) => {
        setPage(newPage)
    }
    const handleChangeRowsPerPage = event => {
        setRowsPerPage(+event.target.value)
        setPage(0)
    }
    const markedStyle = 'background-color :' + theme.palette.primary.lightConstant
    function handleSelectAccount(event, name, id, code) {
        if (selectedAccount.id !== id) {
            accountSelector({ name, id, code })
            props.handleSetIdForParent({ name, id, code })
        } else {
            accountSelector({ name: null, id: null, code: null })
            props.handleSetIdForParent(null)
        }
    }
    return (
        <div className={classes.root}>
            <div
                className={classes.tableWrapper}
                style={{ height: `calc(100vh - ${props.filterDrawerStatus ? '297' : '240'}px)` }}
            >
                <Table aria-label="sticky table">
                    <TableBody>
                        {extraAccounts.slice(page * rowsPerPage, page * rowsPerPage + rowsPerPage).map((item, index) => {
                            return (
                                <TableRow
                                    hover
                                    key={index}
                                    selected={selectedAccount.id === item.id}
                                    onClick={e => handleSelectAccount(e, item.name, item.id, item.code)}
                                    classes={{ selected: classes.selected }}
                                >
                                    <TableCell style={{ width: 100 }} align={theme.direction === 'ltr' ? 'left' : 'right'}>
                                        {item.code}
                                    </TableCell>
                                    <TableCell align={theme.direction === 'ltr' ? 'left' : 'right'}>
                                        {Boolean(props.marked) ? (
                                            <span
                                                dangerouslySetInnerHTML={{
                                                    __html: item.name.replace(
                                                        props.marked,
                                                        '<mark style=" ' + markedStyle + '" /' + props.marked + '>'
                                                    ),
                                                }}
                                            />
                                        ) : (
                                            item.name
                                        )}
                                    </TableCell>
                                </TableRow>
                            )
                        })}
                    </TableBody>
                </Table>
            </div>

            {/* <TablePagination
                rowsPerPageOptions={[10, 25, 100]}
                component="div"
                count={extraAccounts.length}
                rowsPerPage={rowsPerPage}
                page={page}
                SelectProps={{
                    inputProps: { 'aria-label': 'rows per page' },
                    native: true,
                }}
                backIconButtonProps={{
                    'aria-label': 'previous page',
                }}
                nextIconButtonProps={{
                    'aria-label': 'next page',
                }}
                onChangePage={handleChangePage}
                onChangeRowsPerPage={handleChangeRowsPerPage}
            /> */}
        </div>
    )
}
