import { useSnackbar } from 'notistack'
import { CODE_FOR_PAYMENT_TYPES, PAYMENT_TYPES_WITH_CODE } from '../../pages/ReceivePay.page'
import React, { useEffect, useState } from 'react'
import moment from 'moment'
import Dialog from '@mui/material/Dialog'
import DialogTitle from '@mui/material/DialogTitle'
import DialogContent from '@mui/material/DialogContent'
import Typography from '@mui/material/Typography'
import Select from '@mui/material/Select'
import MenuItem from '@mui/material/MenuItem'
import SearchableList from '../searchableList.component'
import { getExtraAccountByTypeURL } from '../../utils/urls'
import MomentDatePicker from '../../material/momentDatePicker'
import DialogActions from '@mui/material/DialogActions'
import Button from '@mui/material/Button'
import { CHEQUE_STATUSES } from '../../pages/ChequeList'
import CircularProgress from '@mui/material/CircularProgress'
import { useTranslation } from 'react-i18next'



const PAYMENT_TYPES = [
    PAYMENT_TYPES_WITH_CODE.cash,
    PAYMENT_TYPES_WITH_CODE.bank,
]

const initialState = {
    type:  PAYMENT_TYPES[1],
    extraAccount: null,
    datetime: new Date(),
}
const useFormState = () => {
    const [state, setState] = useState(initialState)
    const handleSetState = (key, value) => setState({...state, [key]: value})
    return {
        type: state.type,
        extraAccount: state.extraAccount,
        datetime: state.datetime,
        setType: value => setState({...state, type: value, extraAccount: null}),
        setExtraAccount: value => handleSetState('extraAccount', value),
        setDatetime:value => handleSetState('datetime', value),
        resetFormStates: () => setState(initialState)
    }
}

const ChangeStateChequeToPassModal = ({open, onCancel, onSave, loading, isPayable, transferredBankAccountCode}) => {
    const isTransferred = Boolean(transferredBankAccountCode)
    const {enqueueSnackbar} = useSnackbar()
    const {type, extraAccount, datetime, setType, setExtraAccount, setDatetime, resetFormStates} = useFormState()
    const {t} = useTranslation()
    const handleChangeType = (e) => {
        setType(e.target.value)
    }
    const handleSave = () => {
        if (!extraAccount && !isTransferred)
            return enqueueSnackbar("حساب بانک خالی است", {variant: 'error'})
        else if (!datetime)
            return enqueueSnackbar("تاریخ خالی است", {variant: 'error'})
        onSave(
            transferredBankAccountCode ? {code: transferredBankAccountCode} : extraAccount,
            CODE_FOR_PAYMENT_TYPES[type],
            CHEQUE_STATUSES.ChequePassed,
            moment(datetime).toISOString()
        )
    }

    useEffect(() => {
        if (!open) {
            resetFormStates()
        }
    }, [open])
    return (
        <Dialog fullWidth={true} maxWidth={'xs'} onClose={() => {}} aria-labelledby="customized-dialog-title" open={open}>
            <DialogTitle id="customized-dialog-title">
                {t("chequeList.modals.changeToPass.title")}
            </DialogTitle>

            <DialogContent dividers>
                {!isPayable && !isTransferred ? (
                    <div style={{display: 'flex', flexDirection: 'row', alignItems: 'flex-end'}}>
                        <Typography style={{marginLeft: 40}}>{t("chequeList.modals.general.type")}</Typography>
                        <Select
                            labelId="demo-simple-select-label"
                            id="demo-simple-select"
                            value={type}
                            style={{flex: 1}}
                            onChange={handleChangeType}
                        >
                            {PAYMENT_TYPES.map((type, index) => (
                                <MenuItem key={index} value={type} >{t(`chequeList.modals.changeToPass.${CODE_FOR_PAYMENT_TYPES[type]}`)}</MenuItem>
                            ))}
                        </Select>
                    </div>
                ): null}
                <br/>
                {!isTransferred ? (
                    <div style={{display: 'flex', flexDirection: 'row', alignItems: 'flex-end'}}>
                        <Typography style={{marginLeft: 20}}>{t("chequeList.modals.general.extraAccount")}</Typography>
                        <SearchableList
                            style={{flex: 1}}
                            value={extraAccount}
                            setItem={setExtraAccount}
                            childBy={ch => `${ch.code} ${ch.name}`}
                            uri={getExtraAccountByTypeURL}
                            cursorPagination
                            linkParams={CODE_FOR_PAYMENT_TYPES[type]}
                        />
                    </div>
                ) : null}

                <br/>
                <div style={{display: 'flex', flexDirection: 'row', alignItems: 'flex-end'}}>
                    <Typography style={{marginLeft: 30}}>{t("chequeList.modals.general.datetime")}</Typography>
                    <MomentDatePicker style={{flex: 1}} value={datetime} isClickable={true} onDateChange={d => setDatetime(d)}/>
                </div>
                <br/>
            </DialogContent>
            <DialogActions>
                <Button color={'primary'} onClick={onCancel} >
                    {t("chequeList.modals.general.cancel")}
                </Button>
                <Button disabled={loading} variant={'contained'} color={'primary'} onClick={handleSave} >
                    {t("chequeList.modals.general.save")}{loading && <span>&nbsp;&nbsp;<CircularProgress size={10}/></span>}
                </Button>
            </DialogActions>
        </Dialog>
    )
}

export default ChangeStateChequeToPassModal