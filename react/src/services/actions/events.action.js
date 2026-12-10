export const handleOpenToast = (dispatch, payload) => {
  dispatch({ type: "OPEN_TOAST", payload })
}

export const handleCloseToast = dispatch => {
  dispatch({ type: "CLOSE_TOAST" })
}
