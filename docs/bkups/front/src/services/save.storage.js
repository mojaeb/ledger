import { initialState } from './reducers/view.reducer'

export const loadStorage = (name) => {
  try {
    const serializedState = localStorage.getItem(name)
    if (serializedState === null) {
      return initialState
    }
    const parsed = JSON.parse(serializedState)
    if (!parsed || typeof parsed !== 'object') {
      return initialState
    }
    return {
      ...initialState,
      ...parsed,
      settings: {
        ...initialState.settings,
        ...(parsed.settings || {}),
      },
      tenant: {
        ...initialState.tenant,
        ...(parsed.tenant || {}),
      },
      selectedBook: {
        ...initialState.selectedBook,
        ...(parsed.selectedBook || {}),
      },
    }
  } catch {
    return initialState
  }
}

export const saveStorage = (state, name, callback) => {
  try {
    const serializedState = JSON.stringify(state)
    window.localStorage.setItem(name, serializedState)
    if (typeof callback === 'function') {
      callback()
    }
  } catch {
    return undefined
  }
}
