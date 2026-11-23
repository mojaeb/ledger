import { useState } from 'react'

const useToggleState = (initialState) => {
    const convertedInitialState = initialState.reduce((acc, curr) => {
        acc[curr] = false
        return acc
    }, {})

    const [state, setState] = useState(convertedInitialState)
    const handlers = initialState.reduce((acc, curr) => {
        acc[curr] = {
            toTrue: () => setState({...state, [curr]: true}),
            toFalse: () => setState({...state, [curr]: false}),
            toggle: () => setState({...state, [curr]: !state[curr]}),
            resetAndToggle: () => setState({...convertedInitialState, [curr]: !state[curr]})
        }
        return acc
    }, {})
    return [state, handlers]
}

export default useToggleState;