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
import { createTaxURL, deleteTaxURL, getTaxesURL } from '../utils/urls'
import DialogActions from '@mui/material/DialogActions'
import CircularProgress from '@mui/material/CircularProgress'
import Dialog from '@mui/material/Dialog'
import useFormState from '../utils/hooks/useFormState'
import TextField from '@mui/material/TextField'
import { useTranslation } from 'react-i18next'
import NumberField from '../components/InputFields/NumberField'
import useReq from '../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import Menu from '@mui/material/Menu'
import ActionDialog from '../components/modal/ActionDialog'
import { useSnackbar } from 'notistack'
import useRouteName from '../utils/hooks/useRouteName'


function CreateDialog({onClose, editState, open, loading, onSave}) {
    const tPrefix = "product.tax.create-and-update-dialog"
    const [form, setForm, resetForm, setAllFormState] = useFormState({name: '', percent: '', description: ''})
    const {enqueueSnackbar} = useSnackbar()
    const handleClose = () => {
        resetForm()
        onClose()
    }

    const handleSaveForm = () => {
        if (!form.name)
            return enqueueSnackbar(t(tPrefix + ".validations.name"), {variant: 'error'})
        if (!form.percent)
            return enqueueSnackbar(t(tPrefix + ".validations.percent"), {variant: 'error'})
        resetForm()
        onSave({ ...form, percent: parseInt(form.percent) }, editState && editState.id)
    }
    const {t} = useTranslation()

    useEffect(() => {
        if (open && editState) {
            setAllFormState({...form, name: editState.name, percent: editState.percent, description: editState.description})
        }
    }, [open])
    return (
        <Dialog fullWidth={true} maxWidth={'xs'} onClose={handleClose} aria-labelledby="customized-dialog-title" open={open}>
            <DialogTitle id="customized-dialog-title">
                {t(`${tPrefix}${!!editState ? ".edit-title" : ".create-title"}`)}
            </DialogTitle>

            <DialogContent dividers>
                <div style={{display: 'flex', flexDirection: 'row', alignItems: 'flex-end', justifyContent:'space-between'}}>
                    <Typography style={{marginLeft: 20}}>{t(tPrefix + ".name")}*</Typography>
                    <TextField style={{width: '70%'}} value={form.name} onChange={setForm.name.setText}/>
                </div>
                <br/>
                <div style={{display: 'flex', flexDirection: 'row', alignItems: 'flex-end', justifyContent:'space-between'}}>
                    <Typography style={{marginLeft: 30}}>درصد *</Typography>
                    <NumberField style={{width: '70%'}} adornmentStyle={{margin: 0,}} value={form.percent} onChange={setForm.percent.setText} />
                </div>
                <br/>
                <div style={{display: 'flex', flexDirection: 'row', alignItems: 'flex-end', justifyContent:'space-between'}}>
                    <Typography style={{marginLeft: 30}}>{t(tPrefix + ".description")}</Typography>
                    <TextField multiline style={{width: '70%'}} value={form.description} onChange={setForm.description.setText} />
                </div>
            </DialogContent>
            <DialogActions>
                <Button color={'primary'} disabled={loading} onClick={handleClose} >
                    {t(tPrefix + ".cancel")}
                </Button>
                <Button disabled={loading} variant={'contained'} color={'primary'} onClick={handleSaveForm} >
                    {t(`${tPrefix}${!editState ? ".ok" : ".edit"}`)}{loading && <span>&nbsp;&nbsp;<CircularProgress size={10}/></span>}
                </Button>
            </DialogActions>
        </Dialog>
    )
}





