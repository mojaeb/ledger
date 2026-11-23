import { addAccountItem, deleteAccountItem, getAccountByGroupIdApi, getAccountGroupApi } from '../apis'

export const getGroupAccounts = (dispatch, token, tenant, baseURL , callback, error) => {
    getAccountGroupApi(token, tenant, baseURL)
        .then(data => {
            dispatch({
                type: 'GET_ACCOUNTS_GROUP',
                payload: data,
            })
            callback(data)
        })
        .catch(err => error(err))
}

export const handleAddAccountItem = (dispatch, token, state, datas, tenant) => {
    return new Promise((resolve, reject) => {
        addAccountItem(token, state, tenant)
            .then(res => {
                for (let i = 0; i < datas.length; i++) {
                    let elem = datas[i]
                    if (elem.children === undefined) {
                        elem.children = []
                    }
                    if (elem.id === state.type.id) {
                        elem.children.push({
                            ...res.data.data
                        })
                    }
                }
                dispatch({ type: 'GET_ALL_ACCOUNTS', payload: datas })
                resolve(res.data)
            })
            .catch(err => {
                reject(err)
            })
    })
}

export const handleDeleteAccount = (dispatch, accounts, id, token, tenant, zoneAddress) => {
    return new Promise((resolve, reject) => {
        deleteAccountItem(token, id, tenant, zoneAddress)
            .then(res => {
                for (var idx = 0; idx < accounts.length; idx++) {
                    let elem = accounts[idx]
                    if (elem.children && elem.children.length > 0) {
                        for (var i = 0; i < elem.children.length; i++) {
                            if (elem.children[i].id === id) {
                                accounts[idx].children.splice(i, 1)
                                break
                            }
                        }
                    }
                }
                dispatch({ type: 'GET_ALL_ACCOUNTS', payload: accounts })
                resolve()
                console.log('deleted', res, id)
            })
            .catch((err) => {
                reject(err)
            })
    })
}


export const getAccountsByGroupId = (dispatch, groupId, token, tenant, baseURL , callback, error) => {
    getAccountByGroupIdApi(token, groupId, tenant, baseURL)
        .then(accounts => {
            dispatch({
                type: 'GET_ACCOUNTS_TABLE',
                payload: accounts,
            })
            callback(accounts)
        })
        .catch(err => error(err))
}

