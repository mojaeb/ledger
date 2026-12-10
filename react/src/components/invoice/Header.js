import { Button, MenuItem } from '@mui/material'
import Paper from '@mui/material/Paper'
import React from 'react'
import TextField from '../InputFields/TextField'
import { makeStyles } from 'tss-react/mui'
import SearchableList from '../searchableList.component'
import { getExtraAccountByTypeURL, getWarehousesURL } from '../../utils/urls'
import MomentDatePicker from '../../material/momentDatePicker'
import SaveIcon from '@mui/icons-material/Save'
import { Person } from '@mui/icons-material'
import BackdropGreyBox from '../shared/BackdropGreyBox'
import useEnv from '../../utils/useEnv'
import useReq from '../../utils/services/journals/useReq'
import { INVOICE_TYPES } from './utils/enums'


const useStyles = makeStyles()(theme => ({
    container: {
        padding: '10px 15px',
        display: 'flex',
        flexDirection: 'column'
    },
    inputsContainer: {
        display: 'grid',
        flex: 1,
        minWidth: 0,
        gridTemplateColumns: 'repeat(2, minmax(0, 1fr)) minmax(0, 2fr) minmax(15rem, 1fr)',
        gridGap: 10,
        [theme.breakpoints.down('md')]: {
            gridTemplateColumns: 'repeat(2, minmax(0, 1fr))',
        },
        [theme.breakpoints.down('sm')]: {
            gridTemplateColumns: 'minmax(0, 1fr)',
        },
    },
    headerRow: {
        display: 'flex',
        alignItems: 'flex-start',
        gap: 10,
        [theme.breakpoints.down('sm')]: {
            flexDirection: 'column',
            alignItems: 'stretch',
        },
    }
}))



const HeaderCreateAndUpdateInvoice = (
    {
        style,
        onSave,
        onQuickSale,
        form,
        setForm,
        type,
        onPriceLevelChange,
        onSuccessFulWarehouseAutoSelect,
        onDangerousWarehouseAutoSelect,
        onLoadWarehouseAutoSelect,
        warehouseAutoSelect,
        onNewWarehouse,
        onNewPerson,
    }) => {
    const { classes } = useStyles()
    const {dateFormat, t} = useEnv()
    const [req] = useReq()
    const [priceLevels, setPriceLevels] = React.useState([])
    const isSale = type === INVOICE_TYPES.sale || type === INVOICE_TYPES.perSale
    const isPurchase = type === INVOICE_TYPES.purchase || type === INVOICE_TYPES.returnPurchase
    const hasPriceLevel = isSale || isPurchase

    React.useEffect(() => {
        if (!hasPriceLevel) return undefined
        let active = true
        req('price-levels').then(response => {
            if (active) setPriceLevels((response.data || []).filter(level => isSale ? level.is_sale : level.is_purchase))
        }).catch(() => {})
        return () => { active = false }
    }, [hasPriceLevel, isSale])

    const handlePersonChange = person => {
        setForm.person.set(person)
        if (hasPriceLevel) {
            onPriceLevelChange((isSale ? person?.default_sale_price_level_id : person?.default_buy_price_level_id) || '')
        }
    }
    return (
        <Paper className={classes.container} style={style}>
            <div className={classes.headerRow}>
                <div className={classes.inputsContainer}>
                    <SearchableList
                        isDefaultStyle={false}
                        variant={'outlined'}
                        size={"small"}
                        fullWidth
                        label={"شخص"}
                        onAddNew={onNewPerson}
                        value={form.person}
                        onChange={handlePersonChange}
                        uri={getExtraAccountByTypeURL}
                        cursorPagination
                        linkParams={"person"}
                        childBy={i => i.name}
                        icon={<Person color={'primary'} fontSize={'small'}  style={{fontSize: 20}} />}
                    />
                    {hasPriceLevel && <TextField select variant="outlined" size="small" fullWidth
                        label={t('price-levels.invoice-level')}
                        value={form.priceLevelId || ''}
                        onChange={event => onPriceLevelChange(event.target.value)}>
                        <MenuItem value="">—</MenuItem>
                        {priceLevels.map(level => <MenuItem key={level.id} value={level.id}>{level.name}</MenuItem>)}
                    </TextField>}
                    {(isSale || type === INVOICE_TYPES.returnSale) && <SearchableList
                        isDefaultStyle={false} cursorPagination uri={getExtraAccountByTypeURL} linkParams="person"
                        label={t('invoice-commission.visitor')} value={form.visitor}
                        onChange={visitor => setForm.visitor.set(visitor?.id ? visitor : null)}
                        childBy={visitor => visitor.name}
                    />}
                    <SearchableList
                        isDefaultStyle={false}
                        variant={'outlined'}
                        size={"small"}
                        fullWidth
                        onAddNew={onNewWarehouse}
                        autoSelect={warehouseAutoSelect}
                        onSuccessFulAutoSelect={onSuccessFulWarehouseAutoSelect}
                        onDangerousAutoSelect={onDangerousWarehouseAutoSelect}
                        onLoadAutoSelect={onLoadWarehouseAutoSelect}
                        label={"انبار"}
                        value={form.warehouse}
                        onChange={setForm.warehouse.set}
                        uri={() => getWarehousesURL}
                        childBy={i => i.name}
                    />
                    <TextField
                        variant={'outlined'}
                        clearable
                        value={form.description}
                        label={"شرح"}
                        size={"small"}
                        onChange={setForm.description.setText}

                    />
                    <MomentDatePicker
                        fullWidth
                        label={"تاریخ"}
                        isClickable
                        onDateChange={setForm.datetime.set}
                        value={form.datetime}
                        inputProps={{variant: 'outlined', size: 'small'}}
                    />
                    {type !== INVOICE_TYPES.perSale && <TextField
                        variant="outlined" size="small" fullWidth
                        label={t('invoices.counterparty-name')}
                        value={form.counterpartyName || ''}
                        onChange={setForm.counterpartyName.setText}
                    />}
                    {isSale && <TextField
                        variant="outlined" size="small" fullWidth type="number"
                        label={t('invoices.shipping-amount')}
                        value={form.shippingAmount || ''}
                        onChange={setForm.shippingAmount.setText}
                    />}
                    {isPurchase && <TextField
                        variant="outlined" size="small" fullWidth type="number"
                        label={t('invoices.extra-cost-amount')}
                        value={form.extraCostAmount || ''}
                        onChange={setForm.extraCostAmount.setText}
                    />}
                </div>

                <div style={{display: 'flex', flexDirection: 'row', flexWrap: 'wrap', gap: 8}}>
                    <Button startIcon={<SaveIcon/>} variant={"contained"} color={'primary'} onClick={onSave}>
                        ذخیره
                    </Button>
                    {type === INVOICE_TYPES.sale && !form.id && !form.payment &&
                        !form.context?.order_conversion && !form.context?.proforma_conversion &&
                        <Button variant="outlined" onClick={onQuickSale}>{t('quick-sale.submit')}</Button>}
                </div>
            </div>
            {form.id && form.context ? (
                <div style={{paddingTop: 10}}>
                    <BackdropGreyBox>
                        <span>شناسه</span>: <p>{form.id}</p>&nbsp;&nbsp;
                        <span>تاریخ ایجاد</span>: <p>{dateFormat(form.context.created_at)}</p>&nbsp;&nbsp;
                        <span>شماره سند</span>: <p>{form.context.journal_id}</p>&nbsp;
                    </BackdropGreyBox>
                </div>
            ) : null}
        </Paper>
    )
}



export default HeaderCreateAndUpdateInvoice
