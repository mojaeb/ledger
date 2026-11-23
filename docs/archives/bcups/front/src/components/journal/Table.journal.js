import {
    Grid,
    IconButton,
    CircularProgress,
    Paper,
    Table,
    TableBody,
    Zoom,
    TableCell as Cell,
    TableHead,
    TableRow,
    TableContainer,
    Button,
    Typography,
} from '@mui/material'
import AddIcon from '@mui/icons-material/AddBox'
import React, { useEffect, useRef, useState } from 'react'
import JournalRow from './TableRow.journal'
import { withStyles } from '../../material/withStyles.compat'
import { makeStyles } from 'tss-react/mui'
import useColor from '../../utils/hooks/useColor'
import useEnv from '../../utils/useEnv'
import { checkCodeInDocAccounts } from '../../utils/common/checkCodeInDocAccounts'
import { StyledTableCell } from '../shared/CustomTable'

const TableCell = withStyles((theme) => ({
    head: {
        backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.common.white,
        color: theme.palette.mode === 'dark' ? theme.palette.common.white : theme.palette.common.black,
    },
    body: {
        // fontSize: 14,
        padding: '0px 0px 10px 5px',
    },
}))(Cell)



const useStyle = makeStyles()(theme => ({
    emptyReplacementContainer: {
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        marginTop: 80,
    },
    emptyReplacement: {
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.grey[50],
        padding: 20,
        borderRadius: 5,
    },
    label: {
        backgroundColor: theme.palette.lightPrimary,
        borderRadius: theme.shape.borderRadius,
        padding: '1px 10px',
        margin: '0 7px',
        fontSize: 12,
    },
}))


export default function JournalTable
    ({
         t,
         journals,
         onAddJournal: addJournalArticle,
         onDeleteJournal,
         onChangeJournal,
         loading,
         onOpenChequeModal,
     }) {
    const { classes } = useStyle()
    const [primaryColor] = useColor()
    const [focusOnArticle, setFocusOnArticle] = useState(false)
    const onAddJournal = () => {
        setFocusOnArticle(true)
        addJournalArticle()
    }

    return (
        <Grid item style={{ height: '100%', paddingTop: 20 }}>
            <Paper style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
                <TableContainer id={'create-journal-table-container'} style={{ overflowY: 'auto', flex: 1 }}>
                    <Table size={'small'} stickyHeader aria-label="sticky table">
                        <TableHead>
                            <TableRow>
                                <StyledTableCell>{t('account')}</StyledTableCell>
                                <StyledTableCell>{t('create-journal.extra')}</StyledTableCell>
                                <StyledTableCell>{t('memo')}</StyledTableCell>
                                <StyledTableCell>{t('debit')} <span
                                    className={classes.label}>{t('create-journal.row-placeholder.prefix')}</span></StyledTableCell>
                                <StyledTableCell>{t('credit')} <span className={classes.label}>{t('create-journal.row-placeholder.prefix')}</span></StyledTableCell>
                                <TableCell/>
                            </TableRow>
                        </TableHead>
                        <TableBody style={{ overflowY: 'auto', maxHeight: '200px', height: 100 }}>
                            {journals.map((row, i) => (
                                <JournalRow
                                    focusOnArticle={focusOnArticle}
                                    index={i}
                                    t={t}
                                    checkIsCheque={checkCodeInDocAccounts}
                                    onDelete={() => onDeleteJournal(row.id)}
                                    journal={row}
                                    onChangeDebit={e => onChangeJournal(row.id, e.target.value, 'debit')}
                                    onChangeCredit={e => onChangeJournal(row.id, e.target.value, 'credit')}
                                    onSelectAccount={(account) => onChangeJournal(row.id, account, 'account')}
                                    onSelectExtra={(account) => onChangeJournal(row.id, account, 'extra')}
                                    onChangeMemo={e => onChangeJournal(row.id, e.target.value, 'memo')}
                                    onOpenChequeModal={() => onOpenChequeModal(i, row)}
                                />
                            ))}
                        </TableBody>
                    </Table>
                    {!journals.length ? (
                        <Grid className={classes.emptyReplacementContainer}>
                            <Grid className={classes.emptyReplacement}>
                                {loading ? (
                                    <React.Fragment>
                                        <Typography
                                            style={{ color: primaryColor[400] }}>{t('helpSections.create-journal.loading')}</Typography>
                                        <CircularProgress color={'grey'} size={20} style={{ marginTop: 20 }}/>
                                    </React.Fragment>
                                ) : (
                                    <React.Fragment>
                                        <Typography
                                            style={{ color: primaryColor[400] }}>{t('helpSections.create-journal.title')}</Typography>
                                        <Typography>{t('helpSections.create-journal.subtitle')}</Typography>
                                        <Button onClick={onAddJournal} style={{
                                            marginTop: 10,
                                            borderColor: primaryColor[400],
                                            color: primaryColor[400],
                                        }} variant={'outlined'}>
                                            {t('helpSections.create-journal.button')}
                                        </Button>
                                    </React.Fragment>
                                )}
                            </Grid>
                        </Grid>
                    ) : null}
                </TableContainer>
                <Zoom in={journals.length}>
                    <Grid container direction={'row'} justify={'flex-start'} style={{ padding: '10px 12px 10px' }}>
                        <IconButton item aria-label={t('add')} onClick={onAddJournal}> <AddIcon/></IconButton>
                        {/*<Button variant={'outlined'}>ایجاد</Button>*/}
                    </Grid>
                </Zoom>
            </Paper>
        </Grid>
    )
}