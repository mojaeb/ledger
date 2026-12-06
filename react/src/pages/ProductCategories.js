import React, { Suspense, useEffect, useState } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import Paper from '@mui/material/Paper'
import { Autocomplete, Button, CircularProgress } from '@mui/material'
import { deleteCategoryURL, getCategoriesURL, saveAndUpdateCategoryURL } from '../utils/urls'
import useReq from '../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import useFormState from '../utils/hooks/useFormState'
import { useTranslation } from 'react-i18next'
import Dialog from '@mui/material/Dialog'
import DialogTitle from '@mui/material/DialogTitle'
import DialogContent from '@mui/material/DialogContent'
import Typography from '@mui/material/Typography'
import TextField from '@mui/material/TextField'
import DialogActions from '@mui/material/DialogActions'
import IconButton from '@mui/material/IconButton'
import RotateLeftSharpIcon from '@mui/icons-material/RotateLeftSharp'
import ActionDialog from '../components/modal/ActionDialog'
import useRouteName from '../utils/hooks/useRouteName'
import { useSnackbar } from 'notistack'

const CategoriesTree = React.lazy(() => import("../components/CategoriesTree"))


const defaultSelectedItem = {name: 'بدون سرگروه', parent: 0}


function CreateCategory({categories: categoriesItems, onClose, editState, open, loading, onSave, defaultParent}) {
    const categories = [defaultSelectedItem, ...categoriesItems]
    const {enqueueSnackbar} = useSnackbar();
    const initialState = {parent: null, name: ''}
    const [form, setForm, resetForm, setAllFormState] = useFormState(initialState)
    const handleClose = () => {
        resetForm()
        onClose()
    }
    const handleSaveForm = () => {
        if (!form.name) {
            return enqueueSnackbar("فیلد نام خالی است", {variant: 'error'})
        }
        onSave(form, editState && editState.id, () => {
            resetForm()
        })
    }
    const {t} = useTranslation()
    const tPrefix = "product.category.create-and-update-dialog"

    useEffect(() => {
        if (open && editState) {
            setAllFormState({
                ...form,
                name: editState.name,
                parent: editState.parent
            })
        } else if (!open && editState) {
            setAllFormState(initialState)
        }
    }, [open])

    useEffect(() => {
        if (defaultParent) {
            setForm.parent.set(defaultParent)
        }
    }, [defaultParent])

    return (
        <Dialog fullWidth={true} maxWidth={'xs'} onClose={handleClose} aria-labelledby="customized-dialog-title" open={open}>
            <DialogTitle id="customized-dialog-title">
                {!!editState ? "ویرایش دسته بندی" : "ایجاد دسته بندی"}
            </DialogTitle>
            <DialogContent dividers>
                <div style={{display: 'flex', flexDirection: 'row', alignItems: 'flex-end', justifyContent:'space-between'}} >
                    <Typography style={{marginLeft: 20}}>سرگروه*</Typography>
                    <Autocomplete
                        options={categories}
                        autoHighlight
                        disabled={Boolean(editState)}
                        defaultValue={defaultSelectedItem}
                        getOptionLabel={(option) => option?.name ?? ''}
                        onChange={(_ , value) => setForm.parent.set(value)}
                        value={form.parent ? form.parent : defaultSelectedItem}
                        style={{ width: '70%' }}
                        renderInput={(params) => <TextField {...params}  />}
                    />
                </div>
                <br/>
                <div style={{display: 'flex', flexDirection: 'row', alignItems: 'flex-end', justifyContent:'space-between'}}>
                    <Typography style={{marginLeft: 30}}>نام*</Typography>
                    <TextField multiline style={{width: '70%'}} value={form.name} onChange={setForm.name.setText} />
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






const handleGroup = (arr) => {
    function groupBy(parentId = 0) {
        return arr.reduce((acc, curr) => {
            if (curr.parent_id === parentId) {
                acc.push({...curr, children: groupBy(curr.id)})
            }
            return acc
        }, [])
    }
    return groupBy()
}

export const TreeComponent = ({ state, ...props }) => {
    return (
        <Suspense fallback={<span/>}>
            <CategoriesTree
                data={handleGroup(state)}
                {...props}
            />
        </Suspense>
    )
}

export default function ProductCategories({isDropDown, onClick}) {
    useRouteName({route: isDropDown ? null : "products.categories", translation: true})
    const [state, setState ] = useState([])
    const {loading, stopLoading, playLoading} = useLoading()
    const initialState = { status: false, states: {defaultParent: null, editObject: null}}
    const [createAndUpdateModal, setCreateAndUpdateModal] = useState(initialState)
    const [deleteDialogStatus, setDeleteDialogStatus] = useState(null)
    const [cloneDialogStatus, setCloneDialogStatus] = useState(null)

    const handleOpenCreateAndUpdateModalForAdd = () => setCreateAndUpdateModal({ ...createAndUpdateModal, status: true, states: {...createAndUpdateModal.states, defaultParent: null} })
    const handleCreateByParent = (parentObj) => setCreateAndUpdateModal({ ...createAndUpdateModal, status: true, states: {...createAndUpdateModal.states, defaultParent: parentObj} })
    const handleEdit = (obj) => {
        setCreateAndUpdateModal({...createAndUpdateModal, status: true, states: {...createAndUpdateModal.states, editObject: obj}})
    }

    const handleCloseCreateAndUpdateModal = () => setCreateAndUpdateModal(initialState)
    const handleOpenDeleteDialog = obj => setDeleteDialogStatus(obj)
    const handleCloseDeleteDialog = () => setDeleteDialogStatus(null)
    const handleCloseCloneDialog = () => setCloneDialogStatus(null)
    const handleOpenCloneDialog = category => setCloneDialogStatus(category)

    const handleGetCategories = () => {
        playLoading()
        setState([])
        req(getCategoriesURL())
            .then(res => {
                setState(res.data.data)
                stopLoading()
            })
            .catch(() => stopLoading())
    }

    const handleDelete = () => {
        playLoading()
        req(deleteCategoryURL(deleteDialogStatus && deleteDialogStatus.id), 'delete')
            .then(() => {
                if (onClick) {
                    onClick({name: '', id: 0})
                }
                handleGetCategories()
                handleCloseDeleteDialog()
                stopLoading()
            })
            .catch(() => stopLoading())
    }
    const handleClone = () => {
        if (!cloneDialogStatus) return
        playLoading()
        req(`product-categories/${cloneDialogStatus.id}/clone-structure`, 'post', {
            destination_parent_id: cloneDialogStatus.parent_id || 0,
            name: `${cloneDialogStatus.name} (کپی)`,
        })
            .then(() => {
                handleCloseCloneDialog()
                handleGetCategories()
            })
            .catch(() => stopLoading())
    }
    const handleSave = (properties, editId, successfulCallback) => {
        playLoading()
        req(saveAndUpdateCategoryURL(editId), Boolean(editId) ? 'put' : 'post', {parent_id: properties.parent && properties.parent.id, name: properties.name})
            .then(res => {
                if (onClick) {
                    onClick({name: '', id: 0})
                }
                handleCloseCreateAndUpdateModal()
                handleGetCategories()
                successfulCallback()
            })
            .catch(() => stopLoading())
    }
    const [req] = useReq()
    useEffect(() => {
        handleGetCategories()
    }, [])

    if (isDropDown) {
        return (
            <div style={{height: '100%', overflow: 'auto', position: 'relative'}}>
                <div style={{position: 'absolute', top: 0, width: '100%'}}><LoadingView loading={loading} /></div>
                <div style={{padding: 10}}>{!loading && !state.length ? (
                    <Typography variant={"body2"} color={'textSecondary'}>دسته بندی وجود ندارد</Typography>
                ) : null}</div>
                <div style={{paddingRight: 15, paddingTop: 10}}>
                    <TreeComponent
                        state={state}
                        onAdd={handleCreateByParent}
                        onDelete={handleOpenDeleteDialog}
                        onEdit={handleEdit}
                        onClone={handleOpenCloneDialog}
                        onClick={onClick}
                    />
                </div>
                <CreateCategory
                    loading={loading}
                    onClose={handleCloseCreateAndUpdateModal}
                    open={createAndUpdateModal.status}
                    editState={createAndUpdateModal.states.editObject}
                    defaultParent={createAndUpdateModal.states.defaultParent}
                    onSave={handleSave}
                    categories={state}
                />
                <ActionDialog
                    onClick={handleDelete}
                    onClose={handleCloseDeleteDialog}
                    open={Boolean(deleteDialogStatus)}
                    loading={loading}
                    actions={{click: 'حذف', close: 'لغو', color: 'primary'}}
                    title={"حذف دسته بندی"}
                    content={`آیا از حذف دسته بندی ' ${deleteDialogStatus && deleteDialogStatus.name} ' اطمینان دارید؟`}
                />
                <ActionDialog
                    onClick={handleClone}
                    onClose={handleCloseCloneDialog}
                    open={Boolean(cloneDialogStatus)}
                    loading={loading}
                    actions={{click: 'کپی ساختار', close: 'لغو', color: 'primary'}}
                    title="کپی ساختار دسته کالا"
                    content={`زیرشاخه‌ها و کالاهای «${cloneDialogStatus && cloneDialogStatus.name}» کپی شوند؟ موجودی و قیمت کپی نمی‌شوند.`}
                />
            </div>
        )
    }

    return (
        <Layout>
            <GridView targetStyle={{ paddingTop: 10}} scrollable={false} padding={10}>
                <Paper style={{padding: '10px 15px', display: 'flex', flexDirection: 'row-reverse', alignItems:'center'}}>
                    <Button variant={'contained'} color={'primary'} onClick={handleOpenCreateAndUpdateModalForAdd}>جدید</Button> &nbsp;&nbsp;&nbsp;
                    <IconButton onClick={handleGetCategories} size={'small'}><RotateLeftSharpIcon/></IconButton>
                </Paper>
                <Paper style={{height: '100%', overflow: 'auto', position: 'relative'}}>
                    <div style={{position: 'absolute', top: 0, width: '100%'}}><LoadingView loading={loading}  /></div>
                    <div style={{padding: 20}}>
                        {!loading && !state.length ? (
                            <Typography variant={'body2'} color={'textSecondary'}>دسته بندی وجود ندارد</Typography>
                        ) : null}
                        <TreeComponent
                            state={state}
                            onAdd={handleCreateByParent}
                            onDelete={handleOpenDeleteDialog}
                            onEdit={handleEdit}
                            onClone={handleOpenCloneDialog}
                        />
                    </div>
                </Paper>
            </GridView>
            <CreateCategory
                loading={loading}
                onClose={handleCloseCreateAndUpdateModal}
                open={createAndUpdateModal.status}
                editState={createAndUpdateModal.states.editObject}
                defaultParent={createAndUpdateModal.states.defaultParent}
                onSave={handleSave}
                categories={state}
            />
            <ActionDialog
                onClick={handleDelete}
                onClose={handleCloseDeleteDialog}
                open={Boolean(deleteDialogStatus)}
                loading={loading}
                actions={{click: 'حذف', close: 'لغو', color: 'primary'}}
                title={"حذف دسته بندی"}
                content={`آیا از حذف دسته بندی ' ${deleteDialogStatus && deleteDialogStatus.name} ' اطمینان دارید؟`}
            />
            <ActionDialog
                onClick={handleClone}
                onClose={handleCloseCloneDialog}
                open={Boolean(cloneDialogStatus)}
                loading={loading}
                actions={{click: 'کپی ساختار', close: 'لغو', color: 'primary'}}
                title="کپی ساختار دسته کالا"
                content={`زیرشاخه‌ها و کالاهای «${cloneDialogStatus && cloneDialogStatus.name}» کپی شوند؟ موجودی و قیمت کپی نمی‌شوند.`}
            />
        </Layout>
    )
}
