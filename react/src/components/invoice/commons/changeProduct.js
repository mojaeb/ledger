export default function changeProduct(index, value, setState, ) {
    setState(prevState => {
        const records = prevState.records.map((r, i) => {
            if (index === i) {
                if (value) {
                    return {
                        ...r,
                        product: value,
                        amount: value.unit_price || 0,
                        unit: value.unit,
                        bigUnit: value.big_unit,
                        unitPrice: value.unit_price,
                        bigUnitPrice: value.big_unit_price,
                        discount: 0,
                        quantity: 1,
                        taxes: value.taxes || null,
                        unitType: "unit",
                    }
                } else {
                    return {
                        ...r,
                        product: null,
                        unit: null,
                        bigUnit: null,
                        unitPrice: null,
                        bigUnitPrice: null,
                        amount: 0,
                        quantity: 1,
                    }
                }
            }
            return r
        })
        return { ...prevState, records }
    })

}