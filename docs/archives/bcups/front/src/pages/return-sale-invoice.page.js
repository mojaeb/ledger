import React from 'react'
import Invoice from '../components/invoice'
import { INVOICE_TYPES } from '../components/invoice/utils/enums'
import { PAYMENT_PAGE_TYPE } from './createPay.page'


export default function ReturnSaleInvoice() {
    return (
        <Invoice
            label={'invoice.sales.create-return'}
            type={INVOICE_TYPES.returnSale}
            paymentType={PAYMENT_PAGE_TYPE.pay}
            showTab={false}
        />
    )
}