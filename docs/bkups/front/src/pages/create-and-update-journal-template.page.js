import React, { useEffect } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import Paper from '@mui/material/Paper'
import {
    Button,
    Checkbox,
    FormControlLabel,
    IconButton,
    MenuItem,
    Switch,
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableRow,
    TextField,
    Typography,
} from '@mui/material'
import SearchableList from '../components/searchableList.component'
import useFormState from '../utils/hooks/useFormState'
import useReq from '../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import useRouteName from '../utils/hooks/useRouteName'
import useGetQueryParams from '../utils/hooks/useGetQueryParams'
import useRedirect from '../utils/hooks/useRedirect'
import useEnv from '../utils/useEnv'
import { getAccountsWithoutParentURL, journalTemplateByIdURL, journalTemplatesURL } from '../utils/urls'
import { useSnackbar } from 'notistack'
import FooterPaper from '../components/shared/FooterPaper'
import AddIcon from '@mui/icons-material/Add'
import DeleteIcon from '@mui/icons-material/Delete'
import HelperDivision from '../components/shared/HelperDivision'
import AssignmentIcon from '@mui/icons-material/Assignment'


const emptyParam = () => ({ name: '', required: true, value: '' })
const emptyKey = () => ({
    account: null,
    account_id: 0,
    account_code: 0,
    amount_key: '',
    extra_account_key: '',
    formula: '',
    effect: 'debit',
    meta_key: '',
})

const serializeTemplate = (form) => ({
    name: form.name.trim(),
    title: form.title.trim(),
    memo: form.memo,
    is_active: form.is_active,
    params: (form.params || []).filter(p => p.name && p.name.trim()).map(p => ({
        name: p.name.trim(),
        required: Boolean(p.required),
        value: p.value || '',
    })),
    keys: (form.keys || []).filter(k => k.account || k.account_id || k.account_code).map(k => ({
        account_id: k.account && k.account.id ? k.account.id : (k.account_id || 0),
        account_code: k.account && k.account.code ? k.account.code : (k.account_code || 0),
        amount_key: k.amount_key || '',
        extra_account_key: k.extra_account_key || '',
        formula: k.formula || '',
        effect: k.effect || 'debit',
        meta_key: k.meta_key || '',
    })),
})


