import React, { useEffect, useState } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import Paper from '@mui/material/Paper'
import { Button, Checkbox, FormControlLabel, IconButton, MenuItem, TextField, Typography } from '@mui/material'
import CustomTable from '../components/shared/CustomTable'
import useEnv from '../utils/useEnv'
import DialogTitle from '@mui/material/DialogTitle'
import DialogContent from '@mui/material/DialogContent'
import DialogActions from '@mui/material/DialogActions'
import CircularProgress from '@mui/material/CircularProgress'
import Dialog from '@mui/material/Dialog'
import useFormState from '../utils/hooks/useFormState'
import { extraAccountTypeByIdURL, extraAccountTypesURL } from '../utils/urls'
import useReq from '../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import Menu from '@mui/material/Menu'
import ActionDialog from '../components/modal/ActionDialog'
import useRouteName from '../utils/hooks/useRouteName'
import { useSnackbar } from 'notistack'
import AddIcon from '@mui/icons-material/Add'
import DeleteIcon from '@mui/icons-material/Delete'


const emptyMeta = () => ({ key: '', title: '', placeholder: '', input_type: 'string', required: false })
const INPUT_TYPES = ['string', 'number', 'text', 'dropdown', 'radio', 'date']


function TypeDialog({ onClose, editState, open, loading, onSave }) {
    const { t } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [form, setForm, resetForm, setAllForm] = useFormState({
        name: '',
        key: '',
        code: '',
        meta_properties: [emptyMeta()],
    })

    const handleClose = () => {
        resetForm()
        onClose()
    }

    useEffect(() => {
        if (open && editState) {
            setAllForm({
                name: editState.name || '',
                key: editState.key || '',
                code: editState.code || '',
                meta_properties: (editState.meta_properties && editState.meta_properties.length)
                    ? editState.meta_properties
                    : [emptyMeta()],
            })
        }
        if (open && !editState) {
            resetForm()
        }
    }, [open, editState])

    const handleSave = () => {
        if (!form.name || !form.key || !form.code) {
            return enqueueSnackbar(t('extra-account-types.validations.required'), { variant: 'error' })
        }
        onSave({
            name: form.name,
            key: form.key,
            code: parseInt(form.code, 10),
            meta_properties: (form.meta_properties || []).filter(m => m.key && m.title).map(m => ({
                key: m.key,
                title: m.title,
                placeholder: m.placeholder || '',
                input_type: m.input_type || 'string',
                required: Boolean(m.required),
            })),
        }, editState && editState.id)
    }

    return (
        <Dialog fullWidth maxWidth="md" open={open} onClose={handleClose}>
            <DialogTitle>{editState ? t('extra-account-types.edit-title') : t('extra-account-types.create-title')}</DialogTitle>
            <DialogContent dividers>
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 12, marginBottom: 16 }}>
                    <TextField size="small" variant="outlined" label={t('extra-account-types.fields.name')} value={form.name} onChange={setForm.name.setText} />
                    <TextField size="small" variant="outlined" label={t('extra-account-types.fields.key')} value={form.key} onChange={setForm.key.setText} />
                    <TextField size="small" variant="outlined" label={t('extra-account-types.fields.code')} value={form.code} onChange={setForm.code.setText} helperText={t('extra-account-types.fields.code-helper')} />
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                    <Typography>{t('extra-account-types.meta.heading')}</Typography>
                    <Button size="small" startIcon={<AddIcon />} onClick={() => setForm.meta_properties.add(emptyMeta())}>
                        {t('extra-account-types.meta.add')}
                    </Button>
                </div>
                {(form.meta_properties || []).map((meta, index) => (
                    <div key={index} style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr 140px auto auto', gap: 8, marginTop: 8, alignItems: 'center' }}>
                        <TextField size="small" variant="outlined" label={t('extra-account-types.meta.key')} value={meta.key} onChange={(e) => setForm.meta_properties.edit(index, 'key', e.target.value)} />
                        <TextField size="small" variant="outlined" label={t('extra-account-types.meta.title')} value={meta.title} onChange={(e) => setForm.meta_properties.edit(index, 'title', e.target.value)} />
                        <TextField size="small" variant="outlined" label={t('extra-account-types.meta.placeholder')} value={meta.placeholder || ''} onChange={(e) => setForm.meta_properties.edit(index, 'placeholder', e.target.value)} />
                        <TextField select size="small" variant="outlined" label={t('extra-account-types.meta.input_type')} value={meta.input_type || 'string'} onChange={(e) => setForm.meta_properties.edit(index, 'input_type', e.target.value)}>
                            {INPUT_TYPES.map(type => <MenuItem key={type} value={type}>{type}</MenuItem>)}
                        </TextField>
                        <FormControlLabel control={<Checkbox color="primary" checked={Boolean(meta.required)} onChange={(e) => setForm.meta_properties.edit(index, 'required', e.target.checked)} />} label={t('extra-account-types.meta.required')} />
                        <IconButton size="small" onClick={() => setForm.meta_properties.remove(index)}><DeleteIcon fontSize="small" /></IconButton>
                    </div>
                ))}
            </DialogContent>
            <DialogActions>
                <Button onClick={handleClose}>{t('extra-account-types.actions.cancel')}</Button>
                <Button variant="contained" color="primary" disabled={loading} onClick={handleSave}>
                    {t('extra-account-types.actions.save')}{loading ? <span>&nbsp;<CircularProgress size={12} /></span> : null}
                </Button>
            </DialogActions>
        </Dialog>
    )
}


