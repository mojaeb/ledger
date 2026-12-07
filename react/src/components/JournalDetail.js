import React, { useEffect, useRef, useState } from 'react'
import Paper from '@mui/material/Paper'
import Grid from '@mui/material/Grid'
import PdfGenerator from './PdfGenerator'
import { getJournalById } from '../utils/urls'
import CustomBtn from './CustomBtn.component'
import Button from '@mui/material/Button'
import DeleteJournalDialog from './modal/dialogs/DeleteJournal.dialog.component'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import TableContainer from '@mui/material/TableContainer'
import Table from '@mui/material/Table'
import TableHead from '@mui/material/TableHead'
import TableRow from '@mui/material/TableRow'
import TableBody from '@mui/material/TableBody'
import { Fab, Zoom } from '@mui/material'
import EditOutlined from '@mui/icons-material/EditOutlined'
import ThousandSeparate from '../utils/thousandSeparate'
import GridView from './shared/GridView'
import TableCell from '@mui/material/TableCell'
import Typography from '@mui/material/Typography'
import useReq from '../utils/services/journals/useReq'
import useEnv from '../utils/useEnv'
import { useHistory } from 'react-router-dom'
import useDate from '../utils/hooks/useDate'
import useRedirect from '../utils/hooks/useRedirect'
import useRouteName from '../utils/hooks/useRouteName'
import { withStyles } from '../material/withStyles.compat'
import { makeStyles } from 'tss-react/mui'



const useStyles = makeStyles()(theme => ({
    headCell: {
        fontSize: 15,
        fontWeight: 'bold',
    },
    fab: {
        position: 'absolute',
        bottom: theme.spacing(5),
        right: theme.spacing(5),
    },
    footerNumber: {
        backgroundColor: theme.palette.lightPrimary,
        padding: '4px 10px',
        borderRadius: 0,
    },
    journalDetailTitle: {
        color: theme.palette.primary.main,
        fontWeight: 'bold',
    },
}))


const StyledTableRow = withStyles((theme) => ({
    selected: {
        backgroundColor: `${theme.palette.lightPrimary} !important`,
    },
}))(TableRow)
const StyledTableCell = withStyles((theme) => ({
    head: {
        borderLeft: `0.5px solid`,
        borderLeftColor: theme.palette.mode === 'dark' ? theme.palette.grey[600] : '#cfd3d88c',
        backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.common.white,
        color: theme.palette.mode === 'dark' ? theme.palette.common.white : theme.palette.common.black,

    },
    body: {
        borderLeft: `0.5px solid`,
        borderLeftColor: theme.palette.mode === 'dark' ? theme.palette.grey[600] : '#cfd3d88c',
        fontSize: 14,

// borderLeft: `.5px solid #cacaca`
    },
}))(TableCell)


// journals state
const initialJournalState = {
    debit: [],
    credit: [],
    totalDebit: 0,
    totalCredit: 0,
    total: 0,
    journal: {
        created_at: new Date(),
        datetime: new Date(),
        id: null,
        seq: null,
        memo: '',
        status: '',
    },
}

