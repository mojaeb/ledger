import React from 'react'
import MomentDatePicker from '../../material/momentDatePicker'

export default function DateField({label, variant, size, value, onChange, fullWidth, ...props}) {
    return (
        <MomentDatePicker
            isClickable={true}
            label={label}
            inputVariant={variant}
            inputSize={size}
            value={value}
            onDateChange={onChange}
            fullWidth={fullWidth}
            {...props}
        />
    )
}