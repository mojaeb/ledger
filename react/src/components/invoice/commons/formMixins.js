import { generateRowValues } from './generateRowValues'


export const formMixins = (form, decimalRoundType) => {
    const totals = form.records.reduce((acc, curr) => {
        const { totalAmount, tax, taxAmount} = generateRowValues(curr, decimalRoundType)
        acc['amount'] = acc.amount + parseInt(totalAmount) || 0
        acc['tax'] = acc.tax + parseInt(tax) || 0
        acc['taxesAmount'] = acc.taxesAmount + parseInt(taxAmount) || 0
        acc['totalDiscount'] = acc.totalDiscount + parseInt(curr.discount);
        return acc
    }, { amount: 0, tax: 0, taxesAmount: 0, totalDiscount: 0,})
    const everyRecordFull = !(form.records.findIndex(r => !r.product) >= 0)

    return {
        everyRecordFull,
        totalAmounts: totals.amount,
        totalTaxes: totals.tax,
        totalTaxesAmount: totals.taxesAmount,
        totalDiscount: totals.totalDiscount,
    }
}


