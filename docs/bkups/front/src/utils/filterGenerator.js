
// from-to item  {from: {name: "", value: ""}, to: {name: "", value: ""}, name: "", defaultOperator: FILTER_OPERATOR}
// text item     {name: "", value: "", type: operator: ""}
export const FILTER_OPERATORS = {
    eq: 'eq',
    cn: 'cn',
    bt: 'bt',
}
export function filterGenerator(filters = []) {
    return filters.reduce((acc, curr) => {
        if (curr.from && !curr.to) {
            acc.push({fieldName: curr.name, operator: FILTER_OPERATORS.eq, value: curr.from})
        } else if (curr.to && !curr.from) {
            acc.push({fieldName: curr.name, operator: FILTER_OPERATORS.eq, value: curr.to})
        } else if (curr.to && curr.from) {
            acc.push({fieldName: curr.name, operator: FILTER_OPERATORS.bt, value: [curr.from, curr.to]})
        } else if (curr.value && curr.name) {
            acc.push({fieldName: curr.name, operator: curr.operator, value: curr.value})
        }
        return acc
    }, [])
}
