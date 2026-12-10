import React, { useState } from 'react'
import Paper from '@mui/material/Paper'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import MomentDatePicker from '../material/momentDatePicker'
import { alpha } from '@mui/material/styles'
import { makeStyles } from 'tss-react/mui'
import ColoredBox from '../components/ColoredBox'
import {
    Button,
    CircularProgress,
    Grid,
    IconButton,
    InputAdornment,
    Menu,
    MenuItem,
    TextField,
    Typography,
    Zoom,
} from '@mui/material'
import AddIcon from '@mui/icons-material/Add'
import HelperSheetContainer from '../components/HelperSheetContainer'
import useEnv from '../utils/useEnv'
import useColor from '../utils/hooks/useColor'
import DeleteIcon from '@mui/icons-material/Delete'
import CloseIcon from '@mui/icons-material/Close'
import LockIcon from '@mui/icons-material/Lock'
import { NegativeNumberWrapper } from '../utils/thousandSeparate'
import NumberFormatCustom from '../components/shared/NmberFormatCustom'
import Fab from '@mui/material/Fab'
import { blue } from '@mui/material/colors'
import { lime } from '@mui/material/colors'
import { red } from '@mui/material/colors'
import { green } from '@mui/material/colors'
import SearchableList from '../components/searchableList.component'
import { getExtraAccountByTypeURL } from '../utils/urls'
import { EXTRA_ACCOUNT_TYPES } from '../utils/enums'
import { animated, useSpring } from 'react-spring'
import { useTranslation } from 'react-i18next'
import greyBackgroundMaker from '../components/styles/greyBackgroundMaker'
import { PAYMENT_PAGE_TYPE } from './createPay.page'
import LinedLink from '../components/shared/linedLink'
import moment from 'moment'
import { PAYMENT_TYPE_CODE } from '../components/ReceiveAndPay/ReceiveAndPayReport.component'


const useStyles = makeStyles()((theme) => {
    return {
        header: {
            marginBottom: 10,
            padding: '15px 20px',
        },
        container: {
            padding: 0,
            margin: '5px 0',
            overflow: 'hidden',

        },
        customButtonInBox: {
            marginTop: 10,
            borderColor: theme.palette.primary[400],
            color: theme.palette.primary[400],
        },
        containerClassName: {
            backgroundColor: '#fff',
            flexDirection: 'column',
            display: 'flex',
            justifyContent: 'center',
            alignItems: 'center',
            padding: 25,
            borderRadius: 0,
        },
        addButton: { padding: 10 },
        article: {

            borderBottomWidth: 1,
            borderBottomStyle: 'solid',
            padding: '10px 10px 15px',
            display: 'flex',
            flexDirection: 'row',
            borderBottomColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.divider,
            margin: 10,
        },
        fourSomeArticleFieldsContainer: {
            flex: 1,
            display: 'grid',
            gridGap: '10px 10px',
            gridTemplateColumns: '1fr 1fr 1fr 1fr 1fr 1fr',
            gridAutoFlow: 'dense',
            width: '100%',
        },
        twoSomeArticleFieldsContainer: {
            flex: 1,
            display: 'grid',
            gridGap: '10px 70px',
            gridTemplateColumns: '1fr 1fr',
            gridAutoFlow: 'dense',
            width: '80%',
        },
        articleContainer: {
            position: 'absolute',
            top: 0,
            bottom: 0,
            left: 0,
            right: 0,
            overflow: 'auto',
            transition: '0.1s',
        },
        articleContainerWithBG: {
            backgroundColor: theme.palette.background.paper,
        },
        editHeader: greyBackgroundMaker(theme),
        bottomFab: {
            position: 'absolute',
            bottom: theme.spacing(5),
            right: theme.spacing(5),
        },
        containerLayout: {
            height: '100%',
        },
        toolbar: theme.mixins.toolbar,
    }
})


