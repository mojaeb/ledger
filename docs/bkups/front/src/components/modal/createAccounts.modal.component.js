import React, { useEffect, useState } from 'react'
import { useDispatch, useSelector } from 'react-redux'
import SwipeableViews from 'react-swipeable-views'
import {
    Button,
    Card,
    Checkbox,
    CircularProgress,
    Divider,
    FormControlLabel,
    Grid,
    Input,
    InputAdornment,
    Typography,
    useTheme,
} from '@mui/material'
import SearchableList from '../searchableList.component'
import { useTranslation } from 'react-i18next'
import { handleOpenToast } from '../../services/actions/events.action'
import {
    addExtraAccountTypesURL,
    getAllAccountsURL,
    getExtraAccountTypesByAccountURL,
    getExtraAccountTypesURL,
} from '../../utils/urls'
import CheckCircleOutline from '@mui/icons-material/CheckCircleOutline'


import { addAccountItem } from '../../services/apis'

import { FourNumberFormat } from '../shared/NmberFormatCustom'
import useEnv from '../../utils/useEnv'
import { useSnackbar } from 'notistack'
import useReq from '../../utils/services/journals/useReq'


function ModalHeader(props) {
    return (
        <Grid container alignItems={'center'} justify={'flex-start'} direction={'row'} style={{ paddingBottom: 10 }}>
            <Grid item><Typography variant="h5">{props.createLabel}</Typography></Grid>
        </Grid>
    )
}


export default function CreateAccount(props) {
    const theme = useTheme()
    const { t } = useTranslation()
    const [state, setState] = useState({ accountName: '', accountType: '', id: 0 })
    const [index, setIndex] = useState(props.datas.isEdited ? props.datas.index : 0)
    const handleSwipeNext = (accountName, accountType, res) => {
        setIndex(1)
        setState({ ...state, ...res.data, accountName, accountType: accountType.name })
    }
    const handleSwipePrev = () => setIndex(0)

    return (
        <Card style={{ padding: 20 }}>
            <ModalHeader
                createLabel={!index ? props.datas.isEdited ? t('createAccountModal.title.editAccount') : t('createAccountModal.title.createAccount') : t('createAccountModal.title.relatedExtra')}
                index={index}
                dir={theme.direction}
                onPrev={handleSwipePrev}
            />
            <Divider/>
            <SwipeableViews
                axis={theme.direction === 'rtl' ? 'x-reverse' : 'x'}
                index={index}
            >
                <Grid dir={theme.direction}>
                    <CreateAccountModal {...props} swipeNext={handleSwipeNext}/>
                </Grid>
                <Grid dir={theme.direction} style={{ overflow: 'none', height: '100%' }}>
                    <CreateRelatedDetailAccount
                        {...props}
                        swipePrev={handleSwipePrev}
                        account={{ name: state.accountName, type: state.accountType, ...state }}
                    />
                </Grid>
            </SwipeableViews>
        </Card>
    )
}

export const initialCreateAccount = {
    type: null,
    name: '',
    id: '',
    code: null,
    description: '',
    parent_id: 0,
    group_id: 0,
    parentSelected: {
        code: null,
    },
}

