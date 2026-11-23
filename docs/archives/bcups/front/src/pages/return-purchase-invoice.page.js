import React from 'react'
import Invoice from '../components/invoice'
import { INVOICE_TYPES } from '../components/invoice/utils/enums'
import { PAYMENT_PAGE_TYPE } from './createPay.page'


export default function ReturnPurchaseInvoice() {
    return (
        <Invoice
            label={"invoice.purchase.create-return"}
            type={INVOICE_TYPES.returnPurchase}
            paymentType={PAYMENT_PAGE_TYPE.receive}
            showTab={false}
        />
    )
}