import types from '../actions/types/user.action.types'

const initialState = {
  userIsLogIn: false,
  bookSelected: false,
}
const user = (state = initialState, action) => {
  switch (action.type) {
    case types.login:
      state = { ...state, userIsLogIn: true }
      break
    case types.logout:
      state = { ...state, userIsLogIn: false }
      break
    case types.selected:
      state = { ...state, bookSelected: true }
      break
    case types.unselected:
      state = { ...state, bookSelected: false }
      break
    default:
      return state
  }
  return state
}

export default user
