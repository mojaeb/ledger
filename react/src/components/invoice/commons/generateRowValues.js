import { UNIT_TYPES } from '../utils/enums'

export const generateRowValues = (row, decimalRoundType) => {
    const round = decimalRoundType === 3 ? Math.trunc : value => Math.sign(value) * Math.round(Math.abs(value))
    const tax = row.taxes ? (
        row.taxes.reduce((acc, curr) => acc + curr.percent, 0)
    ) : 0
    let discountPercent = 0
    const price = parseInt(row.amount)
    const discount = parseInt(row.discount) || 0
    const selectedUnitType = row.unitType
    const quantity = parseFloat(row.quantity)
    const selectedUnit = (selectedUnitType === UNIT_TYPES.unit ? row.unit?.name : row.bigUnit?.name) || 'واحد'
    const totalAfterDiscount = row.product ? round(price * quantity) - round(discount) : 0
    if (row.product && price && discount && quantity) {
        discountPercent = Math.round((discount / (price * quantity)) * 100)
    }
    const taxAmount = (row.taxes || []).reduce((sum, item) => sum + round(totalAfterDiscount * Number(item.percent) / 100), 0)
    const totalAmount = totalAfterDiscount + taxAmount

    return {
        tax,
        discountPercent,
        totalAmount,
        price,
        selectedUnit,
        taxAmount,
    }
}
