import { editSerializer } from '../../../pages/ReceivePay.page'
import { UNIT_TYPES } from '../utils/enums'


// in edit mode you can use this for
const bindResponsesIntoState = (prevState, i) => {
    return {
        ...prevState,
        person: i.person,
        visitor: i.visitor || (i.visitor_id ? { id: i.visitor_id, name: String(i.visitor_id) } : null),
        priceLevelId: i.price_level_id || '',
        shippingAmount: i.shipping_amount || '',
        extraCostAmount: i.extra_cost_amount || '',
        counterpartyName: i.counterparty_name || '',
        warehouse: i.warehouse,
        datetime: i.date_time,
        description: i.description,
        id: i.id,
        payment: i.payment ? editSerializer({}, i.payment) : null,
        taxes: i.meta && i.meta.taxes,
        context: i,
        records: i.lines ? i.lines.map(line => {
            return {
                product: line.product,
                description: line.description,
                amount: line.quantity_big_unit ? line.big_unit_price :line.unit_price  ,
                unit: line.unit,
                bigUnit: line.big_unit,
                unitPrice: line.unit_price,
                bigUnitPrice: line.big_unit_price,
                discount: parseInt(line.discount_amount),
                unitType: line.quantity_big_unit ? UNIT_TYPES.bigUnit : UNIT_TYPES.unit,
                quantity: parseFloat(line.quantity_big_unit) || parseFloat(line.quantity_unit),
                taxes: line.meta && line.meta.taxes,
                id: line.id,
            }
        }) : [],
    }
}

export default bindResponsesIntoState
