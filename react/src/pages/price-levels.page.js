import React, { useEffect, useState } from 'react'
import { Alert, Button, Checkbox, FormControlLabel, IconButton, LinearProgress, Paper, Table, TableBody, TableCell, TableContainer, TableHead, TableRow, TextField, Typography } from '@mui/material'
import DeleteIcon from '@mui/icons-material/Delete'
import useReq from '../utils/services/journals/useReq'
import useEnv from '../utils/useEnv'
import ProductLevelPrices from '../components/Product/ProductLevelPrices'
import Layout from '../components/Layout.component'
import phase1ErrorMessage from '../utils/phase1ErrorMessage'

const URL = 'price-levels'

export default function PriceLevelsPage() {
    const { t } = useEnv()
    const [req] = useReq()
    const [levels, setLevels] = useState([])
    const [form, setForm] = useState({ name: '', is_sale: true, is_purchase: false, is_default_sale: false, is_default_purchase: false, rounding: 0 })
    const [editing, setEditing] = useState(null)
    const [error, setError] = useState('')
    const [loading, setLoading] = useState(true)
    const [productID, setProductID] = useState('')
    const [selectedProductID, setSelectedProductID] = useState('')
    const load = () => {
        setLoading(true)
        setError('')
        return req(URL, 'get').then(response => setLevels(response.data || []))
            .catch(err => setError(phase1ErrorMessage(err, t, 'price-levels')))
            .finally(() => setLoading(false))
    }
    useEffect(() => { load() }, [])

    const reset = () => { setEditing(null); setForm({ name: '', is_sale: true, is_purchase: false, is_default_sale: false, is_default_purchase: false, rounding: 0 }); setError('') }
    const save = () => req(editing ? `${URL}/${editing}` : URL, editing ? 'put' : 'post', form)
        .then(() => { reset(); load() }).catch(err => setError(phase1ErrorMessage(err, t, 'price-levels')))
    const edit = level => { setEditing(level.id); setForm({ name: level.name, is_sale: level.is_sale, is_purchase: level.is_purchase, is_default_sale: level.is_default_sale, is_default_purchase: level.is_default_purchase, rounding: level.rounding || 0 }) }
    const remove = level => window.confirm(t('price-levels.delete-confirm', { name: level.name })) && req(`${URL}/${level.id}`, 'delete').then(load).catch(err => setError(phase1ErrorMessage(err, t, 'price-levels')))
    const toggle = key => event => setForm(current => ({ ...current, [key]: event.target.checked }))
    return <Layout><Paper sx={{ p: 2, mt: { xs: 10, sm: 10, md: 0 } }}>
        <Typography variant="h6" sx={{ mb: 2 }}>{t('price-levels.title')}</Typography>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, flexWrap: 'wrap' }}>
            <TextField size="small" label={t('price-levels.name')} value={form.name} onChange={event => setForm({ ...form, name: event.target.value })} />
            <FormControlLabel control={<Checkbox checked={form.is_sale} onChange={toggle('is_sale')} />} label={t('price-levels.sale')} />
            <FormControlLabel control={<Checkbox checked={form.is_purchase} onChange={toggle('is_purchase')} />} label={t('price-levels.purchase')} />
            {form.is_sale && <FormControlLabel control={<Checkbox checked={form.is_default_sale} onChange={toggle('is_default_sale')} />} label={t('price-levels.default-sale')} />}
            {form.is_purchase && <FormControlLabel control={<Checkbox checked={form.is_default_purchase} onChange={toggle('is_default_purchase')} />} label={t('price-levels.default-purchase')} />}
            <TextField size="small" type="number" label={t('price-levels.rounding')} value={form.rounding} onChange={event => setForm({ ...form, rounding: Number(event.target.value) })} sx={{ width: 120 }} />
            <Button variant="contained" onClick={save} disabled={!form.name.trim() || (!form.is_sale && !form.is_purchase)}>{editing ? t('price-levels.save') : t('price-levels.add')}</Button>
            {editing && <Button onClick={reset}>{t('price-levels.cancel')}</Button>}
        </div>
        {error && <Alert severity="error" sx={{ mt: 1 }} action={<Button color="inherit" size="small" onClick={load}>{t('phase1-ui.retry')}</Button>}>{error}</Alert>}
        {loading && <LinearProgress sx={{ mt: 1 }} />}
        <TableContainer sx={{ mt: 2, maxWidth: '100%', overflowX: 'auto' }}><Table size="small"><TableHead><TableRow>
            <TableCell>{t('price-levels.name')}</TableCell><TableCell>{t('price-levels.sale')}</TableCell><TableCell>{t('price-levels.purchase')}</TableCell><TableCell>{t('price-levels.default')}</TableCell><TableCell align="right">{t('price-levels.actions')}</TableCell>
        </TableRow></TableHead><TableBody>{!loading && !error && levels.length === 0 && <TableRow><TableCell colSpan={5}><Alert severity="info">{t('price-levels.empty')}</Alert></TableCell></TableRow>}{levels.map(level => <TableRow key={level.id}>
            <TableCell>{level.name}</TableCell><TableCell>{level.is_sale ? '✓' : '—'}</TableCell><TableCell>{level.is_purchase ? '✓' : '—'}</TableCell><TableCell>{[level.is_default_sale && t('price-levels.sale'), level.is_default_purchase && t('price-levels.purchase')].filter(Boolean).join('، ') || '—'}</TableCell>
            <TableCell align="right"><Button onClick={() => edit(level)}>{t('price-levels.edit')}</Button><IconButton aria-label={t('price-levels.delete')} onClick={() => remove(level)}><DeleteIcon /></IconButton></TableCell>
        </TableRow>)}</TableBody></Table></TableContainer>
        <Typography variant="subtitle1" sx={{ mt: 3, mb: 1 }}>{t('price-levels.product-prices')}</Typography>
        <div style={{ display: 'flex', gap: 12, marginBottom: 12 }}>
            <TextField size="small" type="number" label={t('price-levels.product-id')} value={productID} onChange={event => { setProductID(event.target.value); setSelectedProductID('') }} />
            <Button onClick={() => setSelectedProductID(productID)} disabled={!productID}>{t('price-levels.load')}</Button>
        </div>
        {selectedProductID && <ProductLevelPrices key={selectedProductID} productID={selectedProductID} />}
    </Paper></Layout>
}
