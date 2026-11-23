import Axios from 'axios'
import { environments } from '../../configs'

const getbooks = (dispatch, token, tenantID, callback) => {
    console.log(tenantID)
  Axios.get(`${environments.api}books`, {
    headers: {
      Authorization: `Bearer ${token}`,
      "Content-Type": "application/json",
      "X-TenantID": tenantID,
    },
  })
    .then(res => {
        console.log(res)
      dispatch({ type: "GET_BOOKS", payload: res.data.data })
      callback()
    })
    .catch(err => console.log(err))
}


export const setInvoiceAction = id => {
  return {type: "SET_INVOICE_ID", id}
}

export { getbooks }
