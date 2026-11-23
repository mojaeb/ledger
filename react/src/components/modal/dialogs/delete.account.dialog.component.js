import React, { useState } from 'react'
import { useDispatch } from 'react-redux'
import DeleteDialogComponent from '../../shared/DeleteDialogComponent'
import useEnv from '../../../utils/useEnv'

export default function DeleteAccountDialog(props) {
    const [loading, setLoading] = useState(false)
    const dispatch = useDispatch()
    const {token, tenant, t, zoneAddress} = useEnv()
    const handleDelete = () => {
        props.datas.handler(
            dispatch,
            t,
            props.handleClose,
            props.datas.accountsTable,
            props.datas.id,
            token,
            setLoading,
            tenant,
            props.handleCloseWhenSucceed,
            zoneAddress,
        )
    }
    return (
        <DeleteDialogComponent
            titleText={t('deletedialog.title')}
            contentText={t('deletedialog.description').replace('{%name}', props.datas.name)}
            cancelText={t('deletedialog.buttons.cancel')}
            agreeText={t('deletedialog.buttons.agree')}
            onClose={props.handleClose}
            onAgree={handleDelete}
            loading={loading}
        />
    )
}
