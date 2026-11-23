import React, { useEffect, useState } from 'react'
import {
    Button, Dialog, DialogActions, DialogContent, DialogTitle, IconButton,
    MenuItem, Paper, Table, TableBody, TableCell, TableHead, TableRow, TextField,
    Typography,
} from '@mui/material'
import AddIcon from '@mui/icons-material/Add'
import EditIcon from '@mui/icons-material/Edit'
import DeleteIcon from '@mui/icons-material/Delete'
import useReq from '../utils/services/journals/useReq'
import useEnv from '../utils/useEnv'

const URL = 'person-groups'

export default function PersonGroupsPage() {
    const { t } = useEnv()
    const [req] = useReq()
    const [groups, setGroups] = useState([])
    const [editing, setEditing] = useState(null)
    const [dialogOpen, setDialogOpen] = useState(false)
    const [form, setForm] = useState({ name: '', code: '', parent_id: '' })

    const load = () => req(URL, 'get').then(response => setGroups(response.data || []))
    useEffect(() => { load() }, [])

    const save = () => {
        const payload = { ...form, parent_id: form.parent_id ? Number(form.parent_id) : null }
        req(editing ? `${URL}/${editing.id}` : URL, editing ? 'put' : 'post', payload)
            .then(() => { setDialogOpen(false); setEditing(null); load() })
    }

    const remove = group => {
        if (window.confirm(t('person-groups.delete-confirm', { name: group.name }))) {
            req(`${URL}/${group.id}`, 'delete').then(load)
        }
    }

    const startEdit = group => {
        setEditing(group)
        setForm({ name: group.name, code: group.code, parent_id: group.parent_id || '' })
        setDialogOpen(true)
    }

    const parentNames = new Map(groups.map(group => [group.id, group.name]))

    return (
        <Paper sx={{ p: 2 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
                <Typography variant="h6">{t('person-groups.title')}</Typography>
                <Button startIcon={<AddIcon />} variant="contained" onClick={() => { setEditing(null); setForm({ name: '', code: '', parent_id: '' }); setDialogOpen(true) }}>
                    {t('person-groups.add')}
                </Button>
            </div>
            <Table size="small">
                <TableHead><TableRow>
                    <TableCell>{t('person-groups.code')}</TableCell>
                    <TableCell>{t('person-groups.name')}</TableCell>
                    <TableCell>{t('person-groups.parent')}</TableCell>
                    <TableCell align="right">{t('person-groups.actions')}</TableCell>
                </TableRow></TableHead>
                <TableBody>{groups.map(group => <TableRow key={group.id}>
                    <TableCell>{group.code}</TableCell>
                    <TableCell>{group.name}</TableCell>
                    <TableCell>{parentNames.get(group.parent_id) || '—'}</TableCell>
                    <TableCell align="right">
                        <IconButton aria-label={t('person-groups.edit')} onClick={() => startEdit(group)}><EditIcon /></IconButton>
                        <IconButton aria-label={t('person-groups.delete')} onClick={() => remove(group)}><DeleteIcon /></IconButton>
                    </TableCell>
                </TableRow>)}</TableBody>
            </Table>
            <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)}>
                <DialogTitle>{editing ? t('person-groups.edit') : t('person-groups.add')}</DialogTitle>
                <DialogContent sx={{ display: 'grid', gap: 2, pt: '12px !important', minWidth: 360 }}>
                    <TextField label={t('person-groups.name')} value={form.name} onChange={event => setForm({ ...form, name: event.target.value })} />
                    <TextField label={t('person-groups.code')} value={form.code} onChange={event => setForm({ ...form, code: event.target.value })} />
                    <TextField select label={t('person-groups.parent')} value={form.parent_id} onChange={event => setForm({ ...form, parent_id: event.target.value })}>
                        <MenuItem value="">—</MenuItem>
                        {groups.filter(group => group.id !== editing?.id).map(group => <MenuItem key={group.id} value={group.id}>{group.name}</MenuItem>)}
                    </TextField>
                </DialogContent>
                <DialogActions>
                    <Button onClick={() => setDialogOpen(false)}>{t('person-groups.cancel')}</Button>
                    <Button variant="contained" onClick={save} disabled={!form.name.trim() || !form.code.trim()}>{t('person-groups.save')}</Button>
                </DialogActions>
            </Dialog>
        </Paper>
    )
}