export const FIELD_INPUT_TYPE = {
    searchable: 'searchable',
    number: 'number',
    amount: 'amount',
    text: 'text',
    date: 'date',
}
export const RECEIVE_AND_PAY_MENU_ITEMS = [
    'bank',
    'cash',
    'cheque',
    // 'salary', // disabled
]


export const RECEIVE_AND_PAY_TYPES = {
    bank: 'bank',
    cash: 'cash',
    salary: 'salary',
    cheque: 'cheque',
}
const RECEIVE_AND_PAY_COLORS = {
    bank: blue,
    cash: lime,
    salary: red,
    cheque: green,
}

export const PAYMENT_TYPES_WITH_CODE = {
    cash: 1,
    cheque: 2,
    bank: 3,
    salary: 4,
}

export const CODE_FOR_PAYMENT_TYPES = {
    '1': 'cash',
    '2': 'cheque',
    '3': 'bank',
    '4': 'salary',
}

export const PAYMENT_API_KEYS = {
    extraAccountId: 'extra_account_id',
    extraAccount: 'extra_account',
    amount: 'amount',
    bankBranch: 'bank_branch',
    bankName: 'bank_name',
    chequeNumber: 'cheque_number',
    chequeDueDate: 'cheque_due_date',
    reference: 'ref_memo',
    lineType: 'line_type',
}

export const ARTICLES_MODEL = {
    bank: {
        type: RECEIVE_AND_PAY_TYPES.bank,
        color: RECEIVE_AND_PAY_COLORS.bank,
        lineType: PAYMENT_TYPES_WITH_CODE.bank,
        id: null,
        fields: [
            {
                key: 'bankExtra',
                apiKey: PAYMENT_API_KEYS.extraAccountId,
                type: FIELD_INPUT_TYPE.searchable,
                target: EXTRA_ACCOUNT_TYPES.bank,
                data: null,
                required: true,
            },
            {
                key: 'amount',
                apiKey: PAYMENT_API_KEYS.amount,
                type: FIELD_INPUT_TYPE.amount,
                data: null,
                required: true,
            },
            { key: 'reference', apiKey: PAYMENT_API_KEYS.reference, type: FIELD_INPUT_TYPE.text, data: null },
            // {key: 'wage', type: FIELD_INPUT_TYPE.amount, data: null},
        ],
    },
    cash: {
        id: null,
        type: RECEIVE_AND_PAY_TYPES.cash,
        color: RECEIVE_AND_PAY_COLORS.cash,
        lineType: PAYMENT_TYPES_WITH_CODE.cash,
        fields: [
            {
                key: 'cashExtra',
                apiKey: PAYMENT_API_KEYS.extraAccountId,
                type: FIELD_INPUT_TYPE.searchable,
                target: EXTRA_ACCOUNT_TYPES.cash,
                data: null,
                required: true,
            },
            {
                key: 'amount',
                apiKey: PAYMENT_API_KEYS.amount,
                type: FIELD_INPUT_TYPE.amount,
                data: null,
                required: true,
            },
            { key: 'reference', apiKey: PAYMENT_API_KEYS.reference, type: FIELD_INPUT_TYPE.text, data: null },
        ],
    },
    salary: {
        id: null,
        type: RECEIVE_AND_PAY_TYPES.salary,
        color: RECEIVE_AND_PAY_COLORS.salary,
        lineType: PAYMENT_TYPES_WITH_CODE.salary,
        fields: [
            {
                key: 'salaryExtra',
                apiKey: PAYMENT_API_KEYS.extraAccountId,
                type: FIELD_INPUT_TYPE.searchable,
                target: EXTRA_ACCOUNT_TYPES.salary,
                data: null,
                required: true,
            },
            {
                key: 'amount',
                apiKey: PAYMENT_API_KEYS.amount,
                type: FIELD_INPUT_TYPE.amount,
                data: null,
                required: true,
            },
            { key: 'reference', apiKey: PAYMENT_API_KEYS.reference, type: FIELD_INPUT_TYPE.text, data: null },
        ],
    },
    cheque: {
        id: null,
        type: RECEIVE_AND_PAY_TYPES.cheque,
        color: RECEIVE_AND_PAY_COLORS.cheque,
        lineType: PAYMENT_TYPES_WITH_CODE.cheque,
        fields: [
            {
                key: 'chequeExtra',
                apiKey: PAYMENT_API_KEYS.extraAccountId,
                type: FIELD_INPUT_TYPE.searchable,
                target: EXTRA_ACCOUNT_TYPES.person,
                data: null,
                required: true,
            },
            {
                key: 'amount',
                apiKey: PAYMENT_API_KEYS.amount,
                type: FIELD_INPUT_TYPE.amount,
                data: null,
                required: true,
            },
            { key: 'bankName', apiKey: PAYMENT_API_KEYS.bankName, type: FIELD_INPUT_TYPE.text, data: null },
            { key: 'bankBranch', apiKey: PAYMENT_API_KEYS.bankBranch, type: FIELD_INPUT_TYPE.text, data: null },
            {
                key: 'number',
                apiKey: PAYMENT_API_KEYS.chequeNumber,
                type: FIELD_INPUT_TYPE.number,
                data: null,
                required: false,
            },
            { key: 'datetime', apiKey: PAYMENT_API_KEYS.chequeDueDate, type: FIELD_INPUT_TYPE.date, data: null },
        ],
    },
}

