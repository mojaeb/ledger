import React from 'react'
import {
    IconButton,
    TableContainer,
    TableFooter,
    TableHead,
    TablePagination,
    TableRow,
    TableSortLabel,
} from '@mui/material'
import Table from '@mui/material/Table'
import TableBody from '@mui/material/TableBody'
import TextClamp from 'react-string-clamp'
import { PER_PAGES } from '../../utils/enums'
import { withStyles } from '../../material/withStyles.compat'
import { makeStyles } from 'tss-react/mui'
import TableCell from '@mui/material/TableCell'
import useEnv from '../../utils/useEnv'
import { NegativeNumberWrapper } from '../../utils/thousandSeparate'
import { replaceDisplayRowArgs } from '../reports/stickyHeadTable'
import KeyboardArrowDownIcon from '@mui/icons-material/KeyboardArrowDown'
import PropTypes from 'prop-types'
import FabScroll, { useFabScroll } from './FabScroll'
import useRedirect from '../../utils/hooks/useRedirect'
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline'
import NumberFormat from 'react-number-format'

export const StyledTableCell = withStyles((theme) => ({
    head: {
        backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : '#fff',
        color: theme.palette.mode === 'dark' ? theme.palette.common.white : theme.palette.common.black,
        fontWeight: 'bold',
    },
    body: {
        paddingTop: 10,
        paddingBottom: 10,
        borderLeft: `1px solid ${theme.palette.mode === 'dark' ? '#515151' : theme.palette.grey[300]}`,
        whiteSpace: 'nowrap',
    },
    footer: {
        position: 'sticky',
        bottom: 0,
        // color: theme.palette.mode !== 'dark' ? theme.palette.common.white : theme.palette.common.black,
        backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.grey[50],
        color: theme.palette.mode === 'dark' ? theme.palette.common.white : theme.palette.common.black,
        fontWeight: 'bold',
        fontSize: 16,
    },
}))(TableCell)


export const StyledTableRow = withStyles(theme => ({
    root: {
        '&:nth-child(even)': {
            backgroundColor: theme.palette.mode === 'light' ? theme.palette.grey[50] : theme.palette.grey[700],
        },
        '&:nth-child(odd)': {
            backgroundColor: theme.palette.background.paper,
        },
    },
    selected: {
        backgroundColor: theme.palette.lightPrimary + ' !important',
    },
}))(TableRow)


/**
 *
 * under sample is interface the columns
 *
 */
// const columns = [
//     {label: "turnover.table.date", signedNumber: false , footer: "", format: () => {}, width: 0, align: '', visible: true, defaultValue: "", longText: false, key: "transaction_date"},
//     {label: "", format: () => {}, width: 0, align: '', visible: true, value: "", key: ""}
// ]


const useStyles = makeStyles()(theme => ({
    link: {
        textDecoration: 'none',
        color: theme.palette.text.primary,
        '&:hover': {
            textDecoration: 'underline',
        },
    },
    stickyOperator: {
        top: 0,
        left: 'unset !important',
        // backgroundColor: theme.palette.background.paper,
        position: 'sticky !important',
        right: 0,
        zIndex: 3,
    },
    isNumber: {
        direction: 'rtl',
        display: 'flex',
        flexDirection: 'row-reverse',
    },
}))


// TODO disable pagination buttons when loading and get data from server

