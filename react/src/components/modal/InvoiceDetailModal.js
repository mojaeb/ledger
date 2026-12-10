import React from 'react'
import Dialog from '@mui/material/Dialog'
import InvoiceDetail from '../InvoiceDetail'


function InvoiceDetailModal({ open, id, onClose, onDeleteSuccess, onEdit, hasPdfGenerator, actions, readOnly }) {
    return (
        <Dialog open={open} maxWidth={'lg'} fullWidth onClose={onClose}>
            <InvoiceDetail
                hasPdfGenerator={hasPdfGenerator}
                onSuccessDelete={onDeleteSuccess}
                id={id} onEdit={onEdit}
                style={{ height: '70vh' }}
                isModal={true}
                onClose={onClose}
                actions={actions}
                readOnly={readOnly}
            />
        </Dialog>
    )
}

export default InvoiceDetailModal