export default function CreateAndUpdateJournalTemplatePage() {
    const { t } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [req] = useReq()
    const redirect = useRedirect()
    const queryId = useGetQueryParams('id')
    const { loading, stopLoading, playLoading } = useLoading()
    const [form, setForm, resetForm, setAllForm] = useFormState({
        name: '',
        title: '',
        memo: '',
        is_active: true,
        params: [emptyParam()],
        keys: [emptyKey()],
    })

    useRouteName({
        route: queryId ? t('journal-templates.edit-title') : t('journal-templates.create-title'),
        translation: false,
    })

    const hydrateFromTemplate = (template, accounts) => {
        const keys = (template.keys || []).map(k => {
            const account = (accounts || []).find(a => a.id === k.account_id)
                || (accounts || []).find(a => a.code === k.account_code)
                || null
            return {
                ...emptyKey(),
                ...k,
                extra_account_key: k.extra_account_key || '',
                amount_key: k.amount_key || '',
                formula: k.formula || '',
                meta_key: k.meta_key || '',
                effect: k.effect || 'debit',
                account,
            }
        })
        setAllForm({
            name: template.name || '',
            title: template.title || '',
            memo: template.memo || '',
            is_active: template.is_active !== false,
            params: (template.params && template.params.length) ? template.params : [emptyParam()],
            keys: keys.length ? keys : [emptyKey()],
        })
    }

    const handleLoad = () => {
        if (!queryId) {
            return
        }
        playLoading()
        Promise.all([
            req(journalTemplateByIdURL(queryId)),
            req(getAccountsWithoutParentURL()),
        ])
            .then(([templateRes, accountsRes]) => {
                hydrateFromTemplate(templateRes.data.data, accountsRes.data.data || [])
                stopLoading()
            })
            .catch(() => stopLoading())
    }

    useEffect(() => {
        handleLoad()
    }, [queryId])

    const handleSave = () => {
        const payload = serializeTemplate(form)
        if (!payload.name) {
            return enqueueSnackbar(t('journal-templates.validations.name'), { variant: 'error' })
        }
        if (!payload.title) {
            return enqueueSnackbar(t('journal-templates.validations.title'), { variant: 'error' })
        }
        if (!payload.keys.length) {
            return enqueueSnackbar(t('journal-templates.validations.keys'), { variant: 'error' })
        }
        playLoading()
        req(queryId ? journalTemplateByIdURL(queryId) : journalTemplatesURL, queryId ? 'put' : 'post', payload)
            .then(() => {
                stopLoading()
                redirect('/panel/journal-templates')
            })
            .catch(() => stopLoading())
    }

    return (
        <Layout>
            <GridView scrollable padding={10} targetStyle={{ paddingTop: 10, paddingBottom: 10 }}>
                <LoadingView loading={loading} />
                <Paper style={{ padding: 16, marginBottom: 10 }}>
                    <HelperDivision
                        icon={<AssignmentIcon />}
                        title={queryId ? t('journal-templates.edit-title') : t('journal-templates.create-title')}
                        description={t('journal-templates.helper')}
                    />
                    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr auto', gap: 12, marginTop: 16, alignItems: 'center' }}>
                        <TextField
                            size="small"
                            variant="outlined"
                            label={t('journal-templates.fields.name')}
                            value={form.name}
                            onChange={setForm.name.setText}
                        />
                        <TextField
                            size="small"
                            variant="outlined"
                            label={t('journal-templates.fields.title')}
                            value={form.title}
                            onChange={setForm.title.setText}
                        />
                        <TextField
                            size="small"
                            variant="outlined"
                            label={t('journal-templates.fields.memo')}
                            value={form.memo}
                            onChange={setForm.memo.setText}
                        />
                        <FormControlLabel
                            control={<Switch color="primary" checked={Boolean(form.is_active)} onChange={(e) => setForm.is_active.set(e.target.checked)} />}
                            label={t('journal-templates.fields.is_active')}
                        />
                    </div>
                </Paper>

                <Paper style={{ padding: 16, marginBottom: 10 }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
                        <Typography>{t('journal-templates.params.title')}</Typography>
                        <Button size="small" startIcon={<AddIcon />} onClick={() => setForm.params.add(emptyParam())}>
                            {t('journal-templates.params.add')}
                        </Button>
                    </div>
                    <Typography variant="body2" color="textSecondary" style={{ marginBottom: 8 }}>
                        {t('journal-templates.params.helper')}
                    </Typography>
                    <Table size="small">
                        <TableHead>
                            <TableRow>
                                <TableCell>{t('journal-templates.params.name')}</TableCell>
                                <TableCell>{t('journal-templates.params.required')}</TableCell>
                                <TableCell width={70} />
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {(form.params || []).map((param, index) => (
                                <TableRow key={index}>
                                    <TableCell>
                                        <TextField
                                            size="small"
                                            variant="outlined"
                                            fullWidth
                                            value={param.name}
                                            onChange={(e) => setForm.params.edit(index, 'name', e.target.value)}
                                        />
                                    </TableCell>
                                    <TableCell>
                                        <Checkbox
                                            color="primary"
                                            checked={Boolean(param.required)}
                                            onChange={(e) => setForm.params.edit(index, 'required', e.target.checked)}
                                        />
                                    </TableCell>
                                    <TableCell>
                                        <IconButton size="small" onClick={() => setForm.params.remove(index)}>
                                            <DeleteIcon fontSize="small" />
                                        </IconButton>
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </Paper>

                <Paper style={{ padding: 16, marginBottom: 10 }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
                        <Typography>{t('journal-templates.keys.title')}</Typography>
                        <Button size="small" startIcon={<AddIcon />} onClick={() => setForm.keys.add(emptyKey())}>
                            {t('journal-templates.keys.add')}
                        </Button>
                    </div>
                    <Typography variant="body2" color="textSecondary" style={{ marginBottom: 8 }}>
                        {t('journal-templates.keys.helper')}
                    </Typography>
                    <Table size="small">
                        <TableHead>
                            <TableRow>
                                <TableCell style={{ minWidth: 220 }}>{t('journal-templates.keys.account')}</TableCell>
                                <TableCell>{t('journal-templates.keys.effect')}</TableCell>
                                <TableCell>{t('journal-templates.keys.amount_key')}</TableCell>
                                <TableCell>{t('journal-templates.keys.formula')}</TableCell>
                                <TableCell>{t('journal-templates.keys.extra_account_key')}</TableCell>
                                <TableCell>{t('journal-templates.keys.meta_key')}</TableCell>
                                <TableCell width={70} />
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {(form.keys || []).map((key, index) => (
                                <TableRow key={index}>
                                    <TableCell>
                                        <SearchableList
                                            uri={getAccountsWithoutParentURL}
                                            size="small"
                                            variant="outlined"
                                            isDefaultStyle={false}
                                            value={key.account}
                                            setItem={(account) => {
                                                setAllForm(prev => ({
                                                    ...prev,
                                                    keys: prev.keys.map((item, i) => i === index ? {
                                                        ...item,
                                                        account,
                                                        account_id: account && account.id,
                                                        account_code: account && account.code,
                                                    } : item),
                                                }))
                                            }}
                                            childBy={option => `${option.code} ${option.name}`}
                                            parentBy={option => option.parent && option.parent.name}
                                            placeholder={t('journal-templates.keys.account')}
                                        />
                                    </TableCell>
                                    <TableCell>
                                        <TextField
                                            select
                                            size="small"
                                            variant="outlined"
                                            fullWidth
                                            value={key.effect || 'debit'}
                                            onChange={(e) => setForm.keys.edit(index, 'effect', e.target.value)}
                                        >
                                            <MenuItem value="debit">{t('journal-templates.keys.debit')}</MenuItem>
                                            <MenuItem value="credit">{t('journal-templates.keys.credit')}</MenuItem>
                                        </TextField>
                                    </TableCell>
                                    <TableCell>
                                        <TextField
                                            size="small"
                                            variant="outlined"
                                            fullWidth
                                            value={key.amount_key}
                                            onChange={(e) => setForm.keys.edit(index, 'amount_key', e.target.value)}
                                        />
                                    </TableCell>
                                    <TableCell>
                                        <TextField
                                            size="small"
                                            variant="outlined"
                                            fullWidth
                                            value={key.formula}
                                            onChange={(e) => setForm.keys.edit(index, 'formula', e.target.value)}
                                        />
                                    </TableCell>
                                    <TableCell>
                                        <TextField
                                            size="small"
                                            variant="outlined"
                                            fullWidth
                                            value={key.extra_account_key}
                                            onChange={(e) => setForm.keys.edit(index, 'extra_account_key', e.target.value)}
                                        />
                                    </TableCell>
                                    <TableCell>
                                        <TextField
                                            size="small"
                                            variant="outlined"
                                            fullWidth
                                            value={key.meta_key}
                                            onChange={(e) => setForm.keys.edit(index, 'meta_key', e.target.value)}
                                        />
                                    </TableCell>
                                    <TableCell>
                                        <IconButton size="small" onClick={() => setForm.keys.remove(index)}>
                                            <DeleteIcon fontSize="small" />
                                        </IconButton>
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </Paper>

                <FooterPaper>
                    <Button onClick={() => { resetForm(); redirect('/panel/journal-templates') }}>
                        {t('journal-templates.actions.cancel')}
                    </Button>
                    <Button variant="contained" color="primary" disabled={loading} onClick={handleSave} style={{ marginRight: 8 }}>
                        {t('journal-templates.actions.save')}
                    </Button>
                </FooterPaper>
            </GridView>
        </Layout>
    )
}
