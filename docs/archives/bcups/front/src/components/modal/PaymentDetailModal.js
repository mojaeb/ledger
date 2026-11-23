import React from 'react'
import Dialog from '@mui/material/Dialog'
import PaymentDetail from '../PaymentDetail'

export default function PaymentDetailModal(props) {
    return (
        <Dialog open={props.open} fullWidth={true} maxWidth={'lg'} onClose={props.onClose} >
            <PaymentDetail {...props} isModal={true}  style={{height: '70vh'}}/>
        </Dialog>
    )
}