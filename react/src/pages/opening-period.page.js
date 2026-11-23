import React, { useEffect, useState } from 'react'
import { Button, Link as MuiLink, Paper, TextField, Typography } from '@mui/material'
import { Link } from 'react-router-dom'
import { useSelector } from 'react-redux'
import useEnv from '../utils/useEnv'
import useReq from '../utils/services/journals/useReq'

export default function OpeningPeriodPage() {
    const { t } = useEnv()
    const [req] = useReq()
    const book = useSelector(state => state.view.selectedBook)
    const [summary, setSummary] = useState(null)
    const [openingDate, setOpeningDate] = useState('')
    const [error, setError] = useState('')
    const [saving, setSaving] = useState(false)
    const load = () => {
        if (!book?.id) return
        req(`opening/summary?book_id=${book.id}`, 'get')
            .then(response => {
                setSummary(response.data)
                setOpeningDate(response.data.opening_date || '')
                setError('')
            })
            .catch(err => setError(err.response?.data?.message || err.message))
    }
    useEffect(() => { load() }, [book?.id])
    const finalize = () => {
        setSaving(true)
        const payload = { book_id: book.id }
        if (openingDate) payload.opening_date = `${openingDate}T00:00:00Z`
        req('opening/finalize', 'post', payload)
            .then(response => { setSummary(response.data); setError('') })
            .catch(err => setError(err.response?.data?.message || err.message))
            .finally(() => setSaving(false))
    }

    if (!book?.id) return <Paper sx={{ p: 3 }}><Typography>{t('opening-period.no-book')}</Typography></Paper>
    return <Paper sx={{ p: 3, maxWidth: 760 }}>
        <Typography variant="h6" sx={{ mb: 2 }}>{t('opening-period.title')}</Typography>
        {summary && <>
            <Typography sx={{ mb: 1 }}>{t('opening-period.book')}: {book.name}</Typography>
            <Typography sx={{ mb: 1 }}>{t('opening-period.state')}: {t(`opening-period.states.${summary.period_state}`)}</Typography>
            <Typography sx={{ mb: 1 }}>{t('opening-period.line-count')}: {summary.line_count}</Typography>
            <Typography sx={{ mb: 1 }}>{t('opening-period.debit')}: {summary.total_debit}</Typography>
            <Typography sx={{ mb: 2 }}>{t('opening-period.credit')}: {summary.total_credit}</Typography>
            {summary.period_state === 'opening' && <>
                <TextField type="date" size="small" label={t('opening-period.date')} value={openingDate} onChange={event => setOpeningDate(event.target.value)} sx={{ minWidth: 220 }} InputLabelProps={{ shrink: true }} />
                <div style={{ display: 'flex', gap: 12, marginTop: 16 }}>
                    <Button component={Link} to="/panel/create-journal/opening" variant="outlined">{t('opening-period.edit-journal')}</Button>
                    <Button variant="contained" disabled={saving || !summary.balanced || !openingDate} onClick={finalize}>{t('opening-period.finalize')}</Button>
                </div>
            </>}
            {summary.period_state === 'running' && <Typography color="success.main">{t('opening-period.completed')}</Typography>}
        </>}
        {error && <Typography color="error" sx={{ mt: 2 }}>{error}</Typography>}
        {!summary && !error && <Typography>{t('opening-period.loading')}</Typography>}
        <MuiLink component="button" onClick={load} sx={{ mt: 2, display: 'block' }}>{t('opening-period.refresh')}</MuiLink>
    </Paper>
}
