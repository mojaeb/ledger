import React, { useEffect, useState } from 'react'
import { Alert, Button, LinearProgress, MenuItem, Paper, Stack, TextField, Typography } from '@mui/material'
import { useTranslation } from 'react-i18next'
import SearchableList from './searchableList.component'
import useReq from '../utils/services/journals/useReq'
import { getAccountsWithoutParentURL, invoiceFormSettingsURL } from '../utils/urls'

const ACCOUNT_FIELDS = ['goods_account_code', 'services_account_code', 'discount_account_code', 'tax_account_code']
const TYPES = [1, 2, 3, 4, 5]

export default function InvoiceFormSettings() {
    const { t } = useTranslation()
    const [req] = useReq()
    const [type, setType] = useState(1)
    const [settings, setSettings] = useState(null)
    const [accounts, setAccounts] = useState([])
    const [saving, setSaving] = useState(false)
    const [loading, setLoading] = useState(true)
    const [message, setMessage] = useState(null)
    useEffect(() => {
        let current = true
        setSettings(null)
        setMessage(null)
        setLoading(true)
        Promise.all([req(invoiceFormSettingsURL(type)), req(getAccountsWithoutParentURL())])
            .then(([form, chart]) => {
                if (!current) return
                setSettings({ ...form.data.data, decimal_round_type: form.data.data.decimal_round_type || 1 })
                setAccounts(chart.data.data || [])
            })
            .catch(() => { if (current) setMessage({ error: true, key: 'load-error' }) })
            .finally(() => { if (current) setLoading(false) })
        return () => { current = false }
    }, [req, type])

    const setField = (field, value) => setSettings(current => ({ ...current, [field]: value }))
    const save = async event => {
        event.preventDefault()
        setSaving(true)
        setMessage(null)
        try {
            await req(invoiceFormSettingsURL(type), 'put', settings)
            setMessage({ key: 'saved' })
        } catch {
            setMessage({ error: true, key: 'save-error' })
        } finally {
            setSaving(false)
        }
    }

    return <Paper sx={{ p: 2, mt: 2 }} component="form" onSubmit={save}>
        <Typography variant="h6" sx={{ mb: 2 }}>{t('invoice-form-settings.title')}</Typography>
        <Stack spacing={2}>
            <TextField select size="small" disabled={saving} label={t('invoice-form-settings.type')} value={type} onChange={event => setType(event.target.value)}>
                {TYPES.map(value => <MenuItem key={value} value={value}>{t(`invoice-form-settings.types.${value}`)}</MenuItem>)}
            </TextField>
            {loading && <LinearProgress />}
            {message && <Alert severity={message.error ? 'error' : 'success'}>{t(`invoice-form-settings.${message.key}`)}</Alert>}
            {settings && <>
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                    {ACCOUNT_FIELDS.map(field => <SearchableList key={field} uri={getAccountsWithoutParentURL} disabled={saving}
                        isDefaultStyle={false} label={t(`invoice-form-settings.${field}`)}
                        value={accounts.find(account => account.code === settings[field]) || null}
                        childBy={account => `${account.code} ${account.name}`}
                        onChange={account => setField(field, account?.code || 0)} />)}
                </Stack>
                <TextField select size="small" disabled={saving} label={t('invoice-form-settings.rounding')}
                    value={settings.decimal_round_type || 1} onChange={event => setField('decimal_round_type', event.target.value)}>
                    {[1, 2, 3].map(value => <MenuItem key={value} value={value}>{t(`invoice-form-settings.rounding-modes.${value}`)}</MenuItem>)}
                </TextField>
                <TextField multiline minRows={2} disabled={saving} inputProps={{ maxLength: 500 }} value={settings.footer_message || ''}
                    label={t('invoice-form-settings.footer')} onChange={event => setField('footer_message', event.target.value)} />
                <Button type="submit" variant="contained" disabled={saving} sx={{ alignSelf: 'flex-start' }}>{t('invoice-form-settings.save')}</Button>
            </>}
        </Stack>
    </Paper>
}