export default function ExtraAccountTypesPage() {
    const { t, dateFormat } = useEnv()
    useRouteName({ route: 'extra-account-types', translation: true })
    const [rows, setRows] = useState([])
    const [req] = useReq()
    const { loading, stopLoading, playLoading } = useLoading()
    const [dialog, setDialog] = useState(null)
    const [menu, setMenu] = useState({ anchor: null, obj: null })
    const [deleteOpen, setDeleteOpen] = useState(false)

    const load = () => {
        playLoading()
        req(`${extraAccountTypesURL}?page=1&perPage=200&orderBy=id:asc`)
            .then(res => {
                setRows(res.data.data || [])
                stopLoading()
            })
            .catch(() => stopLoading())
    }

    useEffect(() => { load() }, [])

    const handleSave = (form, id) => {
        playLoading()
        req(id ? extraAccountTypeByIdURL(id) : extraAccountTypesURL, id ? 'put' : 'post', form)
            .then(() => {
                setDialog(null)
                load()
            })
            .catch(() => stopLoading())
    }

    const handleDelete = () => {
        req(extraAccountTypeByIdURL(menu.obj.id), 'delete')
            .then(() => {
                setDeleteOpen(false)
                load()
            })
            .catch(() => stopLoading())
    }

    return (
        <Layout>
            <GridView scrollable={false} padding={10} targetStyle={{ paddingTop: 10, paddingBottom: 10 }}>
                <Paper style={{ height: '100%' }}>
                    <LoadingView loading={loading} />
                    <CustomTable
                        rows={rows}
                        onFab={() => setDialog(true)}
                        columns={[
                            { key: 'id', label: t('extra-account-types.list.id'), visible: true, width: '10%' },
                            { key: 'code', label: t('extra-account-types.list.code'), visible: true, width: '10%' },
                            { key: 'key', label: t('extra-account-types.list.key'), visible: true },
                            { key: 'name', label: t('extra-account-types.list.name'), visible: true },
                            { key: 'created_at', label: t('extra-account-types.list.created'), visible: true, format: (row, key) => dateFormat(row[key]) },
                            { label: t('extra-account-types.list.operations'), align: 'center', type: 'operator', visible: true, width: 130, onClick: (e, row) => setMenu({ anchor: e.target, obj: row }) },
                        ]}
                    />
                </Paper>
            </GridView>
            <TypeDialog open={Boolean(dialog)} editState={typeof dialog !== 'boolean' && dialog} loading={loading} onClose={() => setDialog(null)} onSave={handleSave} />
            <ActionDialog
                open={deleteOpen}
                onClose={() => setDeleteOpen(false)}
                onClick={handleDelete}
                loading={loading}
                title={t('extra-account-types.delete.title')}
                content={t('extra-account-types.delete.message').replace('%name%', menu.obj && menu.obj.name)}
                actions={{ close: t('extra-account-types.actions.cancel'), click: t('extra-account-types.actions.delete'), color: 'secondary' }}
            />
            <Menu anchorEl={menu.anchor} open={Boolean(menu.anchor)} onClose={() => setMenu({ ...menu, anchor: null })}>
                <MenuItem onClick={() => { setDialog(menu.obj); setMenu({ ...menu, anchor: null }) }}>{t('extra-account-types.actions.edit')}</MenuItem>
                <MenuItem onClick={() => { setDeleteOpen(true); setMenu({ ...menu, anchor: null }) }}>{t('extra-account-types.actions.delete')}</MenuItem>
            </Menu>
        </Layout>
    )
}
