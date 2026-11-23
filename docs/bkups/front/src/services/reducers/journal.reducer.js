import types from '../actions/types/journal.action.types'
import _ from 'lodash'

const initialState = {
  datetime: new Date(),
  memo: "",
  transactions: [],
  total: {
    debit: 0,
    credit: 0
  }

}

const updateTotals = (transactions) => {
  return {
    debit: _.sumBy(transactions, (item)=> +item.debit),
    credit: _.sumBy(transactions,(item)=> +item.credit)
  }
}
const JournalReducer = (state = initialState, action) => {
  let newTransactions = []
  switch (action.type) {
    case types.SET_TRANSACTIONS:
      newTransactions = [...action.payload]
      return { ...state, total: { ...updateTotals(newTransactions) }, transactions: action.payload }
    case types.ADD_TRANSACTION:
      newTransactions = [...state.transactions, action.payload]
      return { ...state, total: { ...updateTotals(newTransactions) }, transactions: newTransactions }
    case types.REMOVE_TRANSACTION:
     // newTransactions = state.transactions.filter(val => val !== action.payload);
      state.transactions.splice(action.index, 1)
      return { ...state, total: { ...updateTotals(newTransactions) }, transactions: [... state.transactions] }
    case types.SET_TOTALS:
      return { ...state, total: { ...updateTotals(state.transactions) } }
      case types.UPDATE_TRANSACTION:
        state.transactions[action.payload.index] = {...action.payload.data}
        return { ...state, transactions: [...state.transactions], total: { ...updateTotals(state.transactions) } }
    case types.SET_DATE:
      return { ...state, datetime: action.payload }
    case types.SET_MEMO:
      return { ...state, memo: action.payload }
    case types.SET_JOURNAL:
      console.log("set new Journal:", {...action.payload})
      return action.payload
    default:
      return state
  }
}

export default JournalReducer
