import React, { useEffect } from 'react'
import { Button, Paper, TextField, Typography } from '@mui/material'
import useReq from '../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import useFormState from '../utils/hooks/useFormState'
import {
    getAccountsWithoutParentURL,
    getTenantSettingsURL,
    settingsBusinessURL,
    updateSettingsAccountsURL,
    updateSettingsBusinessURL,
} from '../utils/urls'
import SearchableList from './searchableList.component'
import NumberField from './InputFields/NumberField'
import { useSnackbar } from 'notistack'
import useEnv from '../utils/useEnv'


const ACCOUNT_FIELDS = [
    { key: 'receivable_account_code', labelKey: 'receivable' },
    { key: 'payable_account_code', labelKey: 'payable' },
    { key: 'tax_account_code', labelKey: 'tax' },
    { key: 'people_account_code', labelKey: 'people' },
    { key: 'cash_account_code', labelKey: 'cash' },
    { key: 'shipping_account_code', labelKey: 'shipping' },
    { key: 'bank_account_code', labelKey: 'bank' },
    { key: 'receivable_docs_account_code', labelKey: 'receivable_docs' },
    { key: 'payable_docs_account_code', labelKey: 'payable_docs' },
    { key: 'passing_docs_account_code', labelKey: 'passing_docs' },
    { key: 'return_cheque_account_code', labelKey: 'return_cheque' },
    { key: 'earning_summary_account_code', labelKey: 'earning_summary' },
    { key: 'retained_earning_account_code', labelKey: 'retained_earning' },
    { key: 'operational_tax_account_code', labelKey: 'operational_tax' },
    { key: 'ending_account_code', labelKey: 'ending' },
    { key: 'opening_account_code', labelKey: 'opening' },
]

const emptyBusiness = {
    id: null,
    business_title: '',
    economic_code: '',
    national_id: '',
    reg_number: '',
    province: '',
    city: '',
    county: '',
    address: '',
    phone_number: '',
    postal_code: '',
    business_currency: '',
}

const emptyAccounts = ACCOUNT_FIELDS.reduce((acc, curr) => {
    acc[curr.key] = ''
    acc[`${curr.key}_account`] = null
    return acc
}, { id: null, default_operational_tax_percent: '' })


