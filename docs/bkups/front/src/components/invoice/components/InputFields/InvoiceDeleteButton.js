import React from 'react'
import IconButton from '@mui/material/IconButton'
import DeleteIcon from '@mui/icons-material/Delete'


const InvoiceDeleteButton = ({ onDelete }) => (
    <IconButton
        color={'secondary'}
        size={'small'}
        tabIndex={-1}
        onClick={onDelete}
    >
        <DeleteIcon
            color={'secondary'}
            fontSize={'small'}
        />
    </IconButton>
)


export default InvoiceDeleteButton