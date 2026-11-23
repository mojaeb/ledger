import React from 'react'
import PriceField from '../../../InputFields/PriceField'


const InvoiceAmountField = ({ onChange, value, showZero, tabIndex, readonly, adornmentValue, adornmentButtonProps, ...props }) => (
    <PriceField
        size={'small'}
        variant={'outlined'}
        fullWidth
        tabIndex={tabIndex}
        readonly={readonly}
        value={value}
        adornmentValue={adornmentValue}
        onChange={onChange ? (e) => {
            onChange(e.target.value)
        } : null}
        adornmentButtonProps={adornmentButtonProps}
        {...props}
    />
)



export default InvoiceAmountField