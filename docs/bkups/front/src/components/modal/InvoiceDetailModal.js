import React from 'react'
import Dialog from '@mui/material/Dialog'
import InvoiceDetail from '../InvoiceDetail'


function InvoiceDetailModal({ open, id, onClose, onDeleteSuccess, onEdit, hasPdfGenerator }) {
    return (
        <Dialog open={open} maxWidth={'lg'} fullWidth onClose={onClose}>
            <InvoiceDetail
                hasPdfGenerator={hasPdfGenerator}
                onSuccessDelete={onDeleteSuccess}
                id={id} onEdit={onEdit}
                style={{ height: '70vh' }}
                isModal={true}
                onClose={onClose}
            />
        </Dialog>
    )
}

export default InvoiceDetailModal