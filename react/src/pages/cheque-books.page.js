import React, { useEffect, useState } from 'react'
import { Alert, Button, IconButton, LinearProgress, Paper, Table, TableBody, TableCell, TableContainer, TableHead, TableRow, TextField, Typography } from '@mui/material'
import BlockIcon from '@mui/icons-material/Block'
import DeleteIcon from '@mui/icons-material/Delete'
import useReq from '../utils/services/journals/useReq'
import useEnv from '../utils/useEnv'
import Layout from '../components/Layout.component'
import phase1ErrorMessage from '../utils/phase1ErrorMessage'

const URL = 'cheque-books'

export default function ChequeBooksPage() {
    const { t } = useEnv()
    const [req] = useReq()
    const [books, setBooks] = useState([])
    const [selected, setSelected] = useState(null)
    const [leaves, setLeaves] = useState([])
    const [form, setForm] = useState({ bank_extra_account_id: '', series: '', start_number: '', end_number: '' })
    const [issue, setIssue] = useState({ number: '', cheque_id: '' })
    const [error, setError] = useState('')
    const [loading, setLoading] = useState(true)
    const [loadingLeaves, setLoadingLeaves] = useState(false)
    const load = () => {
        setLoading(true)
        setError('')
        return req(URL, 'get').then(response => setBooks(response.data || []))
            .catch(err => setError(phase1ErrorMessage(err, t, 'cheque-books')))
            .finally(() => setLoading(false))
    }
    useEffect(() => { load() }, [])
    const showLeaves = book => {
        setSelected(book)
        setLeaves([])
        setLoadingLeaves(true)
        setError('')
        req(`${URL}/${book.id}/leaves`, 'get').then(response => setLeaves(response.data || []))
            .catch(err => setError(phase1ErrorMessage(err, t, 'cheque-books')))
            .finally(() => setLoadingLeaves(false))
    }
    const create = () => req(URL, 'post', { ...form, bank_extra_account_id: Number(form.bank_extra_account_id), start_number: Number(form.start_number), end_number: Number(form.end_number) })
        .then(() => { setForm({ bank_extra_account_id: '', series: '', start_number: '', end_number: '' }); setError(''); load() }).catch(err => setError(phase1ErrorMessage(err, t, 'cheque-books')))
    const postLeafAction = (action, payload) => req(`${URL}/${selected.id}/${action}`, 'post', payload).then(() => showLeaves(selected)).catch(err => setError(phase1ErrorMessage(err, t, 'cheque-books')))
    const remove = book => {
        if (!window.confirm(t('cheque-books.delete-confirm', { series: book.series }))) return
        req(`${URL}/${book.id}`, 'delete')
            .then(() => { if (selected?.id === book.id) { setSelected(null); setLeaves([]) }; setError(''); load() })
            .catch(err => setError(phase1ErrorMessage(err, t, 'cheque-books')))
    }
    return <Layout><Paper sx={{ p: 2, mt: { xs: 10, sm: 10, md: 0 } }}>
        <Typography variant="h6" sx={{ mb: 2 }}>{t('cheque-books.title')}</Typography>
        <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
            {['bank_extra_account_id', 'series', 'start_number', 'end_number'].map(key => <TextField key={key} size="small" type={key.includes('number') || key === 'bank_extra_account_id' ? 'number' : 'text'} label={t(`cheque-books.${key}`)} value={form[key]} onChange={event => setForm({ ...form, [key]: event.target.value })} />)}
            <Button variant="contained" onClick={create} disabled={!form.bank_extra_account_id || !form.series || !form.start_number || !form.end_number}>{t('cheque-books.add')}</Button>
        </div>
        {loading && <LinearProgress sx={{ mt: 1 }} />}
        {error && <Alert severity="error" sx={{ mt: 1 }} action={<Button color="inherit" size="small" onClick={selected ? () => showLeaves(selected) : load}>{t('phase1-ui.retry')}</Button>}>{error}</Alert>}
        <TableContainer sx={{ mt: 2, maxWidth: '100%', overflowX: 'auto' }}><Table size="small"><TableHead><TableRow><TableCell>{t('cheque-books.series')}</TableCell><TableCell>{t('cheque-books.bank_extra_account_id')}</TableCell><TableCell>{t('cheque-books.range')}</TableCell><TableCell>{t('cheque-books.status')}</TableCell><TableCell>{t('cheque-books.actions')}</TableCell></TableRow></TableHead>
            <TableBody>{!loading && !error && books.length === 0 && <TableRow><TableCell colSpan={5}><Alert severity="info">{t('cheque-books.empty')}</Alert></TableCell></TableRow>}{books.map(book => <TableRow key={book.id}><TableCell>{book.series}</TableCell><TableCell>{book.bank_extra_account_id}</TableCell><TableCell>{book.start_number} – {book.end_number}</TableCell><TableCell>{book.status}</TableCell><TableCell><Button onClick={() => showLeaves(book)}>{t('cheque-books.leaves')}</Button><IconButton aria-label={t('cheque-books.delete')} onClick={() => remove(book)}><DeleteIcon /></IconButton></TableCell></TableRow>)}</TableBody>
        </Table></TableContainer>
        {selected && <><Typography variant="subtitle1" sx={{ mt: 3 }}>{t('cheque-books.leaves')}: {selected.series}</Typography>
            <div style={{ display: 'flex', gap: 12, margin: '12px 0' }}>
                <TextField size="small" type="number" label={t('cheque-books.number')} value={issue.number} onChange={event => setIssue({ ...issue, number: event.target.value })} />
                <TextField size="small" type="number" label={t('cheque-books.cheque_id')} value={issue.cheque_id} onChange={event => setIssue({ ...issue, cheque_id: event.target.value })} />
                <Button disabled={!issue.number || !issue.cheque_id} onClick={() => postLeafAction('issue-leaf', { number: Number(issue.number), cheque_id: Number(issue.cheque_id) })}>{t('cheque-books.issue')}</Button>
            </div>
            {loadingLeaves && <LinearProgress />}
            <TableContainer sx={{ maxWidth: '100%', overflowX: 'auto' }}><Table size="small"><TableHead><TableRow><TableCell>{t('cheque-books.number')}</TableCell><TableCell>{t('cheque-books.status')}</TableCell><TableCell>{t('cheque-books.cheque_id')}</TableCell><TableCell>{t('cheque-books.actions')}</TableCell></TableRow></TableHead><TableBody>{!loadingLeaves && !error && leaves.length === 0 && <TableRow><TableCell colSpan={4}><Alert severity="info">{t('cheque-books.leaves-empty')}</Alert></TableCell></TableRow>}{leaves.map(leaf => <TableRow key={leaf.id}><TableCell>{leaf.number}</TableCell><TableCell>{leaf.status}</TableCell><TableCell>{leaf.cheque_id || '—'}</TableCell><TableCell>{leaf.status === 'unused' && <IconButton aria-label={t('cheque-books.void')} onClick={() => postLeafAction('void-leaf', { number: leaf.number })}><BlockIcon /></IconButton>}</TableCell></TableRow>)}</TableBody></Table></TableContainer>
        </>}
    </Paper></Layout>
}
