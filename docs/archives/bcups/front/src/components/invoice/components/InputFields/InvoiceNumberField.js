import React from 'react'
import NumberField from '../../../InputFields/NumberField'

const InvoiceNumberField = ({  value, onChange, onOpenUnitPriceMenu, rowInfos, unit, readonly }) => {
    return (
        <NumberField
            value={!!value && value}
            size={'small'}
            variant={'outlined'}
            color={'primary'}
            onChange={e => onChange(e.target.value)}
            adornmentValue={unit}
            adornmentStyle={{
                maxWidth: 70,
                minWidth: 70,
            }}
            readonly={readonly}
            onClickAdornmentDropDown={
                rowInfos.row.bigUnit &&
                rowInfos.row.bigUnit ? e => onOpenUnitPriceMenu({
                        anchor: e.target,
                        rowInfos,
                    })
                    : null
            }
        />
    )
}
export default InvoiceNumberField