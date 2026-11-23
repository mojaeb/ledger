import { useState } from 'react'


const DIRECTIONS = {
    desc: 'desc',
    acs: 'asc'
}

const makeObject = (column=[], select) => {
    const selected = select || column[0]
    return column.reduce((acc, curr) => {
        const selectedStatus = selected === curr
        const direction = curr === selected ? DIRECTIONS.desc : DIRECTIONS.acs
        const defaultProps = {status: selectedStatus, direction};
        return {...acc, [curr]: defaultProps}
    }, {})
}
const sortToParam = obj => {
    return Object.keys(obj).reduce((acc, curr) => {
        const status = obj && obj[curr].status
        const direction = obj && obj[curr].direction
        if (status) {
            acc += `&orderBy=${curr}:${direction}`
        }
        return acc
    },'')
}
const useSort = (columns, selected) => {
    const [state, setState] = useState(makeObject(columns, selected))
    const handleChangeSort = (key) => {
        const prevState = Object.keys(state).reduce((acc, curr) => {
            const status = curr === key
            const direction = curr === key && state[curr].direction === DIRECTIONS.desc ? DIRECTIONS.acs : DIRECTIONS.desc
            return {...acc, [curr]: {status, direction}}
        }, {})
        console.log(prevState)
        setState({...prevState})
    }

    return [state, handleChangeSort, sortToParam(state)]
}

export default useSort
export {DIRECTIONS as SORT_DIRECTIONS}