import { INVOICE_TYPES } from '../utils/enums'
import { saveSerializer } from '../../../pages/ReceivePay.page'


export const ERROR_TYPES = {
    notFoundPayment: "not_found_payment",
    notEqualPaymentAndInvoiceMoney: "not_equal_payment_and_invoice_money"
}


const validationForm = (formState, totalAmount, invoiceType, requirePayment = true) => {
    return new Promise((resolve, reject) => {
        if (!formState.person)
            return reject({ message: 'شخص خالی است' })
        if (!formState.warehouse)
            return reject({ message: 'انبار خالی است' })
        if (!formState.datetime)
            return reject({ message: 'تاریخ خالی است' })
        if (!formState.records.length)
            return reject({ message: 'رکورد ندارد' })
        if (formState.payment ) {
            const convertedPayment = saveSerializer(formState.payment)
            const paymentTotalAmount = convertedPayment.lines.reduce((acc, curr) => {
                return acc + curr.amount
            }, 0)
            if (totalAmount !== paymentTotalAmount) {
                return reject({message: "", type: ERROR_TYPES.notEqualPaymentAndInvoiceMoney})
            }
        }
        if (formState.records.length) {
            const incompleteLines = formState.records.reduce((acc, curr) => {
                if (!curr.product)
                    acc = true
                if (!Number.isFinite(Number(curr.quantity)) || Number(curr.quantity) <= 0)
                    acc = true

                return acc
            }, false)
            if (incompleteLines) {
                return reject({ message: 'مقادیر رکورد ها ناقص است' })
            }
        }
        if (requirePayment && !formState.payment && invoiceType !== INVOICE_TYPES.perSale)
            return reject({message: "", type: ERROR_TYPES.notFoundPayment})
        return resolve()
    })
}


export default validationForm
