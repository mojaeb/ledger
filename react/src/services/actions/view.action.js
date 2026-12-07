import viewTypes from './types/view.action.types'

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

const handleSetTenantID = (tenant) => {
  return ({ type: viewTypes.setTenant, tenant })
}

const handleSetSettings = (dispatch, settings) => {
  dispatch({ type: "SET_SETTINGS", payload: settings })
  if (settings.lang === "fa" || settings.lang === "ar")
    dispatch({ type: viewTypes.toRTL })
  else dispatch({ type: viewTypes.toLTR })
}
export {
  handleSetSettings,
  handleSelectionBook,
  handleDrawerToggle,
  handleSetTenantID,
}