export const CHEQUE_STATUSES = {
    ChequeReceived: 1,
    ChequeTransferredToBank: 2,
    ChequePassed: 3,
    ChequeReturned: 4,
    ChequeSpent: 5,
}


export const TRANSLATION_KEY_FOR_CHEQUE_STATUS = {
    [CHEQUE_STATUSES.ChequeTransferredToBank]: 'transferredToBank',
    [CHEQUE_STATUSES.ChequeSpent]: 'spent',
    [CHEQUE_STATUSES.ChequeReturned]: 'returned',
    [CHEQUE_STATUSES.ChequeReceived]: 'received',
    [CHEQUE_STATUSES.ChequePassed]: 'passed',
    undefined: 'undefined',
}


export const initialState = {
    id: null,
    description: '',
    datetime: new Date(),
    person: {
        extraAccount: null,
        amount: '',
    },
    articles: [],
    receivedData: null,
}


export const saveSerializer = (state, paymentType, bookId) => {
    const person = state.person && state.person.extraAccount
    return {
        person_id: state.person.extraAccount && state.person.extraAccount.id,
        date_time: moment(state.datetime).toISOString(),
        ...state.id ? { id: Number.parseInt(state.id) } : null,
        payment_type: paymentType,
        description: state.description,
        book_id: bookId,
        lines: state.articles.map(a => {
            return a.fields.reduce((acc, curr) => {
                acc['id'] = a.id
                acc['line_type'] = a.lineType
                if (curr.apiKey === 'extra_account_id')
                    if ((paymentType === PAYMENT_TYPE_CODE.receive) && (a.lineType === PAYMENT_TYPES_WITH_CODE.cheque)) {
                        acc['extra_account_id'] = person && person.id
                    } else {
                        acc['extra_account_id'] = curr.data && curr.data.id
                    }
                else if (curr.apiKey === 'cheque_due_date')
                    acc['cheque_due_date'] = moment(curr.data).toISOString()
                else if (curr.apiKey)
                    acc[curr.apiKey] = curr.data
                return acc
            }, { extra_account_id: 0, amount: 0, line_type: 0, id: 0 })
        }),
    }
}


export const editSerializer = (prevState, response) => {
    return {
        ...prevState,
        id: response.id,
        description: response.description,
        datetime: response['date_time'],
        person: { extraAccount: response.person, amount: null },
        articles: [...response.lines].map((item) => {
            return {
                ...ARTICLES_MODEL[CODE_FOR_PAYMENT_TYPES[item['line_type']]],
                id: item.id,
                articleMetaData: item,
                fields: ARTICLES_MODEL[CODE_FOR_PAYMENT_TYPES[item['line_type']]].fields.map(f => {
                    if (f.apiKey === PAYMENT_API_KEYS.extraAccountId) {
                        return {
                            ...f,
                            data: item['extra_account'],
                        }
                    } else if (f.apiKey === PAYMENT_API_KEYS.chequeDueDate) {
                        return {
                            ...f,
                            data: item[f.apiKey] || null,
                        }
                    }
                    return {
                        ...f,
                        data: item[f.apiKey],
                    }
                }),
            }
        }),
    }
}

