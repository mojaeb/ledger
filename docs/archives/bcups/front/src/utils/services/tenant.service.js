import Axios from 'axios'

export const getService = (url, tenantId, token, zoneAddress) => {
    return Axios.get(`${zoneAddress}/v1/${url}`, {
        headers: {
            Authorization: `Bearer ${token}`,
            'X-TenantID': tenantId,
        }
    })
}

