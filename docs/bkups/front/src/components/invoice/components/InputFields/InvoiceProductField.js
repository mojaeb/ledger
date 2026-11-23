import React from 'react'
import ProductMegaSearchField from '../../../inventory/ProductShearchField'


const InvoiceProductField = ({ onChange, onFilter, value, onAddNew }) => (
    <ProductMegaSearchField
        size={'small'}
        onAddNew={onAddNew}
        onChange={onChange}
        onFilter={onFilter}
        variant={'outlined'}
        color={'primary'}
        fullWidth
        value={value}
    />
)



export default InvoiceProductField