export const useReceiveAndPayState = (pageType, invoiceAmount) => {
    const [state, setState] = useState(initialState)

    const setDescription = (value) => setState({ ...state, description: value })
    const setDatetime = date => setState({ ...state, datetime: date })
    const setPerson = {
        extra: p => setState(prevState => {
            return {
                ...prevState,
                person: {
                    ...state.person,
                    extraAccount: p,
                },
            }
        }),
        amount: a => setState({ ...state, person: { ...state.person, amount: a } }),
    }
    const handleResetState = () => {
        setState(initialState)
    }
    const handleInitializeData = (r, s) => {
        setState({ ...state, ...s, receivedData: r })
    }

    const totalArticlesAmount = state.articles.reduce((acc, curr) => {
        if (curr) {
            const fieldHasAmount = curr.fields.find(field => field.key === 'amount')
            if (fieldHasAmount.data) {
                acc += curr.fields.find(field => field.key === 'amount').data
            }
        }
        return acc
    }, 0)


    const setArticle = {
        add: type => {
            if (invoiceAmount && (invoiceAmount > totalArticlesAmount)) {
                setState({
                    ...state, articles: [...state.articles, {
                        ...ARTICLES_MODEL[type],
                        fields: ARTICLES_MODEL[type].fields.map(f => {
                            if (f.key === 'amount') {
                                return {
                                    ...f,
                                    data: invoiceAmount - totalArticlesAmount,
                                }
                            }
                            return f
                        })

                    }],
                })
            } else {
                setState({ ...state, articles: [...state.articles, ARTICLES_MODEL[type]] })
            }
        },
        remove: index => {
            setState(prevState => {
                const articles = prevState.articles.filter((_, i) => index !== i)
                return { ...prevState, articles }
            })
        },
        update: (index, fieldKey, data) => {
            if (fieldKey === 'chequeExtra' && pageType === 'pay') {
                return setState(prevState => {
                    const articles = prevState.articles.map((article, i) => {
                        if (i === index) {
                            return {
                                ...article, fields: article.fields.map((field) => {
                                    if (field.key === 'chequeExtra') {
                                        return { ...field, data }
                                    } else if (field.key === 'bankName') {
                                        return { ...field, data: data ? data.name : null }
                                    } else if (field.key === 'bankBranch') {
                                        return { ...field, data: data && data.meta ? data.meta.branch : null }
                                    }
                                    // else if (field.key === 'number') {
                                    //     return { ...field, data: data && data.meta ? data.meta.account_no : null }
                                    // }
                                    return field
                                }),
                            }
                        }
                        return article
                    })
                    return { ...prevState, articles }
                })
            }
            setState(prevState => {
                const articles = prevState.articles.map((article, i) => {
                    if (i === index) {
                        return {
                            ...article, fields: article.fields.map((field) => {
                                if (field.key === fieldKey) {
                                    return { ...field, data }
                                }
                                return field
                            }),
                        }
                    }
                    return article
                })
                return { ...prevState, articles }
            })
        },
    }

    const remainder = totalArticlesAmount - state.person.amount
    return [
        { ...state, totalArticlesAmount, remainder },
        { setDescription, setDatetime, setPerson, setArticle },
        state,
        setState,
        handleResetState,
        handleInitializeData,
    ]
}

export function ReceivePayContainer({ children, isModal }) {
    const { classes } = useStyles()
    if (isModal) {
        return (
            <div className={classes.containerLayout}>
                <div className={classes.toolbar}/>
                <GridView padding={10} scrollable={false}>
                    {children}
                </GridView>
            </div>
        )
    }
    return (
        <Layout>
            <GridView padding={10} scrollable={false}>
                {children}
            </GridView>
        </Layout>
    )
}

