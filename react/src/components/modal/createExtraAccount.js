import React from 'react'
import Dialog from '@mui/material/Dialog'
import Grid from '@mui/material/Grid'
import CreateExtraAccountModal from './create.extra.account.modal.component'
import { makeStyles } from 'tss-react/mui'


export default function CreateExtraAccountDialog({
    open = false,
    onClose,
    onSuccess,
    account = null,
    defaultType,
}) {
    return (
        <CreateExtraAccountModal
            open={open}
            defaultType={defaultType}
            onClose={onClose}
            onSuccess={onSuccess}
            datas={{ extra: account, isEdit: false }}
        />
    )
}

