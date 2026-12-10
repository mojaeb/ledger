import React, { useEffect, useState } from 'react'
import Layout from '../components/Layout.component'
import { makeStyles } from 'tss-react/mui'
import hash from 'object-hash'
import { green } from '@mui/material/colors'
import { Prompt, useHistory, useLocation } from 'react-router-dom'
import JournalTable from '../components/journal/Table.journal'
import JournalHeader from '../components/journal/Header.journal'
import OpeningBalancesDialog from '../components/journal/OpeningBalancesDialog'
import { journalTypes } from '../utils/enums'
import useReq from '../utils/services/journals/useReq'
import { createJournalURL, getExtraAccountByTypeURL, getJournalById, getOpeningAccounts } from '../utils/urls'
import useEnv from '../utils/useEnv'
import ActionDialog from '../components/modal/ActionDialog'
import GridView from '../components/shared/GridView'
import useLoading from '../utils/hooks/useLoading'
import useRouteName from '../utils/hooks/useRouteName'
import Dialog from '@mui/material/Dialog'
import DialogTitle from '@mui/material/DialogTitle'
import DialogActions from '@mui/material/DialogActions'
import DialogContent from '@mui/material/DialogContent'
import { Button } from '@mui/material'
import Grid from '@mui/material/Grid'
import SearchableList from '../components/searchableList.component'
import TextField from '@mui/material/TextField'
import MenuItem from '@mui/material/MenuItem'
import HelperDivision from '../components/shared/HelperDivision'
import AccountBalanceIcon from '@mui/icons-material/AccountBalance'
import MomentDatePicker from '../material/momentDatePicker'
import useFormState from '../utils/hooks/useFormState'
import PriceField from '../components/InputFields/PriceField'
import NumberField from '../components/InputFields/NumberField'
import { checkCodeInDocAccounts } from '../utils/common/checkCodeInDocAccounts'
import moment from 'moment'
import FooterPaper from '../components/shared/FooterPaper'
import useHotkeys from '../hooks/useHotkeys'

export const useStyles = makeStyles()(theme => ({
    table: {
        width: '100%',
    },
    tableContainer: { overflowY: 'auto', maxHeight: '60vh' },
    root: {
        margin: 15,
        padding: 10,
        marginBottom: 0,
    },
    greenButton: {
        color: theme.palette.getContrastText(green[500]),
        backgroundColor: green[500],
        '&:hover': {
            backgroundColor: green[700],
        },
    },
    datePicker: {
        marginBottom: '0px !important',
        margin: 0,
    },
    mainContainer: {
        height: 'calc(100vh - 120px)', flexWrap: 'nowrap',
    },
    editHeader: {
        backgroundColor: theme.palette.mode === 'dark' ? theme.palette.grey[700] : theme.palette.grey[50],
        margin: '10px 0',
        padding: 10,
        display: 'flex',
        flexDirection: 'row',
        borderRadius: 0,
        marginTop: 15,
        '& p': {
            margin: '0 20px',
            '& span': {
                fontWeight: 'bold',
                color: theme.palette.primary.main,
            },
        },
    },

}))


export function useQuery() {
    return new URLSearchParams(useLocation().search)
}


const journalModel = {
    id: 0,
    account: null,
    extra: null,
    credit: null,
    debit: null,
    memo: '',
    cheque: null,
}
export const initialFormState = {
    memo: '',
    date: new Date(),
    journalList: [],
    edited: false,
    journalSelected: null,
    isEditForm: false,
}
const useForm = (id) => {
    const [edited, setEdited] = useState(false)
    const [formState, setFormState] = useState(initialFormState)

    useEffect(() => {
        const editStatus = !formState.isEditForm && (!!formState.memo || !!formState.journalList.find(s => !!s.account || !!s.extra || !!s.memo || !!s.credit || !!s.debit))
        setEdited(editStatus)
    }, [formState])

    useEffect(() => {
        if (id) {
            setEdited(false)
        }
    }, [id])

    const setMemo = memo => setFormState({ ...formState, memo: memo, isEditForm: false })
    const setDate = date => setFormState({ ...formState, date, isEditForm: false })
    const setJournalList = journalList => setFormState({ ...formState, journalList, isEditForm: false })
    return { formState, editedForm: edited, setMemo, setDate, setJournalList, setFormState }
}