const detailEditableJournal = [
    { key: 'id' },
    { key: 'journal_id', link: '/panel/detail-journal/%id' },
    { key: 'created_at', isDate: true },
    { key: 'updated_at', isDate: true },
]


export const ReceiveAndPayHeader = (
    {
        onSave,
        description,
        onSelectPerson,
        onSetDescription,
        datetime,
        person,
        onSetPerson,
        onSetDatetime,
        isEditMode,
        receivedData,
        isModal,
    },
) => {
    const { classes } = useStyles()
    const { t, dateFormat } = useEnv()
    return (
        <Paper className={classes.header}>
            <div style={{ display: 'flex', flexDirection: 'row', alignItems: 'center' }}>
                <Grid container style={{ flex: 1 }} spacing={2}>
                    <Grid item>
                        <SearchableList
                            variant={'outlined'}
                            size={'small'}
                            placeholder={`شخص *`}
                            uri={getExtraAccountByTypeURL}
                            cursorPagination
                            linkParams={'person'}
                            value={person.extraAccount}
                            setItem={onSelectPerson}
                            childBy={ex => ex.name}
                            disabled={isModal}
                        />
                    </Grid>
                    <Grid item style={{ flex: 1 }}>
                        <TextField
                            variant={'outlined'}
                            size={'small'}
                            disabled={isModal}
                            style={{ width: '100%' }}
                            placeholder={`شرح *`}
                            onChange={e => onSetDescription(e.target.value)}
                            value={description}
                        />
                    </Grid>
                    <Grid item>
                        <MomentDatePicker
                            value={datetime}
                            onDateChange={onSetDatetime}
                            isClickable={true}
                            inputVariant={'outlined'}
                            inputSize={'small'}
                            disabled={isModal}
                        />
                    </Grid>
                </Grid>
                <Button
                    variant={'contained'}
                    onClick={onSave}
                    style={{ marginRight: 10 }}
                    color={'primary'}
                >
                    {t('receive-and-pay.footer.save')}
                </Button>
            </div>
            {isEditMode && receivedData ? (
                <div className={classes.editHeader}>
                    {detailEditableJournal.map((item, index) => (
                        <p key={index}>
                                <span>
                                    {t(`receive-and-pay.edit-mode-header.${item.key}`)}
                                </span>: &nbsp;
                            {item.link ? <LinedLink
                                to={item.link.replace(/%id/, receivedData[item.key])}>{receivedData[item.key]}</LinedLink> : item.isDate ? (
                                dateFormat(receivedData[item.key])
                            ) : receivedData[item.key]}
                        </p>
                    ))}
                </div>
            ) : null}
        </Paper>
    )
}


const AmountFormatInput = ({ label, placeholder, value, onChangeAmount, prefix, disabled, style, variant, fullWidth, required, size, pageType }) => {
    return (
        <TextField
            label={label}
            placeholder={placeholder}
            value={value}
            fullWidth={fullWidth}
            variant={variant}
            onChange={e => onChangeAmount(parseInt(e.target.value))}
            disabled={disabled}
            size={size}
            required={required}
            style={style}
            InputProps={{
                inputComponent: NumberFormatCustom,
                endAdornment: prefix ? (
                    <InputAdornment position={'end'}>
                        {prefix}
                    </InputAdornment>
                ) : null,
            }}
        />
    )
}
AmountFormatInput.defaultProps = {
    variant: 'standard',
}


