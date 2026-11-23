import types from '../actions/types/setting.action.types'

const initState = {
  darkTheme: false,
  rtl: false,
  tenantSettings: null,
  dialogs: {
    createJournals: {
      deleteAccount: false
    }
  }
}

const setting = (state = initState, action) => {
  switch (action.type) {
    case types.dark:
      return (state = { ...state, darkTheme: true })
    case types.light:
      return (state = { ...state, darkTheme: true })
    default:
      return state
  }
}

export default setting