const CreateJournalPage = (props) => {
    const history = useHistory()
    const [forceRedirect, setForceRedirect] = useState(false);
    const queryParams = useQuery()
    const idSelected = queryParams.get('id')
    const journalTypeSelection = props.match.params.type

    const { formState, setMemo, setDate, setJournalList, setFormState, editedForm } = useForm(idSelected)
    const { memo, date, journalList } = formState
    const [deleteDialog, setDeleteDialog] = useState(null)
    const [req] = useReq()

    const {setRouteName} = useRouteName()

    const [chequeModal, setChequeModal] = useState(null)
    const [openingBalancesOpen, setOpeningBalancesOpen] = useState(false)
    const openingBalanceRowID = React.useRef(0)
    const openChequeModalStatus = Boolean(chequeModal)

    const handleOpenChequeModal = (index, row) => {

        setChequeModal({ index, row })
    }
    const handleCloseChequeModal = () => {
        setChequeModal(null)
    }

    const [isEdit, setEdit] = useState({ status: false, id: 0 })

    const { loading, stopLoading, playLoading } = useLoading()

    const { bookId, t } = useEnv()

    const handleChangeDate = (prevDate) => setDate(prevDate)
    const handleChangeMemo = (e) => setMemo(e.target.value)
    const appendOpeningBalances = lines => {
        const newRows = lines.map(line => ({
            ...journalModel,
            ...line,
            id: `opening-balance-${++openingBalanceRowID.current}`,
        }))
        setFormState(current => ({
            ...current,
            memo: current.memo || 'سند افتتاحیه',
            journalList: [...current.journalList, ...newRows],
            isEditForm: false,
        }))
        setOpeningBalancesOpen(false)
    }
    const handleAddJournal = () => {
        const nowDate = new Date()
        setJournalList([...journalList, { ...journalModel, id: hash(nowDate.toJSON()) }])
    }
    const openDeleteDialog = id => {
        // setDeleteDialog(id)
        const validateForDelete = item => (item.account && item.account.id) || item.memo || item.debit || item.credit
        const shouldDelete = journalList.some(i => {
            return i.id === id && Boolean(validateForDelete(i))
        })

        if (shouldDelete) {
            setDeleteDialog(id)
        } else {
            setJournalList([...journalList.filter(item => item.id !== id)])
        }
    }

    useEffect(() => {
        if (forceRedirect) {
            history.push('/panel/journals')
        }
    }, [forceRedirect])


    const closeDeleteDialog = () => setDeleteDialog(null)
    const handleDeleteJournal = () => {
        const id = deleteDialog
        setJournalList([...journalList.filter(item => item.id !== id)])
        setDeleteDialog(null)
    }
    const handleChangeJournal = (id, value, name) => {
        setJournalList([...journalList.map(item => {
            if (item.id === id) return { ...item, [name]: value }
            return item
        })])
    }
    const handleChangeChequeOfRow = (formState) => {
        handleChangeJournal(chequeModal.row.id, formState , 'cheque')
        handleCloseChequeModal()
    }

    const handleCreateJournal = () => {
        const convertedJournals = journalList.map((j) => {
            return {
                ...(journalTypes[journalTypeSelection] === journalTypes.opening ? {
                    ...(Number.isInteger(j.id) ? { id: j.id } : null),
                    meta: j.meta,
                } : null),
                credit: parseInt(j.credit) || 0,
                debit: parseInt(j.debit) || 0,
                default_account_id: j.account.id,
                extra_account_id: j.extra && j.extra.id,
                memo: j.memo,
                ...(j.cheque ? {
                    meta: {
                        ...j.meta,
                        cheque: {
                            amount: parseInt(j.cheque.amount),
                            bank_branch: j.cheque.bankBranch,
                            bank_name: j.cheque.bankName,
                            cheque_due_date: moment(j.cheque.datetime).toISOString(),
                            cheque_number: j.cheque.number,
                            cheque_book_id: j.cheque.chequeBookID ? Number(j.cheque.chequeBookID) : null,
                            cheque_leaf_id: j.cheque.chequeLeafID ? Number(j.cheque.chequeLeafID) : null,
                            id: j.cheque.chequeID || 0,
                            cheque_status: j.cheque.chequeStatus || 0,
                            person_id: (j.cheque.extra && j.cheque.extra.id) || (j.extra && j.extra.id),
                        }
                    }
                } : null)
            }
        })
        const data = {
            memo,
            transactions: [...convertedJournals],
            type: journalTypes[journalTypeSelection],
            datetime: new Date(formState.date).toJSON(),
        }

        req(isEdit.status ? getJournalById(isEdit.id, bookId) : createJournalURL(bookId), isEdit.status ? 'put': 'post', data)
            .then(() => {
                if (isEdit.status) {
                    setForceRedirect(true);

                } else {
                    setFormState(initialFormState)
                }
            })
            .catch(() => {})
    }

    const handleSetData = (journalSelected) => {
        setFormState({
            ...formState,
            memo: journalSelected.memo,
            isEditForm: true,
            journalList: journalSelected.transactions ? journalSelected.transactions.map(j => {
                return ({
                    id: j.id,
                    credit: j.credit,
                    debit: j.debit,
                    account: j['default_account'],
                    extra: j['extra_account'] || journalModel.extra,
                    memo: j.memo,
                    meta: j.meta,
                    cheque: j.meta && j.meta.cheque ? {
                        extra: j.meta.cheque.person,
                        amount: j.meta.cheque.amount,
                        bankName: j.meta.cheque.bank_name,
                        bankBranch: j.meta.cheque.bank_branch,
                        number: j.meta.cheque.cheque_number,
                        datetime: j.meta.cheque.cheque_due_date,
                        chequeBookID: j.meta.cheque.cheque_book_id || '',
                        chequeLeafID: j.meta.cheque.cheque_leaf_id || '',
                        chequeID: j.meta.cheque.id || 0,
                        chequeStatus: j.meta.cheque.cheque_status || 0,
                    } : null,
                })
            }) : [],
            date: new Date(journalSelected.datetime),
            journalSelected: journalSelected,
        })

        setEdit({ status: true, id: journalSelected.id })
    }
    const handleGetJournalById = (id) => {
        playLoading()
        req(getJournalById(id, bookId))
            .then(res => {
                stopLoading()
                handleSetData(res.data.data)
            })
            .catch(err => stopLoading())
    }
    //update when mount component
    useEffect(() => {
        if (idSelected) {
            setRouteName("ویرایش سند")
            handleGetJournalById(idSelected)
        } else {
            setRouteName("ثبت سند")
            setEdit({ status: false, id: 0 })
        }
    }, [idSelected, props.location])

    useEffect(() => {
        if (journalTypes[journalTypeSelection] === journalTypes.opening) {
            playLoading()
            setRouteName("سند افتتاحیه")
            req(getOpeningAccounts(bookId))
                .then(res => {
                    const openingJournal = res.data.data?.[0]
                    if (openingJournal) handleGetJournalById(openingJournal.id)
                    else stopLoading()
                })
                .catch(err => {
                    console.log(err)
                    stopLoading()
                })
        } else if (journalTypes[journalTypeSelection] === journalTypes.normal || journalTypes[journalTypeSelection] === journalTypes.closing) {
            setFormState({ ...initialFormState })
            if (journalTypes[journalTypeSelection] === journalTypes.closing) {
                setRouteName(t('drawer.journalOperations.closing'))
            }
        }
    }, [journalTypeSelection])


    const totalDebit = journalList.reduce((acc, curr) => acc + (parseInt(curr.debit) || 0), 0)
    const totalCredit = journalList.reduce((acc, curr) => acc + (parseInt(curr.credit) || 0), 0)
    const haveAccounts = journalList.filter(i => (i.account && (i.account.id || i.account.name))).length === journalList.length
    const haveMemo = Boolean(memo.length)
    const balance = totalCredit === totalDebit && (totalDebit !== 0 && totalCredit !== 0);


    const disabledCreateButton = !haveAccounts || !haveMemo || !balance

    // keyboard shortcuts: F2 / Ctrl+S = save (only when the journal is balanced), F7 / Alt+N = add row
    useHotkeys({
        F2: () => { if (!disabledCreateButton) handleCreateJournal() },
        'Ctrl+S': () => { if (!disabledCreateButton) handleCreateJournal() },
        F7: () => handleAddJournal(),
        'Alt+N': () => handleAddJournal(),
    })

    return (
        <Layout>
            <Prompt when={editedForm && !forceRedirect} message={t('alarms.prompt')} title={'error'}/>
            <GridView padding={10} scrollable={false} targetStyle={{paddingBottom: 10}}>
                <JournalHeader
                    isEdit={idSelected}
                    journalSelectedForEdit={formState.journalSelected}
                    journalType={journalTypeSelection}
                    t={t}
                    date={date}
                    disabledCreateButton={disabledCreateButton}
                    memo={memo}
                    onCreate={handleCreateJournal}
                    onDateChange={handleChangeDate}
                    onMemoChange={handleChangeMemo}
                />
                {journalTypes[journalTypeSelection] === journalTypes.opening && (
                    <Button disabled={loading} onClick={() => setOpeningBalancesOpen(true)}>
                        ورود مانده‌های اول دوره
                    </Button>
                )}
                {openingBalancesOpen && <OpeningBalancesDialog
                    onClose={() => setOpeningBalancesOpen(false)}
                    onApply={appendOpeningBalances}
                />}
                <JournalTable
                    t={t}
                    loading={loading}
                    journals={journalList}
                    onAddJournal={handleAddJournal}
                    onDeleteJournal={openDeleteDialog}
                    onChangeJournal={handleChangeJournal}
                    idSelected={idSelected}
                    onOpenChequeModal={handleOpenChequeModal}
                />
                <FooterPaper items={[
                    {key: t('total_debit'), value: totalDebit},
                    {key: t('total_credit'), value: totalCredit},
                ]} />
            </GridView>
            <ActionDialog
                onClick={handleDeleteJournal}
                onClose={closeDeleteDialog}
                open={Boolean(deleteDialog)}
                title={t('create-journal.delete-dialog.title')}
                content={t('create-journal.delete-dialog.description')}
                actions={{
                    close: t('create-journal.delete-dialog.actions.close'),
                    click: t('create-journal.delete-dialog.actions.click'),
                    color: 'secondary',
                }}
            />
            <ChequeDialog
                open={openChequeModalStatus}
                state={chequeModal && chequeModal.row && chequeModal.row.cheque}
                onClose={handleCloseChequeModal}
                onChange={handleChangeChequeOfRow}
                row={chequeModal && chequeModal.row}
                req={req}
            />
        </Layout>
    )
}


