const initialState = {
    accountsGroup: [],
    accountsTable: [],
    isLoadingAccounts: true,
    allAccounts: [],
    extraAccounts: [],
    generalJournalReport: []
}
const datas = (state = initialState, action) => {
    switch (action.type) {
        case 'GET_ACCOUNTS_GROUP':
            return (state = { ...state, accountsGroup: action.payload })
        case 'GET_ACCOUNTS_TABLE':
            return (state = { ...state, accountsTable: action.payload })
        case 'GET_ALL_ACCOUNTS':
            return (state = { ...state, allAccounts: [...state.allAccounts, action.payload] })
        case 'SET_ACCOUNTS':
            console.log(action.payload)
            return (state = { ...state, allAccounts: [...action.payload] })
        case 'IS_LOADING_ACCOUNTS':
            return (state = { ...state, isLoadingAccounts: true })
        case 'ISNT_LOADING_ACCOUNTS':
            return (state = { ...state, isLoadingAccounts: false })
        case 'SET_EXTRA_ACCOUNT':
            return (state = { ...state, extraAccounts: action.payload })

        default:
            return state
    }
}
export default datas
