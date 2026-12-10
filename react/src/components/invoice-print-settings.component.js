import React, { useEffect, useState } from 'react'
import { Alert, Button, Checkbox, FormControlLabel, LinearProgress, MenuItem, Paper, Stack, TextField, Typography } from '@mui/material'
import { useTranslation } from 'react-i18next'
import useReq from '../utils/services/journals/useReq'
import { invoicePrintTemplatesURL } from '../utils/urls'

const EMPTY = { name: '', paper: 'a4', title: '', footer: '', hide_business: false, hide_description: false, hide_unit_price: false }
const FLAGS = ['hide_business', 'hide_description', 'hide_unit_price']

export default function InvoicePrintSettings() {
    const { t } = useTranslation()
    const [req] = useReq()
    const [templates, setTemplates] = useState([])
    const [form, setForm] = useState(EMPTY)
    const [previewHTML, setPreviewHTML] = useState('')
    const [busy, setBusy] = useState(false)
    const [status, setStatus] = useState(null)
    useEffect(() => {
        let current = true
        setBusy(true)
        setForm(EMPTY)
        setTemplates([])
        setPreviewHTML('')
        setStatus(null)
        req(invoicePrintTemplatesURL).then(({ data }) => {
            if (current) setTemplates(data.data || [])
        }).catch(() => {
            if (current) setStatus({ error: true, key: 'error' })
        }).finally(() => {
            if (current) setBusy(false)
        })
        return () => { current = false }
    }, [req])

    const updateForm = next => {
        setForm(next)
        setPreviewHTML('')
        setStatus(null)
    }
    const updateField = (field, value) => updateForm({ ...form, [field]: value })
    const run = async action => {
        setBusy(true)
        setStatus(null)
        try {
            await action()
        } catch {
            setStatus({ error: true, key: 'error' })
        } finally {
            setBusy(false)
        }
    }
    const preview = () => run(async () => {
        const { data } = await req(`${invoicePrintTemplatesURL}/preview`, 'post', form)
        setPreviewHTML(data)
    })
    const save = event => {
        event.preventDefault()
        return run(async () => {
            const { data } = await req(form.id ? `${invoicePrintTemplatesURL}/${form.id}` : invoicePrintTemplatesURL,
                form.id ? 'put' : 'post', form)
            const saved = data.data
            setTemplates(current => [...current.filter(template => template.id !== saved.id), saved])
            updateForm(saved)
            setStatus({ key: 'saved' })
        })
    }
    const remove = () => {
        if (!window.confirm(t('invoice-print-settings.confirm-delete', { name: form.name }))) return
        return run(async () => {
            await req(`${invoicePrintTemplatesURL}/${form.id}`, 'delete')
            setTemplates(current => current.filter(template => template.id !== form.id))
            updateForm(EMPTY)
        })
    }

    return <Paper component="form" onSubmit={save} sx={{ p: 2, mt: 2 }}>
        <Typography variant="h6" sx={{ mb: 2 }}>{t('invoice-print-settings.title')}</Typography>
        <Stack spacing={2}>
            {busy && <LinearProgress />}
            {status && <Alert severity={status.error ? 'error' : 'success'}>{t(`invoice-print-settings.${status.key}`)}</Alert>}
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField select size="small" fullWidth disabled={busy} label={t('invoice-print-settings.template')} value={form.id || ''}
                    onChange={event => updateForm(templates.find(template => template.id === event.target.value) || EMPTY)}>
                    <MenuItem value="">{t('invoice-print-settings.new')}</MenuItem>
                    {templates.map(template => <MenuItem key={template.id} value={template.id}>{template.name}</MenuItem>)}
                </TextField>
                <TextField size="small" fullWidth required disabled={busy} label={t('invoice-print-settings.name')} value={form.name}
                    inputProps={{ maxLength: 160 }} onChange={event => updateField('name', event.target.value)} />
                <TextField select size="small" fullWidth disabled={busy} label={t('invoice-print-settings.paper')} value={form.paper}
                    onChange={event => updateField('paper', event.target.value)}>
                    <MenuItem value="a4">A4</MenuItem><MenuItem value="a5">A5</MenuItem>
                    <MenuItem value="thermal">{t('invoice-print.thermal')}</MenuItem>
                </TextField>
            </Stack>
            <TextField size="small" disabled={busy} label={t('invoice-print-settings.heading')} value={form.title}
                inputProps={{ maxLength: 160 }} onChange={event => updateField('title', event.target.value)} />
            <TextField size="small" multiline minRows={2} disabled={busy} label={t('invoice-form-settings.footer')} value={form.footer}
                inputProps={{ maxLength: 500 }} onChange={event => updateField('footer', event.target.value)} />
            <Stack direction="row" flexWrap="wrap">
                {FLAGS.map(field => <FormControlLabel key={field} label={t(`invoice-print-settings.${field}`)}
                    control={<Checkbox disabled={busy} checked={form[field]} onChange={event => updateField(field, event.target.checked)} />} />)}
            </Stack>
            <Stack direction="row" spacing={1}>
                <Button type="submit" variant="contained" disabled={busy || !form.name.trim()}>{t('invoice-form-settings.save')}</Button>
                <Button disabled={busy || !form.name.trim()} onClick={preview}>{t('invoice-print-settings.preview')}</Button>
                {form.id && <Button color="error" disabled={busy} onClick={remove}>{t('invoice-print-settings.delete')}</Button>}
            </Stack>
            {previewHTML && <iframe title={t('invoice-print-settings.preview')} sandbox="" srcDoc={previewHTML}
                style={{ width: form.paper === 'thermal' ? 'min(100%, 340px)' : '100%', maxWidth: '100%', border: '1px solid #bcc8d0', height: 440 }} />}
        </Stack>
    </Paper>
}
