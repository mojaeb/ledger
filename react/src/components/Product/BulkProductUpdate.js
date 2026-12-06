import React from 'react'
import Button from '@mui/material/Button'
import Dialog from '@mui/material/Dialog'
import DialogActions from '@mui/material/DialogActions'
import DialogContent from '@mui/material/DialogContent'
import DialogTitle from '@mui/material/DialogTitle'
import MenuItem from '@mui/material/MenuItem'
import TextField from '../InputFields/TextField'
import useReq from '../../utils/services/journals/useReq'

export default function BulkProductUpdate({ ids, onDone }) {
    const [open, setOpen] = React.useState(false)
    const [minimumInventory, setMinimumInventory] = React.useState('')
    const [categoryID, setCategoryID] = React.useState('')
    const [brand, setBrand] = React.useState('')
    const [availability, setAvailability] = React.useState('')
    const [priceLevelID, setPriceLevelID] = React.useState('')
    const [price, setPrice] = React.useState('')
    const [bigUnitPrice, setBigUnitPrice] = React.useState('')
    const [minPrice, setMinPrice] = React.useState('')
    const [maxPrice, setMaxPrice] = React.useState('')
    const [priceLevels, setPriceLevels] = React.useState([])
    const [req] = useReq()

    React.useEffect(() => {
        req('price-levels').then(response => setPriceLevels(response.data || [])).catch(() => {})
    }, [])

    const submit = async () => {
        const payload = { ids }
        if (minimumInventory !== '') payload.minimum_inventory = Number(minimumInventory)
        if (categoryID !== '') payload.category_id = Number(categoryID)
        if (brand !== '') payload.brand = brand
        if (availability !== '') payload.availability = Number(availability)
        const hasPriceChange = [price, bigUnitPrice, minPrice, maxPrice].some(value => value !== '')
        if (hasPriceChange) {
            payload.price_level_id = Number(priceLevelID)
            if (price !== '') payload.price = Number(price)
            if (bigUnitPrice !== '') payload.big_unit_price = Number(bigUnitPrice)
            if (minPrice !== '') payload.min_price = Number(minPrice)
            if (maxPrice !== '') payload.max_price = Number(maxPrice)
        }
        if (Object.keys(payload).length === 1) return
        try {
            await req('products/bulk-update', 'post', payload)
        } catch (error) {
            return
        }
        setOpen(false)
        setMinimumInventory('')
        setCategoryID('')
        setBrand('')
        setAvailability('')
        setPriceLevelID('')
        setPrice('')
        setBigUnitPrice('')
        setMinPrice('')
        setMaxPrice('')
        onDone()
    }

    return <>
        <Button size="small" variant="outlined" disabled={!ids.length} onClick={() => setOpen(true)}>
            اصلاح گروهی ({ids.length})
        </Button>
        <Dialog open={open} onClose={() => setOpen(false)} fullWidth maxWidth="sm">
            <DialogTitle>اصلاح گروهی {ids.length} کالا/خدمت</DialogTitle>
            <DialogContent style={{ display: 'grid', gap: 14, paddingTop: 16 }}>
                <TextField fullWidth size="small" type="number" label="حداقل موجودی (خالی = بدون تغییر)"
                    value={minimumInventory} onChange={event => setMinimumInventory(event.target.value)} />
                <TextField fullWidth size="small" type="number" label="شناسه گروه کالا (۰ = بدون گروه)"
                    value={categoryID} onChange={event => setCategoryID(event.target.value)} />
                <TextField fullWidth size="small" label="برند (خالی = بدون تغییر)"
                    value={brand} onChange={event => setBrand(event.target.value)} />
                <TextField fullWidth size="small" select label="وضعیت (خالی = بدون تغییر)"
                    value={availability} onChange={event => setAvailability(event.target.value)}>
                    <MenuItem value="">بدون تغییر</MenuItem>
                    <MenuItem value="1">موجود</MenuItem>
                    <MenuItem value="2">ناموجود</MenuItem>
                    <MenuItem value="3">پیش‌فروش</MenuItem>
                </TextField>
                <TextField fullWidth size="small" select label="سطح قیمت (برای اصلاح قیمت)"
                    value={priceLevelID} onChange={event => setPriceLevelID(event.target.value)}>
                    <MenuItem value="">انتخاب سطح قیمت</MenuItem>
                    {priceLevels.map(level => <MenuItem key={level.id} value={level.id}>{level.name}</MenuItem>)}
                </TextField>
                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, minmax(0, 1fr))', gap: 12 }}>
                    <TextField size="small" type="number" label="قیمت واحد (خالی = بدون تغییر)"
                        value={price} onChange={event => setPrice(event.target.value)} />
                    <TextField size="small" type="number" label="قیمت واحد بزرگ (خالی = بدون تغییر)"
                        value={bigUnitPrice} onChange={event => setBigUnitPrice(event.target.value)} />
                    <TextField size="small" type="number" label="حداقل قیمت"
                        value={minPrice} onChange={event => setMinPrice(event.target.value)} />
                    <TextField size="small" type="number" label="حداکثر قیمت"
                        value={maxPrice} onChange={event => setMaxPrice(event.target.value)} />
                </div>
            </DialogContent>
            <DialogActions>
                <Button onClick={() => setOpen(false)}>انصراف</Button>
                <Button variant="contained" onClick={submit}>اعمال روی موارد انتخاب‌شده</Button>
            </DialogActions>
        </Dialog>
    </>
}
