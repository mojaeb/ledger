import React, { useState } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import Paper from '@mui/material/Paper'
import { Button, Grid } from '@mui/material'
import DateField from '../components/InputFields/DateField'
import CustomTable from '../components/shared/CustomTable'
import useReq from '../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import useRouteName from '../utils/hooks/useRouteName'
import useEnv from '../utils/useEnv'
import { getSummaryJournalURL } from '../utils/urls'
import PdfGenerator from '../components/PdfGenerator'
import moment from 'moment'
import { useSnackbar } from 'notistack'
import FooterPaper from '../components/shared/FooterPaper'


export default function SummaryJournalPage() {
    const { t, bookId } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [req] = useReq()
    const { loading, stopLoading, playLoading } = useLoading()
    const [fromDate, setFromDate] = useState(moment().startOf('year'))
    const [toDate, setToDate] = useState(moment())
    const [rows, setRows] = useState([])
    useRouteName({ route: 'summary-journal', translation: true })

    const url = getSummaryJournalURL(bookId, fromDate, toDate)

    const handleFilter = () => {
        if (!fromDate || !toDate) {
            return enqueueSnackbar(t('summary-journal.validations.dates'), { variant: 'error' })
        }
        playLoading()
        req(url)
            .then(res => {
                const data = (res.data && res.data.data) || {}
                setRows(data.transactions || [])
                stopLoading()
            })
            .catch(() => stopLoading())
    }

    const totalDebit = rows.reduce((acc, curr) => acc + (curr.debit || 0), 0)
    const totalCredit = rows.reduce((acc, curr) => acc + (curr.credit || 0), 0)

    return (
        <Layout>
            <GridView scrollable={false} padding={10} targetStyle={{ paddingTop: 10, paddingBottom: 10 }}>
                <Paper style={{ padding: '10px 20px' }}>
                    <Grid container justifyContent="space-between" alignItems="center">
                        <Grid item style={{ display: 'flex', gap: 10 }}>
                            <DateField size="small" variant="outlined" label={t('from_date')} value={fromDate} onChange={setFromDate} />
                            <DateField size="small" variant="outlined" label={t('to_date')} value={toDate} onChange={setToDate} />
                        </Grid>
                        <Grid item>
                            <PdfGenerator url={url} />
                            <Button variant="contained" color="primary" onClick={handleFilter} style={{ marginRight: 8 }}>
                                {t('summary-journal.filter')}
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
                            { key: 'account_code', label: t('summary-journal.columns.code'), visible: true, width: 120 },
                            { key: 'account_name', label: t('summary-journal.columns.name'), visible: true, longText: true },
                            { key: 'debit', label: t('summary-journal.columns.debit'), visible: true, signedNumber: true, thousandSeparate: true },
                            { key: 'credit', label: t('summary-journal.columns.credit'), visible: true, signedNumber: true, thousandSeparate: true },
                        ]}
                    />
                </Paper>
                <FooterPaper items={[
                    { key: t('summary-journal.columns.debit'), value: totalDebit },
                    { key: t('summary-journal.columns.credit'), value: totalCredit },
                ]} />
            </GridView>
        </Layout>
    )
}
