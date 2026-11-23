import React, { useEffect, useState } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import Paper from '@mui/material/Paper'
import { Button } from '@mui/material'
import CustomTable from '../components/shared/CustomTable'
import useEnv from '../utils/useEnv'
import DialogTitle from '@mui/material/DialogTitle'
import DialogContent from '@mui/material/DialogContent'
import Typography from '@mui/material/Typography'
import MenuItem from '@mui/material/MenuItem'
import { createWarehouseURL, deleteWarehouseURL, getWarehousesURL } from '../utils/urls'
import DialogActions from '@mui/material/DialogActions'
import CircularProgress from '@mui/material/CircularProgress'
import Dialog from '@mui/material/Dialog'
import useFormState from '../utils/hooks/useFormState'
import TextField from '@mui/material/TextField'
import { useTranslation } from 'react-i18next'
import useReq from '../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import Menu from '@mui/material/Menu'
import ActionDialog from '../components/modal/ActionDialog'
import useRouteName from '../utils/hooks/useRouteName'
import { useSnackbar } from 'notistack'


export function CreateWarehouse({ onClose, editState, open, loading: parentLoading, onCreate }) {
    const [form, setForm, resetForm, setAllFormState] = useFormState({ name: '', description: '' })
    const [req] = useReq()
    const { enqueueSnackbar } = useSnackbar()
    const { loading, stopLoading, playLoading } = useLoading()
    const handleClose = () => {
        resetForm()
        onClose()
    }
    const handleSaveForm = () => {
        playLoading()
        if (form.name) {
            req(createWarehouseURL(editState && editState.id), editState && editState.id ? 'put' : 'post', form)
                .then((res) => {
                    stopLoading()
                    resetForm()
                    onCreate(res.data.data)
                })
                .catch(() => stopLoading())
        } else {
            stopLoading()
            enqueueSnackbar('نام را وارد نمایید', { variant: 'error' })
        }


    }
    const { t } = useTranslation()
    const tPrefix = 'product.warehouse.create-and-update-dialog'

    useEffect(() => {
        if (open && editState) {
            setAllFormState({
                ...form,
                name: editState.name,
                description: editState.description,
            })
        }
    }, [open])
    return (
        <Dialog fullWidth={true} disableBackdropClick={loading} maxWidth={'xs'} onClose={handleClose}
                aria-labelledby="customized-dialog-title" open={open}>
            <DialogTitle id="customized-dialog-title">
                {editState ? 'ویرایش انبار' : 'ایجاد انبار'}
            </DialogTitle>
            <DialogContent dividers>
                <div style={{
                    display: 'flex',
                    flexDirection: 'row',
                    alignItems: 'flex-end',
                    justifyContent: 'space-between',
                }}>
                    <Typography style={{ marginLeft: 20 }}>{t(tPrefix + '.name')}*</Typography>
                    <TextField style={{ width: '70%' }} value={form.name} onChange={setForm.name.setText}/>
                </div>
                <br/>
                <div style={{
                    display: 'flex',
                    flexDirection: 'row',
                    alignItems: 'flex-end',
                    justifyContent: 'space-between',
                }}>
                    <Typography style={{ marginLeft: 30 }}>{t(tPrefix + '.description')}</Typography>
                    <TextField multiline style={{ width: '70%' }} value={form.description}
                               onChange={setForm.description.setText}/>
                </div>
                <br/>
            </DialogContent>

            <DialogActions>
                <Button color={'primary'} disabled={loading || parentLoading} onClick={handleClose}>
                    {t(tPrefix + '.cancel')}
                </Button>
                <Button disabled={loading} variant={'contained'} color={'primary'} onClick={handleSaveForm}>
                    {t(`${tPrefix}${!editState ? '.ok' : '.edit'}`)}{loading &&
                <span>&nbsp;&nbsp;<CircularProgress size={10}/></span>}
                </Button>
            </DialogActions>
        </Dialog>
    )
}


