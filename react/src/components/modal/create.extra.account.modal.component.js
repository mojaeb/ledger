import React, { useEffect } from 'react'
import { Button, Checkbox, Grid, Input, InputAdornment, Typography } from '@mui/material'
import useEnv from '../../utils/useEnv'
import SearchableList from '../searchableList.component'
import { getExtraAccountTypeById, getExtraAccountTypes, postExtraAccount } from '../../utils/urls'
import useReq from '../../utils/services/journals/useReq'
import { NumericFormatter } from '../shared/NmberFormatCustom'
import useLoading, { LoadingView } from '../../utils/hooks/useLoading'
import Dialog from '@mui/material/Dialog'
import DialogActions from '@mui/material/DialogActions'
import DialogContent from '@mui/material/DialogContent'
import DialogTitle from '@mui/material/DialogTitle'
import TextField from '@mui/material/TextField'
import useFormState from '../../utils/hooks/useFormState'
import Collapse from '@mui/material/Collapse'
import FormControl from '@mui/material/FormControl'
import FormLabel from '@mui/material/FormLabel'
import RadioGroup from '@mui/material/RadioGroup'
import FormControlLabel from '@mui/material/FormControlLabel'
import Radio from '@mui/material/Radio'
import Select from '@mui/material/Select'
import MenuItem from '@mui/material/MenuItem'
import NumberFormat from 'react-number-format'
import OutlinedInput from '@mui/material/OutlinedInput'

const INITIAL_FORM_STATE = {
    extraTypeMeta: [],
    name: '',
    extraType: null,
    code: '',
    person_group_id: '',
    credit_limit: '',
    credit_mode: 'warn',
    is_blacklisted: false,
    default_sale_price_level_id: '',
    default_buy_price_level_id: '',
    commission_percent: '',
    collapse: false,
}


