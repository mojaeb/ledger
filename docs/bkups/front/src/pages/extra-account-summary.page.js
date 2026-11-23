import React, { useState } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import Paper from '@mui/material/Paper'
import { Button, Grid } from '@mui/material'
import DateField from '../components/InputFields/DateField'
import SearchableList from '../components/searchableList.component'
import CustomTable from '../components/shared/CustomTable'
import useReq from '../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import useRouteName from '../utils/hooks/useRouteName'
import useEnv from '../utils/useEnv'
import { getExtraAccountSummaryURL, getExtraAccountsURL } from '../utils/urls'
import PdfGenerator from '../components/PdfGenerator'
import moment from 'moment'
import { useSnackbar } from 'notistack'
import FooterPaper from '../components/shared/FooterPaper'


export default function ExtraAccountSummaryPage() {
    const { t, bookId } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [req] = useReq()
    const { loading, stopLoading, playLoading } = useLoading()
    const [fromDate, setFromDate] = useState(moment().startOf('year'))
    const [toDate, setToDate] = useState(moment())
    const [extraAccount, setExtraAccount] = useState(null)
    const [rows, setRows] = useState([])
    const [totals, setTotals] = useState({ total_debit: 0, total_credit: 0, total_balance: 0 })
    useRouteName({ route: 'extra-account-summary', translation: true })

    const url = extraAccount
        ? getExtraAccountSummaryURL(bookId, extraAccount.id, fromDate, toDate)
        : null

    const handleFilter = () => {
        if (!extraAccount) {
            return enqueueSnackbar(t('extra-account-summary.validations.extra'), { variant: 'error' })
        }
        playLoading()
        req(url)
            .then(res => {
                const data = (res.data && res.data.data) || {}
                setRows(data.records || [])
                setTotals({
                    total_debit: data.total_debit || 0,
                    total_credit: data.total_credit || 0,
                    total_balance: data.total_balance || 0,
                })
                stopLoading()
            })
            .catch(() => stopLoading())
    }

    return (
        <Layout>
            <GridView scrollable={false} padding={10} targetStyle={{ paddingTop: 10, paddingBottom: 10 }}>
                <Paper style={{ padding: '10px 20px' }}>
                    <Grid container justifyContent="space-between" alignItems="center">
                        <Grid item style={{ display: 'flex', gap: 10, alignItems: 'center', flex: 1 }}>
                            <div style={{ minWidth: 260 }}>
                                <SearchableList
                                    uri={getExtraAccountsURL}
                                    size="small"
                                    variant="outlined"
                                    label={t('extra-account-summary.fields.extra')}
                                    value={extraAccount}
                                    onChange={setExtraAccount}
                                    childBy={option => `${option.code} ${option.name}`}
                                />
                            </div>
                            <DateField size="small" variant="outlined" label={t('from_date')} value={fromDate} onChange={setFromDate} />
                            <DateField size="small" variant="outlined" label={t('to_date')} value={toDate} onChange={setToDate} />
                        </Grid>
                        <Grid item>
                            {url ? <PdfGenerator url={url} /> : null}
                            <Button variant="contained" color="primary" onClick={handleFilter} style={{ marginRight: 8 }}>
                                {t('extra-account-summary.filter')}
                            </Button>
                        </Grid>
                    </Grid>
                </Paper>
                <Paper style={{ height: '100%', marginTop: 8 }}>
                    <LoadingView loading={loading} />
                    <CustomTable
                        rows={rows}
                        showPagination={false}
                        columns={[
                            { key: 'account_code', label: t('extra-account-summary.columns.code'), visible: true, width: 120 },
                            { key: 'account_name', label: t('extra-account-summary.columns.name'), visible: true, longText: true },
                            { key: 'debit', label: t('extra-account-summary.columns.debit'), visible: true, signedNumber: true, thousandSeparate: true },
                            { key: 'credit', label: t('extra-account-summary.columns.credit'), visible: true, signedNumber: true, thousandSeparate: true },
                            { key: 'balance', label: t('extra-account-summary.columns.balance'), visible: true, signedNumber: true, thousandSeparate: true },
                        ]}
                    />
                </Paper>
                <FooterPaper items={[
                    { key: t('extra-account-summary.columns.debit'), value: totals.total_debit },
                    { key: t('extra-account-summary.columns.credit'), value: totals.total_credit },
                    { key: t('extra-account-summary.columns.balance'), value: totals.total_balance },
                ]} />
            </GridView>
        </Layout>
    )
}