function CreateAccountModal({ handleClose, datas, swipeNext }) {
    const { t } = useTranslation()
    const token = useSelector(state => state.oidc.user.access_token)
    const [loading, setLoading] = useState(false)
    const { accountsTable } = useSelector(state => state.datas)
    const { tenant } = useSelector(state => state.view)
    const dispatch = useDispatch()
    const [req] = useReq();
    const [state, setState] = useState(initialCreateAccount)
    const { enqueueSnackbar } = useSnackbar()
    //
    useEffect(() => {
        if (datas.selectedAccount) {
            setState({
                ...state,
                type: datas.selectedAccount,
                parent_id: datas.selectedAccount.id,
                group_id: datas.selectedAccount.group_id,
            })
        } else if (datas.selected) {
            const selected = datas.selected
            setState({
                ...state, ...selected,
                type: selected.parentSelected,
                code: selected.code.toString().substring(4),
            })
        }
    }, [datas.selected, datas.selectedAccount])
    const setItem = obj => {
        if (obj !== null) {
            setState({ ...state, type: obj, parent_id: obj.id, group_id: obj.group_id })
        }
    }
    const handleValidation = () => {
        return state.type && !!state.name && (state.code && state.code.length === 4) && state.description.length > 0
    }
    const handleCreate = () => {
        setLoading(true)
        const validation = handleValidation()
        if (validation) {
            addAccountItem(token, state, tenant.id, 'post', null, tenant.zoneAddress)
                .then(res => {
                    console.log("result: >>>>>>>>", res, state, )
                    const prevAccounts = accountsTable.map((a) => {
                        if (a.id === res.data.data.parent_id) {
                            a.children.push(res.data.data)
                        }
                        return a
                    })
                    dispatch({ type: 'GET_ALL_ACCOUNTS', payload: datas })
                    dispatch({ type: 'GET_ACCOUNTS_TABLE', payload: prevAccounts })
                    enqueueSnackbar(t('alarms.createAccount.success'), { variant: 'success' })
                    setLoading(false)
                    swipeNext(state.name, state.type, { ...res, ...datas.selectedAccount })
                })
                .catch(err => {
                    if (err.response && err.response.data.message) {
                        err.response.data.message.forEach((m) => {
                            enqueueSnackbar(m, { variant: 'error' })
                        })
                    }
                    console.log(err)
                    setLoading(false)
                })

        } else {
            handleOpenToast(dispatch, {
                message: t('alarms.createAccount.empty'),
                type: 'error',
            })
            setLoading(false)
        }
    }
    const handleChange = event => {
        const value = event.target.value
        const name = event.target.name
        setState({ ...state, [name]: value })
    }
    const handleEdit = () => {
        addAccountItem(token, state, tenant.id, 'put', datas.selected.id, tenant.zoneAddress)
            .then(res => {
                for (let i = 0; i < accountsTable.length; i++) {
                    let elem = accountsTable[i]
                    if (elem.children === undefined) {
                        elem.children = []
                    }
                    if (elem.id === state.type.id) {
                        for (let j = 0; j < elem.children.length; j++) {
                            if (elem.children[j].id === state.id) {
                                elem.children[j] = { ...res.data.data }
                            }
                        }
                    }
                }
                dispatch({ type: 'GET_ALL_ACCOUNTS', payload: accountsTable })
                enqueueSnackbar( t('alarms.createAccount.edit'), { variant: 'success' })
                handleClose()
            })
            .catch(err => {
                handleOpenToast(dispatch, {
                    message: err.response && err.response.data.message,
                    type: 'error',
                })
            })
    }
    return (
        <React.Fragment>
            <Grid container direction="column" style={{ padding: '10px 20px' }}>
                <Grid container direction="row" alignItems="flex-end" justify="space-between" style={{ margin: 10 }}>
                    <Grid item>
                        <Typography variant="subtitle1">{t('createAccountModal.type.label')}</Typography>
                    </Grid>
                    <Grid item style={{ position: 'relative' }}>
                        <SearchableList
                            uri={getAllAccountsURL}
                            setItem={setItem}
                            childBy={option => `${option.code} ${option.name}`}
                            onSort={(a, b) => a.group.id - b.group.id}
                            parentBy={option => option.group.name}
                            value={state.type}
                        />
                    </Grid>
                </Grid>
                <Grid container direction="row" alignItems="flex-end" justify="space-between" style={{ margin: 10 }}>
                    <Grid item>
                        <Typography variant="subtitle1">{t('createAccountModal.name.label')}</Typography>
                    </Grid>
                    <Grid item>
                        <Input style={{ width: 250 }} placeholder={t('createAccountModal.name.placeholder')} name="name"
                               value={state.name} onChange={handleChange}/>
                    </Grid>
                </Grid>
                <Grid container direction="row" alignItems="flex-end" justify="space-between" style={{ margin: 10 }}>
                    <Grid item>
                        <Typography variant="subtitle1">{t('createAccountModal.id.label')}</Typography>
                    </Grid>
                    <Grid item>
                        <Grid container direction="row">
                            <Grid item>
                                <Input
                                    style={{ width: 250, textAlign: 'left', direction: 'ltr' }}
                                    placeholder={t('createAccountModal.id.placeholder')}
                                    name="code"
                                    value={state.code}
                                    onChange={handleChange}
                                    inputComponent={FourNumberFormat}
                                    // inputProps={{inputComponent: FourNumberFormat}}
                                    startAdornment={state.type && <InputAdornment style={{ margin: '0 4px' }}
                                                                                  position={'end'}>{state.type.code.toString().match(/.{1,1}/g).join(' ')}&nbsp; : &nbsp;</InputAdornment>}
                                />
                            </Grid>
                        </Grid>
                    </Grid>
                </Grid>
                <Grid container direction="row" alignItems="flex-end" justify="space-between" style={{ margin: 10 }}>
                    <Grid item>
                        <Typography variant="subtitle1">{t('createAccountModal.description.label')}</Typography>
                    </Grid>
                </Grid>
                <Grid container direction="row" alignItems="flex-end" justify="space-between" style={{ margin: 10 }}>
                    <Input
                        style={{ width: '100%' }}
                        placeholder={t('createAccountModal.description.placeholder')}
                        multiline
                        rows="3"
                        value={state.description}
                        name="description"
                        onChange={handleChange}
                    />
                </Grid>
            </Grid>
            <Divider/>
            <Grid container justify="flex-end" direction={'row'} style={{ marginTop: 20 }}>
                <Button onClick={handleClose} disabled={loading}>
                    {t('createAccountModal.controls.cancel')}
                </Button>&nbsp;&nbsp;
                <Button variant="contained" color="primary" onClick={!datas.isEdited ? handleCreate : handleEdit}
                        disabled={loading}>
                    {datas.isEdited ? t('createAccountModal.controls.edit') : t('createAccountModal.controls.create')}
                </Button>
            </Grid>
        </React.Fragment>
    )
}

