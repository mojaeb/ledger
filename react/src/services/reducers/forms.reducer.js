const initialState = {
  booklist: [],
  finishedGetDatas: false,
  page: {
    saleInvoice: {
      id: null,
    },
  },
}
const forms = (state = initialState, action) => {
  switch (action.type) {
    case "GET_BOOKS":
      return (state = { ...state, booklist: action.payload })
    case 'SET_INVOICE_ID':
      return {
        ...state,
        page: {
          ...state.page,
          saleInvoice: {
            ...state.page.saleInvoice,
            id: action.id,
          },
        },
      }
    default:
      return state
  }
}

export default forms