export default function WarehousePage() {
    useRouteName({ route: 'products.warehouse', translation: true })
    const [createAndUpdateStatus, setCreateAndUpdateStatus] = useState(null)
    const [warehouses, setWarehouses] = useState([])
    const { dateFormat } = useEnv()
    const { t } = useTranslation()
    const [req] = useReq()
    const { loading, stopLoading, playLoading } = useLoading()
    const [menuAnchorEl, setMenuAnchorEl] = useState({ anchor: null, obj: null })
    const [deleteDialogStatus, setDeleteDialogStatus] = useState(false)


    const handleOpenCreateDialog = () => setCreateAndUpdateStatus(true)
    const handleCloseDeleteDialog = () => {
        setDeleteDialogStatus(false)
        setMenuAnchorEl({ anchor: null, obj: null })
    }
    const handleOpenDeleteDialog = () => {
        handleCloseMenu()
        setDeleteDialogStatus(true)
    }

    const handleCloseCreateDialog = () => {
        setCreateAndUpdateStatus(null)
        setTimeout(() => setMenuAnchorEl({ ...menuAnchorEl, obj: null }), 0)
    }
    const handleGetWarehouses = () => {
        playLoading()
        req(getWarehousesURL)
            .then(res => {
                setWarehouses(res.data.data)
                stopLoading()
            })
            .catch(err => stopLoading())
    }
    const handleDelete = () => {
        req(deleteWarehouseURL(menuAnchorEl.obj.id), 'delete')
            .then(() => {
                stopLoading()
                handleGetWarehouses()
                handleCloseDeleteDialog()
            })
            .catch(() => stopLoading())
    }
    const handleCloseMenu = () => setMenuAnchorEl({ ...menuAnchorEl, anchor: null })
    const handleOpenMenu = (e, obj) => setMenuAnchorEl({ anchor: e.target, obj })
    const handleEdit = () => {
        handleCloseMenu()
        handleOpenCreateDialog(true)
    }
    const handleCreateSuccessful = () => {
        handleCloseCreateDialog()
        handleGetWarehouses()
    }

    useEffect(() => {
        handleGetWarehouses()
    }, [])
    return (
        <Layout>
            <GridView scrollable={false} padding={10} targetStyle={{ paddingTop: 10, paddingBottom: 10 }}>
                <Paper style={{ padding: '10px 15px', display: 'flex', flexDirection: 'row-reverse' }}>
                    <Button variant={'contained'} onClick={handleGetWarehouses} color={'primary'}>تهیه گزارش</Button>
                </Paper>
                <Paper style={{ height: '100%' }}>
                    <LoadingView loading={loading}/>
                    <CustomTable
                        rows={warehouses}
                        columns={generateColumns(dateFormat, t, handleOpenMenu)}
                        onFab={handleOpenCreateDialog}
                    />
                </Paper>
            </GridView>
            <CreateWarehouse
                hidden={createAndUpdateStatus}
                onClose={handleCloseCreateDialog}
                open={Boolean(createAndUpdateStatus)}
                loading={loading}
                onCreate={handleCreateSuccessful}
                editState={menuAnchorEl.obj}
            />
            <ActionDialog
                open={deleteDialogStatus}
                onClose={handleCloseDeleteDialog}
                onClick={handleDelete}
                loading={loading}
                title={'حذف انبار'}
                content={`شما قصد حذف انبار '${menuAnchorEl.obj && menuAnchorEl.obj.name}' را دارید، آیا مطمئن هستید؟`}
                actions={{ close: 'خیر', click: 'بله', color: 'secondary' }}
            />
            <Menu
                anchorEl={menuAnchorEl.anchor}
                open={Boolean(menuAnchorEl.anchor)}
                onClose={handleCloseMenu}
            >
                <MenuItem onClick={handleOpenDeleteDialog}
                          style={{ width: 100 }}>{t('receive-and-pay-list.table.menuItems.delete')}</MenuItem>
                <MenuItem onClick={handleEdit}>{t('receive-and-pay-list.table.menuItems.edit')}</MenuItem>
            </Menu>

        </Layout>
    )
}


const generateColumns = (dateformat, t, onOpenMenu) => {
    const formatDatetime = (row, col) => dateformat(row[col])
    return [
        { key: 'id', label: 'شناسه', visible: true, width: '10%' },
        { key: 'created_at', label: 'تاریخ ایجاد', visible: true, format: formatDatetime, width: '17%' },
        { key: 'name', label: 'نام', visible: true },
        { key: 'description', label: 'شرح', visible: true },
        {
            label: 'عملیات',
            align: 'center',
            type: 'operator',
            onClick: (e, row) => onOpenMenu(e, row),
            visible: true,
            width: 130,
        },

    ]
}