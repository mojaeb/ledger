import React, { useState } from 'react'
import GeneralListPage, { LIST_COLUMN_TYPES } from '../components/shared/GeneralList'
import { accountGroupByIdURL, searchAccountGroupsURL, accountGroupsURL } from '../utils/urls'
import Dialog from '@mui/material/Dialog'
import DialogTitle from '@mui/material/DialogTitle'
import DialogContent from '@mui/material/DialogContent'
import DialogActions from '@mui/material/DialogActions'
import { Button, MenuItem, TextField } from '@mui/material'
import useReq from '../utils/services/journals/useReq'
import useLoading from '../utils/hooks/useLoading'
import useFormState from '../utils/hooks/useFormState'
import { useSnackbar } from 'notistack'
import useEnv from '../utils/useEnv'


const GROUP_TYPES = [
    { value: 1, labelKey: 'balance' },
    { value: 2, labelKey: 'cost-benefit' },
    { value: 3, labelKey: 'control' },
    { value: 4, labelKey: 'none' },
]
const ACCOUNT_TYPES = ['Asset', 'Liability', 'Equity', 'Income', 'Expense', 'Other', 'OpenEnd']
const NATURES = ['debit', 'credit', 'both']


function GroupDialog({ open, onClose, editState, onSaved }) {
    const { t } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [req] = useReq()
    const { loading, stopLoading, playLoading } = useLoading()
    const [form, setForm, resetForm, setAllForm] = useFormState({
        name: '',
        code: '',
        type: 'Asset',
        nature: 'debit',
        group_type: 1,
    })

    React.useEffect(() => {
        if (open && editState) {
            setAllForm({
                name: editState.name || '',
                code: editState.code || '',
                type: editState.type || 'Asset',
                nature: editState.nature || 'debit',
                group_type: editState.group_type || 1,
            })
        }
        if (open && !editState) {
            resetForm()
        }
    }, [open, editState])

    const handleSave = () => {
        if (!form.name || !form.code || !form.type) {
            return enqueueSnackbar(t('account-groups.validations.required'), { variant: 'error' })
        }
        playLoading()
        const payload = {
            name: form.name,
            code: parseInt(form.code, 10),
            type: form.type,
            nature: form.nature,
            group_type: parseInt(form.group_type, 10),
        }
        req(editState ? accountGroupByIdURL(editState.id) : accountGroupsURL, editState ? 'put' : 'post', payload)
            .then(() => {
                stopLoading()
                onSaved()
            })
            .catch(() => stopLoading())
    }

    return (
        <Dialog fullWidth maxWidth="xs" open={open} onClose={onClose}>
            <DialogTitle>{editState ? t('account-groups.edit-title') : t('account-groups.create-title')}</DialogTitle>
            <DialogContent dividers>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                    <TextField size="small" variant="outlined" label={t('account-groups.fields.name')} value={form.name} onChange={setForm.name.setText} />
                    <TextField size="small" variant="outlined" label={t('account-groups.fields.code')} value={form.code} onChange={setForm.code.setText} />
                    <TextField select size="small" variant="outlined" label={t('account-groups.fields.type')} value={form.type} onChange={setForm.type.setText}>
                        {ACCOUNT_TYPES.map(type => <MenuItem key={type} value={type}>{t(`account-groups.types.${type}`)}</MenuItem>)}
                    </TextField>
                    <TextField select size="small" variant="outlined" label={t('account-groups.fields.nature')} value={form.nature} onChange={setForm.nature.setText}>
                        {NATURES.map(nature => <MenuItem key={nature} value={nature}>{t(`account-groups.natures.${nature}`)}</MenuItem>)}
                    </TextField>
                    <TextField select size="small" variant="outlined" label={t('account-groups.fields.group_type')} value={form.group_type} onChange={setForm.group_type.setText}>
                        {GROUP_TYPES.map(item => <MenuItem key={item.value} value={item.value}>{t(`account-groups.group-types.${item.labelKey}`)}</MenuItem>)}
                    </TextField>
                </div>
            </DialogContent>
            <DialogActions>
                <Button onClick={onClose}>{t('account-groups.actions.cancel')}</Button>
                <Button variant="contained" color="primary" disabled={loading} onClick={handleSave}>{t('account-groups.actions.save')}</Button>
            </DialogActions>
        </Dialog>
    )
}


export default function AccountGroupsPage() {
    const { t } = useEnv()
    const listRef = React.useRef()
    const [dialog, setDialog] = useState({ open: false, row: null })

    return (
        <React.Fragment>
            <GeneralListPage
                ref={listRef}
                columns={[
                    { key: 'id', label: t('account-groups.list.id'), filterable: true, type: LIST_COLUMN_TYPES.number },
                    { key: 'code', label: t('account-groups.list.code'), filterable: true, type: LIST_COLUMN_TYPES.number },
                    { key: 'name', label: t('account-groups.list.name'), filterable: true, type: LIST_COLUMN_TYPES.text },
                    { key: 'type', label: t('account-groups.list.type'), filterable: true, type: LIST_COLUMN_TYPES.text, format: (row) => t(`account-groups.types.${row.type}`) },
                    { key: 'nature', label: t('account-groups.list.nature'), type: LIST_COLUMN_TYPES.text, format: (row) => t(`account-groups.natures.${row.nature}`) },
                ]}
                hasPagination={true}
                ignoreBookId={true}
                url={searchAccountGroupsURL()}
                method={'post'}
                onAdd={() => setDialog({ open: true, row: null })}
                operators={{
                    edit: { onClick: (row) => setDialog({ open: true, row }) },
                    delete: {
                        onDeleteUrl: (row) => accountGroupByIdURL(row.id),
                        onMessage: (item) => t('account-groups.delete.message').replace('%name%', item && item.name),
                        onTitle: () => t('account-groups.delete.title'),
                    },
                }}
                label={'account-groups'}
            />
            <GroupDialog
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
