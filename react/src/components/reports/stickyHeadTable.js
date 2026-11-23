import React from 'react'
import { withStyles } from '../../material/withStyles.compat'
import { makeStyles } from 'tss-react/mui'
import Paper from '@mui/material/Paper'
import Table from '@mui/material/Table'
import TableBody from '@mui/material/TableBody'
import {TableSortLabel} from '@mui/material'
import TableCell from '@mui/material/TableCell'
import { Tooltip } from '@mui/material'
import TableHead from '@mui/material/TableHead'
import IconButton from '@mui/material/IconButton'
import TablePagination from '@mui/material/TablePagination'
import TableRow from '@mui/material/TableRow'
import { TableContainer } from '@mui/material'
import KeyboardArrowDownIcon from '@mui/icons-material/KeyboardArrowDown'
import HelpIcon from '@mui/icons-material/HelpOutline'
import { useTranslation } from 'react-i18next'
import { LoadingView } from '../../utils/hooks/useLoading'
import TextClamp from 'react-string-clamp'


const StyledTableCell = withStyles((theme) => ({
    head: {
        backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.common.white,
        color: theme.palette.mode === 'dark' ? theme.palette.common.white : theme.palette.common.black,
        flexDirection: 'row',
        fontWeight: 'bold'
    },
    body: {
        // fontSize: 14,
        borderLeft: `1px solid ${theme.palette.mode === "dark" ? '#515151' : theme.palette.grey[300]}`
    },
}))(TableCell)


const useStyles = makeStyles()((theme) => ({
    root: {
        paddingTop: 10,
        width: '100%',
        height: '100%'
    },
    content: {
        overflowY: 'auto',
    },
    container: {
        flex: 1
    },
    tableHead: {
        backgroundColor: theme.palette.secondary,
    },
}))

export const replaceDisplayRowArgs = (data, translate) => {
    const {from, to, count} = data[0]
    const regex = /fromJournal|toJournal|totalJournal/gi
    return translate.replace(regex, e => {
        switch (e) {
            case "fromJournal":
                return from;
            case "toJournal":
                return to;
            case "totalJournal":
                return count;
            default:
                return null
        }
    })
}

export default function StickyHeadTable(props) {
    //props for handle functions
    const {handleChangePage, handleChangeRowsPerPage, sortState, setSortState} = props
    const { onOpenMenu, rows, columns, total, rowsPerPage, page, loading, onClickJournal} = props
    // data props

    const {t} = useTranslation()
    const { classes } = useStyles()
    return (
        <div className={classes.root}>
            <LoadingView loading={loading}/>
            <Paper style={{display: 'flex',flexDirection: 'column', height: '100%'}}>
                <TableContainer  className={classes.container}>
                    <Table size="small" stickyHeader aria-label="sticky table">
                        <TableHead>
                            <TableRow>
                                {columns.map((column) => (
                                    <StyledTableCell key={column.id} align={column.align ? column.align : 'center'}>
                                        {column.sortable ? (
                                            <TableSortLabel
                                                active={sortState[column.id].status}
                                                direction={sortState[column.id].direction}
                                                onClick={() => setSortState(column.id)}
                                            >
                                                {column.label}
                                            </TableSortLabel>
                                        ) : column.label}
                                    </StyledTableCell>
                                ))}
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {rows.map((row, index) => {
                                return (
                                    <TableRow hover role="checkbox" style={{userSelect: 'none', cursor: 'pointer' }} tabIndex={-1} key={index}>
                                        {columns.map((column) => {
                                            if (column.id === 'operations') {
                                                return (
                                                    <StyledTableCell style={{width: column.minWidth}}  key={column.id} align={column.align ? column.align : 'center'}>
                                                        <IconButton aria-label="expand row" onClick={e => onOpenMenu(e, row)} size="small">
                                                            <KeyboardArrowDownIcon/>
                                                        </IconButton>
                                                    </StyledTableCell>
                                                )
                                            }
                                            const value = row[column.id]
                                            return (
                                                <StyledTableCell style={{width: column.minWidth}} onClick={() => onClickJournal(row)}  key={column.id} align={column.align ? column.align : 'center'}>
                                                    <div style={{display: 'flex'}}>
                                                        {column.format ? column.format(value) : column.longText ? (
                                                            <TextClamp styles={{display: 'inline', flex: 1, alignItems: "center"}} text={value}/>
                                                        ) : value}
                                                        {row.type === 1 ? column.id === 'memo' ? <Helper title={t("journal_list.opening_helper")}/> : null : null}
                                                    </div>
                                                </StyledTableCell>
                                            )
                                        })}
                                    </TableRow>
                                )
                            })}
                        </TableBody>
                    </Table>
                </TableContainer>
                <TablePagination
                    rowsPerPageOptions={[10, 25, 50, 100]}
                    component="div"
                    labelDisplayedRows={(...allProps) => replaceDisplayRowArgs(allProps, t("journal_list.tablePagination.totalAndPage"))}
                    labelRowsPerPage={t("journal_list.tablePagination.perPage")}
                    count={total}
                    rowsPerPage={rowsPerPage}
                    page={page}
                    onChangePage={handleChangePage}
                    onChangeRowsPerPage={handleChangeRowsPerPage}
                />
            </Paper>
        </div>
    )
}


const Helper = ({title}) => {
    return (
        <Tooltip title={title}>
            <IconButton size="small" color={'help'}>
                <HelpIcon />
            </IconButton>
        </Tooltip>
    )
}