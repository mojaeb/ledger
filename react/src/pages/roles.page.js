import React, { useState } from 'react'
import GeneralListPage, { LIST_COLUMN_TYPES } from '../components/shared/GeneralList'
import { rolesByIdURL, searchRolesURL, getRulesURL } from '../utils/urls'
import Dialog from '@mui/material/Dialog'
import DialogTitle from '@mui/material/DialogTitle'
import DialogContent from '@mui/material/DialogContent'
import DialogActions from '@mui/material/DialogActions'
import { Button, TextField } from '@mui/material'
import useReq from '../utils/services/journals/useReq'
import useLoading from '../utils/hooks/useLoading'
import useFormState from '../utils/hooks/useFormState'
import { useSnackbar } from 'notistack'
import useEnv from '../utils/useEnv'


function RoleDialog({ open, onClose, editState, onSaved }) {
    const { t } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [req] = useReq()
    const { loading, stopLoading, playLoading } = useLoading()
    const [form, setForm, resetForm, setAllForm] = useFormState({ title: '', key: '' })

    React.useEffect(() => {
        if (open && editState) {
            setAllForm({ title: editState.title || '', key: editState.key || '' })
        }
        if (open && !editState) {
            resetForm()
        }
    }, [open, editState])

    const handleSave = () => {
        if (!form.title || !form.key) {
            return enqueueSnackbar(t('roles.validations.required'), { variant: 'error' })
        }
        playLoading()
        req(editState ? rolesByIdURL(editState.id) : getRulesURL(), editState ? 'put' : 'post', {
            title: form.title,
            key: form.key,
        })
            .then(() => {
                stopLoading()
                onSaved()
            })
            .catch(() => stopLoading())
    }

    return (
        <Dialog fullWidth maxWidth="xs" open={open} onClose={onClose}>
            <DialogTitle>{editState ? t('roles.edit-title') : t('roles.create-title')}</DialogTitle>
            <DialogContent dividers>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                    <TextField size="small" variant="outlined" label={t('roles.fields.title')} value={form.title} onChange={setForm.title.setText} />
                    <TextField size="small" variant="outlined" label={t('roles.fields.key')} value={form.key} onChange={setForm.key.setText} helperText={t('roles.fields.key-helper')} disabled={Boolean(editState)} />
                </div>
            </DialogContent>
            <DialogActions>
                <Button onClick={onClose}>{t('roles.actions.cancel')}</Button>
                <Button variant="contained" color="primary" disabled={loading} onClick={handleSave}>{t('roles.actions.save')}</Button>
            </DialogActions>
        </Dialog>
    )
}


function RolesPage() {
    const { t } = useEnv()
    const listRef = React.useRef()
    const [dialog, setDialog] = useState({ open: false, row: null })
    return (
        <React.Fragment>
            <GeneralListPage
                ref={listRef}
                columns={[
                    { key: 'id', label: t('roles.list.id'), filterable: true, type: LIST_COLUMN_TYPES.number },
                    { key: 'title', label: t('roles.list.title'), filterable: true, type: LIST_COLUMN_TYPES.text },
                    { key: 'key', label: t('roles.list.key'), filterable: true, type: LIST_COLUMN_TYPES.text },
                ]}
                hasPagination={false}
                ignoreBookId={true}
                url={searchRolesURL()}
                method={'post'}
                onAdd={() => setDialog({ open: true, row: null })}
                operators={{
                    edit: { onClick: (row) => setDialog({ open: true, row }) },
                    delete: {
                        onDeleteUrl: (row) => rolesByIdURL(row.id),
                        onMessage: (item) => t('roles.delete.message').replace('%name%', item && item.title),
                        onTitle: () => t('roles.delete.title'),
                    },
                }}
                label={'access.roles'}
            />
            <RoleDialog
                open={dialog.open}
                editState={dialog.row}
                onClose={() => setDialog({ open: false, row: null })}
                onSaved={() => {
                    setDialog({ open: false, row: null })
                    listRef.current && listRef.current.onReload && listRef.current.onReload()
                }}
            />
        </React.Fragment>
    )
}

export default RolesPage
