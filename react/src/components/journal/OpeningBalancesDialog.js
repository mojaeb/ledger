import React, { useEffect, useState } from 'react'
import {
    Alert, Autocomplete, Button, Dialog, DialogActions, DialogContent, DialogTitle,
    MenuItem, Stack, TextField, Typography,
} from '@mui/material'
import useReq from '../../utils/services/journals/useReq'
import { getAccountsWithoutParentURL, getExtraAccountByTypeURL, getTenantSettingsURL, getWarehousesURL } from '../../utils/urls'

const categories = {
    person: 'شخص',
    cash: 'صندوق',
    bank: 'بانک',
    inventory: 'موجودی کالا',
}
const permanentTypes = ['Asset', 'Liability', 'Equity']
const accountLabel = account => `${account.code} — ${account.name}`
const emptyRow = id => ({
    id, category: 'person', amount: '', side: 'debit', account: null, extra: null,
    product: null, warehouse: null, quantity: '', unitCost: '',
})
const rowAmount = row => row.category === 'inventory'
    ? Math.round(Number(row.quantity) * Number(row.unitCost))
    : Number(row.amount)

export default function OpeningBalancesDialog({ onClose, onApply }) {
    const [req] = useReq()
    const [accounts, setAccounts] = useState([])
    const [details, setDetails] = useState({})
    const [inventory, setInventory] = useState(null)
    const [inventoryError, setInventoryError] = useState('')
    const [rows, setRows] = useState([emptyRow(1)])
    const [equity, setEquity] = useState(null)
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState('')

    useEffect(() => {
        let active = true
        Promise.all([
            req(getAccountsWithoutParentURL()),
            ...['person', 'cash', 'bank'].map(type => req(getExtraAccountByTypeURL(type))),
        ]).then(([accountsResponse, people, cash, banks]) => {
            if (!active) return
            setAccounts((accountsResponse.data.data || []).filter(account =>
                !account.has_children && permanentTypes.includes(account.type)))
            setDetails({ person: people.data.data || [], cash: cash.data.data || [], bank: banks.data.data || [] })
        }).catch(err => {
            if (active) setError(err.response?.data?.message || 'اطلاعات حساب‌ها دریافت نشد.')
        }).finally(() => {
            if (active) setLoading(false)
        })
        return () => { active = false }
    }, [])

    useEffect(() => {
        if (loading || error) return
        let active = true
        Promise.all([req('products/fast-search?exclude_services=true'), req(getWarehousesURL), req(getTenantSettingsURL)])
            .then(([products, warehouses, settings]) => {
                if (!active) return
                const account = accounts.find(item => item.code === settings.data.data?.inventory_account_code)
                if (!account) {
                    setInventoryError('حساب معین موجودی کالا را در تنظیمات حسابداری تعیین کنید.')
                    return
                }
                setInventory({
                    account,
                    products: (products.data.data || []).filter(product => product.extra_account_id),
                    warehouses: warehouses.data.data || [],
                })
            })
            .catch(() => { if (active) setInventoryError('اطلاعات ثبت موجودی دریافت نشد.') })
        return () => { active = false }
    }, [loading, error, accounts])

    const changeRow = (id, patch) => setRows(current =>
        current.map(row => row.id === id ? { ...row, ...patch } : row))
    const totals = rows.reduce((sum, row) => {
        sum[row.side] += rowAmount(row) || 0
        return sum
    }, { debit: 0, credit: 0 })
    const difference = totals.debit - totals.credit
    const valid = rows.every(row => (row.category === 'inventory'
        ? inventory && row.product && row.warehouse && Number(row.quantity) > 0 && Number(row.unitCost) > 0
        : row.account && row.extra) && Number.isSafeInteger(rowAmount(row)) && rowAmount(row) > 0) &&
        Number.isSafeInteger(totals.debit) && Number.isSafeInteger(totals.credit) &&
        (difference === 0 || equity)

    const apply = () => {
        const lines = rows.map(row => row.category === 'inventory' ? {
            account: inventory.account,
            extra: { id: row.product.extra_account_id, name: row.product.title, code: row.product.code },
            debit: rowAmount(row),
            credit: 0,
            memo: `${row.product.title} — ${row.warehouse.name}`,
            meta: {
                inventory: {
                    warehouse_id: row.warehouse.id,
                    quantity: Number(row.quantity),
                    unit_cost_amount: Number(row.unitCost),
                },
            },
        } : {
            account: row.account,
            extra: row.extra,
            debit: row.side === 'debit' ? Number(row.amount) : 0,
            credit: row.side === 'credit' ? Number(row.amount) : 0,
            memo: categories[row.category],
        })
        if (difference) {
            lines.push({
                account: equity,
                debit: Math.max(-difference, 0),
                credit: Math.max(difference, 0),
                memo: 'سرمایهٔ اول دوره',
            })
        }
        onApply(lines)
    }

    return (
        <Dialog open onClose={onClose} fullWidth maxWidth="md">
            <DialogTitle>مانده‌های اول دوره</DialogTitle>
            <DialogContent>
                <Stack spacing={2} sx={{ pt: 1 }}>
                    {loading && <Typography>در حال دریافت حساب‌ها…</Typography>}
                    {error && <Alert severity="error">{error}</Alert>}
                    {rows.some(row => row.category === 'inventory') && inventoryError && <Alert severity="error">{inventoryError}</Alert>}
                    {rows.map(row => (
                        <Stack key={row.id} direction={{ xs: 'column', md: 'row' }} spacing={1}>
                            <TextField select size="small" label="نوع مانده" value={row.category}
                                sx={{ minWidth: 140 }} onChange={event => changeRow(row.id, {
                                    ...emptyRow(row.id), category: event.target.value,
                                })}>
                                {Object.entries(categories).map(([key, label]) => <MenuItem key={key} value={key}>{label}</MenuItem>)}
                            </TextField>
                            {row.category === 'inventory' ? <>
                                <Autocomplete size="small" fullWidth disabled={!inventory} options={inventory?.products || []}
                                    value={row.product} getOptionLabel={product => `${product.code} — ${product.title}`}
                                    onChange={(_, product) => changeRow(row.id, { product })}
                                    renderInput={params => <TextField {...params} label="کالا" />} />
                                <Autocomplete size="small" fullWidth disabled={!inventory} options={inventory?.warehouses || []}
                                    value={row.warehouse} getOptionLabel={warehouse => warehouse.name}
                                    onChange={(_, warehouse) => changeRow(row.id, { warehouse })}
                                    renderInput={params => <TextField {...params} label="انبار" />} />
                                <TextField size="small" type="number" label="تعداد در واحد کالا" value={row.quantity}
                                    inputProps={{ min: 0, step: 'any' }} sx={{ minWidth: 120 }}
                                    onChange={event => changeRow(row.id, { quantity: event.target.value })} />
                                <TextField size="small" type="number" label="بهای واحد" value={row.unitCost}
                                    inputProps={{ min: 0, step: 'any' }} sx={{ minWidth: 120 }}
                                    onChange={event => changeRow(row.id, { unitCost: event.target.value })} />
                            </> : <>
                            <Autocomplete size="small" fullWidth disabled={loading} options={accounts.filter(account =>
                                account.type === (row.side === 'credit' ? 'Liability' : 'Asset'))}
                                value={row.account} getOptionLabel={accountLabel}
                                onChange={(_, account) => changeRow(row.id, { account })}
                                renderInput={params => <TextField {...params} label="حساب معین" />} />
                            <Autocomplete size="small" fullWidth disabled={loading}
                                options={details[row.category] || []} value={row.extra} getOptionLabel={accountLabel}
                                onChange={(_, extra) => changeRow(row.id, { extra })}
                                renderInput={params => <TextField {...params} label={categories[row.category]} />} />
                            <TextField size="small" type="number" label="مبلغ" value={row.amount}
                                inputProps={{ min: 1, step: 1 }} sx={{ minWidth: 110 }}
                                onChange={event => changeRow(row.id, { amount: event.target.value })} />
                            </>}
                            {row.category === 'person' && <TextField select size="small" label="مانده"
                                value={row.side} sx={{ minWidth: 120 }}
                                onChange={event => changeRow(row.id, { side: event.target.value, account: null })}>
                                <MenuItem value="debit">بدهکار</MenuItem>
                                <MenuItem value="credit">بستانکار</MenuItem>
                            </TextField>}
                            <Button disabled={rows.length === 1} onClick={() => setRows(current =>
                                current.filter(item => item.id !== row.id))}>حذف</Button>
                        </Stack>
                    ))}
                    <Button sx={{ alignSelf: 'flex-start' }} onClick={() => setRows(current =>
                        [...current, emptyRow(current.at(-1).id + 1)])}>افزودن ردیف</Button>
                    <Typography>بدهکار: {totals.debit.toLocaleString('fa-IR')} · بستانکار: {totals.credit.toLocaleString('fa-IR')}</Typography>
                    {difference !== 0 && <Autocomplete size="small" options={accounts.filter(account => account.type === 'Equity')}
                        value={equity} getOptionLabel={accountLabel} onChange={(_, account) => setEquity(account)}
                        renderInput={params => <TextField {...params} label="حساب سرمایه برای ثبت اختلاف" />} />}
                </Stack>
            </DialogContent>
            <DialogActions>
                <Button onClick={onClose}>انصراف</Button>
                <Button disabled={loading || Boolean(error) || !valid} variant="contained" onClick={apply}>افزودن به سند</Button>
            </DialogActions>
        </Dialog>
    )
}
