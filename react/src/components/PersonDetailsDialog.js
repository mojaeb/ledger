import React, { useEffect, useState } from 'react'
import {
    Button, Checkbox, Dialog, DialogActions, DialogContent, DialogTitle,
    FormControlLabel, Grid, IconButton, TextField, Typography,
} from '@mui/material'
import DeleteIcon from '@mui/icons-material/Delete'
import AddIcon from '@mui/icons-material/Add'
import useEnv from '../utils/useEnv'
import useReq from '../utils/services/journals/useReq'

const emptyDetails = { roles: [], addresses: [], bank_accounts: [] }
const roleOptions = ['customer', 'supplier', 'intermediary', 'employee']
const emptyAddress = { kind: '', title: '', province: '', city: '', county: '', address: '', postal_code: '', phone_number: '' }
const emptyBankAccount = { bank_name: '', branch: '', account_type: '', account_number: '', sheba: '', card_number: '', pos_terminal: '' }

export default function PersonDetailsDialog({ open, personID, onClose }) {
    const { t } = useEnv()
    const [req] = useReq()
    const [details, setDetails] = useState(emptyDetails)
    const [error, setError] = useState('')
    const [saving, setSaving] = useState(false)
    useEffect(() => {
        if (!open || !personID) return
        setError('')
        req(`extra-accounts/${personID}/details`, 'get')
            .then(response => setDetails({ ...emptyDetails, ...response.data }))
            .catch(err => setError(err.response?.data?.message || err.message))
    }, [open, personID])

    const toggleRole = role => event => setDetails(current => ({
        ...current,
        roles: event.target.checked
            ? [...current.roles, { role }]
            : current.roles.filter(item => item.role !== role),
    }))
    const setRow = (collection, index, key, value) => setDetails(current => ({
        ...current,
        [collection]: current[collection].map((row, rowIndex) => rowIndex === index ? { ...row, [key]: value } : row),
    }))
    const removeRow = (collection, index) => setDetails(current => ({ ...current, [collection]: current[collection].filter((_, i) => i !== index) }))
    const save = () => {
        setSaving(true)
        req(`extra-accounts/${personID}/details`, 'put', details)
            .then(response => { setDetails({ ...emptyDetails, ...response.data }); setError(''); onClose() })
            .catch(err => setError(err.response?.data?.message || err.message))
            .finally(() => setSaving(false))
    }
    const selectedRoles = new Set(details.roles.map(item => item.role))

    return <Dialog open={open} onClose={onClose} fullWidth maxWidth="md">
        <DialogTitle>{t('person-details.title')}</DialogTitle>
        <DialogContent dividers>
            <Typography variant="subtitle1" sx={{ mb: 1 }}>{t('person-details.roles')}</Typography>
            <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap', marginBottom: 20 }}>
                {roleOptions.map(role => <FormControlLabel key={role} control={<Checkbox checked={selectedRoles.has(role)} onChange={toggleRole(role)} />} label={t(`person-details.role-options.${role}`)} />)}
            </div>

            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <Typography variant="subtitle1">{t('person-details.addresses')}</Typography>
                <Button startIcon={<AddIcon />} onClick={() => setDetails(current => ({ ...current, addresses: [...current.addresses, { ...emptyAddress }] }))}>{t('person-details.add-address')}</Button>
            </div>
            {details.addresses.map((address, index) => <Grid container spacing={1} key={address.id || `address-${index}`} sx={{ mb: 1 }}>
                {Object.keys(emptyAddress).map(key => <Grid item xs={12} sm={key === 'address' ? 12 : 6} md={key === 'address' ? 12 : 3} key={key}>
                    <TextField fullWidth size="small" multiline={key === 'address'} label={t(`person-details.fields.${key}`)} value={address[key] || ''} onChange={event => setRow('addresses', index, key, event.target.value)} />
                </Grid>)}
                <Grid item xs={12}><IconButton aria-label={t('person-details.remove')} onClick={() => removeRow('addresses', index)}><DeleteIcon /></IconButton></Grid>
            </Grid>)}

            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 20 }}>
                <Typography variant="subtitle1">{t('person-details.bank-accounts')}</Typography>
                <Button startIcon={<AddIcon />} onClick={() => setDetails(current => ({ ...current, bank_accounts: [...current.bank_accounts, { ...emptyBankAccount }] }))}>{t('person-details.add-bank')}</Button>
            </div>
            {details.bank_accounts.map((account, index) => <Grid container spacing={1} key={account.id || `bank-${index}`} sx={{ mb: 1 }}>
                {Object.keys(emptyBankAccount).map(key => <Grid item xs={12} sm={6} md={3} key={key}>
                    <TextField fullWidth size="small" label={t(`person-details.fields.${key}`)} value={account[key] || ''} onChange={event => setRow('bank_accounts', index, key, event.target.value)} />
                </Grid>)}
                <Grid item xs={12}><IconButton aria-label={t('person-details.remove')} onClick={() => removeRow('bank_accounts', index)}><DeleteIcon /></IconButton></Grid>
            </Grid>)}
            {error && <Typography color="error" sx={{ mt: 2 }}>{error}</Typography>}
        </DialogContent>
        <DialogActions>
            <Button onClick={onClose}>{t('person-details.cancel')}</Button>
            <Button variant="contained" onClick={save} disabled={saving}>{t('person-details.save')}</Button>
        </DialogActions>
    </Dialog>
}