function CustomTable(
    {
        rows,
        columns,
        footerVisible,
        page,
        userSelectText,
        perPage,
        selectKey,
        onDoubleClick,
        count,
        onChangePage,
        onChangePerPage,
        onSelectRow,
        showPagination,
        onFab,
        FabIcon,
        sortItems,
        onSort,
        loading,
        pointerHover,
    }) {
    const { direction, t } = useEnv()
    const { classes } = useStyles()
    const redirect = useRedirect()
    const [showFab, tableRef, onScrollTable] = useFabScroll()
    /*
    props:
    link:   you can send path in column link
    to:     to add param in link with data in row you can send key with "linkKeyParam"
    and set data with regex patten you can declare "%s or %id in your link
    */

    const handleClickRowOperator = (row, col) => e => {
        e.stopPropagation()
        col.onClick(e, row, col)
    }
    const handleRedirect = (row, col) => e => {
        e.stopPropagation()
        e.preventDefault()
        if (col.to) {
            redirect(col.to(row, col))
        } else {
            redirect(row[col.linkKeyParam] ? col.link.replace(/%s|%id/, row[col.linkKeyParam]) : col.link)
        }
    }

    return (
        <React.Fragment>
            <TableContainer style={{ flex: 1, height: '100%', position: 'relative' }}
                            onScroll={onFab ? onScrollTable : null}>
                <Table
                    size="small"
                    ref={tableRef}
                    stickyHeader={true}>
                    <TableHead>
                        <TableRow>
                            {columns && columns.map((col, index) => {
                                if (col.type === 'operator') {
                                    return (
                                        <StyledTableCell
                                            key={index}
                                            align={col.align}
                                            style={{
                                                // ...col.width ? { width: col.width } : {},
                                                minWidth: 80,
                                                width: 80,
                                            }}
                                            className={classes.stickyOperator}
                                        >
                                            {col.label}
                                        </StyledTableCell>
                                    )
                                } else if (col.visible) {
                                    return (
                                        <StyledTableCell
                                            key={index}
                                            align={col.align}
                                            style={{
                                                ...col.width ? { width: col.width } : {},
                                                minWidth: col.minWidth,
                                                whiteSpace: 'nowrap',
                                                direction: col.direction ? col.direction : direction,
                                            }}>
                                            {col.sortable && sortItems && sortItems[col.key] ? (
                                                <TableSortLabel
                                                    active={sortItems[col.key].status}
                                                    direction={sortItems[col.key].direction}
                                                    onClick={() => onSort(col.key)}
                                                    disabled={loading}
                                                >
                                                    {col.label}
                                                </TableSortLabel>

                                            ) : col.label}
                                        </StyledTableCell>
                                    )
                                }
                                return null
                            })}
                        </TableRow>
                    </TableHead>
                    <TableBody>
                        {rows && rows.map((row, index) => {
                            return (
                                <StyledTableRow
                                    style={{
                                        cursor: Boolean(onDoubleClick || pointerHover) ? 'pointer' : 'auto',
                                        userSelect: !userSelectText ? 'none' : 'auto',
                                    }}
                                    onDoubleClick={onDoubleClick ? () => onDoubleClick(row) : null}
                                    selected={selectKey ? row[selectKey] : false}
                                    hover={Boolean(onSelectRow)}
                                    onClick={onSelectRow ? () => onSelectRow(row) : null}
                                    key={index}
                                >
                                    {columns.map((col) => {
                                        let textOfRow = typeof col.format === 'function' ? col.format(row, col.key) : row[col.key]
                                        let withStyles = col.withStyles && col.withStyles(row)


                                        if (col.type === 'operator') {
                                            return (
                                                <StyledTableCell
                                                    align={col.align}
                                                    key={index}
                                                    style={{
                                                        // ...col.width ? { width: col.width } : {},
                                                        minWidth: 80,
                                                        width: 80,
                                                        paddingTop: 0,
                                                        paddingBottom: 0,
                                                        direction: col.direction ? col.direction : direction,
                                                        position: 'sticky',
                                                        background: 'inherit',
                                                        left: 0,
                                                        zIndex: 1,
                                                    }}
                                                >
                                                    <IconButton onClick={handleClickRowOperator(row, col)} size="small">
                                                        <KeyboardArrowDownIcon/>
                                                    </IconButton>
                                                </StyledTableCell>
                                            )
                                        }
                                        return (
                                            <React.Fragment key={index + col.key}>
                                                {col.visible ? (
                                                    <StyledTableCell
                                                        key={index}
                                                        align={col.align}
                                                        style={{
                                                            ...col.width ? { width: col.width } : {},
                                                            minWidth: col.minWidth,
                                                            maxWidth: col.maxWidth,
                                                            position: 'relative',
                                                            direction: col.direction ? col.direction : direction,
                                                            ...withStyles,
                                                        }}>

                                                        {col.isNumber ? (
                                                                <span className={classes.isNumber}
                                                                      style={{ color: parseInt(textOfRow) < 0 ? 'red' : null }}>{textOfRow}</span>
                                                            ) :
                                                            textOfRow && (col.link || col.to) ? (
                                                                <a
                                                                    className={classes.link}
                                                                    href={'#'}
                                                                    onClick={handleRedirect(row, col)}
                                                                >
                                                                    {col.signedNumber ? (
                                                                        <NegativeNumberWrapper thousandSeparate ltr
                                                                                               number={textOfRow}/>
                                                                    ) : col.longText ? (
                                                                        <span title={textOfRow} style={{
                                                                            width: col.width,
                                                                            minWidth: col.minWidth,
                                                                            maxWidth: col.maxWidth,
                                                                        }}>
                                                                            <span style={{
                                                                                display: 'block',
                                                                                width: '100%',
                                                                                whiteSpace: 'nowrap',
                                                                                overflow: 'hidden',
                                                                                textOverflow: 'ellipsis',
                                                                            }}>
                                                                                {textOfRow}
                                                                            </span>
                                                                        </span>
                                                                    ) : textOfRow
                                                                    }
                                                                </a>
                                                            ) : col.thousandSeparate ? (
                                                                <span>
                                                                    <NumberFormat
                                                                        style={{ color: parseInt(textOfRow) < 0 ? 'red' : null }}
                                                                        value={textOfRow}
                                                                        className={classes.isNumber}
                                                                        thousandSeparator
                                                                        displayType={'text'}
                                                                    />
                                                                </span>
                                                            ) : col.signedNumber ? (
                                                                <NegativeNumberWrapper thousandSeparate ltr
                                                                                       number={textOfRow}/>
                                                            ) : col.longText && textOfRow ? (
                                                                <span title={textOfRow} style={{
                                                                    width: col.width,
                                                                    minWidth: col.minWidth,
                                                                    maxWidth: col.maxWidth,
                                                                }}>
                                                                    <span style={{
                                                                        display: 'block',
                                                                        width: '100%',
                                                                        whiteSpace: 'nowrap',
                                                                        overflow: 'hidden',
                                                                        textOverflow: 'ellipsis',
                                                                    }}>
                                                                        {textOfRow}
                                                                    </span>

                                                                </span>
                                                            ) : Boolean(row[col.key]) ? textOfRow : null}

                                                        {col.additionalComponent && col.additionalComponent(row, col)}

                                                    </StyledTableCell>
                                                ) : null}
                                            </React.Fragment>
                                        )
                                    })}
                                </StyledTableRow>
                            )
                        })}
                    </TableBody>
                    <TableFooter>
                        {footerVisible ? (
                            <TableRow>
                                {columns.map((col, index) => {
                                    return (
                                        <React.Fragment>
                                            {col.visible ? (
                                                <StyledTableCell
                                                    align={col.align}
                                                    style={{
                                                        ...col.width ? { width: col.width } : {},
                                                        minWidth: col.minWidth,
                                                        direction: col.direction ? col.direction : direction,
                                                    }}>
                                                    {col.footer ? col.signedNumber ? (
                                                        <NegativeNumberWrapper number={col.footer}/>
                                                    ) : col.longText ? (
                                                        <span title={col.footer} style={{
                                                            width: col.width,
                                                            minWidth: col.minWidth,
                                                            maxWidth: col.maxWidth,
                                                        }}>
                                                            <span style={{
                                                                display: 'block',
                                                                width: '100%',
                                                                whiteSpace: 'nowrap',
                                                                overflow: 'hidden',
                                                                textOverflow: 'ellipsis',
                                                            }}>
                                                                {col.footer}
                                                            </span>
                                                        </span>
                                                    ) : col.footer : null}
                                                </StyledTableCell>
                                            ) : null}
                                        </React.Fragment>
                                    )
                                })}
                            </TableRow>
                        ) : null}
                    </TableFooter>
                </Table>

            </TableContainer>
            {onFab ? (
                    <FabScroll
                        onClick={onFab}
                        bottomSpacing={showPagination ? 12 : 8}
                        isAddButton={!Boolean(FabIcon)}
                        show={showFab}
                        style={{ zIndex: 2 }}
                        Icon={FabIcon}
                    />
                ) :
                null
            }
            {
                showPagination ? (
                    <TablePagination
                        rowsPerPageOptions={PER_PAGES}
                        component="div"
                        count={count}
                        labelDisplayedRows={(...allProps) => {
                            return replaceDisplayRowArgs(allProps, t('journal_list.tablePagination.totalAndPage'))
                        }}
                        labelRowsPerPage={t('journal_list.tablePagination.perPage')}
                        rowsPerPage={perPage}
                        page={page - 1}
                        onChangePage={onChangePage}
                        onChangeRowsPerPage={onChangePerPage}
                    />
                ) : null
            }

        </React.Fragment>
    )
}

CustomTable.defaultProps = {
    userSelectText: true,
    showPagination: true,
    loading: false,
}
CustomTable.propTypes = {
    userSelectText: PropTypes.bool,
}

export default CustomTable