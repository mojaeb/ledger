import viewTypes from './types/view.action.types'

const modalCloseDispatch = dispatch => {
  dispatch({ type: viewTypes.closeModal })
}

const modalOpenDispatch = dispatch => {
  dispatch({ type: viewTypes.openModal })
}

const changeLangDispatch = (dispatch, payload) => {
  dispatch({ type: viewTypes.changeLang, payload })
  // if (payload === "fa" || payload === "ar") dispatch({ type: viewTypes.toRTL })
  // else dispatch({ type: viewTypes.toLTR })
}

/**
 * @abstract : this action
 * @param {function} dispatch
 * @param {true} typeOpen
 *
 */
const handleDrawerToggle = (dispatch, type) => {
  if (type) dispatch({ type: viewTypes.openDrawerToggle })
  else dispatch({ type: viewTypes.closeDrawerToggle })
}

const handleSelectionBook = (dispatch, name, id) => {
  return dispatch({ type: "SET_BOOK", name, id })
}

const handleSetBusiness = (dispatch, business) => {
  dispatch({ type: "SET_BUSINESS", business })
}
const handleSetTenantID = (tenant) => {
  return ({ type: viewTypes.setTenant, tenant })
}

const setDateType = (dispatch, dateType) => {
  dispatch({ type: "SET_DATE_TYPE", payload: dateType })
}
const handleSetTimeZone = (dispatch, timezone) => {
  dispatch({ type: "SET_TIMEZONE", payload: timezone })
}



const handleSetSettings = (dispatch, settings) => {
  dispatch({ type: "SET_SETTINGS", payload: settings })
  if (settings.lang === "fa" || settings.lang === "ar")
    dispatch({ type: viewTypes.toRTL })
  else dispatch({ type: viewTypes.toLTR })
}
export {
  handleSetSettings,
  modalCloseDispatch,
  handleSetTimeZone,
  modalOpenDispatch,
  handleSelectionBook,
  changeLangDispatch,
  handleDrawerToggle,
  setDateType,
  handleSetBusiness,
  handleSetTenantID,
}
