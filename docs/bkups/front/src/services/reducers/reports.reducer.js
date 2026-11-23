const initState = {
  reload: false
}

const ReportsReducer = (state = initState, action) => {
  switch (action.type) {
    case 'RELOAD':
      return (state = { ...state, reload: action.payload })

    default:
      return state
  }
}

export default ReportsReducer
