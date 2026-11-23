import React from 'react'
import Invoice from '../components/invoice'
import { PAYMENT_PAGE_TYPE } from './createPay.page'
import { INVOICE_TYPES } from '../components/invoice/utils/enums'


export default function PurchaseInvoicePage() {
    return (
        <Invoice
            label={'invoice.purchase.create'}
            paymentType={PAYMENT_PAGE_TYPE.pay}
            type={INVOICE_TYPES.purchase}
            showTab={false}
        />
    )
}