import React, { useEffect, useState } from 'react'
import Dialog from '@mui/material/Dialog'
import DialogTitle from '@mui/material/DialogTitle'
import DialogContent from '@mui/material/DialogContent'
import Typography from '@mui/material/Typography'
import { RECEIVE_AND_PAY_TYPES } from '../../pages/ReceivePay.page'
import SearchableList from '../searchableList.component'
import { getExtraAccountByTypeURL } from '../../utils/urls'
import MomentDatePicker from '../../material/momentDatePicker'
import DialogActions from '@mui/material/DialogActions'
import Button from '@mui/material/Button'
import CircularProgress from '@mui/material/CircularProgress'
import { CHEQUE_STATUSES } from '../../pages/ChequeList'
import moment from 'moment'
import { useSnackbar } from 'notistack'
import { useTranslation } from 'react-i18next'


// "general": {
//     "cancel": "لغو",
//         "save": "ذخیره",
//         "type": "نوع    ",
//         "extraAccount": "حساب   ",
//         "datetime":  "تاریخ  "
// },
// "changeToPass": {
//     "bank": "بانک",
//         "cash": "صندوق",
//         "salary": "تنخواه گردان",
//         "title": "پاس کردن چک دریافتنی"
// },
// "changeToTransferredBank": {
//     "title": ""
// },
// "changeToReturned": {
//     "title": ""
// },



const initialState = {
    datetime: new Date(),
    extraAccount: null
}

const useFormState = () => {
    const [state, setState] = useState(initialState)

    const handleSetState = (key, value) => setState({...state, [key]: value})
    const handleResetStates = () => setState(initialState)
    return {
        extraAccount: state.extraAccount,
        datetime: state.datetime,
        setExtraAccount: value => handleSetState('extraAccount', value),
        setDatetime: value => handleSetState('datetime', value),
        resetStates: handleResetStates
    }
}


export default function ChangeChequeStatusToBankModal ({loading, onCancel, open, onSave}) {
    const {extraAccount, datetime, setExtraAccount, setDatetime, resetStates} = useFormState()
    const {enqueueSnackbar} = useSnackbar()
    const {t} = useTranslation()
    const handleSave = () => {
        console.log(extraAccount, datetime)
        if (!extraAccount)
            return enqueueSnackbar(t("chequeList.modals.validations.extraIsNull"), {variant: 'error'})
        else if (!datetime)
            return enqueueSnackbar(t("chequeList.modals.validations.datetimeIsNull"), {variant: 'error'})
        onSave(
            extraAccount,
            RECEIVE_AND_PAY_TYPES.bank,
            CHEQUE_STATUSES.ChequeTransferredToBank,
            moment(datetime).toISOString()
        )
    }

    useEffect(() => {
        if (!open) {
            resetStates()
        }
    }, [open])
    return (
        <Dialog fullWidth={true} maxWidth={'xs'} onClose={() => {}} aria-labelledby="customized-dialog-title" open={open}>
            <DialogTitle id="customized-dialog-title">
                {t("chequeList.modals.changeToTransferredBank.title")}
            </DialogTitle>
            <DialogContent dividers>
                <div style={{display: 'flex', flexDirection: 'row', alignItems: 'flex-end'}}>
                    <Typography style={{marginLeft: 20}}>{t("chequeList.modals.general.datetime")}</Typography>
                    <MomentDatePicker style={{flex: 1}} value={datetime} isClickable={true} onDateChange={d => setDatetime(d)}/>
                </div>
                <br/>
                <div style={{display: 'flex', flexDirection: 'row', alignItems: 'flex-end'}}>
                    <Typography style={{marginLeft: 20}}>بانک</Typography>
                    <SearchableList
                        style={{flex: 1}}
                        value={extraAccount}
                        setItem={setExtraAccount}
                        childBy={ch => `${ch.code} ${ch.name}`}
                        uri={getExtraAccountByTypeURL}
                        cursorPagination
                        linkParams={RECEIVE_AND_PAY_TYPES.bank}
                    />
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