export default function BusinessSettingsPanel() {
    const { t } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [req] = useReq()
    const { loading, stopLoading, playLoading } = useLoading()
    const [business, setBusiness, , setAllBusiness] = useFormState(emptyBusiness)
    const [accounts, setAccounts, , setAllAccounts] = useFormState(emptyAccounts)

    const hydrateAccounts = (setting, leafAccounts) => {
        const next = { ...emptyAccounts, id: setting.id }
        ACCOUNT_FIELDS.forEach(field => {
            const code = setting[field.key]
            next[field.key] = code || ''
            next[`${field.key}_account`] = (leafAccounts || []).find(a => a.code === code) || null
        })
        next.default_operational_tax_percent = setting.default_operational_tax_percent || ''
        setAllAccounts(next)
    }

    useEffect(() => {
        playLoading()
        Promise.all([
            req(settingsBusinessURL),
            req(getTenantSettingsURL),
            req(getAccountsWithoutParentURL()),
        ])
            .then(([businessRes, settingsRes, accountsRes]) => {
                const businessData = (businessRes.data && businessRes.data.data) || {}
                const setting = (settingsRes.data && settingsRes.data.data) || {}
                setAllBusiness({ ...emptyBusiness, ...businessData, id: businessData.id || setting.id })
                hydrateAccounts(setting, accountsRes.data.data || [])
                stopLoading()
            })
            .catch(() => stopLoading())
    }, [])

    const handleSaveBusiness = () => {
        if (!business.id) {
            return enqueueSnackbar(t('business-settings.validations.id'), { variant: 'error' })
        }
        playLoading()
        req(updateSettingsBusinessURL(business.id), 'put', {
            id: business.id,
            business_title: business.business_title,
            economic_code: business.economic_code,
            national_id: business.national_id,
            reg_number: business.reg_number,
            province: business.province,
            city: business.city,
            county: business.county,
            address: business.address,
            phone_number: business.phone_number,
            postal_code: business.postal_code,
            business_currency: business.business_currency,
        })
            .then((res) => {
                stopLoading()
                enqueueSnackbar((res.data && res.data.message) || t('business-settings.saved'), { variant: 'success' })
            })
            .catch(() => stopLoading())
    }

    const handleSaveAccounts = () => {
        if (!accounts.id) {
            return enqueueSnackbar(t('business-settings.validations.id'), { variant: 'error' })
        }
        const payload = ACCOUNT_FIELDS.reduce((acc, curr) => {
            acc[curr.key] = parseInt(accounts[curr.key], 10) || 0
            return acc
        }, {
            id: accounts.id,
            default_operational_tax_percent: parseInt(accounts.default_operational_tax_percent, 10) || 0,
        })
        playLoading()
        req(updateSettingsAccountsURL(accounts.id), 'put', payload)
            .then((res) => {
                stopLoading()
                enqueueSnackbar((res.data && res.data.message) || t('business-settings.saved'), { variant: 'success' })
            })
            .catch(() => stopLoading())
    }

    return (
        <div style={{ padding: 16 }}>
            <LoadingView loading={loading} />
            <Paper style={{ padding: 16, marginBottom: 16 }}>
                <Typography variant="h6" style={{ marginBottom: 12 }}>{t('business-settings.business.title')}</Typography>
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 12 }}>
                    <TextField size="small" variant="outlined" label={t('business-settings.business.business_title')} value={business.business_title} onChange={setBusiness.business_title.setText} />
                    <TextField size="small" variant="outlined" label={t('business-settings.business.economic_code')} value={business.economic_code} onChange={setBusiness.economic_code.setText} />
                    <TextField size="small" variant="outlined" label={t('business-settings.business.national_id')} value={business.national_id} onChange={setBusiness.national_id.setText} />
                    <TextField size="small" variant="outlined" label={t('business-settings.business.reg_number')} value={business.reg_number} onChange={setBusiness.reg_number.setText} />
                    <TextField size="small" variant="outlined" label={t('business-settings.business.province')} value={business.province} onChange={setBusiness.province.setText} />
                    <TextField size="small" variant="outlined" label={t('business-settings.business.city')} value={business.city} onChange={setBusiness.city.setText} />
                    <TextField size="small" variant="outlined" label={t('business-settings.business.county')} value={business.county} onChange={setBusiness.county.setText} />
                    <TextField size="small" variant="outlined" label={t('business-settings.business.phone_number')} value={business.phone_number} onChange={setBusiness.phone_number.setText} />
                    <TextField size="small" variant="outlined" label={t('business-settings.business.postal_code')} value={business.postal_code} onChange={setBusiness.postal_code.setText} />
                    <TextField size="small" variant="outlined" label={t('business-settings.business.business_currency')} value={business.business_currency} onChange={setBusiness.business_currency.setText} />
                    <TextField size="small" variant="outlined" label={t('business-settings.business.address')} value={business.address} onChange={setBusiness.address.setText} style={{ gridColumn: '1 / -1' }} />
                </div>
                <div style={{ marginTop: 12, textAlign: 'left' }}>
                    <Button variant="contained" color="primary" disabled={loading} onClick={handleSaveBusiness}>
                        {t('business-settings.actions.save-business')}
                    </Button>
                </div>
            </Paper>
            <Paper style={{ padding: 16 }}>
                <Typography variant="h6" style={{ marginBottom: 12 }}>{t('business-settings.accounts.title')}</Typography>
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
                    {ACCOUNT_FIELDS.map(field => (
                        <SearchableList
                            key={field.key}
                            uri={getAccountsWithoutParentURL}
                            size="small"
                            variant="outlined"
                            label={t(`business-settings.accounts.${field.labelKey}`)}
                            value={accounts[`${field.key}_account`]}
                            onChange={(account) => {
                                setAllAccounts(prev => ({
                                    ...prev,
                                    [field.key]: account && account.code,
                                    [`${field.key}_account`]: account,
                                }))
                            }}
                            childBy={option => `${option.code} ${option.name}`}
                            parentBy={option => option.parent && option.parent.name}
                        />
                    ))}
                    <NumberField
                        size="small"
                        variant="outlined"
                        label={t('business-settings.accounts.tax_percent')}
                        value={accounts.default_operational_tax_percent}
                        onChange={setAccounts.default_operational_tax_percent.setText}
                    />
                </div>
                <div style={{ marginTop: 12, textAlign: 'left' }}>
                    <Button variant="contained" color="primary" disabled={loading} onClick={handleSaveAccounts}>
                        {t('business-settings.actions.save-accounts')}
                    </Button>
                </div>
            </Paper>
        </div>
    )
}
