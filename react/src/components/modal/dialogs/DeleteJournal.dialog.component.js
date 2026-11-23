import React, { useState } from 'react'
import DeleteDialogComponent from '../../shared/DeleteDialogComponent'
import useEnv from '../../../utils/useEnv'
import useReq from '../../../utils/services/journals/useReq'
import { deleteJournalById } from '../../../utils/urls'

export default function DeleteJournalDialog(props) {
    const [loading, setLoading] = useState(false)
    const {t} = useEnv()
    const [req] = useReq();
    const handleDelete = () => {
        setLoading(true)
        req(deleteJournalById(props.datas.id), 'delete')
            .then(() => {
                setLoading(false)
                props.onSuccess()
                props.handleClose()
            })
            .catch(err => {
                console.log(err, err.response, err.status)
                props.handleClose();
            })
    }
    return (
        <DeleteDialogComponent
            titleText={t('journal_list.delete_dialog.title')}
            contentText={t('journal_list.delete_dialog.body').replace('{%name}', props.datas.name)}
            cancelText={t('deletedialog.buttons.cancel')}
            agreeText={t('deletedialog.buttons.agree')}
            onClose={props.handleClose}
            onAgree={handleDelete}
            loading={loading}
        />
    )
}
