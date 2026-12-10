import React, { forwardRef, useState, useImperativeHandle } from 'react'
import ActionDialog from '../modal/ActionDialog'
import useReq from '../../utils/services/journals/useReq'
import useLoading from '../../utils/hooks/useLoading'

const DeleteActionDialog = forwardRef(({ name, placeholder, onSuccessDelete, loadingParent, url, onDelete }, ref) => {
    const [openDeleteDialog, setOpenDeleteDialog] = useState(false)
    const [req] = useReq()
    const { loading, stopLoading, playLoading } = useLoading()
    const handleOpenDeleteDialog = () => setOpenDeleteDialog(true)
    const handleCloseDeleteDialog = () => setOpenDeleteDialog(false)



    useImperativeHandle(ref, () => ({
        onOpen: handleOpenDeleteDialog,
        onClose: handleCloseDeleteDialog,
    }))

    const handleRemove = () => {
        if (onDelete) {
            return onDelete
        }
        playLoading()
        req(url, 'DELETE')
            .then(() => {
                stopLoading()
                handleCloseDeleteDialog()
                onSuccessDelete()
            })
            .catch(() => {
                stopLoading()
            })
    }

    return (
        <ActionDialog
            onClick={handleRemove}
            onClose={handleCloseDeleteDialog}
            loading={loadingParent || loading}
            open={openDeleteDialog}
            content={`شما قصد حذف ${name} ' ${placeholder} ' را دارید، آیا مطمئن هستید؟`}
            title={`حذف ${name}`}
            actions={{close: "لغو", click: "بله", color: 'primary'}}
        />
    )
})
DeleteActionDialog.displayName = 'DeleteActionDialog'
export default DeleteActionDialog
