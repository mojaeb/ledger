import React, { useEffect, useState } from 'react'
import { Alert, Button, LinearProgress, Link as MuiLink, Paper, Typography } from '@mui/material'
import { Link } from 'react-router-dom'
import { useSelector } from 'react-redux'
import moment from 'moment'
import MomentDatePicker from '../material/momentDatePicker'
import useEnv from '../utils/useEnv'
import useReq from '../utils/services/journals/useReq'
import Layout from '../components/Layout.component'
import phase1ErrorMessage from '../utils/phase1ErrorMessage'

export default function OpeningPeriodPage() {
    const { t } = useEnv()
    const [req] = useReq()
    const book = useSelector(state => state.view.selectedBook)
    const [summary, setSummary] = useState(null)
    const [openingDate, setOpeningDate] = useState('')
    const [error, setError] = useState('')
    const [saving, setSaving] = useState(false)
    const [loading, setLoading] = useState(false)
    const load = () => {
        if (!book?.id) return
        setLoading(true)
        setError('')
        req(`opening/summary?book_id=${book.id}`, 'get')
            .then(response => {
                setSummary(response.data)
                setOpeningDate(response.data.opening_date?.slice(0, 10) || '')
                setError('')
            })
            .catch(err => setError(phase1ErrorMessage(err, t, 'opening-period')))
            .finally(() => setLoading(false))
    }
    useEffect(() => { load() }, [book?.id])
    const finalize = () => {
        setSaving(true)
        const payload = { book_id: book.id }
        if (openingDate) payload.opening_date = `${openingDate}T00:00:00Z`
        req('opening/finalize', 'post', payload)
            .then(response => { setSummary(response.data); setError('') })
            .catch(err => setError(phase1ErrorMessage(err, t, 'opening-period')))
            .finally(() => setSaving(false))
    }

    if (!book?.id) return <Layout><Paper sx={{ p: 3, mt: { xs: 10, sm: 10, md: 0 } }}><Typography>{t('opening-period.no-book')}</Typography></Paper></Layout>
    return <Layout><Paper sx={{ p: 3, mt: { xs: 10, sm: 10, md: 0 }, maxWidth: 760 }}>
        <Typography variant="h6" sx={{ mb: 2 }}>{t('opening-period.title')}</Typography>
        {loading && <LinearProgress sx={{ mb: 2 }} />}
        {summary && <>
            <Typography sx={{ mb: 1 }}>{t('opening-period.book')}: {book.name}</Typography>
            <Typography sx={{ mb: 1 }}>{t('opening-period.state')}: {t(`opening-period.states.${summary.period_state}`)}</Typography>
            <Typography sx={{ mb: 1 }}>{t('opening-period.line-count')}: {summary.line_count}</Typography>
            <Typography sx={{ mb: 1 }}>{t('opening-period.debit')}: {summary.total_debit}</Typography>
            <Typography sx={{ mb: 2 }}>{t('opening-period.credit')}: {summary.total_credit}</Typography>
            {summary.line_count === 0 && summary.period_state === 'opening' && <Alert severity="info" sx={{ mb: 2 }}>{t('opening-period.empty')}</Alert>}
            {summary.period_state === 'opening' && <>
                <MomentDatePicker
                    label={t('opening-period.date')}
                    value={openingDate || null}
                    onDateChange={date => setOpeningDate(date ? moment(date).locale('en').format('YYYY-MM-DD') : '')}
                />
                <div style={{ display: 'flex', gap: 12, marginTop: 16 }}>
                    <Button component={Link} to="/panel/create-journal/opening" variant="outlined">{t('opening-period.edit-journal')}</Button>
                    <Button variant="contained" disabled={saving || !summary.balanced || !openingDate} onClick={finalize}>{t('opening-period.finalize')}</Button>
                </div>
            </>}
            {summary.period_state === 'running' && <Typography color="success.main">{t('opening-period.completed')}</Typography>}
        </>}
        {error && <Alert severity="error" sx={{ mt: 2 }} action={<Button color="inherit" size="small" onClick={load}>{t('phase1-ui.retry')}</Button>}>{error}</Alert>}
        {!summary && !error && <Typography>{t('opening-period.loading')}</Typography>}
        <MuiLink component="button" onClick={load} sx={{ mt: 2, display: 'block' }}>{t('opening-period.refresh')}</MuiLink>
    </Paper></Layout>
}
