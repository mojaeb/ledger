import React, { useState } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import Paper from '@mui/material/Paper'
import { Button, Checkbox, FormControlLabel, TextField } from '@mui/material'
import DateField from '../components/InputFields/DateField'
import PriceField from '../components/InputFields/PriceField'
import useFormState from '../utils/hooks/useFormState'
import useReq from '../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import useRouteName from '../utils/hooks/useRouteName'
import useEnv from '../utils/useEnv'
import { closeFiscalYearURL, closePermanentAccountsURL, closeTemporaryAccountsURL } from '../utils/urls'
import { useSnackbar } from 'notistack'
import FooterPaper from '../components/shared/FooterPaper'
import HelperDivision from '../components/shared/HelperDivision'
import TodayIcon from '@mui/icons-material/Today'
import moment from 'moment'
import ActionDialog from '../components/modal/ActionDialog'


const buildPayload = (form, bookId) => ({
    book_id: bookId,
    datetime: moment(form.datetime).toISOString(),
    tax_amount: parseFloat(form.tax_amount) || 0,
    use_default_tax_percent: Boolean(form.use_default_tax_percent),
    close_balance_sheet_accounts: Boolean(form.close_balance_sheet_accounts),
    create_new_book: Boolean(form.create_new_book),
    new_book_name: form.new_book_name || '',
    start_date: form.start_date ? moment(form.start_date).toISOString() : null,
    end_date: form.end_date ? moment(form.end_date).toISOString() : null,
})


export default function FiscalClosePage() {
    const { t, bookId } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [req] = useReq()
    const { loading, stopLoading, playLoading } = useLoading()
    const [confirm, setConfirm] = useState(null)
    const [form, setForm] = useFormState({
        datetime: moment(),
        tax_amount: '',
        use_default_tax_percent: true,
        close_balance_sheet_accounts: false,
        create_new_book: false,
        new_book_name: '',
        start_date: moment(),
        end_date: moment().add(1, 'year').subtract(1, 'day'),
    })

    useRouteName({ route: 'fiscal-close', translation: true })

    const handleRun = (url) => {
        if (!bookId) {
            return enqueueSnackbar(t('fiscal-close.validations.book'), { variant: 'error' })
        }
        playLoading()
        req(url, 'post', buildPayload(form, bookId))
            .then((res) => {
                stopLoading()
                setConfirm(null)
                enqueueSnackbar((res.data && res.data.message) || t('fiscal-close.success'), { variant: 'success' })
            })
            .catch(() => {
                stopLoading()
                setConfirm(null)
            })
    }

    return (
        <Layout>
            <GridView scrollable padding={10} targetStyle={{ paddingTop: 10, paddingBottom: 10 }}>
                <LoadingView loading={loading} />
                <Paper style={{ padding: 16, marginBottom: 10 }}>
                    <HelperDivision
                        icon={<TodayIcon />}
                        title={t('fiscal-close.title')}
                        description={t('fiscal-close.helper')}
                    />
                    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 12, marginTop: 16 }}>
                        <DateField
                            size="small"
                            variant="outlined"
                            fullWidth
                            label={t('fiscal-close.fields.datetime')}
                            value={form.datetime}
                            onChange={setForm.datetime.set}
                        />
                        <PriceField
                            size="small"
                            variant="outlined"
                            fullWidth
                            label={t('fiscal-close.fields.tax_amount')}
                            value={form.tax_amount}
                            onChange={setForm.tax_amount.setText}
                            disabled={form.use_default_tax_percent}
                        />
                        <FormControlLabel
                            control={<Checkbox color="primary" checked={Boolean(form.use_default_tax_percent)} onChange={(e) => setForm.use_default_tax_percent.set(e.target.checked)} />}
                            label={t('fiscal-close.fields.use_default_tax')}
                        />
                        <FormControlLabel
                            control={<Checkbox color="primary" checked={Boolean(form.close_balance_sheet_accounts)} onChange={(e) => setForm.close_balance_sheet_accounts.set(e.target.checked)} />}
                            label={t('fiscal-close.fields.close_balance_sheet')}
                        />
                        <FormControlLabel
                            control={<Checkbox color="primary" checked={Boolean(form.create_new_book)} onChange={(e) => setForm.create_new_book.set(e.target.checked)} />}
                            label={t('fiscal-close.fields.create_new_book')}
                        />
                        {form.create_new_book ? (
                            <TextField
                                size="small"
                                variant="outlined"
                                label={t('fiscal-close.fields.new_book_name')}
                                value={form.new_book_name}
                                onChange={setForm.new_book_name.setText}
                            />
                        ) : null}
                        {form.create_new_book ? (
                            <DateField
                                size="small"
                                variant="outlined"
                                fullWidth
                                label={t('fiscal-close.fields.start_date')}
                                value={form.start_date}
                                onChange={setForm.start_date.set}
                            />
                        ) : null}
                        {form.create_new_book ? (
                            <DateField
                                size="small"
                                variant="outlined"
                                fullWidth
                                label={t('fiscal-close.fields.end_date')}
                                value={form.end_date}
                                onChange={setForm.end_date.set}
                            />
                        ) : null}
                    </div>
                </Paper>
                <FooterPaper>
                    <Button variant="outlined" color="primary" disabled={loading} onClick={() => setConfirm({ url: closeTemporaryAccountsURL, title: t('fiscal-close.actions.temps') })}>
                        {t('fiscal-close.actions.temps')}
                    </Button>
                    <Button variant="outlined" color="primary" disabled={loading} onClick={() => setConfirm({ url: closePermanentAccountsURL, title: t('fiscal-close.actions.permanents') })} style={{ marginRight: 8 }}>
                        {t('fiscal-close.actions.permanents')}
                    </Button>
                    <Button variant="contained" color="primary" disabled={loading} onClick={() => setConfirm({ url: closeFiscalYearURL, title: t('fiscal-close.actions.all') })} style={{ marginRight: 8 }}>
                        {t('fiscal-close.actions.all')}
                    </Button>
                </FooterPaper>
            </GridView>
            <ActionDialog
                open={Boolean(confirm)}
                onClose={() => setConfirm(null)}
                onClick={() => handleRun(confirm.url)}
                loading={loading}
                title={confirm && confirm.title}
                content={t('fiscal-close.confirm')}
                actions={{ close: t('fiscal-close.actions.cancel'), click: t('fiscal-close.actions.ok'), color: 'secondary' }}
            />
        </Layout>
    )
}
