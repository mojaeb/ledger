import React from 'react'
import Invoice from '../components/invoice'
import { INVOICE_TYPES } from '../components/invoice/utils/enums'
import { PAYMENT_PAGE_TYPE } from './createPay.page'


export default function SaleInvoice() {

    return (
        <Invoice
            type={INVOICE_TYPES.sale}
            paymentType={PAYMENT_PAGE_TYPE.receive}
            showTab={true}
            label={"invoice.sales.create"}
        />
    )
}