import { handleOpenToast } from '../../../../services/actions/events.action'
import { handleDeleteAccount } from '../../../../services/actions/datas.action'

export default function handleGetIdAndDelete(dispatch, t, handleClose, accountsTable, id, token, setLoading, tenant ,handleCloseWhenSucceed, zoneAddress) {
    setLoading(true)
    handleDeleteAccount(dispatch, accountsTable, id, token, tenant, zoneAddress)
        .then(() => {
            handleCloseWhenSucceed()
            setLoading(false)
            handleOpenToast(dispatch, {
                message: t('alarms.delete.success'),
                type: 'success',
            })
        })
        .catch((err) => {
            handleClose()
            handleOpenToast(dispatch, {
                message: err.response && err.response.data.message,
                type: 'error',
            })
        })
}
