import React, { useEffect, useState } from 'react'
import Dialog from '@mui/material/Dialog'
import DialogTitle from '@mui/material/DialogTitle'
import DialogContent from '@mui/material/DialogContent'
import Typography from '@mui/material/Typography'
import MomentDatePicker from '../../material/momentDatePicker'
import DialogActions from '@mui/material/DialogActions'
import Button from '@mui/material/Button'
import CircularProgress from '@mui/material/CircularProgress'
import { CHEQUE_STATUSES } from '../../pages/ChequeList'
import moment from 'moment'
import { useSnackbar } from 'notistack'
import { useTranslation } from 'react-i18next'


const datetimeInitialState = null;

export default function ChangeChequeStatusToReturnedModal ({loading, onCancel, open, onSave}) {
    const [datetime, setDatetime] = useState(datetimeInitialState);
    const {enqueueSnackbar} = useSnackbar()
    const {t} = useTranslation()
    const handleSave = () => {
        if (!datetime)
            return enqueueSnackbar("تاریخ خالی است", {variant: 'error'})
        onSave(
            CHEQUE_STATUSES.ChequeReturned,
            moment(datetime).toISOString()
        )
    }
    const resetStates = () => {
        setDatetime(datetimeInitialState)
    }

    useEffect(() => {
        if (!open) resetStates()
    }, [open])
    return (
        <Dialog fullWidth={true} maxWidth={'xs'} onClose={() => {}} aria-labelledby="customized-dialog-title" open={open}>
            <DialogTitle id="customized-dialog-title">
                {t("chequeList.modals.changeToReturned.title")}
            </DialogTitle>

            <DialogContent dividers>
                <div style={{display: 'flex', flexDirection: 'row', alignItems: 'flex-end'}}>
                    <Typography>{t("chequeList.modals.general.datetime")} &nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;</Typography>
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