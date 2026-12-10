import moment from 'moment'
import { saveSerializer } from '../../../pages/ReceivePay.page'
import { getOrCreateInvoiceURL, invoiceByIdURL } from '../../../utils/urls'
import { UNIT_TYPES } from '../utils/enums'

// header fields added in phase 2 keep the value that was loaded with the invoice unless the form sets one
const fromForm = (form, key, contextKey, fallback) => {
    if (form[key] !== undefined && form[key] !== null) return form[key]
    if (form.context && form.context[contextKey] !== undefined && form.context[contextKey] !== null) return form.context[contextKey]
    return fallback
}

export const saveInvoice = (req, form, props, paymentType, saveWithoutPayment) => {
    const obj = {
        // optimistic lock: the server rejects the save (409) when the invoice changed since it was loaded
        version: form.id ? form.context?.version : undefined,
        order_conversion: form.id ? undefined : form.context?.order_conversion,
        proforma_conversion: form.id ? undefined : form.context?.proforma_conversion,
        ref_number: form.context?.order_conversion || form.context?.proforma_conversion ? form.context.ref_number : undefined,
        visitor_id: form.visitor?.id || 0,
        price_level_id: Number(fromForm(form, 'priceLevelId', 'price_level_id', 0)) || 0,
        shipping_amount: Number(fromForm(form, 'shippingAmount', 'shipping_amount', 0)) || 0,
        extra_cost_amount: Number(fromForm(form, 'extraCostAmount', 'extra_cost_amount', 0)) || 0,
        counterparty_name: fromForm(form, 'counterpartyName', 'counterparty_name', ''),
        date_time: moment(form.datetime).toISOString(),
        person_id: form.person.id,
        lines: form.records.map(line => {
            return {
                product_id: line.product.id,
                description: line.product.title,
                discount_amount: parseInt(line.discount),
                quantity_unit: line.unitType === UNIT_TYPES.unit ? parseFloat(line.quantity) : 0,
                quantity_big_unit: line.unitType === UNIT_TYPES.bigUnit ? parseFloat(line.quantity) : 0,
                unit_id: line.unit && line.unit.id,
                big_unit_id: line.bigUnit && line.bigUnit.id,
                unit_price: line.unitType === UNIT_TYPES.unit ?  parseInt(line.amount) : 0,
                big_unit_price: line.unitType === UNIT_TYPES.bigUnit ?  parseInt(line.amount) : 0,
                meta: {taxes: line.taxes},
                id: line.id,
            }
        }),
        invoice_type: props.type,
        payment: saveWithoutPayment ? null : saveSerializer({
                ...form.payment,
                description: form.description,
                datetime: form.datetime,
                person: {
                    ...form.payment.person,
                    extra_account: form.person,
                },
            },
            paymentType,
            props.bookId,
            form.id,
        ),
        description: form.description,
        warehouse_id: form.warehouse.id,
        book_id: props.bookId,
    }

    const forceCash = !form.payment ? form.forceCash : false

    return req(
        form.id
            ? invoiceByIdURL(form.id, forceCash, props.bookId)
            : props.quickSale ? `invoices/quick-sale?book_id=${props.bookId}` : getOrCreateInvoiceURL(forceCash, props.bookId),
        form.id ? "PUT" : "POST",
        obj,
    )
}