export default function JournalDetail({id: selectedId, isModal, onDeleteSucceed}) {
    const { classes } = useStyles()
    const [data, setData] = useState(null)
    const [journals, setJournals] = useState({ ...initialJournalState })
    const [req] = useReq()
    const { t, bookId } = useEnv()
    const history = useHistory()
    const { formatDate } = useDate()
    const redirectHandler = useRedirect()
    const { loading, stopLoading, playLoading } = useLoading()
    const {setRoute}  = useRouteName()


    function handlePutStates(states = { transactions: null }) {
        const makeGroups = (type) => {
            if (!states.transactions) {
                return {
                    arr: [],
                    total: 0,
                }
            }
            const splitCosts = states.transactions.reduce((acc, curr) => {
                if (curr) {
                    acc[curr.debit ? 'debit' : 'credit'].push(curr)
                    return acc
                }
            }, { debit: [], credit: [] })
            let col = new Map()
            let total = 0
            splitCosts[type].forEach((journal) => {
                const { general_account, default_account, debit, credit } = journal
                total += journal[type]
                const { id: parentId } = general_account
                col.has(parentId) || col.set(parentId, { ...general_account, accounts: [], debit: 0, credit: 0 })
                col.get(parentId).accounts.push({ ...default_account, debit, credit, meta_properties: journal })
                col.get(parentId)[type] += journal[type]
            })
            return {
                arr: [...col.values()],
                total,
            }
        }
        const debitArr = makeGroups('debit')
        const creditArr = makeGroups('credit')
        const totalAllJournal = creditArr.total + debitArr.total
        setJournals({
            ...journals,
            debit: debitArr.arr,
            credit: creditArr.arr,
            journal: states,
            total: totalAllJournal,
            totalCredit: debitArr.total,
            totalDebit: creditArr.total,
        })
    }


    //response data
    useEffect(() => {
        playLoading()
        if (!isModal) {
            setRoute({ route: 'detail-account', translation: true })
        }

        req(getJournalById(selectedId, bookId))
            .then(res => {
                setData(res.data.data)
                handlePutStates(res.data.data)
                stopLoading()
            })
            .catch(() => {})
    }, [])

    const tableRef = useRef()
    const [showFab, setShowFab] = useState(true)
    const handleEdit = () => {
        if (data.type === 3) {
            history.push(`/panel/create-journal/normal?id=${selectedId}`)
        } else if (data.type === 1) {
            history.push(`/panel/create-journal/opening?id=${selectedId}`)
        }
    }
    const onScroll = e => {
        const topSize = tableRef.current.offsetHeight - e.target.offsetHeight
        const scrollPosition = Math.ceil(e.target.scrollTop)
        setShowFab(topSize > scrollPosition)
    }

    const handleRedirectWhenDeleted = () => {
        if (isModal) {
            onDeleteSucceed && onDeleteSucceed()
        } else {
            redirectHandler('/panel/journals')
        }
    }
    return (
        <GridView scrollable={false} style={{ padding: 10 }}>
            <Paper style={{ marginBottom: 16, padding: 20, fontSize: 15 }}>
                <Grid style={{ display: 'flex', justifyContent: 'space-between', flexDirection: 'row' }}>
                    <Grid container direction={'column'}>
                        <Grid item><span
                            className={classes.journalDetailTitle}>{t('journal_details.id')}</span>: {journals.journal.id}
                        </Grid>
                        <Grid item><span
                            className={classes.journalDetailTitle}>{t('journal_details.seq')}</span>: {journals.journal.seq}
                        </Grid>
                    </Grid>
                    <Grid container direction={'column'}>
                        <Grid item><span
                            className={classes.journalDetailTitle}>{t('journal_details.created_at')}</span>
                            : {formatDate(journals.journal.created_at)}</Grid>
                        <Grid item><span
                            className={classes.journalDetailTitle}>{t('journal_details.datetime')}</span>
                            : {formatDate(journals.journal.datetime)}</Grid>
                    </Grid>
                    <Grid container direction={'column'}>
                    </Grid>
                    <Grid item style={{ whiteSpace: 'nowrap' }}>
                        <PdfGenerator url={getJournalById(selectedId, bookId)}/>
                        &nbsp;&nbsp;
                        <CustomBtn
                            color="secondary"
                            variant="contained"
                            btnType={Button}
                            onClick={() => {
                            }}
                            onSuccess={handleRedirectWhenDeleted}
                            ismodal={'false'}
                            datas={{ id: selectedId, name: journals.journal.memo }}
                            com={DeleteJournalDialog}
                        >
                            {t('journalsList.delete')}
                        </CustomBtn>
                    </Grid>
                </Grid>
                <Grid><span className={classes.journalDetailTitle}>{t('journal_details.description')}</span>:
                    <span title={journals.journal.memo}>
                            {journals.journal.memo}
                        </span>
                </Grid>

            </Paper>
            <Paper style={{ height: '100%', position: 'relative' }}>
                <LoadingView loading={loading}/>
                <TableContainer style={{ height: '100%', overflow: 'auto' }} onScroll={onScroll}>
                    <Table size={'small'} stickyHeader ref={tableRef}>
                        <TableHead>
                            <TableRow>
                                <StyledTableCell className={classes.headCell} style={{ width: 110 }}
                                                 colSpan={1}>{t('journal_details.account_code')}</StyledTableCell>
                                <StyledTableCell className={classes.headCell} align={'center'}
                                                 colSpan={2}>{t('journal_details.account')}</StyledTableCell>
                                <StyledTableCell className={classes.headCell}
                                                 colSpan={1}>{t('journal_details.amount')}</StyledTableCell>
                                <StyledTableCell className={classes.headCell}
                                                 colSpan={1}>{t('journal_details.debit')}</StyledTableCell>
                                <StyledTableCell className={classes.headCell}
                                                 colSpan={1}>{t('journal_details.credit')}</StyledTableCell>
                            </TableRow>
                        </TableHead>

                        <TableBody>
                            {journals.debit.map((article, i) => (
                                <React.Fragment key={article.id || article.code || i}>
                                    <DetailRow selected={true} key={i} isDebit={true} isRoot={true}
                                               article={article} code={article.code}/>
                                    {article.accounts.map((account) => (
                                        <DetailRow key={account.id || account.code} isDebit={true} article={account} code={account.code}/>
                                    ))}
                                </React.Fragment>
                            ))}


                            {journals.credit.map((article, i) => (
                                <React.Fragment key={article.id || article.code || i}>
                                    <DetailRow selected key={i} isDebit={false} isRoot={true} article={article}
                                               code={article.code}/>
                                    {article.accounts.map((account) => {

                                        return (
                                            <DetailRow key={account.id || account.code} isDebit={false} article={account}
                                                       code={account.code}/>
                                        )
                                    })}
                                </React.Fragment>
                            ))}
                        </TableBody>
                    </Table>
                </TableContainer>
                <Zoom in={showFab} style={{ transitionDelay: `${showFab ? 500 : 0}ms` }}>
                    <Fab onClick={handleEdit} className={classes.fab} color={'primary'}>
                        <EditOutlined/>
                    </Fab>
                </Zoom>
            </Paper>
            <Paper>
                <Grid container justify={'flex-end'} direction={'row'} style={{ marginTop: 10, padding: 10 }}>
                    <Grid item style={{ margin: '0 35px' }}>
                        <b>{t('journal_details.total_debit')}: &nbsp;
                            <ThousandSeparate
                                className={classes.footerNumber}>{journals.totalDebit}</ThousandSeparate>
                        </b>
                    </Grid>
                    <Grid item style={{ margin: '0 35px' }}>
                        <b>{t('journal_details.total_credit')}: &nbsp;
                            <ThousandSeparate
                                className={classes.footerNumber}>{journals.totalCredit}</ThousandSeparate>
                        </b>
                    </Grid>
                </Grid>
            </Paper>
        </GridView>
    )
}



