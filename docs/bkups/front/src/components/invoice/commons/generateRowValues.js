import { UNIT_TYPES } from '../utils/enums'

export const generateRowValues = (row) => {
    const tax = row.taxes ? (
        row.taxes.reduce((acc, curr) => acc + curr.percent, 0)
    ) : 0
    let discountPercent = 0
    const price = parseInt(row.amount)
    const discount = parseInt(row.discount) || 0
    const selectedUnitType = row.unitType
    const quantity = parseFloat(row.quantity)
    const selectedUnit = (row.unit || row.bigUnit) ? selectedUnitType === UNIT_TYPES.unit ? row.unit.name : row.bigUnit.name : 'واحد'
    const totalAfterDiscount = Math.round(row.product ? (price * quantity) - discount : 0)
    if (row.product && price && discount && quantity) {
        discountPercent = Math.round((discount / (price * quantity)) * 100)
    }
    const totalAmount = Math.round((totalAfterDiscount * (tax / 100)) + totalAfterDiscount)
    const taxAmount = Math.round((quantity * price) * (tax / 100))

    return {
        tax,
        discountPercent,
        totalAmount,
        price,
        selectedUnit,
        taxAmount,
    }
}