const availableRecognition = (newTypes, currentType) => {
    const findIndex = newTypes.findIndex(cur => cur.id === currentType.id)
    return findIndex > -1
}

function CreateRelatedDetailAccount(props) {
    const { t, errorToast } = useEnv()
    const theme = useTheme()
    const [req] = useReq()

    const [types, setTypes] = useState([])
    const [loading, setLoading] = useState(false)
    const [createLoading, setCreateLoading] = useState(false)

    const getTypes = () => {
        setLoading(true)
        req(getExtraAccountTypesURL)
            .then(res => {
                if (props.datas.isEdited) {
                    req(getExtraAccountTypesByAccountURL(props.datas.id))
                        .then(newRes => {
                            setLoading(false)
                            setTypes(res.data.data.map(i => {
                                const check = availableRecognition(newRes.data.data, i)
                                return ({ ...i, checked: check })
                            }))
                        })
                        .catch(err => console.log(err))
                } else {
                    setTypes([...res.data.data])
                    setLoading(false)
                }
            })
            .catch(err => {
                setLoading(false)
                errorToast(err.response && err.response.data.message)
            })
    }
    useEffect(() => {
        getTypes()
    }, [])

     const handleAddExtraAccountType = (method) => {
        setCreateLoading(true);
        const id = props.datas.isEdited ? props.datas.selected.id : props.account && props.account.data.id
        const data = {
            extra_account_type_ids: [...types.filter(item => {
                if (item.checked) {
                    return item.id
                }
                return null
            }).map(i => i.id)],
        }
        req(addExtraAccountTypesURL(id), method, data)
            .then(() => {
                setCreateLoading(false)
                props.handleClose()
            })
            .catch(err => {
                setCreateLoading(false)
                errorToast(err.response && err.response.data.message)
            })
    }


    const handleChangeCheckBox = (e, id) => {
        const list = types.map(item => {
            if (item.id === id) {
                return ({ ...item, checked: !item.checked })
            }
            return item
        })

        setTypes([...list])
    }


    const handleCreateAndUpdate = () => {
        if (props.datas.isEdited) {
            handleAddExtraAccountType('put')
        } else {
            handleAddExtraAccountType('post')
        }
    }

    return (
        <Grid container style={{ height: '100%', display: 'flex' }} direction={'column'}>
            <Grid item style={{ flexGrow: 1 }}>
                <Grid direction={'column'} container style={{ padding: 20 }}>

                    <Grid item direction={'row'} container>
                        <Grid item>
                            <CheckCircleOutline color={'primary'}
                                                style={theme.direction === 'rtl' ? { marginLeft: 10 } : { marginRight: 10 }}/>
                        </Grid>
                        <Grid item dir={'rtl'}>
                            <Typography variant={'body1'} style={{ display: 'flex' }}>
                                <b>{t('createAccountModal.name.label')} :</b> &nbsp;
                                {(props.datas.selected ? props.datas.selected.name : props.account.name).substr(0, 40)}
                            </Typography>
                        </Grid>
                    </Grid>

                    <Grid item direction={'row'} container>
                        <Grid item>
                            <CheckCircleOutline color={'primary'}
                                                style={theme.direction === 'rtl' ? { marginLeft: 10 } : { marginRight: 10 }}/>
                        </Grid>
                        <Grid item dir={'rtl'}>
                            <Typography variant={'body1'} style={{ display: 'flex' }}>
                                <b>{t('createAccountModal.parentName')} :</b> &nbsp;
                                {props.datas.selected ? props.datas.selected.parentSelected.name : props.datas.selectedAccount && props.datas.selectedAccount.name}

                            </Typography>
                        </Grid>
                    </Grid>
                    <Grid item style={{ marginTop: 20 }}>
                        <Grid container alignItems={'center'} justify={'space-between'}>
                            <Grid item>
                                <Typography variant={'h6'} style={{ fontWeight: 'bold' }}>
                                    {t('createAccountModal.headerRelatedDetailLabel')}
                                </Typography>
                            </Grid>
                            {/*<Grid item>{t("createAccountModal.selectAll")}<Checkbox checked={haveChecked} color={'primary'} onChange={checkAll}/></Grid>*/}
                        </Grid>
                        <Grid container direction={'row'} style={{ padding: '10px 0' }}>
                            {loading ? (
                                    <div style={{
                                        width: '100%',
                                        marginTop: 30,
                                        display: 'flex',
                                        justifyContent: 'center',
                                        alignItems: 'center',
                                    }}>
                                        <CircularProgress size={20}/>
                                    </div>
                                ) :
                                types.map((type, index) => (
                                    <Grid key={index} item lg={4} md={5} style={{ marginBottom: 10 }}>
                                        <FormControlLabel
                                            style={{ marginRight: -5 }}
                                            value={type.name}
                                            checked={type.checked}
                                            disabled={!(type['can_modify'])}
                                            onChange={e => handleChangeCheckBox(e, type.id)}
                                            control={<Checkbox color="primary"/>}
                                            label={type.name}
                                            labelPlacement="end"
                                        />
                                    </Grid>
                                ))
                            }


                        </Grid>
                    </Grid>

                </Grid>
            </Grid>
            <Grid item direction={'row'}>
                <Divider/>
                <Grid container direction={'row'} justify={'flex-end'} style={{ marginTop: 20 }}>
                    <Grid item><Button
                        onClick={props.handleClose}>{t('createAccountModal.controls.cancel')}</Button></Grid>
                    &nbsp;&nbsp;
                    <Grid item>
                        <Button color={'primary'} disabled={createLoading} variant={'contained'}
                                onClick={handleCreateAndUpdate}>
                            {props.datas.isEdited ? t('createAccountModal.controls.edit') : t('createAccountModal.controls.create')}
                        </Button>
                    </Grid>
                </Grid>
            </Grid>
        </Grid>
    )
}

