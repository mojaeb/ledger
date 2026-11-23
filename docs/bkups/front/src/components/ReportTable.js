import React, { useEffect, useState } from 'react'
import Layout from '../components/Layout.component'
import { useTheme } from '@mui/material/styles'
import { makeStyles } from 'tss-react/mui'
import GridView from './shared/GridView'
import Collapse from '@mui/material/Collapse'
import Paper from '@mui/material/Paper'
import {
    Button,
    Grid,
    TextField,
} from '@mui/material'
import ExpandMore from '@mui/icons-material/ExpandMore'
import ExpandLess from '@mui/icons-material/ExpandLess'
import MomentDatePicker from '../material/momentDatePicker'
import SearchableList from '../components/searchableList.component'
import {
    extraAccountById,
    getAccountByIdURL,
    getAccountsWithoutParentURL,
    getAccountsWithParentURL,
    getExtraAccountsByAccountIDURL, getExtraAccountsURL, getGeneralJournalReport,
    getTurnoverURL,
} from '../utils/urls'
import useReq from '../utils/services/journals/useReq'
import useEnv from '../utils/useEnv'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import { PER_PAGES } from '../utils/enums'
import { useQuery } from '../pages/create-journal.page'
import CustomTable from './shared/CustomTable'
import CustomFormHelper from './CustomFormHelper.component'
import moment from 'moment'
import PdfGenerator from './PdfGenerator'
import { NegativeNumberWrapper } from '../utils/thousandSeparate'
import IconButton from '@mui/material/IconButton'
import Typography from '@mui/material/Typography'


const useStyles = makeStyles()(theme => ({
    searchableList: {},
    autoCompleteBox: {
        margin: '0 10px',
    },
    searchableListParent: {
        width: 250,
    },
    searchableListExtra: {
        width: 300,
    },
    codeInput: {
        width: 100,

    },
    collapseContainer: {
        marginTop: 20,
        borderRadius: 5,
        paddingTop: 10,
        marginBottom: 5,
        paddingBottom: 10,
        background: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.grey[50],
    },
    prevReminder: {
        padding: '10px 10px',
        margin: '20px 0 0',
        borderRadius: theme.shape.borderRadius,
        backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.grey[50],
    },
    textOverflow: {
        padding: 0,
        margin: 0,
        whiteSpace: 'nowrap',
        overflow: 'hidden',
        position: 'relative',
        textOverflow: 'ellipsis',
        display: 'inline-block',
    },
}))

const initialFilterForm = (type) => {
    return {
        fromDate: type === REPORT_TYPES.turnover ? null : moment().subtract(1, 'month'),
        toDate: type === REPORT_TYPES.turnover ? null : moment(),
        groupAccount: null,
        parentAccount: null,
        account: null,
        extraAccount: null,
        fromCode: null,
        toCode: null,
        updated: false,
    }
}

const REPORT_TYPES = {
    turnover: 'turnover',
    generalJournal: 'general-journal',
}

const initialPaginationState = { perPage: PER_PAGES[1], page: 1, count: 0 }

