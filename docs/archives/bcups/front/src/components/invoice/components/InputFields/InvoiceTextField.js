import React from 'react'
import TextField from '../../../InputFields/TextField'


const InvoiceTextField = ({ value, onChange }) => (
    <TextField
        value={value}
        onChange={e => onChange(e.target.value)}
        size={'small'}
        variant={'outlined'}
        fullWidth
    />
)


export default InvoiceTextField