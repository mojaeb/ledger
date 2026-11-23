import React, { useState } from 'react'


/**
 * use this hook
 * useFilter([{state: 'id', initialState: 'hello', key: 'id', operator: 'cn|eq|...'}])
 * configs: { betweenStates: [{from: 'from_date', to: 'to_date'}]}
 * @param initialFilters
 */
export const FILTER_OPERATORS = {
    eq: 'eq',
    cn: 'cn',
    bt: 'bt',
}







/**
 * query type was result type and generate on "body" and "param" types
 * @param filters
 * @param type
 * @returns {*}
 */

export const FILTER_TYPES = {
    body: "body",
    param: "param"
}

export function filterGenerator(filters = [], type=FILTER_TYPES.body) {
    if (type.toLowerCase() === FILTER_TYPES.body) {
        return filters.reduce((acc, curr) => {
            if (curr.from && !curr.to) {
                acc.push({
                    fieldName: curr.name,
                    operator: FILTER_OPERATORS.eq,
                    value: curr.from,
                })
            } else if (curr.to && !curr.from) {
                acc.push({
                    fieldName: curr.name,
                    operator: FILTER_OPERATORS.eq,
                    value: curr.to,
                })
            } else if (curr.to && curr.from) {
                acc.push({
                    fieldName: curr.name,
                    operator: FILTER_OPERATORS.bt,
                    value: [curr.from, curr.to],
                })
            } else if (curr.value && curr.name) {
                acc.push({
                    fieldName: curr.name,
                    operator: curr.operator,
                    value: curr.value,
                })
            }
            return acc
        }, [])
    } else if (type === FILTER_TYPES.param) {
        return filters.reduce((acc, curr, index, arr) => {
            if (curr.value) {
                acc += `${curr.name}=${curr.value}${arr.length - 1 > index ? '&': ''}`
            }
            return acc
        }, "")
    }
}

export default function useFilter(initialFilters = [], configs = { betweenKeys: [], filterType: null }) {
    const filterFactory = () => {
        return initialFilters.reduce((acc, curr) => {
            acc[curr.state] = curr.initialState ? curr.initialState : null
            return acc
        }, {})
    }

    const [filter, setFilter] = useState(filterFactory())

    const stateHandlers = initialFilters.reduce((acc, curr) => {
        acc[curr.state] = {
            set: (value) => setFilter({ ...filter, [curr.state]: value }),
            reset: () => setFilter({ ...filter, [curr.state]: curr.initialState }),
            add: (value) =>
                setFilter({ ...filter, [curr.state]: [...filter[curr.state], value] }),

        }
        return acc
    }, {})

    const handlers = {
        ...stateHandlers,
        set: (key, value) => setFilter({...filter, [key]: value}),
        multiSet: (arrKeys, value) => {
            const obj = arrKeys.reduce((acc, curr) => {
                acc[curr] = value
                return acc
            }, {})
            setFilter({...filter, ...obj})
        }
    }

    const requestFilter = initialFilters.reduce((acc, curr) => {
        const betweenKeys = configs.betweenKeys && configs.betweenKeys.find((i) => {
            if (i.from === curr.state || i.to === curr.state) {
                return i
            }
        })
        if (betweenKeys && betweenKeys.to === curr.state) return acc
        if (betweenKeys && betweenKeys.from === curr.state) {
            acc.push({
                from: filter[betweenKeys.from] && curr.format ? curr.format(filter[betweenKeys.from]) : filter[betweenKeys.from],
                to: filter[betweenKeys.to] && curr.format ? curr.format(filter[betweenKeys.to]) : filter[betweenKeys.to],
                name: betweenKeys.key,
            })
        } else {
            acc.push({
                name: curr.key,
                value: filter[curr.state] && curr.format ? curr.format(filter[curr.state]) : filter[curr.state],
                operator: curr.operator,
            })
        }
        return acc
    }, [])

    return [filter, handlers, filterGenerator(requestFilter, configs.filterType, filter), setFilter]
}
