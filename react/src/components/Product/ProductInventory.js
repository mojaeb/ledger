import React from 'react'
import Grid from '@mui/material/Grid'
import TextField from '@mui/material/TextField'
import HelperDivision from '../shared/HelperDivision'
import LocalShippingIcon from '@mui/icons-material/LocalShipping'
import AutocompleteField from '../InputFields/AutocompleteField'
import NumberField from '../InputFields/NumberField'


export const AVAILABILITY_ITEMS = [
    { name: 'موجود', value: 1 },
    { name: 'ناموجود', value: 2 },
    { name: 'پیش سفارش', value: 3 },
]


function ProductInventory({ form, setForm }) {
    return (
        <Grid container direction={'column'} spacing={4}>
            <Grid item lg={12}>
                <HelperDivision
                    icon={<LocalShippingIcon/>}
                    title={'دسترس پذیری'}
                    description={'در این بخش میتوانید موجودی و نقطه سفارش را مشخص کنید'}
                />
            </Grid>
            <Grid item lg={5}>
                <NumberField
                    label={'نقطه سفارش'}
                    value={form.minimumInventory}
                    onChange={setForm.minimumInventory.setText}
                    variant={'outlined'} size={'small'}
                    fullWidth={true}
                />
            </Grid>
            <Grid item lg={5}>
                <AutocompleteField
                    label={'دسترس پذیری محصول'}
                    value={form.availability}
                    fullWidth
                    options={AVAILABILITY_ITEMS}
                    onChange={setForm.availability.set}
                    variant={'outlined'}
                    size={'small'}
                    color={'primary'}
                    filterSelectedOptions
                />
            </Grid>
        </Grid>
    )
}

export default ProductInventory