export  default function ProductTaxPage() {
    useRouteName({route: "products.tax", translation: true})
    const [createAndUpdateStatus, setCreateAndUpdateStatus] = useState(null)
    const [taxes, setTaxes, reset] = useState([])
    const {dateFormat} = useEnv()
    const {t} = useTranslation()
    const [req] = useReq()
    const {loading, stopLoading, playLoading} = useLoading()
    const [menuAnchorEl, setMenuAnchorEl] = useState({anchor: null, obj: null})
    const [deleteDialogStatus, setDeleteDialogStatus] = useState(false)
    const handleOpenCreateDialog = () => setCreateAndUpdateStatus(true)
    const handleCloseDeleteDialog = () => setDeleteDialogStatus(false)
    const handleOpenDeleteDialog = () => {
        handleCloseMenu()
        setDeleteDialogStatus(true)
    }
    const handleCloseCreateDialog = () => {
        setCreateAndUpdateStatus(null)
    }
    const handleCloseMenu = () => setMenuAnchorEl({...menuAnchorEl, anchor: null})
    const handleOpenMenu = (e, obj) => setMenuAnchorEl({anchor: e.target, obj})
    const handleEdit = () => {
        handleCloseMenu()
        setCreateAndUpdateStatus(menuAnchorEl.obj)
    }



    const handleGetTaxes = () => {
        playLoading()
        req(getTaxesURL)
            .then(res => {
                setTaxes(res.data.data)
                stopLoading()
            })
            .catch(err => stopLoading())
    }
    const handleSave = (formState, id) => {
        playLoading()
        req(createTaxURL(id), id ? 'put' : 'post', formState)
            .then(() => {
                handleGetTaxes()
                handleCloseCreateDialog()
            })
            .catch(() => stopLoading())
    }
    const handleDelete = () => {
        req(deleteTaxURL(menuAnchorEl.obj.id), 'delete')
            .then(() => {
                stopLoading()
                handleGetTaxes()
                handleCloseDeleteDialog()
            })
            .catch(() => stopLoading())
    }



    useEffect(() => {
        handleGetTaxes()
    }, [])
    return (
        <Layout>
            <GridView scrollable={false} padding={10} targetStyle={{paddingTop: 10, paddingBottom: 10}}>
                <Paper style={{padding: '10px 15px', display: 'flex', flexDirection: 'row-reverse'}}>
                    <Button variant={'contained'} onClick={handleGetTaxes} color={'primary'}>تهیه گزارش</Button>
                </Paper>
                <Paper style={{height: '100%'}}>
                    <LoadingView loading={loading}/>
                    <CustomTable
                        rows={taxes}
                        columns={generateColumns(dateFormat, t, handleOpenMenu)}
                        onFab={handleOpenCreateDialog}
                    />
                </Paper>
            </GridView>
            <CreateDialog
                onClose={handleCloseCreateDialog}
                open={Boolean(createAndUpdateStatus)}
                loading={loading}
                onSave={handleSave}
                editState={typeof createAndUpdateStatus !== "boolean" && createAndUpdateStatus}
            />
            <ActionDialog
                open={deleteDialogStatus}
                onClose={handleCloseDeleteDialog}
                onClick={handleDelete}
                loading={loading}
                title={"حذف مالیات"}
                content={`شما قصد حذف مالیات ' ${menuAnchorEl.obj && menuAnchorEl.obj.name} ' را دارید، آیا مطمئن هستید؟`}
                actions={{close: 'لغو', click: 'حذف', color: 'primary'}}
            />
            <Menu
                anchorEl={menuAnchorEl.anchor}
                open={Boolean(menuAnchorEl.anchor)}
                onClose={handleCloseMenu}
            >
                <MenuItem onClick={handleOpenDeleteDialog} style={{width: 100}}>
                    {t("receive-and-pay-list.table.menuItems.delete")}
                </MenuItem>
                <MenuItem onClick={handleEdit}>
                    {t("receive-and-pay-list.table.menuItems.edit")}
                </MenuItem>
            </Menu>

        </Layout>
    )
}



const generateColumns = (dateformat, t, onOpenMenu) => {
    const formatDatetime = (row, col) => dateformat(row[col])
    return [
        {key: 'id', label: 'شناسه', visible: true, width: '10%'},
        {key: 'created_at', label: 'تاریخ ایجاد', visible: true, format: formatDatetime, width: '17%'},
        {key: 'name', label: 'نام', visible: true, },
        {key: 'percent', label: 'درصد', visible: true, },
        {key: 'description', label: 'شرح', visible: true},
        { label: "عملیات" ,align: 'center', type: 'operator', onClick: (e, row) => onOpenMenu(e, row), visible: true, width: 130}

    ]
}