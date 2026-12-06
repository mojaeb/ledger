import React, { useEffect, useState } from 'react'
import { Alert, Button, LinearProgress, Table, TableBody, TableCell, TableContainer, TableHead, TableRow, TextField } from '@mui/material'
import useEnv from '../../utils/useEnv'
import useReq from '../../utils/services/journals/useReq'
import phase1ErrorMessage from '../../utils/phase1ErrorMessage'

const fields = ['price', 'big_unit_price', 'min_price', 'max_price']
export default function ProductLevelPrices({ productID }) {
    const { t } = useEnv()
    const [req] = useReq()
    const [levels, setLevels] = useState([])
    const [prices, setPrices] = useState({})
    const [loading, setLoading] = useState(true)
    const [saving, setSaving] = useState(false)
    const [saved, setSaved] = useState(false)
    const [error, setError] = useState('')
    const url = `products/${productID}/prices`

    useEffect(() => {
        let active = true
        Promise.all([req('price-levels'), req(url)]).then(([levelsResponse, pricesResponse]) => {
            if (!active) return
            setLevels((levelsResponse.data || []).filter(level => level.is_sale))
            setPrices(Object.fromEntries((pricesResponse.data || []).map(price => [price.price_level_id, price])))
        }).catch(error => {
            if (active) setError(phase1ErrorMessage(error, t, 'price-levels'))
        }).finally(() => {
            if (active) setLoading(false)
        })
        return () => { active = false }
    }, [url])

    const save = async event => {
        event.preventDefault()
        const rows = levels.map(({ id }) => ({
            price_level_id: id,
            ...Object.fromEntries(fields.map(field => [field, prices[id]?.[field] ?? ''])),
        })).filter(row => fields.some(field => row[field] !== ''))
        setSaving(true)
        setError('')
        setSaved(false)
        try {
            await req(url, 'put', rows.map(row => ({
                price_level_id: row.price_level_id,
                ...Object.fromEntries(fields.map(field => [field, Number(row[field])])),
            })))
            setSaved(true)
        } catch (error) {
            setError(phase1ErrorMessage(error, t, 'price-levels'))
        } finally {
            setSaving(false)
        }
    }

    if (loading) return <LinearProgress />

    return <form onSubmit={save}>
        {error && <Alert severity="error">{error}</Alert>}
        {saved && <Alert severity="success">{t('price-levels.prices-saved')}</Alert>}
        {!error && !levels.length && <Alert severity="info">{t('price-levels.no-sale-levels')}</Alert>}
        {!!levels.length && <>
            <TableContainer>
                <Table size="small">
                    <TableHead><TableRow>
                        <TableCell>{t('price-levels.name')}</TableCell>
                        {fields.map(field => <TableCell key={field}>{t(`price-levels.${field.replaceAll('_', '-')}`)}</TableCell>)}
                    </TableRow></TableHead>
                    <TableBody>{levels.map(level => <TableRow key={level.id}>
                        <TableCell>{level.name}</TableCell>
                        {fields.map(field => <TableCell key={field}>
                            <TextField
                                type="number" size="small" sx={{ minWidth: 100 }}
                                inputProps={{ min: 0, step: 'any', 'aria-label': `${level.name} ${t(`price-levels.${field.replaceAll('_', '-')}`)}` }}
                                value={prices[level.id]?.[field] ?? ''}
                                disabled={saving}
                                onChange={event => {
                                    const value = event.target.value
                                    setSaved(false)
                                    setPrices(current => ({ ...current, [level.id]: { ...current[level.id], [field]: value } }))
                                }}
                            />
                        </TableCell>)}
                    </TableRow>)}</TableBody>
                </Table>
            </TableContainer>
            <Button sx={{ mt: 2 }} type="submit" variant="contained" disabled={saving}>{t('price-levels.save-prices')}</Button>
        </>}
    </form>
}