export default function CreateExtraAccountModal({ onClose, open, loading, onSuccess, datas, defaultType }) {
    const { playLoading, stopLoading, loading: loadingGetAccount } = useLoading()
    const { t, errorToast } = useEnv()
    const [req] = useReq()
    const [state, setState, resetState, setAllFormState] = useFormState(INITIAL_FORM_STATE)
    const [personGroups, setPersonGroups] = React.useState([])
    const [priceLevels, setPriceLevels] = React.useState([])

    const handleCreateAndUpdate = async () => {
        // const validation
        if (!state.extraType) return errorToast('extra-accounts.modal.warnings.type', true)
        if (!state.name) return errorToast('extra-accounts.modal.warnings.name', true)
        if (!state.code) return errorToast('extra-accounts.modal.warnings.code', true)
        const validation = state.name && state.code && state.extraType
        if (!validation) return errorToast('alarms.checkYourInputs', true)
        const data = {
            name: state.name,
            code: state.code,
            status: 'active',
            extra_account_type_id: state.extraType.id,
            meta: state.extraTypeMeta.reduce((acc, curr) => {
                if (curr) {
                    Object.assign(acc, { [curr.key]: curr.text })
                }
                return acc
            }, {}),
        }
        if (state.extraType.key === 'person') {
            Object.assign(data, {
                person_group_id: state.person_group_id ? Number(state.person_group_id) : null,
                credit_limit: Number(state.credit_limit) || 0,
                credit_mode: state.credit_mode,
                is_blacklisted: Boolean(state.is_blacklisted),
                default_sale_price_level_id: state.default_sale_price_level_id ? Number(state.default_sale_price_level_id) : null,
                default_buy_price_level_id: state.default_buy_price_level_id ? Number(state.default_buy_price_level_id) : null,
                commission_percent: Number(state.commission_percent) || 0,
            })
        }
        try {
            playLoading()
            const res = await req(postExtraAccount(datas.isEdit ? datas.extra.id : null), datas.isEdit ? 'put' : 'post', data)
            if (onSuccess) {
                onSuccess(res)
            }
            stopLoading()
            onClose()
        } catch (e) {
            stopLoading()
        }
    }
    const handleSetExtraTypes = type => {
        setAllFormState({
            ...state,
            extraType: type,
            extraTypeMeta: type && type['meta_properties'] ? type['meta_properties'].map((i) => {
                return { ...i, text: '' }
            }) : [],
        })
    }

    useEffect(() => {
        if (open && (defaultType === 'person' || state.extraType?.key === 'person')) {
            Promise.all([req('person-groups', 'get'), req('price-levels', 'get')])
                .then(([groupsRes, levelsRes]) => {
                    setPersonGroups(groupsRes.data || [])
                    setPriceLevels(levelsRes.data || [])
                })
                .catch(() => {})
        }
        if (datas.isEdit && open) {
            playLoading()
            req(getExtraAccountTypeById(datas.extra.extra_account_type_id))
                .then(res => {
                    stopLoading()
                    setAllFormState({
                        ...state, name: datas.extra.name,
                        extraType: res.data.data,
                        code: datas.extra.code.toString().substr(2, 5),
                        person_group_id: datas.extra.person_group_id || '',
                        credit_limit: datas.extra.credit_limit || '',
                        credit_mode: datas.extra.credit_mode || 'warn',
                        is_blacklisted: Boolean(datas.extra.is_blacklisted),
                        default_sale_price_level_id: datas.extra.default_sale_price_level_id || '',
                        default_buy_price_level_id: datas.extra.default_buy_price_level_id || '',
                        commission_percent: datas.extra.commission_percent || '',
                        extraTypeMeta: res.data.data.meta_properties ? res.data.data.meta_properties.map(meta => ({
                            ...meta,
                            text: datas.extra.meta && datas.extra.meta[meta.key],
                        })) : [],
                    })
                })
                .catch(stopLoading)
        } else if (open && defaultType) {
            playLoading()
            req(getExtraAccountTypes)
                .then(res => {
                    stopLoading()
                    handleSetExtraTypes(res.data.data.find(i=> i.key===defaultType))
                })
                .catch(stopLoading)
        }
    }, [datas.isEdit, open, state.extraType?.key])
    return (
        <Dialog open={open} keepMounted={false} onExited={resetState} onClose={onClose} maxWidth={'sm'}
                fullWidth={true}>
            <DialogTitle>
                <Typography
                    variant="h5">{datas.isEdit ? t('extra-accounts.modal.edit-title') : t('extra-accounts.modal.create-title')}</Typography>
            </DialogTitle>
            <LoadingView loading={loadingGetAccount}/>
            <DialogContent dividers={true} style={{ paddingLeft: 0, paddingRight: 0 }}>
                <GeneralItems
                    state={state}
                    setState={setState}
                    t={t}
                    hasDefaultType={Boolean(defaultType)}
                    onChangeType={handleSetExtraTypes}
                />
                {state.extraType?.key === 'person' && <Grid container spacing={1} style={{ padding: '4px 20px 12px' }}>
                    <Grid item sm={6} xs={12}><TextField select fullWidth size="small" label={t('person-groups.title')} value={state.person_group_id} onChange={e => setState.person_group_id.set(e.target.value)}>
                        <MenuItem value="">—</MenuItem>{personGroups.map(group => <MenuItem key={group.id} value={group.id}>{group.name}</MenuItem>)}
                    </TextField></Grid>
                    <Grid item sm={6} xs={12}><TextField fullWidth size="small" type="number" label={t('extra-accounts.person.credit-limit')} value={state.credit_limit} onChange={setState.credit_limit.setText} /></Grid>
                    <Grid item sm={6} xs={12}><TextField select fullWidth size="small" label={t('extra-accounts.person.credit-mode')} value={state.credit_mode} onChange={e => setState.credit_mode.set(e.target.value)}>
                        <MenuItem value="warn">{t('extra-accounts.person.credit-mode-warn')}</MenuItem>
                        <MenuItem value="block">{t('extra-accounts.person.credit-mode-block')}</MenuItem>
                    </TextField></Grid>
                    <Grid item sm={6} xs={12}><FormControlLabel control={<Checkbox checked={state.is_blacklisted} onChange={e => setState.is_blacklisted.set(e.target.checked)} />} label={t('extra-accounts.person.blacklisted')} /></Grid>
                    <Grid item sm={6} xs={12}><TextField select fullWidth size="small" label={t('price-levels.default-sale')} value={state.default_sale_price_level_id} onChange={e => setState.default_sale_price_level_id.set(e.target.value)}>
                        <MenuItem value="">—</MenuItem>{priceLevels.filter(level => level.is_sale).map(level => <MenuItem key={level.id} value={level.id}>{level.name}</MenuItem>)}
                    </TextField></Grid>
                    <Grid item sm={6} xs={12}><TextField select fullWidth size="small" label={t('price-levels.default-purchase')} value={state.default_buy_price_level_id} onChange={e => setState.default_buy_price_level_id.set(e.target.value)}>
                        <MenuItem value="">—</MenuItem>{priceLevels.filter(level => level.is_purchase).map(level => <MenuItem key={level.id} value={level.id}>{level.name}</MenuItem>)}
                    </TextField></Grid>
                    <Grid item sm={6} xs={12}><TextField fullWidth size="small" type="number" label={t('extra-accounts.person.commission-percent')} value={state.commission_percent} onChange={setState.commission_percent.setText} /></Grid>
                </Grid>}
                <div style={{ padding: '10px 25px 0' }} hidden={!state.extraTypeMeta.length}>
                    <Button onClick={() => setState.collapse.set(!state.collapse)} variant={'outlined'}
                            size={'small'}>{!state.collapse ? 'نمایش' : 'بستن'} اطلاعات تکمیلی</Button>
                </div>
                <Collapse in={state.collapse}>
                    <GenerateInputs
                        types={state.extraTypeMeta}
                        onChangeTypes={typesChanged => setAllFormState({ ...state, extraTypeMeta: typesChanged })}
                        t={t}
                    />
                </Collapse>
            </DialogContent>
            <DialogActions>
                <Button onClick={onClose}
                        disabled={loading}>{t('extra-accounts.modal.actions.cancel')}</Button>&nbsp;&nbsp;
                <Button variant="contained" color="primary" onClick={handleCreateAndUpdate}
                        disabled={loading}>{t(`extra-accounts.modal.actions.${datas.isEdit ? 'edit': 'create'}`)}</Button>
            </DialogActions>
        </Dialog>
    )
}