function ReportTableComponent({ reportType }) {
    const [filterForm, setFilterForm] = useState(initialFilterForm(reportType))
    const [req] = useReq()
    const { loading, playLoading, stopLoading } = useLoading(false)
    const [pagination, setPagination] = useState(initialPaginationState)
    const { bookId, errorToast } = useEnv()
    const isTurnover = reportType === REPORT_TYPES.turnover
    const queryParams = useQuery()
    const selectedAccountId = queryParams.get('id')
    const selectedGroupAccountId = queryParams.get('parentId')
    const selectedExtraAccountId = queryParams.get('extraId')
    const [totalHistory, setTotalHistory] = useState([])
    const [turnoverMemo, setTurnoverMemo] = useState('')
    const [generalJournalsMemo, setGeneralJournalsMemo] = useState('')

    const [state, setState] = useState({
        rows: [],
        total: null,
        before: null,
        pagination: { page: 0, perPage: 0, total: 0 },
    })

    const handlePushHistory = ({ rows, page, firstBefore }) => {
        const totalPage = [
            page > 1 ? totalHistory[totalHistory.length - 1] : null,
            page === 1 ? firstBefore : null,
            ...rows,
        ].reduce((acc, curr) => {
            if (curr) {
                acc.debit += curr.debit
                acc.credit += curr.credit
                acc.reminder = curr.reminder
            }
            return acc
        }, { debit: 0, credit: 0, reminder: 0 })

        setTotalHistory(prevState => {
            if (!prevState[page - 1] || !prevState.length) {
                if (page === 1) {
                    return [totalPage]
                }
                return [...prevState, totalPage]
            }
            return prevState
        })
    }

    const handleFilter = (takenAccount = null, type = null, extraAccountId = null) => {
        const account = (filterForm.account || filterForm.parentAccount) || takenAccount
        //validation dates and selected account
        if (!Boolean(account) && isTurnover && !filterForm.extraAccount && !extraAccountId) {
            return errorToast('turnover.alarms.errors.account-empty', true)
        }
        if ((account || filterForm.extraAccount || extraAccountId) && isTurnover) {
            playLoading()
            const requestURL = getTurnoverURL(bookId, {
                ...filterForm,
                extraAccount: extraAccountId ? {
                    ...filterForm.extraAccount,
                    id: extraAccountId,
                } : filterForm.extraAccount,
            }, (filterForm.parentAccount || type === 'parent') && filterForm.extraAccount ? null : account && account.id, pagination.perPage, pagination.page, turnoverMemo)
            req(requestURL)
                .then(res => {
                    setState({
                        ...state,
                        ...res.data.data,
                        pagination: { ...res.data.pagination },
                    })
                    handlePushHistory({
                        rows: res.data.data.rows,
                        page: res.data.pagination.page,
                        firstBefore: res.data.data.before,
                    })
                    stopLoading()
                })
                .catch(err => console.log(err))// handle with toast and show error
        } else if (!isTurnover && filterForm.fromDate && filterForm.toDate) {
            playLoading()
            req(getGeneralJournalReport(bookId, filterForm.fromDate, filterForm.toDate, pagination.perPage, pagination.page, generalJournalsMemo))
                .then(res => {
                    setState({
                        ...state,
                        ...res.data.data,
                        pagination: { ...res.data.pagination },
                    })
                    handlePushHistory({ rows: res.data.data.rows, page: res.data.pagination.page })
                    stopLoading()
                })
                .catch(console.log)
        }
    }

    const handleFilterAndClearPagination = () => {
        //first time to filter
        setTotalHistory([])
        if (isTurnover) {
            if (pagination.page === initialPaginationState.page) {
                handleFilter()
            } else {
                setPagination(initialPaginationState)
            }
        } else {
            if (!state.pagination.page) {
                handleFilter()
            } else {
                if (pagination.page === initialPaginationState.page) {
                    handleFilter()
                } else {
                    setPagination(initialPaginationState)
                }
            }
        }
    }
    useEffect(() => {
        if (state.rows.length) {
            handleFilter()
        }
    }, [pagination.page])


    useEffect(() => {
        const accountId = selectedAccountId || selectedGroupAccountId

        if (accountId && selectedExtraAccountId) {
            playLoading()
            req(getAccountByIdURL(accountId))
                .then(accRes => {

                    req(extraAccountById(selectedExtraAccountId))
                        .then(res => {
                            setFilterForm({ ...filterForm, account: accRes.data.data, extraAccount: res.data.data })

                            handleFilter(accRes.data.data, selectedAccountId ? 'general' : 'parent', res.data.data.id)
                        })


                })
                .catch(e => {/*handled error in hook*/
                })

        } else if (accountId) {
            playLoading()
            req(getAccountByIdURL(accountId))
                .then(res => {
                    setFilterForm({ ...filterForm, [selectedAccountId ? 'account' : 'parentAccount']: res.data.data })
                    stopLoading()
                    handleFilter(res.data.data, selectedAccountId ? 'general' : 'parent')
                })
                .catch(e => {/*handled error in hook*/
                })
        } else if (selectedExtraAccountId) {
            playLoading()
            req(extraAccountById(selectedExtraAccountId))
                .then(res => {
                    setFilterForm({ ...filterForm, extraAccount: res.data.data })
                    stopLoading()
                    handleFilter(null, null, res.data.data.id)

                })
        }
    }, [selectedAccountId, selectedGroupAccountId, selectedExtraAccountId])

    useEffect(() => {
        if (!isTurnover) {
            handleFilter()
        }
    }, [])


    const accountForFilter = filterForm.parentAccount || filterForm.account ? filterForm.parentAccount ? filterForm.parentAccount.id : filterForm.account.id : null
    const turnoverResponseURL = getTurnoverURL(bookId, {
        ...filterForm,
        extraAccount: filterForm.extraAccount,
    }, accountForFilter, pagination.perPage, pagination.page, turnoverMemo)
    const generalJournalResponseURL = getGeneralJournalReport(bookId, filterForm.fromDate, filterForm.toDate, pagination.perPage, pagination.page, generalJournalsMemo)


    const handleReportPdf = () => {
        alert(turnoverResponseURL)
    }

    const handleChangePage = (_event, value) => {
        setPagination({ ...pagination, page: value + 1 })
    }
    const handleChangePerPage = (e) => {
        setPagination({ ...pagination, perPage: e.target.value })
    }
    const { classes } = useStyles()
    return (
        <Layout className={classes.root}>
            <GridView scrollable={false} padding={15}>
                <ReportFilter
                    isTurnover={isTurnover}
                    page={state.pagination.page}
                    totalHistory={totalHistory}
                    url={isTurnover ? turnoverResponseURL : generalJournalResponseURL}
                    before={state.before}
                    setFilterForm={setFilterForm}
                    onFilter={handleFilterAndClearPagination}
                    filterForm={filterForm}
                    extraAccountId={selectedExtraAccountId}
                    onReportPdf={handleReportPdf}
                    onChangeTurnoverMemo={t => setTurnoverMemo(t)}
                    turnoverMemo={turnoverMemo}
                    generalJournalMemo={generalJournalsMemo}
                    onChangeGeneralAccountMemo={t => {
                        setGeneralJournalsMemo(t)
                    }}
                />
                <ReportTable
                    isTurnover={isTurnover}
                    count={state.pagination.total}
                    before={state.before}
                    page={state.pagination.page}
                    perPage={pagination.perPage}
                    onChangePerPage={handleChangePerPage}
                    onChangePage={handleChangePage}
                    loading={loading}
                    rows={state.rows}
                    totalHistory={totalHistory}
                    total={state.total}
                />
                <FooterReport data={state.total} isTurnover={isTurnover}/>
            </GridView>
        </Layout>
    )
}


