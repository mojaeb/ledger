import { environments } from '../../../configs'
import Axios from 'axios'
import { getJournalById } from '../../urls'

const  createJournals  = (token, bookId, journal, tenantID, isEdit)=>{

    const url = !isEdit.status ? `${environments.api}journals?bookId=${bookId}` : getJournalById(isEdit.id, bookId)
    // return axios as promise function

    return new Promise((resolve, reject) => {
        Axios({
            method: !isEdit.status ? 'post' : 'put',
            url: url,
            data: journal,
            headers: {
                Authorization: `Bearer ${token}`,
                'Content-Type': 'application/json',
                'X-TenantID': tenantID,
            },
        })
            .then(res => resolve(res))
            .catch(err => reject(err))
    })
}

export default createJournals;