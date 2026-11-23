import React, { useState } from 'react'
import Grid from '@mui/material/Grid'
import TextField from '@mui/material/TextField'
import HelperDivision from '../shared/HelperDivision'
import AttachMoneyIcon from '@mui/icons-material/AttachMoney';
import SearchableList from '../searchableList.component'
import { getTaxesURL } from '../../utils/urls'
import PriceField from '../InputFields/PriceField'
import DateField from '../InputFields/DateField'


function ProductPricing({ form, setForm }) {


    return (
        <Grid container direction={'column'} spacing={4}>
            <Grid item lg={5}>
                <SearchableList
                    onAdd={(e, fixedOptions) => setForm.taxes.set([...e])}
                    value={form.taxes}
                    multiple={true}
                    uri={() => getTaxesURL}
                    size={'small'}
                    variant={'outlined'}
                    style={{width: '100%'}}
                    childBy={i => `${i.name}: ${i.percent}%`}
                    fullWidth={true}
                    label={"مالیات"}
                />
            </Grid>
            <Grid item lg={12}>
                <HelperDivision
                    icon={<AttachMoneyIcon/>}
                    title={"فروش فوق العاده"}
                    description={"در این قسمت میتواننید قیمت های فروش فوق العاده را اضافه کنید"}
                />
            </Grid>
            <Grid item lg={5}>
                <Grid container spacing={4}>
                    <Grid item lg={6}>
                        <PriceField value={form.saleUnitPrice} label={'قیمت فروش واحد اصلی'} onChange={setForm.saleUnitPrice.setText} variant={'outlined'} size={'small'} fullWidth={true}/>
                    </Grid>
                    <Grid item lg={6}><PriceField label={'قیمت فروش واحد فرعی'} value={form.saleBigUnitPrice} variant={'outlined'} size={'small'} onChange={setForm.saleBigUnitPrice.setText} fullWidth={true}/></Grid>
                </Grid>
            </Grid>
            <Grid item lg={5}>
                <DateField
                    label={'تاریخ اعتبار قیمت فروش'}
                    variant={'outlined'}
                    size={'small'}
                    fullWidth={true}
                    value={form.validityDateOfSalePrice}
                    onChange={setForm.validityDateOfSalePrice.set}
                />
            </Grid>
        </Grid>
    )
}

export default ProductPricing