const ReportFilter = (props) => {
    const { classes } = useStyles()
    const { t } = useEnv()
    const theme = useTheme()
    const { setFilterForm, filterForm, onFilter, before: beforeState, isTurnover, totalHistory, page, extraAccountId } = props
    const handleSet = (key, value, secondary) => {
        const newState = { ...filterForm, [key]: value, updated: true }
        if (secondary && secondary.key) {
            Object.assign(newState, { [secondary.key]: secondary.value })
        }
        setFilterForm(newState)
    }

    const [filterCollapse, setFilterCollapse] = useState(Boolean(extraAccountId))
    // const showBeforeSection = isTurnover ? Boolean(beforeState) : page > 1
    // const before = isTurnover ? beforeState : totalHistory[page - 2]
    return (
        <Paper style={{ marginBottom: 20, padding: '10px 20px' }}>
            <Grid container direction={'row'} justify={'flex-start'} alignItems={'center'}>
                {/*TODO add parent filter with change searchable list component*/}
                {props.isTurnover ? (
                    <React.Fragment>
                        <Grid item className={classes.autoCompleteBox}>
                            <SearchableList
                                uri={getAccountsWithParentURL}
                                setItem={ac => handleSet('parentAccount', ac, { key: 'account', value: null })}
                                childBy={option => `${option.code} ${option.name}`}
                                onSort={(a, b) => a.group.id - b.group.id}
                                parentBy={option => option.group.name}
                                isDefaultStyle={false}
                                fullWidth={true}
                                variant={'outlined'}
                                size={'small'}
                                label={t('turnover.placeholder.helpers.account-group')}
                                value={filterForm.parentAccount}
                                style={{ width: 200 }}
                                placeholder={t('turnover.placeholder.account')}
                            />
                        </Grid>
                        <Grid item className={classes.autoCompleteBox}>
                            <SearchableList
                                variant={'outlined'}
                                size={'small'}
                                label={t('turnover.placeholder.helpers.account')}
                                uri={getAccountsWithoutParentURL}
                                setItem={ac => handleSet('account', ac, { key: 'parentAccount', value: null })}
                                childBy={option => `${option.code} ${option.name}`}
                                parentBy={option => option.parent.name}
                                onSort={(a, b) => a.parent_id - b.parent_id}
                                value={filterForm.account}
                                style={{ width: 200 }}
                                isDefaultStyle={false}
                                placeholder={t('turnover.placeholder.account')}
                            />
                        </Grid>
                    </React.Fragment>
                ) : null}
                <Grid item>
                    <MomentDatePicker
                        value={filterForm.fromDate}
                        style={{ width: 150 }}
                        inputSize={'small'}
                        inputVariant={'outlined'}
                        isClickable
                        label={t('turnover.placeholder.helpers.from-date')}
                        onDateChange={t => handleSet('fromDate', t)}
                    />
                </Grid>
                <Grid item>
                    <MomentDatePicker
                        inputSize={'small'}
                        inputVariant={'outlined'}
                        isClickable
                        label={t('turnover.placeholder.helpers.to-date')}
                        value={filterForm.toDate}
                        style={{ margin: '0 10px', width: 150 }}
                        onDateChange={t => handleSet('toDate', t)}
                    />
                </Grid>
                {!isTurnover ? (
                    <Grid item style={{ margin: '0 10px' }}>
                        <TextField
                            variant={'outlined'}
                            size={'small'}
                            value={props.generalJournalMemo}
                            onChange={t => props.onChangeGeneralAccountMemo(t.target.value)}
                            className={classes.codeInput}
                            style={{ width: 200 }}
                            label={t('turnover.placeholder.helpers.memo')}
                        />
                    </Grid>
                ) : null}
                <Grid item style={{ flex: 1, flexDirection: 'row-reverse', display: 'flex', alignItems: 'center' }}>
                    <Button variant={'contained'} color={'primary'} onClick={onFilter}>
                        {t('turnover.filter_buttons.ok')}
                    </Button>
                    &nbsp;<PdfGenerator url={props.url}/>
                    &nbsp;&nbsp;
                    {isTurnover ? (
                        <IconButton variant={'contained'} size={'small'} color={'primary'} onClick={() => setFilterCollapse(!filterCollapse)}>
                            {!filterCollapse ? <ExpandMore/> : <ExpandLess/>}
                        </IconButton>
                    ) : null}
                </Grid>
            </Grid>
            {props.isTurnover ? (
                <Collapse in={filterCollapse} addEndListener={() => {
                }}>
                    <Grid container direction={'row'} style={{ marginTop: 20, marginBottom: 5, backgroundColor: '#00000004', padding: 10, borderRadius: 5, }}>
                        <Grid item style={{ margin: '0 10px' }}>
                            <TextField
                                value={filterForm.fromCode}
                                onChange={t => handleSet('fromCode', t.target.value)}
                                className={classes.codeInput}
                                variant={"outlined"}
                                size={"small"}
                                label={t('turnover.placeholder.helpers.from-code')}
                            />
                        </Grid>
                        <Grid item style={{ margin: '0 10px' }}>
                            <TextField
                                value={filterForm.toCode}
                                onChange={t => handleSet('toCode', t.target.value)}
                                className={classes.codeInput}
                                variant={"outlined"}
                                size={"small"}
                                label={t('turnover.placeholder.helpers.to-code')}
                            />
                        </Grid>
                        <Grid item style={{ margin: '0 10px' }}>
                            <TextField
                                value={props.turnoverMemo}
                                onChange={t => props.onChangeTurnoverMemo(t.target.value)}
                                className={classes.codeInput} style={{ width: 200 }}
                                placeholder={t('turnover.placeholder.toCode')}
                                variant={"outlined"}
                                size={"small"}
                                label={t('turnover.placeholder.helpers.memo')}
                            />

                        </Grid>
                        <Grid item className={classes.autoCompleteBox}>
                            <SearchableList
                                uri={filterForm.account ? getExtraAccountsByAccountIDURL : getExtraAccountsURL}
                                linkParams={filterForm.account && filterForm.account.id}
                                setItem={ac => handleSet('extraAccount', ac)}
                                childBy={option => `${option.code} ${option.name}`}
                                variant={"outlined"}
                                size={"small"}
                                label={t(`turnover.placeholder.helpers.extra-account`)}
                                value={filterForm.extraAccount}
                                className={classes.searchableListExtra}
                                placeholder={t('turnover.placeholder.account')}
                            />
                        </Grid>
                    </Grid>
                </Collapse>
            ) : null}
            {/*<Fade style={{ transitionDelay:'100ms'}} in={showBeforeSection} unmountOnExit>*/}
            {/*    <Grid container className={classes.prevReminder}>*/}
            {/*        <Grid item style={{flex: 1}}><Typography style={{fontWeight: 'bold'}}>{t("turnover.before.caption")}</Typography> </Grid>*/}
            {/*        <Grid item style={{display: 'flex', flexDirection: 'row'}}>*/}
            {/*            <Grid item><Typography style={{fontWeight: 'bold'}}>{t("turnover.before.debit")}: {before && before.debit}</Typography></Grid>&nbsp;&nbsp;&nbsp;&nbsp;*/}
            {/*            <Grid item><Typography style={{fontWeight: 'bold'}}>{t("turnover.before.credit")}: {before && before.credit}</Typography></Grid>*/}
            {/*        </Grid>*/}
            {/*    </Grid>*/}
            {/*</Fade>*/}
        </Paper>
    )
}


