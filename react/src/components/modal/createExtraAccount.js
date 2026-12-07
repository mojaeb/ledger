import React from 'react'
import CreateExtraAccountModal from './create.extra.account.modal.component'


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