const INITIAL_CHEQUE_FORM_STATE = {
    extra: null,
    amount: 0,
    bankName: '',
    bankBranch: '',
    number: '',
    datetime: new Date(),
    chequeBookID: '',
    chequeLeafID: '',
    chequeID: 0,
    chequeStatus: 0,
}


const ChequeDialog = ({ open, onClose, onChange, state, row, req } ) => {
    const docAccount = open && row && checkCodeInDocAccounts(row.account.code)
    const isPayableCheque = docAccount?.account === 'payable_docs_account_code'

    const [form, setForm, resetFormState, setAllState] = useFormState(INITIAL_CHEQUE_FORM_STATE)
    const [chequeBooks, setChequeBooks] = useState([])
    const [chequeLeaves, setChequeLeaves] = useState([])

    useEffect(() => {
        if (!open || !isPayableCheque) return
        req('cheque-books', 'get').then(response => setChequeBooks((response.data || []).filter(book => book.status === 'active')))
    }, [open, isPayableCheque])

    useEffect(() => {
        if (!open || !form.chequeBookID) {
            setChequeLeaves([])
            return
        }
        req(`cheque-books/${form.chequeBookID}/leaves`, 'get')
            .then(response => setChequeLeaves((response.data || []).filter(leaf => leaf.status === 'unused' || String(leaf.id) === String(form.chequeLeafID))))
    }, [open, form.chequeBookID, form.chequeLeafID])

    const handleSubmitCheque = () => {
        onChange(form)
    }
    useEffect(() => {
        if (!open && form !== initialFormState) {
            resetFormState()
        } else if (open && state) {
            console.log(state)
            setAllState({ ...state })
        }
    }, [open])

    console.log("state .....", state)

    return (
        <Dialog
            maxWidth={'sm'}
            open={open}
            onClose={onClose}
            aria-labelledby="responsive-dialog-title"
            tabIndex={-1}
        >
            <DialogTitle id="responsive-dialog-title">ثبت چک</DialogTitle>
            <DialogContent dividers={true}>
                <Grid container>
                    {docAccount && docAccount.visibleExtraAccount ? (
                        <Grid item sm={6} style={{ paddingLeft: 10 }}>
                            <SearchableList
                                variant={'outlined'}
                                fullWidth
                                value={form.extra}
                                uri={getExtraAccountByTypeURL}
                                cursorPagination
                                linkParams={docAccount.extraAccountType}
                                childBy={i => i.name}
                                label={'شخص'}
                                color={'primary'}
                                size={'small'}
                                onChange={setForm.extra.set}
                            />
                        </Grid>
                    ) : null}
                    {isPayableCheque && <>
                        <Grid item sm={6} style={{ padding: 5 }}>
                            <TextField select fullWidth size="small" label="دسته‌چک" value={form.chequeBookID || ''} onChange={event => setAllState({ ...form, chequeBookID: event.target.value, chequeLeafID: '' })}>
                                <MenuItem value="">بدون دسته‌چک</MenuItem>
                                {chequeBooks.map(book => <MenuItem key={book.id} value={book.id}>{book.series} ({book.start_number}–{book.end_number})</MenuItem>)}
                            </TextField>
                        </Grid>
                        {form.chequeBookID && <Grid item sm={6} style={{ padding: 5 }}>
                            <TextField select fullWidth size="small" label="برگه چک" value={form.chequeLeafID || ''} onChange={event => {
                                // picking a leaf fills the cheque number so it cannot be mistyped
                                const leaf = chequeLeaves.find(item => String(item.id) === String(event.target.value))
                                setAllState({ ...form, chequeLeafID: event.target.value, number: leaf ? String(leaf.number) : form.number })
                            }}>
                                <MenuItem value="">انتخاب برگه</MenuItem>
                                {chequeLeaves.map(leaf => <MenuItem key={leaf.id} value={leaf.id}>{leaf.number}{leaf.status === 'issued' ? ' (برگه‌ی فعلی)' : ''}</MenuItem>)}
                            </TextField>
                        </Grid>}
                    </>}
                    <Grid item sm={docAccount && docAccount.visibleExtraAccount ? 6 : 12}>
                        <PriceField
                            variant={'outlined'}
                            fullWidth
                            label={'مبلغ'}
                            color={'primary'}
                            size={'small'}
                            value={form.amount}
                            onChange={setForm.amount.setText}
                        />
                    </Grid>
                    <Grid sm={12}>
                        <HelperDivision
                            size={'small'}
                            icon={<AccountBalanceIcon fontSize={'small'}/>}
                            title={'مشخصات بانک'}
                            description={'شما میتوانید مشخصات بانک را در زیر وارد نمایید'}
                        />
                    </Grid>
                    <Grid item sm={4} style={{ paddingLeft: 5, paddingRight: 5 }}>
                        <TextField
                            variant={'outlined'}
                            color={'primary'}
                            size={'small'}
                            label={'نام بانک'}
                            value={form.bankName}
                            onChange={setForm.bankName.setText}
                        />
                    </Grid>
                    <Grid item sm={4} style={{ paddingLeft: 5, paddingRight: 5 }}>
                        <TextField
                            variant={'outlined'}
                            color={'primary'}
                            size={'small'}
                            label={'شعبه بانک'}
                            value={form.bankBranch}
                            onChange={setForm.bankBranch.setText}
                        />
                    </Grid>
                    <Grid item sm={4} style={{ paddingLeft: 5, paddingRight: 5 }}>
                        <NumberField
                            variant={'outlined'}
                            color={'primary'}
                            size={'small'}
                            label={'شماره'}
                            value={form.number}
                            onChange={setForm.number.setText}
                        />
                    </Grid>
                    <Grid item sm={8} style={{ paddingTop: 12, paddingRight: 5, paddingLeft: 5 }}>
                        <MomentDatePicker
                            isClickable={true}
                            fullWidth
                            inputVariant={'outlined'}
                            inputSize={'small'}
                            label={'تاریخ'}
                            value={form.datetime}
                            onDateChange={setForm.datetime.set}
                        />
                    </Grid>
                </Grid>
            </DialogContent>
            <DialogActions>
                <Button onClick={onClose} color="primary">
                    لغو
                </Button>
                <Button
                    variant={'contained'}
                    onClick={handleSubmitCheque}
                    color="primary"
                >
                    تایید
                </Button>
            </DialogActions>
        </Dialog>
    )
}

export default CreateJournalPage