const ReportTable = ({ loading, rows, total, page, perPage, count, onChangePage, onChangePerPage, isTurnover, ...props }) => {
    const { t, dateFormat } = useEnv()
    const formatDateCel = (row, key) => {
        return dateFormat(row[key])
    }

    const columns = [
        {
            label: t('turnover.table.date'),
            format: formatDateCel,
            width: '10%',
            visible: true,
            longText: false,
            key: 'transaction_date',
        },
        {
            label: t('turnover.table.code'),
            footer: '',
            width: '5%',
            visible: true,
            link: '/panel/detail-journal/%id',
            linkKeyParam: 'journal_id',
            longText: false,
            key: 'journal_id',
        },
        {
            label: t('turnover.table.accountNameGeneral'),
            width: 200,
            link: '/panel/reports/turnover?parentId=%id',
            linkKeyParam: 'general_account_id',
            visible: !isTurnover,
            longText: true,
            key: 'general_account_name',
            footer: '',
        },
        {
            label: t('turnover.table.accountName'),
            width: 200,
            link: '/panel/reports/turnover?id=%id',
            linkKeyParam: 'account_id',
            visible: !isTurnover,
            longText: true,
            key: 'account_name',
            footer: '',
        },
        {
            label: t('turnover.table.descriptions'),
            width: '30%',
            visible: true,
            longText: true,
            key: 'description',
            footer: '',
        },
        {
            label: t('turnover.table.debit'),
            width: '10%',
            signedNumber: true,
            visible: true,
            direction: 'ltr',
            longText: false,
            key: 'debit',
            footer: total && total.debit,
        },
        {
            label: t('turnover.table.credit'),
            width: '10%',
            signedNumber: true,
            visible: true,
            direction: 'ltr',
            longText: false,
            key: 'credit',
            footer: total && total.credit,
        },
        {
            label: t('turnover.table.remain'),
            width: '10%',
            signedNumber: true,
            visible: isTurnover,
            direction: 'ltr',
            longText: false,
            key: 'reminder',
            footer: total && (total.credit - total.debit),
        },
    ]
    const showBeforeSection = isTurnover ? Boolean(props.before) : page > 1

    const before = page === 1 ? props.before : props.totalHistory[page - 2]
    const beforeItem = {
        ...before,
        description: t('turnover.before.caption'),
        journal_id: 0,
        account_id: 0,
        general_account_name: '',
    }
    let rowsAndBefore = showBeforeSection && before && (before.debit || before.credit) ? [beforeItem, ...rows] : rows


    return (
        <React.Fragment>
            <LoadingView loading={loading}/>
            <Paper style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
                <CustomTable
                    rows={rowsAndBefore}
                    columns={columns}

                    userSelectText={true}
                    count={count}
                    onChangePage={onChangePage}
                    page={page}
                    footerVisible={false}
                    onChangePerPage={onChangePerPage}
                    perPage={perPage}
                />
            </Paper>
        </React.Fragment>
    )
}


