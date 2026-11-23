import React, { useEffect } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import Paper from '@mui/material/Paper'
import { Button, Grid } from '@mui/material'
import SearchableList from '../components/searchableList.component'
import TextField from '@mui/material/TextField'
import PriceField from '../components/InputFields/PriceField'
import DateField from '../components/InputFields/DateField'
import useFormState from '../utils/hooks/useFormState'
import useReq from '../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import useRouteName from '../utils/hooks/useRouteName'
import useGetQueryParams from '../utils/hooks/useGetQueryParams'
import useRedirect from '../utils/hooks/useRedirect'
import useEnv from '../utils/useEnv'
import {
    createJournalByTemplateURL,
    getExtraAccountsURL,
    getJournalTemplatesURL,
    journalTemplateByIdURL,
} from '../utils/urls'
import { useSnackbar } from 'notistack'
import FooterPaper from '../components/shared/FooterPaper'
import HelperDivision from '../components/shared/HelperDivision'
import NoteAddIcon from '@mui/icons-material/NoteAdd'
import moment from 'moment'


const getParamKind = (paramName, keys) => {
    const extra = (keys || []).some(k => k.extra_account_key === paramName)
    const meta = (keys || []).some(k => k.meta_key === paramName)
    const amount = (keys || []).some(k => k.amount_key === paramName || (k.formula && k.formula.indexOf(paramName) >= 0))
    if (extra) {
        return 'extra'
    }
    if (meta) {
        return 'meta'
    }
    if (amount) {
        return 'amount'
    }
    return 'text'
}


