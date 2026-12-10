import React, { useCallback, useEffect, useState } from 'react'
import { useHistory } from 'react-router-dom'
import {
    Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, LinearProgress, MenuItem,
    Paper, Stack, Table, TableBody, TableCell, TableContainer, TableHead, TableRow, TextField, Typography,
} from '@mui/material'
import Layout from '../components/Layout.component'
import ProductSearch from '../components/inventory/ProductAndServiceFullSearchModal'
import SearchableList from '../components/searchableList.component'
import useEnv from '../utils/useEnv'
import useReq from '../utils/services/journals/useReq'
import { getExtraAccountByTypeURL, getWarehousesURL } from '../utils/urls'

const TYPES = ['sale', 'purchase']
const STATUSES = ['new', 'in_progress', 'partially_delivered', 'completed', 'canceled']
const newOrder = type => ({ type, person: null, warehouse: null, ref_number: '', description: '', lines: [] })
const canEdit = order => !order.id || ['new', 'in_progress'].includes(order.status) &&
    order.lines.every(line => !line.converted_quantity)

export default function OrdersPage() {
    const { t, bookId } = useEnv()
    return <OrdersForBook key={bookId} bookId={bookId} t={t} />
}

function OrdersForBook({ t, bookId }) {
    const history = useHistory()
    const [req] = useReq()
    const [type, setType] = useState('')
    const [status, setStatus] = useState('')
    const [orders, setOrders] = useState([])
    const [editor, setEditor] = useState(null)
    const [pickingProduct, setPickingProduct] = useState(false)
    const [conversion, setConversion] = useState(null)
    const [loading, setLoading] = useState(false)
    const [busy, setBusy] = useState(false)
    const [error, setError] = useState('')
    const [refresh, setRefresh] = useState(0)
    const endpoint = useCallback((path = '', filters = {}) => {
        return `orders${path}?${new URLSearchParams({ bookId, ...filters })}`
    }, [bookId])

    useEffect(() => {
        if (!bookId) return
        let current = true
        setOrders([])
        setError('')
        setLoading(true)
        req(endpoint('', { type, status })).then(({ data }) => {
            if (current) setOrders(data || [])
        }).catch(() => {
            if (current) setError('orders.load-error')
        }).finally(() => {
            if (current) setLoading(false)
        })
        return () => { current = false }
    }, [bookId, endpoint, req, refresh, status, type])

    const setField = (field, value) => setEditor(form => ({ ...form, [field]: value }))
    const setLine = (index, field, value) => setEditor(form => ({
        ...form, lines: form.lines.map((line, position) => position === index ? { ...line, [field]: value } : line),
    }))
    const removeLine = index => setEditor(form => ({
        ...form, lines: form.lines.filter((_, position) => position !== index),
    }))
    const addLine = product => {
        setEditor(form => ({
            ...form,
            lines: [...form.lines, {
                product_id: product.id,
                unit_id: product.unit_id,
                description: product.title,
                quantity: 1,
                unit_price: (form.type === 'purchase' ? product.unit_price : product.sale_unit_price || product.unit_price) || 0,
                discount_amount: 0,
            }],
        }))
        setPickingProduct(false)
    }

    const run = async action => {
        setBusy(true)
        setError('')
        try {
            await action()
        } catch (err) {
            setError(err.response?.status === 409 ? 'orders.conflict' : 'orders.save-error')
        } finally {
            setBusy(false)
        }
    }
    const closeEditor = () => {
        setEditor(null)
        setConversion(null)
        setError('')
    }
    const openOrder = id => run(async () => {
        const { data } = await req(endpoint(`/${id}`))
        setEditor(data)
    })
    const save = event => {
        event.preventDefault()
        return run(async () => {
            await req(endpoint(editor.id ? `/${editor.id}` : ''), editor.id ? 'put' : 'post', {
                version: editor.version,
                type: editor.type,
                status: editor.status,
                person_id: editor.person?.id,
                warehouse_id: editor.warehouse?.id || editor.warehouse_id || 0,
                date_time: editor.date_time || new Date().toISOString(),
                due_date: editor.due_date,
                price_level_id: editor.price_level_id,
                visitor_id: editor.visitor_id,
                ref_number: editor.ref_number,
                description: editor.description,
                lines: editor.lines.map(line => ({
                    product_id: line.product_id,
                    unit_id: line.unit_id,
                    description: line.description,
                    quantity: Number(line.quantity),
                    unit_price: Number(line.unit_price),
                    discount_amount: Number(line.discount_amount),
                })),
            })
            closeEditor()
            setRefresh(value => value + 1)
        })
    }
    const cancelOrder = () => {
        if (!window.confirm(t('orders.cancel-confirm'))) return
        return run(async () => {
            await req(endpoint(`/${editor.id}/cancel`), 'post', { version: editor.version })
            closeEditor()
            setRefresh(value => value + 1)
        })
    }
    const remaining = line => Math.max(0, line.quantity - (line.converted_quantity || 0))
    const beginConversion = () => setConversion(editor.lines.map(remaining))
    const draftInvoice = () => run(async () => {
        const quantities = conversion.map(Number)
        const { data: draft } = await req(endpoint(`/${editor.id}/convert-to-invoice`), 'post', { quantities })
        draft.date_time = new Date().toISOString()
        draft.order_conversion = { order_id: editor.id, version: editor.version, quantities }
        draft.lines = draft.lines.map(line => ({
            ...line,
            unit: line.product?.unit?.id === line.unit_id ? line.product.unit : { id: line.unit_id },
            meta: { taxes: line.product?.taxes || [] },
        }))
        history.push(`/panel/invoice/${editor.type}`, { invoiceDraft: draft })
    })

    const editable = editor && canEdit(editor)
    return <Layout>
        <Paper sx={{ p: 2, mt: { xs: 10, md: 0 } }}>
            <Stack direction="row" gap={1.5} flexWrap="wrap" alignItems="center">
                <Typography variant="h6" sx={{ mr: 'auto' }}>{t('orders.title')}</Typography>
                <TextField select size="small" label={t('orders.type')} value={type} onChange={event => setType(event.target.value)} sx={{ minWidth: 130 }}>
                    <MenuItem value="">{t('orders.all')}</MenuItem>
                    {TYPES.map(value => <MenuItem key={value} value={value}>{t(`orders.types.${value}`)}</MenuItem>)}
                </TextField>
                <TextField select size="small" label={t('orders.status')} value={status} onChange={event => setStatus(event.target.value)} sx={{ minWidth: 145 }}>
                    <MenuItem value="">{t('orders.all')}</MenuItem>
                    {STATUSES.map(value => <MenuItem key={value} value={value}>{t(`orders.statuses.${value}`)}</MenuItem>)}
                </TextField>
                <Button variant="contained" disabled={!bookId || busy} onClick={() => setEditor(newOrder(type || 'sale'))}>{t('orders.add')}</Button>
            </Stack>
            {error && !editor && <Alert severity="error" action={<Button onClick={() => setRefresh(value => value + 1)}>{t('phase1-ui.retry')}</Button>}>{t(error)}</Alert>}
            {loading && <LinearProgress sx={{ my: 1 }} />}
            <TableContainer sx={{ mt: 2 }}>
                <Table size="small">
                    <TableHead><TableRow>{['serial', 'type', 'person', 'status', 'amount'].map(key => <TableCell key={key}>{t(`orders.${key}`)}</TableCell>)}<TableCell /></TableRow></TableHead>
                    <TableBody>
                        {!loading && !error && !orders.length && <TableRow><TableCell colSpan={6}>{t('orders.empty')}</TableCell></TableRow>}
                        {orders.map(order => <TableRow key={order.id}>
                            <TableCell>{order.serial}</TableCell>
                            <TableCell>{t(`orders.types.${order.type}`)}</TableCell>
                            <TableCell>{order.person?.name || '—'}</TableCell>
                            <TableCell>{t(`orders.statuses.${order.status}`)}</TableCell>
                            <TableCell>{order.amount?.toLocaleString()}</TableCell>
                            <TableCell><Button disabled={busy} onClick={() => openOrder(order.id)}>{t('orders.details')}</Button></TableCell>
                        </TableRow>)}
                    </TableBody>
                </Table>
            </TableContainer>
        </Paper>
        {editor && <Dialog open fullWidth maxWidth="md" onClose={busy ? undefined : closeEditor}>
            <form onSubmit={save}>
                <DialogTitle>{editor.id ? t('orders.details') : t('orders.add')}</DialogTitle>
                <DialogContent dividers>
                    {error && <Alert severity="error" sx={{ mb: 2 }}>{t(error)}</Alert>}
                    <Stack direction={{ xs: 'column', sm: 'row' }} gap={2}>
                        <TextField select size="small" fullWidth disabled={busy || Boolean(editor.id) || Boolean(editor.lines.length)} label={t('orders.type')} value={editor.type} onChange={event => setField('type', event.target.value)}>
                            {TYPES.map(value => <MenuItem key={value} value={value}>{t(`orders.types.${value}`)}</MenuItem>)}
                        </TextField>
                        <SearchableList cursorPagination uri={getExtraAccountByTypeURL} linkParams="person" isDefaultStyle={false}
                            disabled={!editable || busy} value={editor.person} onChange={value => setField('person', value?.id ? value : null)} label={t('orders.person')} />
                        <SearchableList uri={() => getWarehousesURL} isDefaultStyle={false} disabled={!editable || busy}
                            value={editor.warehouse || (editor.warehouse_id ? { name: String(editor.warehouse_id) } : null)} onChange={value => setEditor(form => ({
                                ...form, warehouse: value?.id ? value : null, warehouse_id: value?.id || 0,
                            }))} label={t('orders.warehouse')} />
                        {editor.id && <TextField select size="small" fullWidth disabled={!editable || busy} label={t('orders.status')}
                            value={editor.status} onChange={event => setField('status', event.target.value)}>
                            {(editable ? STATUSES.slice(0, 2) : [editor.status]).map(value =>
                                <MenuItem key={value} value={value}>{t(`orders.statuses.${value}`)}</MenuItem>)}
                        </TextField>}
                    </Stack>
                    <Stack direction={{ xs: 'column', sm: 'row' }} gap={2} sx={{ my: 2 }}>
                        {['ref_number', 'description'].map(field => <TextField key={field} size="small" fullWidth disabled={!editable || busy}
                            value={editor[field] || ''} label={t(`orders.${field}`)} onChange={event => setField(field, event.target.value)} />)}
                    </Stack>
                    <TableContainer><Table size="small">
                        <TableHead><TableRow>{['product', 'quantity', 'unit_price', 'discount_amount', 'converted'].map(key => <TableCell key={key}>{t(`orders.${key}`)}</TableCell>)}<TableCell /></TableRow></TableHead>
                        <TableBody>{editor.lines.map((line, index) => <TableRow key={line.id || index}>
                            <TableCell>{line.product?.title || line.description || line.product_id}</TableCell>
                            {['quantity', 'unit_price', 'discount_amount'].map(field => <TableCell key={field}>
                                <TextField required size="small" type="number" disabled={!editable || busy} value={line[field]}
                                    inputProps={{ min: field === 'quantity' ? 0.000001 : 0, step: 'any', 'aria-label': t(`orders.${field}`) }}
                                    onChange={event => setLine(index, field, event.target.value)} sx={{ minWidth: 90 }} />
                            </TableCell>)}
                            <TableCell>{line.converted_quantity || 0}</TableCell>
                            <TableCell>{editable && <Button disabled={busy} onClick={() => removeLine(index)}>{t('orders.remove')}</Button>}</TableCell>
                        </TableRow>)}</TableBody>
                    </Table></TableContainer>
                    {editable && <Button disabled={busy} onClick={() => setPickingProduct(true)}>{t('orders.add-product')}</Button>}
                    {conversion && <Stack spacing={1} sx={{ mt: 2 }}>
                        {editor.lines.map((line, index) => <TextField key={line.id} size="small" type="number" disabled={busy || !remaining(line)}
                            label={line.product?.title || line.description || line.product_id}
                            helperText={t('orders.remaining', { quantity: remaining(line) })}
                            value={conversion[index]} inputProps={{ min: 0, max: remaining(line), step: 'any' }}
                            onChange={event => setConversion(values => values.map((value, position) => position === index ? event.target.value : value))} />)}
                    </Stack>}
                </DialogContent>
                <DialogActions>
                    <Button disabled={busy} onClick={closeEditor}>{t('orders.close')}</Button>
                    {editor.id && !['completed', 'canceled'].includes(editor.status) &&
                        <Button color="error" disabled={busy} onClick={cancelOrder}>{t('orders.cancel-order')}</Button>}
                    {editor.id && !['completed', 'canceled'].includes(editor.status) && (conversion ?
                        <Button disabled={busy || !conversion.some(value => Number(value) > 0) ||
                            conversion.some((value, index) => Number(value) < 0 || Number(value) > remaining(editor.lines[index]))}
                            onClick={draftInvoice}>{t('orders.open-invoice')}</Button> :
                        <Button disabled={busy} onClick={beginConversion}>{t('orders.convert')}</Button>)}
                    {editable && <Button variant="contained" type="submit" disabled={busy || !editor.person?.id || !editor.lines.length}>{t('orders.save')}</Button>}
                </DialogActions>
            </form>
        </Dialog>}
        <ProductSearch open={pickingProduct} onClose={() => setPickingProduct(false)} onChange={addLine} excludeServices={false} />
    </Layout>
}