const useFooterStyles = makeStyles()(theme => ({
    container: {
        display: 'flex',
        marginTop: 15,
        justifyContent: 'space-between',
        '& div': {
            fontSize: 15,
            fontWeight: 'bold',
            padding: '15px 20px',
        },
    },
    footerNumber: {
        backgroundColor: theme.palette.lightPrimary,
        padding: '4px 10px',
        borderRadius: theme.shape.borderRadius,
    },
}))

const FooterReport = (props) => {
    const { t } = useEnv()
    const data = props.data || { debit: 0, credit: 0 }
    const { classes } = useFooterStyles()
    return (
        <Paper className={classes.container}>
            <div style={{ flex: 1 }}>{t('turnover.table.footer.totalCount')}</div>
            <div>
                <Typography variant={'body2'} style={{fontWeight: 'bold', display: 'inline'}}>{t('turnover.table.footer.debit')}</Typography>: &nbsp;
                <NegativeNumberWrapper ltr bold number={data['debit']} thousandSeparate className={classes.footerNumber}/>
            </div>
            <div>
                <Typography variant={'body2'} style={{fontWeight: 'bold', display: 'inline'}}>{t('turnover.table.footer.credit')}</Typography>: &nbsp;
                <NegativeNumberWrapper bold className={classes.footerNumber} number={data['credit']} ltr thousandSeparate/>
            </div>
            {props.isTurnover ? (
                <div>
                    <Typography variant={'body2'} style={{fontWeight: 'bold', display: 'inline'}}>{t('turnover.table.footer.remind')}</Typography>: &nbsp;
                    <NegativeNumberWrapper bold className={classes.footerNumber}
                                           number={parseInt(data['credit']) - parseInt(data['debit'])} thousandSeparate
                                           ltr/>
                </div>
            ) : null}
        </Paper>
    )
}


export default ReportTableComponent
