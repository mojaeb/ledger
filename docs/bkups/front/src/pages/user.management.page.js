import React, { useEffect, useState } from 'react'
import GeneralListPage, { LIST_COLUMN_TYPES } from '../components/shared/GeneralList'
import { getMemberByIdURL, getMembers, membersURL, getRulesURL } from '../utils/urls'
import Dialog from '@mui/material/Dialog'
import useReq from '../utils/services/journals/useReq'
import DialogTitle from '@mui/material/DialogTitle'
import DialogContent from '@mui/material/DialogContent'
import DialogActions from '@mui/material/DialogActions'
import Button from '@mui/material/Button'
import { Grid, MenuItem } from '@mui/material'
import TextField from '@mui/material/TextField'
import useLoading from '../utils/hooks/useLoading'


const INITIAL_FORM_STATE = {
    username: '',
    displayName: '',
    role: '',
    password: '',
}

const CreateAndEditMemberModal = ({ open, onClose, onCreateSuccessful, id }) => {
    const [req] = useReq()
    const { loading, stopLoading, playLoading } = useLoading()
    const [form, setForm] = useState(INITIAL_FORM_STATE)
    const [roles, setRoles] = useState([])

    useEffect(() => {
        if (!open) {
            setForm(INITIAL_FORM_STATE)
            return
        }
        req(`${getRulesURL()}?page=1&perPage=200`)
            .then((res) => setRoles(res.data.data || []))
            .catch(() => {})
        if (id) {
            playLoading()
            req(getMemberByIdURL(id))
                .then((res) => {
                    const member = (res.data && res.data.data) || {}
                    setForm({
                        username: member.username || '',
                        displayName: member.display_name || '',
                        role: member.role || '',
                        password: '',
                    })
                    stopLoading()
                })
                .catch(() => stopLoading())
        } else {
            setForm(INITIAL_FORM_STATE)
        }
    }, [open, id])

    const handleCreateAndUpdate = () => {
        if (form.username && form.displayName && form.role) {
            playLoading()
            const payload = {
                username: form.username,
                display_name: form.displayName,
                role: form.role,
            }
            if (form.password) {
                payload.password = form.password
            }
            req(id ? getMemberByIdURL(id) : getMembers(), id ? 'put' : 'post', payload)
                .then(() => {
                    stopLoading()
                    onCreateSuccessful && onCreateSuccessful()
                })
                .catch(() => stopLoading())
        }
    }

    const handleChangeFormStateText = (type) => e => {
        setForm({ ...form, [type]: e.target.value })
    }

    return (
        <Dialog fullWidth={true} maxWidth={'xs'} open={open} onClose={onClose}>
            <DialogTitle>{id ? 'ویرایش کاربر' : 'افزودن کاربر'}</DialogTitle>
            <DialogContent dividers={true}>
                <Grid container direction={'column'} spacing={2}>
                    <Grid item>
                        <TextField
                            variant={'outlined'}
                            required={true}
                            fullWidth={true}
                            label={'نام کاربری'}
                            value={form.username}
                            onChange={handleChangeFormStateText('username')}
                        />
                    </Grid>
                    <Grid item>
                        <TextField
                            variant={'outlined'}
                            required={true}
                            fullWidth={true}
                            value={form.displayName}
                            label={'عنوان'}
                            onChange={handleChangeFormStateText('displayName')}
                        />
                    </Grid>
                    <Grid item>
                        <TextField
                            select
                            variant={'outlined'}
                            required={true}
                            value={form.role}
                            fullWidth={true}
                            label={'نقش'}
                            onChange={handleChangeFormStateText('role')}
                        >
                            {roles.map(role => (
                                <MenuItem key={role.id || role.key} value={role.key}>{role.title} ({role.key})</MenuItem>
                            ))}
                        </TextField>
                    </Grid>
                    <Grid item>
                        <TextField
                            variant={'outlined'}
                            type="password"
                            fullWidth={true}
                            value={form.password}
                            label={id ? 'رمز عبور (اختیاری)' : 'رمز عبور'}
                            onChange={handleChangeFormStateText('password')}
                        />
                    </Grid>
                </Grid>
            </DialogContent>
            <DialogActions>
                <Button onClick={onClose} color="primary" disabled={loading}>
                    انصراف
                </Button>
                <Button onClick={handleCreateAndUpdate} variant={'contained'} disabled={loading} color="primary">
                    ذخیره
                </Button>
            </DialogActions>
        </Dialog>
    )
}


const INITIAL_MODAL_STATE = { open: false, id: null }

function UserManagementPage() {
    const [modalState, setModalState] = useState(INITIAL_MODAL_STATE)
    const listRef = React.useRef()
    return (
        <React.Fragment>
            <GeneralListPage
                ref={listRef}
                columns={[
                    { key: 'id', label: 'شناسه', filterable: true, type: LIST_COLUMN_TYPES.number },
                    { key: 'username', label: 'نام کاربری', filterable: true, type: LIST_COLUMN_TYPES.text },
                    { key: 'display_name', label: 'عنوان', filterable: true, type: LIST_COLUMN_TYPES.text },
                    { key: 'role', label: 'نقش', filterable: true, type: LIST_COLUMN_TYPES.text },
                ]}
                url={membersURL()}
                method={'post'}
                hasPagination={false}
                ignoreBookId={true}
                operators={{
                    delete: {
                        onDeleteUrl: (row) => getMemberByIdURL(row.id),
                        onMessage: (item) => `شما قصد حذف کاربر ' ${item && item.username} ' را دارید، آیا مطمئن هستید؟`,
                        onTitle: () => 'حذف کاربر',
                    },
                    edit: {
                        onClick: (row) => setModalState({ open: true, id: row.id }),
                    },
                }}
                onAdd={() => setModalState({ open: true, id: null })}
                label={'access.users'}
            />
            <CreateAndEditMemberModal
                open={modalState.open}
                id={modalState.id}
                onClose={() => setModalState(INITIAL_MODAL_STATE)}
                onCreateSuccessful={() => {
                    setModalState(INITIAL_MODAL_STATE)
                    listRef.current && listRef.current.onReload && listRef.current.onReload()
                }}
            />
        </React.Fragment>
    )
}

export default UserManagementPage
