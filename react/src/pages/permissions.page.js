import React, { useEffect, useState } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import Paper from '@mui/material/Paper'
import { Button, IconButton, MenuItem, TextField, Typography } from '@mui/material'
import useReq from '../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import useRouteName from '../utils/hooks/useRouteName'
import useEnv from '../utils/useEnv'
import { getRulesURL, rolePoliciesURL } from '../utils/urls'
import { useSnackbar } from 'notistack'
import FooterPaper from '../components/shared/FooterPaper'
import HelperDivision from '../components/shared/HelperDivision'
import ShieldIcon from '../components/icons/ShieldIcon'
import AddIcon from '@mui/icons-material/Add'
import DeleteIcon from '@mui/icons-material/Delete'
import ActionDialog from '../components/modal/ActionDialog'


const PRESETS = [
    { label: 'اسناد', object: '/v1/journals*', action: '*' },
    { label: 'گزارش‌ها', object: '/v1/reports*', action: '*' },
    { label: 'دریافت و پرداخت', object: '/v1/payments*', action: '*' },
    { label: 'چک‌ها', object: '/v1/cheques*', action: '*' },
    { label: 'انتقال وجه', object: '/v1/transfer-money*', action: '*' },
    { label: 'فاکتورها', object: '/v1/invoices*', action: '*' },
    { label: 'کالاها', object: '/v1/products*', action: '*' },
    { label: 'انبار', object: '/v1/inventory*', action: '*' },
    { label: 'انبارها', object: '/v1/warehouses*', action: '*' },
    { label: 'حساب‌ها', object: '/v1/accounts*', action: '*' },
    { label: 'تفصیلی‌ها', object: '/v1/extra-accounts*', action: '*' },
    { label: 'تنظیمات', object: '/v1/settings*', action: '*' },
    { label: 'اعضا', object: '/v1/members*', action: '*' },
    { label: 'نقش‌ها', object: '/v1/roles*', action: '*' },
    { label: 'دسترسی کامل', object: '/v1*', action: '*' },
]


export default function PermissionsPage() {
    const { t } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [req] = useReq()
    const { loading, stopLoading, playLoading } = useLoading()
    const [roles, setRoles] = useState([])
    const [roleKey, setRoleKey] = useState('')
    const [policies, setPolicies] = useState([{ object: '', action: '*' }])
    const [seedDialogOpen, setSeedDialogOpen] = useState(false)
    useRouteName({ route: 'access.permissions', translation: true })

    useEffect(() => {
        playLoading()
        req(`${getRulesURL()}?page=1&perPage=200`)
            .then(res => {
                const items = res.data.data || []
                setRoles(items)
                if (items.length) {
                    setRoleKey(items[0].key)
                }
                stopLoading()
            })
            .catch(() => stopLoading())
    }, [])

    const loadPolicies = (key) => {
        if (!key) {
            return
        }
        playLoading()
        req(rolePoliciesURL(key))
            .then(res => {
                const data = (res.data && res.data.data) || {}
                setPolicies((data.policies && data.policies.length) ? data.policies : [{ object: '', action: '*' }])
                stopLoading()
            })
            .catch(() => stopLoading())
    }

    useEffect(() => {
        if (roleKey) {
            loadPolicies(roleKey)
        }
    }, [roleKey])

    const handleSave = () => {
        const payload = {
            role: roleKey,
            policies: policies.filter(p => p.object).map(p => ({
                object: p.object,
                action: p.action || '*',
            })),
        }
        playLoading()
        req(rolePoliciesURL(roleKey), 'put', payload)
            .then((res) => {
                stopLoading()
                enqueueSnackbar((res.data && res.data.message) || t('permissions.saved'), { variant: 'success' })
            })
            .catch(() => stopLoading())
    }

    const handleSeedDefaultRoles = () => {
        playLoading()
        req('permissions/seed-default-roles', 'post', {})
            .then(res => {
                stopLoading()
                setSeedDialogOpen(false)
                const added = res.data || {}
                enqueueSnackbar(t('permissions.seed-result', {
                    accountant: added.accountant || 0,
                    storekeeper: added.storekeeper || 0,
                    seller: added.seller || 0,
                }), { variant: 'success' })
            })
            .catch(() => stopLoading())
    }

    const addPreset = (preset) => {
        setPolicies(prev => {
            if (prev.some(p => p.object === preset.object && p.action === preset.action)) {
                return prev
            }
            const cleaned = prev.filter(p => p.object)
            return [...cleaned, { object: preset.object, action: preset.action }]
        })
    }

    return (
        <Layout>
            <GridView scrollable padding={10} targetStyle={{ paddingTop: 10, paddingBottom: 10 }}>
                <LoadingView loading={loading} />
                <Paper style={{ padding: 16, marginBottom: 10 }}>
                    <HelperDivision icon={<ShieldIcon />} title={t('permissions.title')} description={t('permissions.helper')} />
                    <Button size="small" variant="outlined" disabled={loading}
                        onClick={() => setSeedDialogOpen(true)} style={{ marginTop: 12 }}>
                        {t('permissions.seed-default-roles')}
                    </Button>
                    <TextField
                        select
                        size="small"
                        variant="outlined"
                        label={t('permissions.fields.role')}
                        value={roleKey}
                        onChange={(e) => setRoleKey(e.target.value)}
                        style={{ marginTop: 16, minWidth: 260 }}
                    >
                        {roles.map(role => (
                            <MenuItem key={role.id} value={role.key}>{role.title} ({role.key})</MenuItem>
                        ))}
                    </TextField>
                    <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginTop: 12 }}>
                        {PRESETS.map(preset => (
                            <Button key={preset.object} size="small" variant="outlined" onClick={() => addPreset(preset)}>
                                {preset.label}
                            </Button>
                        ))}
                    </div>
                </Paper>
                <Paper style={{ padding: 16 }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
                        <Typography>{t('permissions.list-title')}</Typography>
                        <Button size="small" startIcon={<AddIcon />} onClick={() => setPolicies([...policies, { object: '', action: '*' }])}>
                            {t('permissions.add')}
                        </Button>
                    </div>
                    {policies.map((policy, index) => (
                        <div key={index} style={{ display: 'grid', gridTemplateColumns: '2fr 1fr auto', gap: 8, marginBottom: 8 }}>
                            <TextField size="small" variant="outlined" label={t('permissions.fields.object')} value={policy.object} onChange={(e) => {
                                const next = [...policies]
                                next[index] = { ...next[index], object: e.target.value }
                                setPolicies(next)
                            }} />
                            <TextField size="small" variant="outlined" label={t('permissions.fields.action')} value={policy.action} onChange={(e) => {
                                const next = [...policies]
                                next[index] = { ...next[index], action: e.target.value }
                                setPolicies(next)
                            }} />
                            <IconButton onClick={() => setPolicies(policies.filter((_, i) => i !== index))}><DeleteIcon /></IconButton>
                        </div>
                    ))}
                </Paper>
                <FooterPaper>
                    <Button variant="contained" color="primary" disabled={loading || !roleKey} onClick={handleSave}>
                        {t('permissions.save')}
                    </Button>
                </FooterPaper>
            </GridView>
            <ActionDialog
                open={seedDialogOpen}
                loading={loading}
                onClick={handleSeedDefaultRoles}
                onClose={() => setSeedDialogOpen(false)}
                title={t('permissions.seed-title')}
                content={t('permissions.seed-confirm')}
                actions={{ click: t('permissions.seed-default-roles'), close: t('permissions.cancel'), color: 'primary' }}
            />
        </Layout>
    )
}
