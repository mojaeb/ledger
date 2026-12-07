import ActionDialog from '../modal/ActionDialog'
import React from 'react'
import { useTranslation } from 'react-i18next'

const ReturnToReceiveModal = ({onClose, open, onSave, loading}) => {
    const {t} = useTranslation()
    return (
        <ActionDialog
            onClose={onClose}
            open={open}
            loading={loading}
            onClick={onSave}
            title={t("chequeList.modals.changeToReceive.title")}
            content={t("chequeList.modals.changeToReceive.content")}
            actions={{close: t("chequeList.modals.general.cancel"), click: t("chequeList.modals.general.save"), color: 'primary'}}
        />
    )
}

export default ReturnToReceiveModal