export const ReceiveAndPayRecords = ({ onAddArticle, articles, onDeleteArticle, gridMode, onUpdateArticle, loading, pageType }) => {
    const { classes } = useStyles()
    const { t, isDark } = useEnv()
    const [anchorMenu, setAnchorMenu] = useState(null)
    const openMenu = Boolean(anchorMenu)

    function handleOpenMenu(e) {
        setAnchorMenu(e.currentTarget)
    }

    function handleCloseMenu(e) {
        setAnchorMenu(null)
    }

    function handleAddArticle(type) {
        onAddArticle(type)
        handleCloseMenu()
    }

    return (
        <div style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
            <Paper className={classes.container}
                   style={{ flex: 1, display: 'flex', flexDirection: 'column', position: 'relative' }}>
                <div style={{ flex: 1, flexDirection: 'column', display: 'flex', position: 'relative' }}>
                    <div
                        className={[classes.articleContainer, articles.length ? classes.articleContainerWithBG : null].join(' ')}>
                        {articles.map((article, articleIndex) => {
                            const chequeStatus = article.articleMetaData && article.articleMetaData.cheque && article.articleMetaData.cheque['cheque_status']
                            const chequeHasTransactions = chequeStatus > 1
                            return (
                                <div key={articleIndex} className={classes.article} style={{ position: 'relative' }}>
                                    {chequeHasTransactions ? <LockChequeSheet chequeStatus={chequeStatus}/> : null}
                                    <div style={{ padding: '5px 13px', width: 90 }}>
                                        <ColoredBox
                                            color={isDark ? chequeHasTransactions ? '#dddddd80' : article.color[900] : chequeHasTransactions ? '#dddddd80' : article.color[50]}
                                            style={{ color: isDark ? '#fff' : article.color[700] }}>
                                            {t('receive-and-pay.articles.articleTitle.' + article.type)}
                                        </ColoredBox>
                                    </div>
                                    <div className={classes.fourSomeArticleFieldsContainer}>
                                        {article.fields.filter(f => {
                                            if (article.type === 'cheque' && pageType === PAYMENT_PAGE_TYPE.receive && f.key === 'chequeExtra') {
                                                return false
                                            } else {
                                                return f
                                            }
                                        }).map((inputField, index) => {
                                            return (
                                                <div key={index}>
                                                    {(() => {
                                                        const replacementSearchableListTarget = pageType === PAYMENT_PAGE_TYPE.pay ? article.type === RECEIVE_AND_PAY_TYPES.cheque ? EXTRA_ACCOUNT_TYPES.bank : null : null
                                                        const placeholder = t(`receive-and-pay.articles.placeholders.${inputField.key}`)
                                                        // change target url param for  cheque article and pay page

                                                        switch (inputField.type) {
                                                            case FIELD_INPUT_TYPE.amount:
                                                                return (
                                                                    <AmountFormatInput
                                                                        label={placeholder}
                                                                        fullWidth={true}
                                                                        value={inputField.data || ''}
                                                                        onChangeAmount={value => onUpdateArticle(articleIndex, inputField.key, value)}
                                                                        required={inputField.required}
                                                                        variant={'outlined'}
                                                                        disabled={chequeHasTransactions}
                                                                        size={'small'}
                                                                    />
                                                                )
                                                            case FIELD_INPUT_TYPE.text:
                                                                return (
                                                                    <TextField
                                                                        value={inputField.data || ''}
                                                                        label={placeholder}
                                                                        variant={'outlined'}
                                                                        disabled={chequeHasTransactions}
                                                                        size={'small'}
                                                                        fullWidth
                                                                        required={inputField.required}
                                                                        style={{ width: '100%' }}
                                                                        onChange={e => onUpdateArticle(articleIndex, inputField.key, e.target.value)}
                                                                    />
                                                                )
                                                            case FIELD_INPUT_TYPE.number:
                                                                return (
                                                                    <TextField
                                                                        value={inputField.data || ''}
                                                                        label={placeholder}
                                                                        variant={'outlined'}
                                                                        fullWidth
                                                                        disabled={chequeHasTransactions}
                                                                        size={'small'}
                                                                        required={inputField.required}
                                                                        onChange={e => onUpdateArticle(articleIndex, inputField.key, e.target.value)}
                                                                    />
                                                                )
                                                            case FIELD_INPUT_TYPE.searchable: {
                                                                const searchablePlaceholder = t(`receive-and-pay.articles.placeholders.${replacementSearchableListTarget || inputField.key}`)
                                                                return (
                                                                    <SearchableList
                                                                        value={inputField.data}
                                                                        label={searchablePlaceholder}
                                                                        variant={'outlined'}
                                                                        size={'small'}
                                                                        disabled={chequeHasTransactions}
                                                                        isDefaultStyle={false}
                                                                        required={inputField.required}
                                                                        uri={getExtraAccountByTypeURL}
                                                                        cursorPagination
                                                                        linkParams={replacementSearchableListTarget ? replacementSearchableListTarget : inputField.target}
                                                                        childBy={i => i.name}
                                                                        style={{ width: '100%' }}
                                                                        fullWidth={true}
                                                                        setItem={e => onUpdateArticle(articleIndex, inputField.key, e)}
                                                                    />

                                                                )
                                                            }
                                                            case FIELD_INPUT_TYPE.date:
                                                                return (
                                                                    <MomentDatePicker
                                                                        isClickable={true}
                                                                        inputVariant={'outlined'}
                                                                        inputSize={'small'}
                                                                        disabled={chequeHasTransactions}
                                                                        required={inputField.required}
                                                                        value={inputField.data}
                                                                        placeholder={placeholder}
                                                                        style={{ width: '100%' }}
                                                                        onDateChange={e => onUpdateArticle(articleIndex, inputField.key, e)}
                                                                    />

                                                                )
                                                            default:
                                                                return null
                                                        }
                                                    })()}
                                                </div>
                                            )
                                        })}
                                    </div>
                                    <div style={{ display: 'flex', flexDirection: 'row-reverse', padding: '0 30px' }}>
                                        <div>
                                            <IconButton
                                                disabled={chequeHasTransactions}
                                                color={'secondary'}
                                                size={'small'}
                                                onClick={() => onDeleteArticle(articleIndex)}>
                                                <DeleteIcon/>
                                            </IconButton>
                                        </div>
                                    </div>
                                </div>
                            )
                        })}
                    </div>
                    {!articles.length ? (
                        <HelperReplacement
                            pageType={pageType}
                            onAdd={handleOpenMenu}
                            t={t}
                            loadingText={t('receive-and-pay.loading-helper.label')}
                            title={`  اینجا میتوانید نوع فیلد ${pageType === PAYMENT_PAGE_TYPE.pay ? 'پرداختی' : 'دریافتی'} خود را انتخاب کنید`}
                            loading={loading}
                        />
                    ) : null}

                </div>

                <Zoom in={Boolean(articles.length)}>
                    <Fab className={classes.bottomFab} color={'primary'} onClick={handleOpenMenu}><AddIcon/></Fab>
                </Zoom>
                <Menu
                    id="receive-and-pay-menu"
                    anchorEl={anchorMenu}
                    keepMounted
                    open={openMenu}
                    anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}
                    transformOrigin={{ vertical: 'bottom', horizontal: 'center' }}
                    onClose={handleCloseMenu}
                >
                    {RECEIVE_AND_PAY_MENU_ITEMS.map((type, index) => {
                        return (
                            <MenuItem
                                key={index}
                                onClick={() => handleAddArticle(type)}
                            >
                                {t('receive-and-pay.articles.articleTitle.' + type)}
                            </MenuItem>
                        )
                    })}
                </Menu>
            </Paper>
        </div>
    )
}


