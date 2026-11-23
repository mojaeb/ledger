import { useDispatch, useSelector } from 'react-redux'
import { useTranslation } from 'react-i18next'
import { useTheme } from '@mui/material/styles'
import { formatDateTime } from './index'
import { useSnackbar } from 'notistack'

export default function useEnv() {
    const oidcUser = useSelector(state => (state.oidc && state.oidc.user) || {})
    const tenant = useSelector(state => state.view.tenant)
    const tenantSettings = useSelector(state => state.view.tenantSettings)
    const selectedBook = useSelector(state => state.view.selectedBook)
    const { timeZone, dateType } = useSelector(state => state.view.settings)
    const dispatch = useDispatch()
    const { enqueueSnackbar } = useSnackbar()
    const profileName = (oidcUser.profile && oidcUser.profile.name) || ''
    const token = oidcUser.access_token
    const tenantId = tenant && tenant.id
    const zoneAddress = tenant && tenant.zoneAddress
    const bookId = selectedBook && selectedBook.id
    const { t } = useTranslation()
    const theme = useTheme()
    const direction = theme.direction
    const align = direction === 'rtl' ? 'right' : 'left'
    const isRTL = direction === 'rtl'
    const isLight = Boolean(theme.palette.mode === 'light')
    const isDark = !isLight

    const dateFormat = (value) => {
        return formatDateTime(new Date(value), timeZone, dateType)
    }
    const toast = ({ translate, message, type, param }) => {
        let result = translate ? t(translate) : message
        if (translate && param) {
            result = t(translate).replace(param.regex, param.text)
        }
        dispatch({
            type: 'OPEN_TOAST', payload: {
                message: result,
                type: type,
            },
        })
    }
    const successToast = (message, isTranslate) => {
        enqueueSnackbar(isTranslate ? t(message) : message, { variant: 'success' })
    }
    const errorToast = (message, isTranslate) => {
        enqueueSnackbar(isTranslate ? t(message) : message, { variant: 'error' })
    }
    return {
        translate: t,
        t,
        isRTL,
        token,
        tenant,
        bookId,
        tenantId,
        isDark,
        isLight,
        align,
        direction,
        toast,
        dateFormat,
        successToast,
        errorToast,
        profileName,
        tenantSettings,
        zoneAddress,
    }
}