export default function CreateJournalFromTemplatePage() {
    const { t, bookId } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [req] = useReq()
    const redirect = useRedirect()
    const queryName = useGetQueryParams('name')
    const queryId = useGetQueryParams('id')
    const { loading, stopLoading, playLoading } = useLoading()
    const [form, setForm, , setAllForm] = useFormState({
        template: null,
        memo: '',
        datetime: moment(),
        paramValues: {},
        extraValues: {},
    })

    useRouteName({ route: 'journal-from-template', translation: true })

    const applyTemplate = (template) => {
        const paramValues = {}
        const extraValues = {}
        ;(template.params || []).forEach(p => {
            paramValues[p.name] = p.value || ''
        })
        setAllForm({
            template,
            memo: template.memo || '',
            datetime: moment(),
            paramValues,
            extraValues,
        })
    }

    const loadTemplate = (template) => {
        if (!template || !template.id) {
            applyTemplate({ params: [], keys: [], memo: '' })
            return
        }
        if (template.params && template.keys) {
            applyTemplate(template)
            return
        }
        playLoading()
        req(journalTemplateByIdURL(template.id))
            .then(res => {
                applyTemplate(res.data.data)
                stopLoading()
            })
            .catch(() => stopLoading())
    }

    useEffect(() => {
        if (!queryName && !queryId) {
            return
        }
        playLoading()
        req(getJournalTemplatesURL())
            .then(res => {
                const templates = res.data.data || []
                const found = templates.find(tm => String(tm.id) === String(queryId) || tm.name === queryName)
                stopLoading()
                if (found) {
                    loadTemplate(found)
                }
            })
            .catch(() => stopLoading())
    }, [queryName, queryId])

    const handleChangeParam = (name, value) => {
        setForm.paramValues.set({ ...form.paramValues, [name]: value })
    }

    const handleSave = () => {
        if (!form.template || !form.template.name) {
            return enqueueSnackbar(t('journal-from-template.validations.template'), { variant: 'error' })
        }
        const missing = (form.template.params || []).find(p => p.required && !form.paramValues[p.name])
        if (missing) {
            return enqueueSnackbar(t('journal-from-template.validations.required').replace('%name%', missing.name), { variant: 'error' })
        }
        playLoading()
        req(createJournalByTemplateURL(bookId), 'post', {
            book_id: bookId,
            template_name: form.template.name,
            memo: form.memo,
            date_time: moment(form.datetime).toISOString(),
            params: (form.template.params || []).map(p => ({
                name: p.name,
                value: form.paramValues[p.name] == null ? '' : String(form.paramValues[p.name]),
            })),
        })
            .then(() => {
                stopLoading()
                redirect('/panel/journals')
            })
            .catch(() => stopLoading())
    }

    const keys = (form.template && form.template.keys) || []

    return (
        <Layout>
            <GridView scrollable padding={10} targetStyle={{ paddingTop: 10, paddingBottom: 10 }}>
                <LoadingView loading={loading} />
                <Paper style={{ padding: 16, marginBottom: 10 }}>
                    <HelperDivision
                        icon={<NoteAddIcon />}
                        title={t('journal-from-template.title')}
                        description={t('journal-from-template.helper')}
                    />
                    <Grid container spacing={2} style={{ marginTop: 8 }}>
                        <Grid item xs={12} md={4}>
                            <SearchableList
                                uri={getJournalTemplatesURL}
                                size="small"
                                variant="outlined"
                                label={t('journal-from-template.fields.template')}
                                value={form.template}
                                onChange={loadTemplate}
                                childBy={option => option.title ? `${option.title} (${option.name})` : option.name}
                            />
                        </Grid>
                        <Grid item xs={12} md={4}>
                            <DateField
                                size="small"
                                variant="outlined"
                                fullWidth
                                label={t('journal-from-template.fields.datetime')}
                                value={form.datetime}
                                onChange={setForm.datetime.set}
                            />
                        </Grid>
                        <Grid item xs={12} md={4}>
                            <TextField
                                size="small"
                                variant="outlined"
                                fullWidth
                                label={t('journal-from-template.fields.memo')}
                                value={form.memo}
                                onChange={setForm.memo.setText}
                            />
                        </Grid>
                    </Grid>
                </Paper>

                {form.template && form.template.params && form.template.params.length ? (
                    <Paper style={{ padding: 16, marginBottom: 10 }}>
                        <Grid container spacing={2}>
                            {form.template.params.map((param) => {
                                const kind = getParamKind(param.name, keys)
                                const label = `${param.name}${param.required ? ' *' : ''}`
                                return (
                                    <Grid item xs={12} md={4} key={param.name}>
                                        {kind === 'extra' ? (
                                            <SearchableList
                                                uri={getExtraAccountsURL}
                                                size="small"
                                                variant="outlined"
                                                label={label}
                                                value={form.extraValues[param.name] || null}
                                                onChange={(extra) => {
                                                    setAllForm(prev => ({
                                                        ...prev,
                                                        extraValues: { ...prev.extraValues, [param.name]: extra },
                                                        paramValues: { ...prev.paramValues, [param.name]: extra && extra.id },
                                                    }))
                                                }}
                                                childBy={option => `${option.code} ${option.name}`}
                                            />
                                        ) : kind === 'amount' ? (
                                            <PriceField
                                                size="small"
                                                variant="outlined"
                                                fullWidth
                                                label={label}
                                                value={form.paramValues[param.name] || ''}
                                                onChange={(e) => handleChangeParam(param.name, e.target.value)}
                                            />
                                        ) : (
                                            <TextField
                                                size="small"
                                                variant="outlined"
                                                fullWidth
                                                multiline={kind === 'meta'}
                                                label={label}
                                                value={form.paramValues[param.name] || ''}
                                                onChange={(e) => handleChangeParam(param.name, e.target.value)}
                                            />
                                        )}
                                    </Grid>
                                )
                            })}
                        </Grid>
                    </Paper>
                ) : null}

                <FooterPaper>
                    <Button onClick={() => redirect('/panel/journal-templates')}>
                        {t('journal-from-template.actions.cancel')}
                    </Button>
                    <Button variant="contained" color="primary" disabled={loading} onClick={handleSave} style={{ marginRight: 8 }}>
                        {t('journal-from-template.actions.save')}
                    </Button>
                </FooterPaper>
            </GridView>
        </Layout>
    )
}
