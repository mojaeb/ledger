import { useState } from 'react'


export default function useFormState(initialState) {
    const [state, setState] = useState(initialState)
    let handlers;
    if (initialState) {
        handlers = Object.keys(initialState).reduce((acc, curr) => {
            acc[curr] = {
                set: value => setState({...state, [curr]: value}),
                add: value => setState({...state, [curr]: [...state[curr], value]}),
                reset: () => setState({...state, [curr]: initialState[curr]}),
                setText: (e) => setState({...state, [curr]: e.target.value}),
                remove : (index) => setState({...state,[curr]: state[curr].filter((_e, i) => i !== index) }),
                edit: (index, key, value) => setState(prevState => {
                    const editedArray = prevState[curr].map((item, i) => {
                        if (index === i) {
                            return {...item, [key]: value }
                        }
                        return item
                    })
                    return {...prevState, [curr]: editedArray }
                })
            }
            return acc
        }, {})
    }

    const resetState = () => setState(initialState)
    const resetOtherThan = (key) => {
        if (typeof key === "string") {
            setState({...initialState, [key]: state[key]})
        } else if (Array.isArray(key)) {
            if (key.length > 0) {
                setState(() => {
                    const intactItems = key.reduce((acc, curr) => {
                        acc[curr] = state[curr]
                        return acc
                    }, {})
                    return {...initialState, ...intactItems}
                })
            } else {
                resetState()
            }
        } else {
            resetState()
        }
    }

    return [state, handlers, resetState, setState, resetOtherThan]
}