import { useCallback } from 'react'
import { useSelector } from 'react-redux'
import Axios from 'axios'
import { useTranslation } from 'react-i18next'
import { useSnackbar } from 'notistack'


const HTTP_RESPONSE_STATUS = {
    create: 201,
    conflict: 409,

}
const METHODS = {
    'post': 'POST',
    'delete': 'DELETE',
    'update': 'PUT',
    'get': 'GET',
}


export default function useReq() {
    const token = useSelector(state => state.oidc.user && state.oidc.user.access_token)
    const tenant = useSelector(state => state.view.tenant && state.view.tenant.id)
    const zoneAddress = useSelector(state => state.view.tenant && state.view.tenant.zoneAddress)
    const { t } = useTranslation()
    const { enqueueSnackbar } = useSnackbar()


    const get = useCallback((
        url,
        method = 'get',
        data = {},
        disableToast = false,
        prefixZoneAddress = true,
    ) => {
        return new Promise((resolve, reject) => {
            Axios({
                method,
                baseURL: prefixZoneAddress ? zoneAddress + '/v1/' : '',
                url,
                headers: {
                    Authorization: `Bearer ${token}`,
                    'Content-Type': 'application/json',
                    'X-TenantID': tenant,
                },
                data,
            })
                .then(res => {
                    if (res.status === HTTP_RESPONSE_STATUS.create && typeof res.data?.message === 'string' && res.data.message.trim()) {
                        enqueueSnackbar(
                            res.data.message,
                            { variant: 'success' },
                        )
                    }
                    if (method.toUpperCase() === METHODS.delete && typeof res.data?.message === 'string' && res.data.message.trim()) {
                        enqueueSnackbar(
                            res.data.message,
                            { variant: 'success' },
                        )
                    }
                    resolve(res)
                })
                .catch(err => {
                    if (!disableToast) {

                        if (!err.response) {
                            enqueueSnackbar(
                                t('alarms.toasts.error_internet_connection'),
                                { variant: 'error' },
                            )
                            reject(err)
                        } else {
                            if (err.response && err.response.data.message) {
                                if (Array.isArray(err.response.data.message)) {
                                    err.response.data.message.forEach((m) => {
                                        enqueueSnackbar(m, { variant: 'error' })
                                    })
                                } else {
                                    enqueueSnackbar(err.response.data.message.toString(), { variant: 'error' })
                                }
                            }
                            reject(err)
                        }
                    }
                })
        })
    }, [enqueueSnackbar, t, tenant, token, zoneAddress])


    return [get]
}