const useLockChequeSheetStyle = makeStyles()(theme => ({
    container: {
        position: 'absolute',
        top: 0,
        bottom: 0,
        left: 0,
        right: 0,
        backgroundPositionY: 0,
        backgroundRepeat: 'no-repeat',
        backgroundSize: 'auto 180px',
        backgroundImage: `linear-gradient(0deg, ${alpha(theme.palette.primary.main, 0.8)}, ${alpha(theme.palette.grey[100], 0.1)})`,
        zIndex: 2,
        display: 'flex',
        flexDirection: 'column',
        paddingRight: 30,
    },
    helperContainer: {
        flex: 1,
        display: 'flex',
        flexDirection: 'row-reverse',
        justifyContent: 'flex-start',
        alignItems: 'center',
    },
    helperTextSheet: {
        backgroundColor: theme.palette.background.paper,
        borderRadius: 0,
        display: 'flex',
        flexDirection: 'row-reverse',
        alignItems: 'center',
        justifyContent: 'center',
        boxShadow: theme.shadows[1],
        whiteSpace: 'nowrap',
        margin: 4,
    },
    helper: {
        backgroundColor: theme.palette.primary.main,
        borderRadius: 0,
        height: 10,
        width: 10,
        display: 'flex',
        justifyContent: 'center',
        alignItems: 'center',
        boxShadow: theme.shadows[1],
        padding: 20,
        transition: '500ms',
        '&:hover': {
            boxShadow: theme.shadows[8],
        },
    },
    helperText: {
        overflow: 'hidden',
    },
}))


