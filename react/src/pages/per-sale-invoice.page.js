import Invoice from '../components/invoice'
import { INVOICE_TYPES } from '../components/invoice/utils/enums'
import { PAYMENT_PAGE_TYPE } from './createPay.page'
import React from 'react'

export default function PerSaleInvoicePage() {
    return (
        <Invoice
            label={'invoice.sales.create-pre-sale'}
            type={INVOICE_TYPES.perSale}
            ignorePayment={true}
            paymentType={PAYMENT_PAGE_TYPE.receive}
            showTab={false}
        />
    )
}