const GeneralItems = ({ state, setState, t, onChangeType, hasDefaultType }) => {
    return (
        <Grid container={true} style={{ padding: '0 20px' }}>
            <Grid item sm={4} style={{ padding: 5 }}>
                <SearchableList
                    disabled={hasDefaultType}
                    uri={() => getExtraAccountTypes}
                    childBy={option => `${option.code} ${option.name}`}
                    fullWidth={true}
                    variant={'outlined'}
                    size={'small'}
                    isDefaultStyle={false}
                    onChange={onChangeType}
                    value={state.extraType}
                    placeholder={t('extra-accounts.modal.typePlaceholder')}

                />
            </Grid>
            <Grid item sm={4} style={{ padding: 5 }}>
                <TextField
                    value={state.name}
                    fullWidth={true}
                    onChange={setState.name.setText}
                    name={'name'}
                    variant={'outlined'}
                    size={'small'}
                    placeholder={t('extra-accounts.modal.namePlaceholder')}
                />
            </Grid>
            <Grid item sm={4} style={{ padding: 5 }}>
                <OutlinedInput
                    value={state.code}
                    variant={'outlined'}
                    fullWidth={true}
                    onChange={setState.code.setText}
                    name={'code'}
                    startAdornment={state.extraType ? (
                        <Typography style={{paddingLeft: 10}}>{state.extraType.code}</Typography>
                    ) : null}
                    inputProps={{ splitFormat: '# # # # #' }}
                    style={{ textAlign: 'left', direction: 'ltr', padding: '0.25em' }}
                    inputComponent={NumericFormatter}
                    placeholder={t('extra-accounts.modal.codePlaceholder')}
                />
            </Grid>
        </Grid>
    )
}


const INPUT_TYPES = {
    text: 'text',
    string: 'string',
    email: 'email',
    dropdown: 'dropdown',
    radio: 'radio',
    number: 'number', // is not implemented in server side
}
//TODO add pointer cursor in select extra account 
const DynamicInputField = ({ type, items, value, onChange, label, name }) => {
    switch (type) {
        case INPUT_TYPES.text:
            return (
                <TextField
                    variant={'outlined'}
                    size={'small'}
                    multiline={true}
                    name={name}
                    onChange={e => onChange(e.target.value)}
                    value={value}
                    fullWidth={true}
                    label={label}
                />
            )
        case INPUT_TYPES.string:
            return (
                <TextField
                    variant={'outlined'}
                    size={'small'}
                    name={name}
                    onChange={e => onChange(e.target.value)}
                    value={value}
                    fullWidth={true}
                    label={label}
                />
            )
        case INPUT_TYPES.email:
            return (
                <TextField
                    variant={'outlined'}
                    size={'small'}
                    type={'email'}
                    name={name}
                    onChange={e => onChange(e.target.value)}
                    value={value}
                    fullWidth={true}
                    placeholder={label}
                />
            )
        case INPUT_TYPES.dropdown:
            return (
                <Select
                    fullWidth={true}
                    variant={'outlined'}
                    value={value}
                    style={{ padding: 4 }}
                    onChange={e => onChange(e.target.value)}
                >
                    {items.map(i => <MenuItem value={i.value}>{i.display}</MenuItem>)}
                </Select>
            )
        case INPUT_TYPES.radio:
            return <div>
                <FormControl component="fieldset">
                    <FormLabel component="legend">{label}</FormLabel>
                    <RadioGroup aria-label="gender" name="gender1" value={value}
                                onChange={(e) => onChange(e.target.value)}>
                        {items.map(i => <FormControlLabel value={i.value} control={<Radio/>} label={i.display}/>)}
                    </RadioGroup>
                </FormControl>
            </div>
        default:
            return null
    }
}


const GenerateInputs = ({ types, onChangeTypes }) => {
    const handleChange = (value, key) => {
        onChangeTypes(types.map(t => t.key === key ? { ...t, text: value } : t))
    }
    return (
        <Grid
            container
            style={{
                marginBottom: 10,
                marginTop: 10,
                display: 'grid',
                gridGap: 10,
                maxHeight: '40vh',
                overflow: 'auto',
                padding: '10px 25px',
            }}
        >
            {types.map((type, index) => (
                <Grid item key={index}>
                    <DynamicInputField
                        type={type.input_type}
                        items={type.values}
                        value={type.text}
                        onChange={v => handleChange(v, type.key)}
                        name={type.key}
                        label={type.title ? `${type.required ? '*' : ''} ${type.title}` : ''}
                    />
                </Grid>
            ))}
        </Grid>
    )


}
