import React, { useEffect, useRef, useState } from 'react'
import Layout from '../components/Layout.component'
import Paper from '@mui/material/Paper'
import GridView from '../components/shared/GridView'
import Button from '@mui/material/Button'
import MomentDatePicker from '../material/momentDatePicker'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import TextField from '@mui/material/TextField'
import SearchableList from '../components/searchableList.component'
import { createTransferMoney, getExtraAccountByTypeURL, getTransferMoneyById } from '../utils/urls'
import { makeStyles } from 'tss-react/mui'
import { alpha, Typography } from '@mui/material'
import Autocomplete from '@mui/lab/Autocomplete'
import useReq from '../utils/services/journals/useReq'
import useEnv from '../utils/useEnv'
import moment from 'moment'
import NumberFormatCustom from '../components/shared/NmberFormatCustom'
import useGetQueryParams from '../utils/hooks/useGetQueryParams'
import { useSnackbar } from 'notistack'
import useRouteName from '../utils/hooks/useRouteName'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import GeneralModals from '../components/shared/GeneralModals'

const useStyles = makeStyles()(theme => (
    {
        formHeader: {
            display: 'flex',
            flexDirection: 'row',
            paddingBottom: 20,
            '&>p': {
                color: theme.palette.primary.main,

            },
        },
        amountContainer: {
            backgroundColor: theme.palette.mode === 'dark' ? alpha(theme.palette.grey[700], 0.6) : alpha(theme.palette.grey[100], 0.8),
            borderColor: theme.palette.mode === 'dark' ? alpha(theme.palette.grey[700], 0.6) : alpha(theme.palette.grey[200], 0.4),
            borderWidth: 3,
            borderStyle: 'solid',
            marginTop: 40,
            width: '70%',
            display: 'flex',
            flexDirection: 'column',
            padding: 20,
            borderRadius: 0,

        },
        iconContainer: {
            padding: 20,
            '& div': {
                borderRadius: 0,
                borderWidth: 2,
                borderColor: theme.palette.secondary.main,
                borderStyle: 'solid',
                lineHeight: 0,
                padding: 10,
            },
        },
    }
))


const TRANSFER_MONEY_TYPES = [
    { name: 'بانک', id: 1, type: 'bank' },
    { name: 'صندوق', id: 2, type: 'cash' },
]

const INITIAL_FORM_STATE = {
    description: '',
    datetime: new Date(),
    number: '',
    type_source: TRANSFER_MONEY_TYPES[0],
    type_destination: TRANSFER_MONEY_TYPES[0],
    extra_account_source: null,
    extra_account_destination: null,
    ref: '',
    amount: '',
}

const useFormState = () => {
    const [state, setState] = useState(INITIAL_FORM_STATE)

    const handleSetFormState = Object.keys(state).reduce((acc, curr) => {
        acc[curr] = {
            set: (value, resetKey) => {
                let prevState = { ...state, [curr]: value }
                if (resetKey)
                    prevState[resetKey] = INITIAL_FORM_STATE[resetKey]
                setState(prevState)
            },
            reset: () => setState({ ...state, [curr]: INITIAL_FORM_STATE[curr] }),
        }
        return acc
    }, {})
    const resetForm = () => setState(INITIAL_FORM_STATE)
    return [state, handleSetFormState, resetForm, setState]
}

// const validationForm = ({}) => {
//
// }

