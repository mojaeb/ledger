export const generateUnitInfos = (obj, form) => {
    const productUnit =
        obj.rowInfos &&
        obj.rowInfos.row &&
        obj.rowInfos.row.unit
    const productBigUnit =
        obj.rowInfos &&
        obj.rowInfos.row &&
        obj.rowInfos.row.bigUnit

    const productUnitName = productUnit && productUnit.name
    const productBigUnitName = productBigUnit && productBigUnit.name

    const selectedUnitType =
        obj.rowInfos &&
        form.records &&
        form.records[obj.rowInfos.index] &&
        form.records[obj.rowInfos.index].unitType

    const ratio =
        obj.rowInfos &&
        obj.rowInfos.row &&
        obj.rowInfos.row.product && obj.rowInfos.row.product.unit_ratio

    return { productUnit, productBigUnit, productUnitName, productBigUnitName, selectedUnitType, unitRatio: ratio }
}