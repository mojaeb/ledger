const initialState = {
  toast: {
    open: false,
    type: "success",
  },
}

const events = (state = initialState, action) => {
  switch (action.type) {
    case "OPEN_TOAST":
      return (state = { ...state, toast: { ...action.payload, open: true } })
    case "CLOSE_TOAST":
      return (state = {
        ...state,
        toast: { ...state.toast, open: false, message: "" },
      })
    default:
      return state
  }
}

export default events