function CreateAndUpdateTransferMoneyPage(props) {
    const queryId = useGetQueryParams('id')
    const [formState, setFormState, resetForm, setAllStates] = useFormState()
    const [req] = useReq()
    const { classes } = useStyles()
    const generalModalsRef = useRef()

    const { bookId } = useEnv()
    const { loading, stopLoading, playLoading } = useLoading()

    const { enqueueSnackbar } = useSnackbar()
    useRouteName({ translation: false, route: 'ایجاد انتقال وجه' })


    const handleSave = () => {
        if (!formState.extra_account_source || !formState.extra_account_destination)
            return enqueueSnackbar('حساب تفصیلی خالی است', { variant: 'error' })
        if (!formState.amount)
            return enqueueSnackbar('لطفا مبلغ را وارد نمایید', { variant: 'error' })
        if (!formState.description)
            return enqueueSnackbar('لطفا شرح را وارد نمایید', { variant: 'error' })
        if (!formState.type_destination || !formState.type_source)
            return enqueueSnackbar('لطفا نوع تفصیلی را انتخاب نمایید', { variant: 'error' })
        if (!formState.datetime)
            return enqueueSnackbar('لطفا تاریخ را انتخاب نمایید', { variant: 'error' })


        playLoading()
        req(queryId ? getTransferMoneyById(queryId) : createTransferMoney(bookId), queryId ? 'put' : 'post', {
            description: formState.description,
            datetime: moment(formState.datetime).toISOString(),
            type_source: formState.type_source.id,
            type_destination: formState.type_destination.id,
            extra_account_source_id: formState.extra_account_source.id,
            extra_account_destination_id: formState.extra_account_destination.id,
            amount: parseInt(formState.amount),
            ref: formState.ref,
        })
            .then(() => {
                if (queryId) {
                    props.history.goBack()
                }
                resetForm()
                stopLoading()
            })
            .catch(() => stopLoading())


    }
    const handleGet = () => {
        playLoading()
        req(getTransferMoneyById(queryId))
            .then(res => {
                const data = res.data.data
                setAllStates({
                    ...formState,
                    description: data.description,
                    datetime: data.datetime,
                    type_source: TRANSFER_MONEY_TYPES.find(i => i.id === data.type_source),
                    type_destination: TRANSFER_MONEY_TYPES.find(i => i.id === data.type_destination),
                    extra_account_source: data.extra_account_source,
                    extra_account_destination: data.extra_account_destination,
                    ref: data.ref,
                    amount: data.amount,
                })
                stopLoading()
            })
            .catch(err => stopLoading())
    }

    useEffect(() => {
        if (queryId) {
            handleGet()
        }
    }, [])

    const handleOpenSourceExtraAccountModal = (onChangeHandler) => {
        generalModalsRef.current.onOpenExtraAccount(
            onChangeHandler,
            {
                defaultType: formState.type_source && formState.type_source.type,
            },
        )
    }
    const handleOpenDestinationExtraAccountModal = (onChangeHandler) => {
        generalModalsRef.current.onOpenExtraAccount(
            onChangeHandler,
            {
                defaultType: formState.type_source && formState.type_destination.type,
            },
        )
    }

    return (
        <GeneralModals
            ref={generalModalsRef}
            hasExtraAccount
        >
            <Layout>
                <GridView index={2} targetStyle={{ paddingTop: 10, paddingBottom: 10 }} padding={10} scrollable={false}>
                    <Paper
                        style={{ padding: '10px 20px', display: 'flex', flexDirection: 'row', alignItems: 'center' }}>
                        <div
                            style={{ flex: 1, display: 'grid', gridTemplateColumns: '40% 15% 15%', gridColumnGap: 20 }}>

                        </div>
                        <div>
                            <Button color={'primary'} variant={'contained'} onClick={handleSave}>ذخیره</Button>
                        </div>
                    </Paper>
                    <Paper style={{
                        display: 'flex',
                        flexDirection: 'row',
                        justifyContent: 'center',
                        height: '100%',
                        padding: 30,
                        overflow: 'hidden',
                        position: 'relative',
                    }}>
                        <div style={{ position: 'absolute', top: 0, width: '100%' }}>
                            <LoadingView loading={loading}/>
                        </div>
                        <div style={{ display: 'flex', flexDirection: 'column', width: 800 }}>
                            <div className={classes.formHeader}>
                                <Typography style={{ flex: 1, padding: '0 10px' }}>مبدا</Typography>
                                <div style={{ padding: '0 35px' }}/>
                                <Typography style={{ flex: 1, padding: '0 10px' }}>مقصد</Typography>
                            </div>
                            <div style={{
                                display: 'flex',
                                flexDirection: 'row',
                                justifyContent: 'center',
                                alignItems: 'center',
                            }}>
                                <div style={{ flex: 1 }}>
                                    <Autocomplete
                                        options={TRANSFER_MONEY_TYPES}
                                        autoHighlight
                                        placeholder={'نوع حساب'}
                                        getOptionLabel={(option) => option.name}
                                        onChange={(_, value) => setFormState.type_source.set(value, 'extra_account_source')}
                                        value={formState.type_source}
                                        style={{ width: '100%' }}
                                        renderInput={(params) => <TextField {...params} size="small"
                                                                            variant="outlined"/>}
                                    />
                                    <br/>
                                    <SearchableList
                                        size={'small'}
                                        variant={'outlined'}
                                        fullWidth
                                        onAddNew={handleOpenSourceExtraAccountModal}
                                        value={formState.extra_account_source}
                                        onChange={setFormState.extra_account_source.set}
                                        uri={getExtraAccountByTypeURL}
                                        cursorPagination
                                        label={'حساب تفصیلی'}
                                        disabled={!formState.type_source}
                                        linkParams={formState.type_source && formState.type_source.type}
                                        childBy={i => i.name}
                                        style={{ width: '100%' }}
                                    />
                                </div>
                                <div className={classes.iconContainer}>
                                    <div><ArrowBackIcon color={'secondary'}/></div>
                                </div>
                                <div style={{ flex: 1 }}>
                                    <Autocomplete
                                        options={TRANSFER_MONEY_TYPES}
                                        autoHighlight
                                        placeholder={'نوع حساب'}
                                        getOptionLabel={(option) => option.name}
                                        onChange={(_, value) => setFormState.type_destination.set(value, 'extra_account_destination')}
                                        value={formState.type_destination}
                                        style={{ width: '100%' }}
                                        renderInput={(params) => <TextField {...params} size="small"
                                                                            variant="outlined"/>}
                                    />
                                    <br/>
                                    <SearchableList
                                        size={'small'}
                                        variant={'outlined'}
                                        fullWidth
                                        value={formState.extra_account_destination}
                                        onChange={setFormState.extra_account_destination.set}
                                        uri={getExtraAccountByTypeURL}
                                        cursorPagination
                                        label={'حساب تفصیلی'}
                                        disabled={!formState.type_destination}
                                        onAddNew={handleOpenDestinationExtraAccountModal}
                                        childBy={i => i.name}
                                        style={{ width: '100%' }}
                                        linkParams={formState.type_destination && formState.type_destination.type}
                                    />

                                </div>
                            </div>
                            <div style={{ display: 'flex', flexDirection: 'row', justifyContent: 'center' }}>
                                <div className={classes.amountContainer}>
                                    <TextField
                                        label={'مبلغ'}
                                        variant={'outlined'}
                                        size={'small'}
                                        fullWidth
                                        value={formState.amount}
                                        onChange={e => setFormState.amount.set(e.target.value)}
                                        InputProps={{
                                            inputComponent: NumberFormatCustom,
                                        }}
                                    />
                                    <br/>
                                    <TextField
                                        value={formState.description}
                                        fullWidth
                                        size={'small'}
                                        variant={'outlined'}
                                        placeholder={'شرح'}
                                        onChange={e => setFormState.description.set(e.currentTarget.value)}
                                        style={{ flex: 1 }}
                                    />

                                    <br/>

                                    <MomentDatePicker placeholder={'dsf'} inputVariant={'outlined'} inputSize={'small'}
                                                      isClickable={true} value={formState.datetime}
                                                      onDateChange={setFormState.datetime.set} style={{ flex: 1 }}/>
                                    <br/>
                                    <TextField
                                        label={'ارجاع'}
                                        variant={'outlined'}
                                        size={'small'}
                                        fullWidth
                                        value={formState.ref}
                                        onChange={e => setFormState.ref.set(e.target.value)}
                                    />
                                </div>
                            </div>
                        </div>
                    </Paper>
                </GridView>
            </Layout>
        </GeneralModals>
    )
}

export default CreateAndUpdateTransferMoneyPage