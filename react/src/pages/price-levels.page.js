import React, { useEffect, useState } from 'react'
import { Button, Checkbox, FormControlLabel, IconButton, Paper, Table, TableBody, TableCell, TableHead, TableRow, TextField, Typography } from '@mui/material'
import DeleteIcon from '@mui/icons-material/Delete'
import useReq from '../utils/services/journals/useReq'
import useEnv from '../utils/useEnv'

const URL = 'price-levels'

export default function PriceLevelsPage() {
    const { t } = useEnv()
    const [req] = useReq()
    const [levels, setLevels] = useState([])
    const [form, setForm] = useState({ name: '', is_sale: true, is_purchase: false, is_default_sale: false, is_default_purchase: false, rounding: 0 })
    const [editing, setEditing] = useState(null)
    const [error, setError] = useState('')
    const [productID, setProductID] = useState('')
    const [productPrices, setProductPrices] = useState([])
    const load = () => req(URL, 'get').then(response => setLevels(response.data || []))
    useEffect(() => { load() }, [])

    const reset = () => { setEditing(null); setForm({ name: '', is_sale: true, is_purchase: false, is_default_sale: false, is_default_purchase: false, rounding: 0 }); setError('') }
    const save = () => req(editing ? `${URL}/${editing}` : URL, editing ? 'put' : 'post', form)
        .then(() => { reset(); load() }).catch(err => setError(err.response?.data?.error || err.message))
    const edit = level => { setEditing(level.id); setForm({ name: level.name, is_sale: level.is_sale, is_purchase: level.is_purchase, is_default_sale: level.is_default_sale, is_default_purchase: level.is_default_purchase, rounding: level.rounding || 0 }) }
    const remove = level => window.confirm(t('price-levels.delete-confirm', { name: level.name })) && req(`${URL}/${level.id}`, 'delete').then(load).catch(err => setError(err.response?.data?.error || err.message))
    const toggle = key => event => setForm(current => ({ ...current, [key]: event.target.checked }))
    const loadProductPrices = () => {
        if (!productID) return
        req(`products/${productID}/prices`, 'get').then(response => {
            const existing = new Map((response.data || []).map(price => [price.price_level_id, price]))
            setProductPrices(levels.filter(level => level.is_sale).map(level => ({
                ...(existing.get(level.id) || {}),
                price_level_id: level.id,
                price: existing.get(level.id)?.price || '',
                big_unit_price: existing.get(level.id)?.big_unit_price || '',
                min_price: existing.get(level.id)?.min_price || '',
                max_price: existing.get(level.id)?.max_price || '',
            })))
            setError('')
        }).catch(err => setError(err.response?.data?.error || err.message))
    }
    const updateProductPrice = (index, key, value) => setProductPrices(current => current.map((row, i) => i === index ? { ...row, [key]: value } : row))
    const saveProductPrices = () => req(`products/${productID}/prices`, 'put', productPrices.map(row => ({
        price_level_id: Number(row.price_level_id),
        price: Number(row.price) || 0,
        big_unit_price: Number(row.big_unit_price) || 0,
        min_price: Number(row.min_price) || 0,
        max_price: Number(row.max_price) || 0,
    }))).then(loadProductPrices).catch(err => setError(err.response?.data?.error || err.message))

    return <Paper sx={{ p: 2 }}>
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
        {error && <Typography color="error" sx={{ mt: 1 }}>{error}</Typography>}
        <Table size="small" sx={{ mt: 2 }}><TableHead><TableRow>
            <TableCell>{t('price-levels.name')}</TableCell><TableCell>{t('price-levels.sale')}</TableCell><TableCell>{t('price-levels.purchase')}</TableCell><TableCell>{t('price-levels.default')}</TableCell><TableCell align="right">{t('price-levels.actions')}</TableCell>
        </TableRow></TableHead><TableBody>{levels.map(level => <TableRow key={level.id}>
            <TableCell>{level.name}</TableCell><TableCell>{level.is_sale ? '✓' : '—'}</TableCell><TableCell>{level.is_purchase ? '✓' : '—'}</TableCell><TableCell>{[level.is_default_sale && t('price-levels.sale'), level.is_default_purchase && t('price-levels.purchase')].filter(Boolean).join('، ') || '—'}</TableCell>
            <TableCell align="right"><Button onClick={() => edit(level)}>{t('price-levels.edit')}</Button><IconButton aria-label={t('price-levels.delete')} onClick={() => remove(level)}><DeleteIcon /></IconButton></TableCell>
        </TableRow>)}</TableBody></Table>
        <Typography variant="subtitle1" sx={{ mt: 3, mb: 1 }}>{t('price-levels.product-prices')}</Typography>
        <div style={{ display: 'flex', gap: 12, marginBottom: 12 }}>
            <TextField size="small" type="number" label={t('price-levels.product-id')} value={productID} onChange={event => setProductID(event.target.value)} />
            <Button onClick={loadProductPrices} disabled={!productID}>{t('price-levels.load')}</Button>
            <Button variant="contained" onClick={saveProductPrices} disabled={!productID || !productPrices.length}>{t('price-levels.save-prices')}</Button>
        </div>
        <Table size="small"><TableHead><TableRow>
            <TableCell>{t('price-levels.name')}</TableCell><TableCell>{t('price-levels.price')}</TableCell><TableCell>{t('price-levels.big-unit-price')}</TableCell><TableCell>{t('price-levels.min-price')}</TableCell><TableCell>{t('price-levels.max-price')}</TableCell>
        </TableRow></TableHead><TableBody>{productPrices.map((row, index) => <TableRow key={row.price_level_id}>
            <TableCell>{levels.find(level => level.id === row.price_level_id)?.name}</TableCell>
            {['price', 'big_unit_price', 'min_price', 'max_price'].map(key => <TableCell key={key}><TextField type="number" size="small" value={row[key]} onChange={event => updateProductPrice(index, key, event.target.value)} /></TableCell>)}
        </TableRow>)}</TableBody></Table>
    </Paper>
}
