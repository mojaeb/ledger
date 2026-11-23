import { IconButton, Input, InputAdornment, TableCell, TableRow, TextField } from '@mui/material'
import DeleteIcon from '@mui/icons-material/Delete'
import SearchableList from '../searchableList.component'
import { getAccountsURL, getAccountsWithoutParentURL, getExtraAccountsByAccountIDURL } from '../../utils/urls'
import React, { useEffect, useRef } from 'react'
import NumberFormatCustom from '../shared/NmberFormatCustom'
import useEnv from '../../utils/useEnv'
import { withStyles } from '../../material/withStyles.compat'
import Button from '@mui/material/Button'

const StyledTableCell = withStyles((theme) => ({
    head: {
        backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.common.white,
        color: theme.palette.mode === 'dark' ? theme.palette.common.white : theme.palette.common.black,
    },
    body: {
        // fontSize: 14,
        padding: '5px 2px 2px 8px',
    },
}))(TableCell)

export default function JournalRow(
    {
        focusOnArticle,
        journal,
        index,
        align,
        onChangeMemo,
        onDelete,
        onSelectAccount,
        onSelectExtra,
        onChangeDebit,
        onChangeCredit,
        checkIsCheque,
        onAddCheque,
        onOpenChequeModal,
        t,
    }) {

    return (
        <TableRow key={index} hover>
            <StyledTableCell align={align} style={{ width: '22%' }}>
                <SearchableList
                    uri={getAccountsWithoutParentURL}
                    setItem={onSelectAccount}
                    autofocus={focusOnArticle}
                    variant={'outlined'}
                    size={'small'}
                    isDefaultStyle={false}
                    onSort={(a, b) => a.parent_id - b.parent_id}
                    value={journal.account && journal.account.id ? { ...journal.account } : null}
                    childBy={option => `${option.code} ${option.name}`}
                    parentBy={option => option.parent && option.parent.name}
                    placeholder={t('create-journal.row-placeholder.account')}
                    defaultValue={journal.account ? { ...journal.account } : null}
                />
            </StyledTableCell>
            <StyledTableCell align={align} style={{ width: '22%' }}>
                <SearchableList
                    uri={getExtraAccountsByAccountIDURL}
                    linkParams={journal.account ? journal.account.id : undefined}
                    value={journal.extra}
                    setItem={onSelectExtra}
                    variant={'outlined'}
                    size={'small'}
                    isDefaultStyle={false}
                    autoSelect={false}
                    childBy={option => `${option.code} ${option.name}`}
                    placeholder={t('create-journal.row-placeholder.account')}
                    disabled={journal.account ? !journal.account.id : true}
                    adornment={journal.account && Boolean(checkIsCheque(journal.account.code)) ? (
                        <Button
                            size={'small'}
                            disabled={!journal.extra}
                            variant={'contained'}
                            color={'primary'}
                            tabIndex={-1}
                            autoFocus={false}
                            onClick={(e) => {
                                e.stopPropagation();
                                e.nativeEvent.stopImmediatePropagation();
                                onOpenChequeModal()
                            }}
                        >
                            چک
                        </Button>
                    ) : null}
                />
            </StyledTableCell>
            <StyledTableCell align={align}>
                <TextField
                    placeholder={t('create-journal.row-placeholder.description')}
                    value={journal.memo}
                    style={{ width: '100%' }}
                    variant={'outlined'}
                    size={'small'}
                    onChange={onChangeMemo}
                />
            </StyledTableCell>
            <StyledTableCell align={align} style={{ width: '12%' }}>
                <MoneyTextField
                    disabled={journal.credit ? journal.credit > 0 : false}
                    value={journal.debit}
                    onChange={onChangeDebit}
                    variant={'outlined'}
                    size={'small'}
                />
            </StyledTableCell>
            <StyledTableCell align={align} style={{ width: '12%' }}>
                <MoneyTextField
                    disabled={journal.debit ? journal.debit > 0 : false}
                    value={journal.credit}
                    onChange={onChangeCredit}
                    variant={'outlined'}
                    size={'small'}
                />
            </StyledTableCell>
            <StyledTableCell style={{ width: 1 }}>
                <IconButton color={'secondary'} onClick={onDelete}>
                    <DeleteIcon/>
                </IconButton>
            </StyledTableCell>
        </TableRow>
    )
}

export const MoneyTextField = ({ placeholder, prefix, onChange, value, disabled, ...props }) => {
    return (
        <TextField
            placeholder={placeholder}
            value={value}
            onChange={onChange}
            disabled={disabled}
            {...props}
            InputProps={{
                inputComponent: NumberFormatCustom,
                endAdornment: prefix ? (
                    <InputAdornment position={'end'}>
                        {prefix}
                    </InputAdornment>
                ) : null,
            }}
        />
    )
}