const DetailRow = ({ code, selected, article, isDebit, isRoot }) => {
    return (
        <StyledTableRow hover={false} selected={selected}>
            <StyledTableCell>{code}</StyledTableCell>
            <TableCell>
                {isDebit ? isRoot ? <Typography variant={'h6'}>{article.name}</Typography> : (
                    <AccountCell article={article}/>
                ) : null}
            </TableCell>
            <StyledTableCell>
                {!isDebit ? isRoot ? <Typography variant={'h6'}>{article.name}</Typography> : (
                    <AccountCell article={article}/>
                ) : null}
            </StyledTableCell>
            <StyledTableCell><ThousandSeparate>{!isRoot ? article.debit || article.credit : null}</ThousandSeparate></StyledTableCell>
            <StyledTableCell><ThousandSeparate>{isRoot && isDebit && article.debit}</ThousandSeparate></StyledTableCell>
            <StyledTableCell><ThousandSeparate>{isRoot && !isDebit && article.credit}</ThousandSeparate></StyledTableCell>
        </StyledTableRow>
    )
}
const AccountCell = ({ article }) => {
    const extra_account = article.meta_properties['extra_account']
    const description = article.meta_properties['memo']

    return (
        <React.Fragment>
            <div style={{ fontSize: 15, display: 'flex', flexDirection: 'row', justifyContent: 'space-between' }}>
                <span>{article.name}</span>
            </div>
            {extra_account ? (
                <div style={{ fontSize: 12 }}>
                    {extra_account.code}:&nbsp;{extra_account.name}
                </div>
            ) : null}
            <div style={{ fontSize: 12 }}>
                {description}
            </div>
        </React.Fragment>
    )
}
