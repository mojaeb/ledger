import React, { useEffect, useState } from 'react'
import {
    Button, Dialog, DialogActions, DialogContent, DialogTitle, IconButton,
    Alert, LinearProgress, MenuItem, Paper, Table, TableBody, TableCell, TableContainer, TableHead, TableRow, TextField,
    Typography,
} from '@mui/material'
import AddIcon from '@mui/icons-material/Add'
import EditIcon from '@mui/icons-material/Edit'
import DeleteIcon from '@mui/icons-material/Delete'
import useReq from '../utils/services/journals/useReq'
import useEnv from '../utils/useEnv'
import Layout from '../components/Layout.component'
import phase1ErrorMessage from '../utils/phase1ErrorMessage'

const URL = 'person-groups'

export default function PersonGroupsPage() {
    const { t } = useEnv()
    const [req] = useReq()
    const [groups, setGroups] = useState([])
    const [editing, setEditing] = useState(null)
    const [dialogOpen, setDialogOpen] = useState(false)
    const [error, setError] = useState('')
    const [loading, setLoading] = useState(true)
    const [form, setForm] = useState({ name: '', code: '', parent_id: '' })

    const load = () => {
        setLoading(true)
        setError('')
        return req(URL, 'get').then(response => setGroups(response.data || []))
            .catch(err => setError(phase1ErrorMessage(err, t, 'person-groups')))
            .finally(() => setLoading(false))
    }
    useEffect(() => { load() }, [])

    const save = () => {
        const payload = { ...form, parent_id: form.parent_id ? Number(form.parent_id) : null }
        req(editing ? `${URL}/${editing.id}` : URL, editing ? 'put' : 'post', payload)
            .then(() => { setDialogOpen(false); setEditing(null); setError(''); load() })
            .catch(err => setError(phase1ErrorMessage(err, t, 'person-groups')))
    }

    const remove = group => {
        if (window.confirm(t('person-groups.delete-confirm', { name: group.name }))) {
            req(`${URL}/${group.id}`, 'delete').then(load)
                .catch(err => setError(phase1ErrorMessage(err, t, 'person-groups')))
        }
    }

    const startEdit = group => {
        setEditing(group)
        setForm({ name: group.name, code: group.code, parent_id: group.parent_id || '' })
        setDialogOpen(true)
    }

    const parentNames = new Map(groups.map(group => [group.id, group.name]))

    return (
        <Layout><Paper sx={{ p: 2, mt: { xs: 10, sm: 10, md: 0 } }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
                <Typography variant="h6">{t('person-groups.title')}</Typography>
                <Button startIcon={<AddIcon />} variant="contained" onClick={() => { setEditing(null); setForm({ name: '', code: '', parent_id: '' }); setError(''); setDialogOpen(true) }}>
                    {t('person-groups.add')}
                </Button>
            </div>
            {loading && <LinearProgress />}
            {error && !dialogOpen && <Alert severity="error" action={<Button color="inherit" size="small" onClick={load}>{t('phase1-ui.retry')}</Button>}>{error}</Alert>}
            <TableContainer sx={{ maxWidth: '100%', overflowX: 'auto' }}><Table size="small">
                <TableHead><TableRow>
                    <TableCell>{t('person-groups.code')}</TableCell>
                    <TableCell>{t('person-groups.name')}</TableCell>
                    <TableCell>{t('person-groups.parent')}</TableCell>
                    <TableCell align="right">{t('person-groups.actions')}</TableCell>
                </TableRow></TableHead>
                <TableBody>{!loading && !error && groups.length === 0 && <TableRow><TableCell colSpan={4}><Alert severity="info">{t('person-groups.empty')}</Alert></TableCell></TableRow>}{groups.map(group => <TableRow key={group.id}>
                    <TableCell>{group.code}</TableCell>
                    <TableCell>{group.name}</TableCell>
                    <TableCell>{parentNames.get(group.parent_id) || '—'}</TableCell>
                    <TableCell align="right">
                        <IconButton aria-label={t('person-groups.edit')} onClick={() => startEdit(group)}><EditIcon /></IconButton>
                        <IconButton aria-label={t('person-groups.delete')} onClick={() => remove(group)}><DeleteIcon /></IconButton>
                    </TableCell>
                </TableRow>)}</TableBody>
            </Table></TableContainer>
            <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)} fullWidth maxWidth="sm">
                <DialogTitle>{editing ? t('person-groups.edit') : t('person-groups.add')}</DialogTitle>
                <DialogContent sx={{ display: 'grid', gap: 2, pt: '12px !important', minWidth: { xs: 'auto', sm: 360 } }}>
                    {error && <Typography color="error">{error}</Typography>}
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
        </Paper></Layout>
    )
}
