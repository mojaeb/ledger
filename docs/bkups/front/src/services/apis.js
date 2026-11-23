import Axios from 'axios'
import { deleteAccountByAccountIdURL, getAccountByGroupIdURL, getAccountGroupURL } from '../utils/urls'
import { environments } from '../configs'
import _ from 'lodash'

//axios api for connect to server and CRUD data

export function getAccountGroupApi(token, tenant, baseURL) {
    return new Promise((resolve, reject) => {
        Axios.get(getAccountGroupURL(), {
            baseURL: baseURL + '/v1/',
            headers: {
                Authorization: `Bearer ${token}`,
                'Content-Type': 'application/json',
                'X-TenantID': tenant,
            },
        })
            .then(data => resolve(data.data.data))
            .catch(err => reject(err))
    })
}


export const getAccountByGroupIdApi = (token, groupId, tenant, baseURL) => {
    return new Promise((resolve, reject) => {
        Axios.get(getAccountByGroupIdURL(groupId), {
            baseURL: baseURL + '/v1/',
            headers: {
                Authorization: `Bearer ${token}`,
                'Content-Type': 'application/json',
                'X-TenantID': tenant,
            },
        })
            .then(async res => {
                const { data } = res.data
                let level2 = {}
                for (let i of data) {
                    if (i.level === 2) {
                        if (_.hasIn(level2, i.parent_id)) {
                            level2[i.parent_id].push(i)
                        } else {
                            level2 = { ...level2, [i.parent_id]: [i] }
                        }
                    }
                }

                let level1 = []
                for (let i of data) {
                    if (i.level === 1 && i.parent_id === 0) {
                        i.children = level2[i.id]
                        level1.push(i)
                    }
                }
                resolve(level1)
            })
            .catch(err => reject(err))
    })
}




export const addAccountItem = (token, state, tenant, method = 'post', id = null, BaseURL) => {
    let data = {
        name: state.name,
        code: state.code.toString(),
        parent_id: state.parent_id,
        group_id: state.group_id,
        description: state.description,
    }
    return new Promise((resolve, reject) => {
        Axios({
            method: method,
            baseURL: BaseURL + '/v1/',
            url: `${environments.api}accounts${id ? `/${id}` : ''}`,
            headers: {
                Authorization: `Bearer ${token}`,
                'Content-Type': 'application/json',
                'X-TenantID': tenant,
            },
            data: { ...data },
        })
            .then(res => {
                resolve(res)
            })
            .catch(err => {
                reject(err)
            })
    })
}

export const deleteAccountItem = (token, itemId, tenant, baseURL) => {

    return new Promise((resolve, reject) => {
        Axios.delete(deleteAccountByAccountIdURL(itemId), {
            baseURL: baseURL + '/v1/',
            headers: {
                Authorization: `Bearer ${token}`,
                'Content-Type': 'application/json',
                'X-TenantID': tenant.id,
            },
        })
            .then(() => {
                resolve()
            })
            .catch(err => reject(err))
    })
}




export const getJournalsWithFilter = (token, bookId, page = 1, perPage = 15, tenant, filters, sortParam) => {
    console.log(filters)
    const url = `${environments.api}journals/search?book_id=${bookId}&page=${page}&perPage=${perPage}${sortParam}`
    return new Promise((resolve, reject) => {
        Axios({
            method: 'post',
            url: url,
            data: {
                filters,
            },
            headers: {
                Authorization: `Bearer ${token}`,
                'Content-Type': 'application/json',
                'X-TenantID': tenant,
            },
        })
            .then(resp => {
                console.log(resp)
                resolve(resp)
            })
            .catch(err => reject(err))
    })
}

