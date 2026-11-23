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
import { createUnitURL, deleteUnitURL, getUnitsURL } from '../utils/urls'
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


function CreateUnit({onClose, editState, open, loading, onSave}) {
    const [form, setForm, resetForm, setAllFormState] = useFormState({name: '', description: ''})
    const handleClose = () => {
        resetForm()
        onClose()
    }
    const handleSaveForm = () => {
        resetForm()
        onSave(form, editState && editState.id)
    }
    const {t} = useTranslation()
    const tPrefix = "product.units.create-and-update-dialog"

    useEffect(() => {
        if (open && editState) {
            setAllFormState({
                ...form,
                name: editState.name,
                description: editState.description
            })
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
                    <Typography style={{marginLeft: 30}}>{t(tPrefix + ".description")}</Typography>
                    <TextField multiline style={{width: '70%'}} value={form.description} onChange={setForm.description.setText} />
                </div>
                <br/>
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



const INITIAL_ANCHOR_STATE = {anchor: null, obj: null}

export  default function ProductUnitsPage() {
    useRouteName({route: "products.units", translation: true})
    const [createAndUpdateStatus, setCreateAndUpdateStatus] = useState(null)
    const [units, setUnits] = useState([])
    const {dateFormat} = useEnv()
    const {t} = useTranslation()
    const [req] = useReq()
    const {loading, stopLoading, playLoading} = useLoading()
    const [menuAnchorEl, setMenuAnchorEl] = useState(INITIAL_ANCHOR_STATE)
    const [deleteDialogStatus, setDeleteDialogStatus] = useState(false)


    const handleOpenCreateDialog = () => {

        setCreateAndUpdateStatus(() => {
            setMenuAnchorEl(INITIAL_ANCHOR_STATE)
            return true
        })

    }
    const handleCloseDeleteDialog = () => setDeleteDialogStatus(false)
    const handleOpenDeleteDialog = () => {
        handleCloseMenu()
        setCreateAndUpdateStatus(null)
        setDeleteDialogStatus(true)
    }

    const handleCloseCreateDialog = () => {
        setCreateAndUpdateStatus(null)
        setTimeout(() => setMenuAnchorEl({...menuAnchorEl, obj: null}), 0)
    }
    const handleGetUnits = () => {
        playLoading()
        req(getUnitsURL)
            .then(res => {
                setUnits(res.data.data)
                stopLoading()
            })
            .catch(err => stopLoading())
    }
    const handleSave = (formState, id) => {
        playLoading()
        req(createUnitURL(id), id ? 'put' : 'post', formState)
            .then(() => {
                handleGetUnits()
                handleCloseCreateDialog()
            })
            .catch(() => stopLoading())
    }
    const handleDelete = () => {
        req(deleteUnitURL(menuAnchorEl.obj.id), 'delete')
            .then(() => {
                stopLoading()
                handleGetUnits()
                handleCloseDeleteDialog()
            })
            .catch(() => stopLoading())
    }
    const handleCloseMenu = () => setMenuAnchorEl({...menuAnchorEl, anchor: null})
    const handleOpenMenu = (e, obj) => setMenuAnchorEl({anchor: e.target, obj})
    const handleEdit = () => {
        handleCloseMenu()
        setCreateAndUpdateStatus(true)
    }

    useEffect(() => {
        handleGetUnits()
    }, [])
    return (
        <Layout>
            <GridView scrollable={false} padding={10} targetStyle={{paddingTop: 10, paddingBottom: 10}}>
                <Paper style={{padding: '10px 15px', display: 'flex', flexDirection: 'row-reverse'}}>
                    <Button variant={'contained'} onClick={handleGetUnits} color={'primary'}>تهیه گزارش</Button>
                </Paper>
                <Paper style={{height: '100%'}}>
                    <LoadingView loading={loading}/>
                    <CustomTable
                        rows={units}
                        columns={generateColumns(dateFormat, t, handleOpenMenu)}
                        onFab={handleOpenCreateDialog}
                    />
                </Paper>
            </GridView>
            <CreateUnit
                hidden={createAndUpdateStatus}
                onClose={handleCloseCreateDialog}
                open={Boolean(createAndUpdateStatus)}
                loading={loading}
                onSave={handleSave}
                editState={menuAnchorEl.obj}
            />
            <ActionDialog
                open={deleteDialogStatus}
                onClose={handleCloseDeleteDialog}
                onClick={handleDelete}
                loading={loading}
                title={"حذف واحد"}
                content={`شما قصد حذف واحد ' ${menuAnchorEl.obj && menuAnchorEl.obj.name} ' را دارید، آیا مطمئن هستید؟`}
                actions={{close: 'خیر', click: 'بله', color: 'secondary'}}
            />
            <Menu
                anchorEl={menuAnchorEl.anchor}
                open={Boolean(menuAnchorEl.anchor)}
                onClose={handleCloseMenu}
            >
                <MenuItem onClick={handleOpenDeleteDialog} style={{width: 100}}>{t("receive-and-pay-list.table.menuItems.delete")}</MenuItem>
                <MenuItem onClick={handleEdit}>{t("receive-and-pay-list.table.menuItems.edit")}</MenuItem>
            </Menu>

        </Layout>
    )
}



const generateColumns = (dateformat, t, onOpenMenu) => {
    const formatDatetime = (row, col) => dateformat(row[col])
    return [
        {key: 'id', label: 'شناسه', visible: true, width: '10%'},
        {key: 'created_at', label: 'تاریخ ایجاد', visible: true, format: formatDatetime, width: '17%'},
        {key: 'name', label: 'نام', visible: true},
        {key: 'description', label: 'شرح', visible: true},
        { label: "عملیات" ,align: 'center', type: 'operator', onClick: (e, row) => onOpenMenu(e, row), visible: true, width: 130}

    ]
}