const LockChequeSheet = ({ chequeStatus }) => {
    const { classes } = useLockChequeSheetStyle()
    const [helperState, setHelperState] = useState(false)
    const { t } = useTranslation()
    const styleProps = useSpring({ width: helperState ? 450 : 0, padding: helperState ? 10 : 0 })
    const props = useSpring({ backgroundPositionY: helperState ? -20 : 0 })
    return (
        <animated.div className={classes.container} style={props}>
            <div className={classes.helperContainer}>
                <div className={classes.helperTextSheet}>
                    <animated.div className={classes.helperText} style={styleProps}>
                        <span
                            style={{ padding: '0' }}>{t('receive-and-pay.cheque-has_transaction-helper').toString().replace('%status%', t(`chequeList.table.statuses.${TRANSLATION_KEY_FOR_CHEQUE_STATUS[chequeStatus]}`))}</span>
                    </animated.div>
                    <div className={classes.helper} onClick={() => setHelperState(!helperState)}>
                        {helperState ? <CloseIcon style={{ color: '#fff' }}/> : <LockIcon style={{ color: '#fff' }}/>}
                    </div>
                </div>
            </div>
        </animated.div>
    )
}


export const HelperReplacement = ({ onAdd, loading, title }) => {
    const [primaryColor] = useColor()
    const { t } = useTranslation()
    return (
        <HelperSheetContainer
            containerStyle={{ flex: 1, justifyContent: 'center', display: 'flex', alignItems: 'center' }}>
            {!loading ? (
                <React.Fragment>
                    <Typography style={{ color: primaryColor[400] }}>{title}</Typography>
                    <Typography style={{ marginBottom: 5 }}>{t('helpSections.create-journal.subtitle')}</Typography>
                    <Button onClick={onAdd}
                            style={{ marginTop: 10, borderColor: primaryColor[400], color: primaryColor[400] }}
                            variant={'outlined'} color={'primary'}
                    >
                        {t('helpSections.create-journal.button')}
                    </Button>
                </React.Fragment>
            ) : (
                <div style={{
                    minWidth: 100,
                    display: 'flex',
                    flexDirection: 'column',
                    justifyContent: 'center',
                    alignItems: 'center',
                }}>
                    <Typography
                        style={{ color: primaryColor[400] }}>{t('receive-and-pay.loading-helper.label')}</Typography>
                    <CircularProgress color={'grey'} size={20} style={{ marginTop: 20 }}/>
                </div>
            )}
        </HelperSheetContainer>
    )
}

export const ReceiveAndPayFooter = ({ totalArticlesAmount }) => {
    const { t } = useTranslation()
    return (
        <Paper style={{ marginTop: 10, padding: '15px 20px', display: 'flex', flexDirection: 'row-reverse' }}>
            <b>{t('receive-and-pay.footer.total')}:
                &nbsp;&nbsp;
                <ColoredBox value={parseInt(totalArticlesAmount)} copiable={true}>
                    <NegativeNumberWrapper
                        ltr
                        number={totalArticlesAmount}
                        thousandSeparate
                    />
                </ColoredBox>
            </b>
            &nbsp;&nbsp;
        </Paper>
    )
}
