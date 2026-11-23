import { useDispatch } from 'react-redux'
import { useTranslation } from 'react-i18next'

export const handleOpenToast = (dispatch, payload) => {
  dispatch({ type: "OPEN_TOAST", payload })
}
export const useToast = () => {
  const dispatch = useDispatch()
  const {t} = useTranslation();
  return (options) => {
    const message = options.translate ? t(options.translate) : options.message
    dispatch({
      type: "OPEN_TOAST", payload: {
        message: message,
        type: options.type,
      }
    })
    }


}



export const handleCloseToast = dispatch => {
  dispatch({ type: "CLOSE_TOAST" })
}
