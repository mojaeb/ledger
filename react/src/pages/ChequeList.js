import { LABEL_TYPES, LIST_COLUMN_TYPES } from '../components/shared/GeneralList'
import React, { useImperativeHandle, useState } from 'react'
import { Button, Checkbox, CircularProgress, Dialog, DialogActions, DialogContent, DialogTitle } from '@mui/material'
import { useSnackbar } from 'notistack'
import { useTranslation } from 'react-i18next'
import useEnv from '../utils/useEnv'
import useLoading from '../utils/hooks/useLoading'
import useReq from '../utils/services/journals/useReq'
import { changeChequeStatusURL } from '../utils/urls'
import ChangeStateChequeToPassModal from '../components/ChequeList/ChangeStateChequeToPassModal'
import ChequeReceiptsModal from '../components/ChequeList/ChequeReceiptsModal'
import ReturnToReceiveModal from '../components/ChequeList/ReturnToReceiveModal'
import ChangeChequeStatusToBankModal from '../components/ChequeList/ChangeStatusToBankModal'
import ChangeChequeStatusToReturnedModal from '../components/ChequeList/ChangeToReturnedModal'
import { FILTER_DRAWER_ITEM_TYPES } from '../components/shared/FilterDrawer'


export const RECEIVE_AND_PAY_TYPES = {
    receive: 1,
    pay: 2,
}

export const CHEQUE_STATUSES = {
    ChequeReceived: 1,
    ChequeTransferredToBank: 2,
    ChequePassed: 3,
    ChequeReturned: 4,
    // ChequeSpent: 5,
}

export const convertChequeStatusCodeToWord = (status) => {
    switch (status) {
        case CHEQUE_STATUSES.ChequeReceived:
            return 'عادی'
        case CHEQUE_STATUSES.ChequeTransferredToBank:
            return 'درجریان وصول'
        case CHEQUE_STATUSES.ChequePassed:
            return 'وصول شده'
        case CHEQUE_STATUSES.ChequeReturned:
            return 'عودت شده'
        default:
            return ''
    }
}

export const MENU = {
    toBank: 'toBank',
    toNormal: 'toNormal',
    toReturned: 'toReturned',
    toPass: 'toPass',
    receipts: 'receipts',
}

export const INITIAL_SELECTED_STATE = { id: null }

export const INITIAL_MODAL_STATE = {
    toPass: null,
    toBank: null,
    toReturned: null,
    toNormal: null,
    receipts: null,
}

export const useChequeBatchSelection = (onReload) => {
    const [selectedIds, setSelectedIds] = useState([])
    const [confirmOpen, setConfirmOpen] = useState(false)
    const { bookId } = useEnv()
    const [req] = useReq()
    const { enqueueSnackbar } = useSnackbar()
    const { t } = useTranslation()
    const [loading, setLoading] = useState(false)

    const toggleSelected = (id) => {
        setSelectedIds(current => current.includes(id)
            ? current.filter(selectedId => selectedId !== id)
            : [...current, id])
    }

    const selectionColumn = {
        key: 'batch_selection',
        label: t('chequeList.batch.select'),
        width: 52,
        format: () => '',
        additionalComponent: row => (
            <Checkbox
                size="small"
                checked={selectedIds.includes(row.id)}
                inputProps={{ 'aria-label': t('chequeList.batch.selectCheque', { number: row.cheque_number || row.id }) }}
                onClick={event => event.stopPropagation()}
                onChange={() => toggleSelected(row.id)}
            />
        ),
    }

    const runBatchReturn = async () => {
        setLoading(true)
        try {
            const response = await req(`cheques/batch-change-status?bookId=${bookId}`, 'post', {
                ids: selectedIds,
                status: CHEQUE_STATUSES.ChequeReceived,
            })
            const results = Array.isArray(response.data) ? response.data : []
            const succeeded = results.filter(result => result.ok).map(result => result.id)
            const failed = results.filter(result => !result.ok)
            setSelectedIds(current => current.filter(id => !succeeded.includes(id)))
            if (succeeded.length) {
                enqueueSnackbar(t('chequeList.batch.success', { count: succeeded.length }), { variant: 'success' })
                onReload && onReload()
            }
            if (failed.length) {
                enqueueSnackbar(t('chequeList.batch.failure', { count: failed.length }), { variant: 'warning' })
            }
            setConfirmOpen(false)
        } catch (_error) {
            // useReq shows the API error in the shared notification area.
        } finally {
            setLoading(false)
        }
    }

    const headerStartAdornment = (
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <span>{t('chequeList.batch.selected', { count: selectedIds.length })}</span>
            <Button
                size="small"
                variant="outlined"
                disabled={!selectedIds.length || loading}
                onClick={() => setConfirmOpen(true)}
            >
                {t('chequeList.batch.return')}
            </Button>
            {selectedIds.length ? (
                <Button size="small" disabled={loading} onClick={() => setSelectedIds([])}>{t('chequeList.batch.clear')}</Button>
            ) : null}
            <Dialog open={confirmOpen} onClose={() => !loading && setConfirmOpen(false)}>
                <DialogTitle>{t('chequeList.batch.title')}</DialogTitle>
                <DialogContent>
                    {t('chequeList.batch.confirm', { count: selectedIds.length })}
                </DialogContent>
                <DialogActions>
                    <Button disabled={loading} onClick={() => setConfirmOpen(false)}>{t('chequeList.batch.cancel')}</Button>
                    <Button disabled={loading} variant="contained" onClick={runBatchReturn}>
                        {t('chequeList.batch.execute')}{loading ? <CircularProgress size={14} style={{ marginInlineStart: 8 }} /> : null}
                    </Button>
                </DialogActions>
            </Dialog>
        </div>
    )

    return { selectionColumn, headerStartAdornment }
}


export const generateChequeColumnList = (t, { isReceive } = { isReceive: true }) => {
// const TRANSLATION_KEY_FOR_CHEQUE_STATUS = {
//     [CHEQUE_STATUSES.ChequeTransferredToBank]: 'transferredToBank',
//     [CHEQUE_STATUSES.ChequeSpent]: 'spent',
//     [CHEQUE_STATUSES.ChequeReturned]: 'returned',
//     [CHEQUE_STATUSES.ChequeReceived]: 'received',
//     [CHEQUE_STATUSES.ChequePassed]: 'passed',
//     undefined: 'undefined',
// }
    const generateStatusDropDownItems = () => {
        return Object.entries(CHEQUE_STATUSES).map(([key, value]) => ({
            value: value,
            display: t(`chequeList.table.statuses.${key}`),
        }))
    }
    return [
        {
            key: 'id',
            label: t('chequeList.table.header.id'),
            width: '10%',
            filterable: true,
            type: LIST_COLUMN_TYPES.number,
            labelType: LABEL_TYPES.number,
            sortable: true,
        },
        {
            filterable: true,
            sortable: true,
            type: LIST_COLUMN_TYPES.number,
            labelType: LABEL_TYPES.number,
            key: 'cheque_number',
            label: t('chequeList.table.header.cheque_number'),
            width: '10%',
        },
        {
            key: 'sayad_id',
            type: LIST_COLUMN_TYPES.text,
            filterable: true,
            labelType: LABEL_TYPES.text,
            label: t('cheque-books.sayad_id'),
            width: '16%',
        },
        {
            key: 'cheque_due_date',
            type: LIST_COLUMN_TYPES.datetime,
            labelType: 'datetime',
            filterable: true,
            label: t('chequeList.table.header.created_at'),
            width: '12%',
        },
        {
            key: 'amount',
            type: LIST_COLUMN_TYPES.amount,
            filterable: true,
            label: t('chequeList.table.header.amount'),
            width: '16%',
            labelType: 'price',
        },
        {
            key: 'cheque_status',
            type: LIST_COLUMN_TYPES.dropdown,
            filterable: true,
            filterProps: {
                operator: "eq",
                type: FILTER_DRAWER_ITEM_TYPES.dropdown,
                icon: null,
                items: generateStatusDropDownItems(),
            },
            label: t('chequeList.table.header.cheque_status'),
            width: '16%',
            format: row => convertChequeStatusCodeToWord(parseInt(row['cheque_status']) || 0),
        },
        {
            key: 'person',
            format: (row) => row['person'].name,
            label: isReceive ? t('chequeList.table.header.person') : 'بانک',
            width: '18%',
        },
        {
            key: 'bank_name',
            label: t('chequeList.table.header.bank_name'),
            width: '16%',
            visible: true,
        },
    ]
}

export const generateOperators = (t, handleClickMenu, { chequeStatus, isReceive: isReceiveOperator } = {
    chequeStatus: null,
    isReceive: false,
}) => {
    const isTransferredToBank = CHEQUE_STATUSES.ChequeTransferredToBank === chequeStatus
    const isPassed = CHEQUE_STATUSES.ChequePassed === chequeStatus
    const isReturned = CHEQUE_STATUSES.ChequeReturned === chequeStatus
    const isReceived = CHEQUE_STATUSES.ChequeReceived === chequeStatus
    return {
        customs: [
            ...((isReceived) && isReceiveOperator) ? [{
                label: t('chequeList.table.menu.transferToBank'),
                onClick: handleClickMenu(MENU.toBank),
            }] : [],
            ...(isReceived) ? [{
                label: t('chequeList.table.menu.returnCheque'),
                onClick: handleClickMenu(MENU.toReturned),
            }] : [],
            ...(isReceived || isTransferredToBank) ? [{
                label: t('chequeList.table.menu.passCheque'),
                onClick: handleClickMenu(MENU.toPass),
            }] : [],
            ...(isPassed || isTransferredToBank || isReturned) ? [{
                label: t('chequeList.table.menu.returnToReceive'),
                onClick: handleClickMenu(MENU.toNormal),
            }] : [],
            { label: t('chequeList.table.menu.transactionReceipts'), onClick: handleClickMenu(MENU.receipts) },
        ],
    }
}


export const ChequeModalsProvider = React.forwardRef(({ children, selectedCheque, onReloadList, isPayable }, ref) => {
    const { bookId } = useEnv()
    const [modals, setModals] = useState(INITIAL_MODAL_STATE)
    const { loading, stopLoading, playLoading } = useLoading()
    const [req] = useReq()

    const handleOpenModal = (type) => () => setModals({ ...modals, [type]: true })
    const handleCloseModal = (type) => () => setModals({ ...modals, [type]: false })


    const handleChangeChequeStatus = ({ type, extra, datetime, status }) => {
        playLoading()
        req(changeChequeStatusURL(selectedCheque.id), 'post', {
            datetime,
            extra_account_code: extra && parseInt(extra.code),
            entrance_type: type,
            status,
            book_id: bookId,
        })
            .then(() => {
                onReloadList()
                stopLoading()

                setModals(INITIAL_MODAL_STATE)
            })
            .catch(() => stopLoading())

    }

    useImperativeHandle(ref, () => ({
        openModal: type => handleOpenModal(type)(),
    }))

    const handleReturnToReceive = () => {
        handleChangeChequeStatus({ status: CHEQUE_STATUSES.ChequeReceived })
    }
    const handleChangeToPass = (extra, type, status, datetime) => {
        handleChangeChequeStatus({ extra, type, status, datetime })
    }
    const handleChangeToBankStatus = (extra, type, status, datetime) => {
        handleChangeChequeStatus({ extra, type, status, datetime })
    }
    const handleChangeToReturned = (status, datetime) => {
        handleChangeChequeStatus({ status, datetime })
    }

    return (
        <React.Fragment>
            {children}
            <ChangeStateChequeToPassModal
                open={modals.toPass}
                onCancel={handleCloseModal(MENU.toPass)}
                onSave={handleChangeToPass}
                loading={loading}
                isPayable={isPayable}
                transferredBankAccountCode={selectedCheque && selectedCheque.processing_bank_account_code}
            />
            <ChequeReceiptsModal
                open={modals.receipts}
                onClose={handleCloseModal(MENU.receipts)}
                chequeId={selectedCheque && selectedCheque.id}
                loading={loading}
                onReturnToReceive={handleOpenModal(MENU.toNormal)}
                containerLoading={loading}
            />
            <ReturnToReceiveModal
                open={modals.toNormal}
                onClose={handleCloseModal(MENU.toNormal)}
                onSave={handleReturnToReceive}
                loading={loading}
            />
            <ChangeChequeStatusToBankModal
                loading={loading}
                open={modals.toBank}
                onCancel={handleCloseModal(MENU.toBank)}
                onSave={handleChangeToBankStatus}
            />
            <ChangeChequeStatusToReturnedModal
                loading={loading}
                open={modals.toReturned}
                onCancel={handleCloseModal(MENU.toReturned)}
                onSave={handleChangeToReturned}
            />
        </React.Fragment>
    )
})
ChequeModalsProvider.displayName = 'ChequeModalsProvider'


// import React, { useEffect, useRef, useState } from 'react'
// import Layout from '../components/Layout.component'
// import GridView from '../components/shared/GridView'
// import Paper from '@mui/material/Paper'
// import CustomTable from '../components/shared/CustomTable'
// import useEnv from '../utils/useEnv'
// import useReq from '../utils/services/journals/useReq'
// import { changeChequeStatusURL, getChequesURL, getExtraAccountByTypeURL } from '../utils/urls'
// import useLoading, { LoadingView } from '../utils/hooks/useLoading'
// import Menu from '@mui/material/Menu'
// import MenuItem from '@mui/material/MenuItem'
// import { useTranslation } from 'react-i18next'
// import moment from 'moment'
// import ChangeStateChequeToPassModal from '../components/ChequeList/ChangeStateChequeToPassModal'
// import ChequeReceiptsModal from '../components/ChequeList/ChequeReceiptsModal'
// import ReturnToReceiveModal from '../components/ChequeList/ReturnToReceiveModal'
// import ChangeChequeStatusToBankModal from '../components/ChequeList/ChangeStatusToBankModal'
// import ChangeChequeStatusToReturnedModal from '../components/ChequeList/ChangeToReturnedModal'
// import FilterDrawerProvider, { FILTER_DRAWER_ITEM_TYPES } from '../components/shared/FilterDrawer'
// import CalendarTodayIcon from '@mui/icons-material/CalendarToday'
// import useFilter from '../utils/hooks/useFilter'
// import { FILTER_OPERATORS } from '../utils/filterGenerator'
// import AccountBalanceIcon from '@mui/icons-material/AccountBalance'
// import PersonIcon from '@mui/icons-material/Person'
// import useRouteName from '../utils/hooks/useRouteName'
// import PageHeader from '../components/shared/PageHeader.component'
// import NoteIcon from '@mui/icons-material/Note'
// import FormatListNumberedIcon from '@mui/icons-material/FormatListNumbered'
// import GeneralListPage, { LIST_COLUMN_TYPES } from '../components/shared/GeneralList'
//
// const useChequeListState = () => {
//     const [cheques, setCheques] = useState({ data: [], pagination: { page: 0, perPage: 0, total: 0 } })
//     const [anchor, setAnchor] = useState({ selected: null, anchor: null })
//     const [filterDrawer, setFilterDrawer] = useState(false)
//     const [modalsState, setModalState] = useState({
//         passerModal: false,
//         chequesHistoryModal: false,
//         returnToReceive: false,
//         changeToBank: false,
//         changeToReturned: false,
//     })
//     const handleSetCheque = (ch) => {
//         setCheques(ch)
//     }
//     const handleUnsetAnchorEl = () => {
//         setAnchor({ ...anchor, anchor: null })
//     }
//     const handleSetAnchorEl = (a) => {
//         setAnchor({ ...anchor, anchor: a.currentTarget })
//     }
//     const handleSelectRow = (row) => {
//         setAnchor({ ...anchor, selected: row })
//     }
//     const handleSetAnchor = (a, row) => {
//         setAnchor({ ...anchor, selected: row, anchor: a.currentTarget })
//     }
//     const modalsStateHandlers = Object.keys(modalsState).reduce((acc, curr) => {
//         acc[curr] = {
//             open: () => setModalState({ ...modalsState, [curr]: true }),
//             close: () => setModalState({ ...modalsState, [curr]: false }),
//             openAndCloseMenu: () => {
//                 setModalState({ ...modalsState, [curr]: true })
//                 // handleUnsetAnchorEl()
//             },
//         }
//         return acc
//     }, {})
//     return {
//         cheques,
//         selected: anchor.selected,
//         anchorEl: anchor.anchor,
//         modalsState: modalsState,
//         // handlers
//         setCheques: handleSetCheque,
//         selectRow: handleSelectRow,
//         setAnchor: handleSetAnchor,
//         setAnchorEl: handleSetAnchorEl,
//         unSetAnchorEl: handleUnsetAnchorEl,
//         // change state handler objects
//         setModalsState: modalsStateHandlers,
//         filterDrawer,
//         openFilterDrawer: () => setFilterDrawer(true),
//         closeFilterDrawer: () => setFilterDrawer(false),
//     }
// }
//
// export const RECEIVE_AND_PAY_TYPES = {
//     receive: 1,
//     pay: 2,
// }
//
// export const CHEQUE_STATUSES = {
//     ChequeReceived: 1,
//     ChequeTransferredToBank: 2,
//     ChequePassed: 3,
//     ChequeReturned: 4,
//     ChequeSpent: 5,
// }
//
//
// export const TRANSLATION_KEY_FOR_CHEQUE_STATUS = {
//     [CHEQUE_STATUSES.ChequeTransferredToBank]: 'transferredToBank',
//     [CHEQUE_STATUSES.ChequeSpent]: 'spent',
//     [CHEQUE_STATUSES.ChequeReturned]: 'returned',
//     [CHEQUE_STATUSES.ChequeReceived]: 'received',
//     [CHEQUE_STATUSES.ChequePassed]: 'passed',
//     undefined: 'undefined',
// }
//
// const convertChequeStatusCodeToWord = (status) => {
//     switch (status) {
//         case CHEQUE_STATUSES.ChequeReceived:
//             return 'عادی'
//         case CHEQUE_STATUSES.ChequeTransferredToBank:
//             return 'درجریان وصول'
//         case CHEQUE_STATUSES.ChequePassed:
//             return 'وصول شده'
//         case CHEQUE_STATUSES.ChequeReturned:
//             return 'عودت شده'
//         default:
//             return ''
//     }
// }
//
//
// const MENU = {
//     toBank: "toBank",
//     toNormal: "toNormal",
//     toReturned: "toReturned",
//     toPass: "toPass",
//     receipts: "receipts",
// }
//
// const INITIAL_SELECTED_STATE = {
//     id: null,
// }
//
// const INITIAL_MODAL_STATE = {
//     toPass: null,
//     toBank: null,
//     toReturned: null,
//     toNormal: null,
//     receipts: null,
// }
//
// function ChequeList() {
//     const listRef = useRef()
//     const { t } = useTranslation()
//     ///////////////////////////////////////////
//     const { bookId } = useEnv()
//     const [selectedRow, setSelectedRow] = useState(null)
//     const [selectedCheque, setSelectedCheque] = useState(INITIAL_SELECTED_STATE)
//
//     const [modals, setModals] = useState(INITIAL_MODAL_STATE)
//
//     const handleOpenModal = (type) => () => {
//         setModals({
//             ...modals,
//             [type]: true
//         })
//     }
//     const handleCloseModal = (type) => () => {
//         setModals({
//             ...modals,
//             [type]: false
//         })
//     }
//
//
//
//     const [req] = useReq()
//
//     const { loading, stopLoading, playLoading } = useLoading()
//
//
//     const handleChangeChequeStatus = ({ type, extra, datetime, status }, successCallback) => {
//         playLoading()
//         req(changeChequeStatusURL(selectedCheque.id), 'post', {
//             datetime,
//             extra_account_code: extra && parseInt(extra.code),
//             entrance_type: type,
//             status,
//             book_id: bookId,
//         })
//             .then(() => {
//                 listRef.current.onReload()
//                 stopLoading()
//                 setModals(INITIAL_MODAL_STATE)
//                 successCallback()
//             })
//             .catch(() => stopLoading())
//
//     }
//
//     const handleReturnToReceive = () => {
//         handleChangeChequeStatus({ status: CHEQUE_STATUSES.ChequeReceived }, () => {
//             handleClearSelected()
//         })
//     }
//     const handleChangeToPass = (extra, type, status, datetime) => {
//         handleChangeChequeStatus({ extra, type, status, datetime }, () => {
//             handleClearSelected()
//         })
//     }
//     const handleChangeToBankStatus = (extra, type, status, datetime) => {
//         handleChangeChequeStatus({ extra, type, status, datetime }, () => {
//             handleClearSelected()
//         })
//     }
//     const handleChangeToReturned = (status, datetime) => {
//         handleChangeChequeStatus({ status, datetime }, () => {
//             handleClearSelected()
//         })
//     }
//
//     //////////////////////////////////////
//     const handleClearSelected = () => {
//         // setSelectedCheque(INITIAL_SELECTED_STATE)
//     }
//     const handleSelectChequeWhenOpenMenu = (row) => {
//         setSelectedRow(row)
//     }
//
//     const handleClickMenu = (type) => () => {
//         const selectedRow = listRef && listRef.current && listRef.current.menuState && listRef.current.menuState.row
//         setSelectedCheque({ ...selectedRow})
//         handleOpenModal(type)()
//     }
//
//
//     const chequeStatus = selectedRow && selectedRow['cheque_status']
//     const isTransferredToBank = CHEQUE_STATUSES.ChequeTransferredToBank === chequeStatus
//     const isPassed = CHEQUE_STATUSES.ChequePassed === chequeStatus
//     const isReturned = CHEQUE_STATUSES.ChequeReturned === chequeStatus
//     const isReceived = CHEQUE_STATUSES.ChequeReceived === chequeStatus
//
//     return (
//         <React.Fragment>
//             <GeneralListPage
//                 ref={listRef}
//                 columns={[
//                     {
//                         key: 'id',
//                         label: t('chequeList.table.header.id'),
//                         width: '10%',
//                         sortable: true,
//                     },
//                     {
//                         key: 'cheque_number',
//                         label: t('chequeList.table.header.cheque_number'),
//                         width: '10%',
//                     },
//                     {
//                         key: 'cheque_due_date',
//                         type: LIST_COLUMN_TYPES.datetime,
//                         labelType: 'datetime',
//                         label: t('chequeList.table.header.created_at'),
//                         width: '12%',
//                     },
//                     {
//                         key: 'amount',
//                         label: t('chequeList.table.header.amount'),
//                         width: '16%',
//                         labelType: 'price',
//                     },
//                     {
//                         key: 'cheque_status',
//                         label: t('chequeList.table.header.cheque_status'),
//                         width: '16%',
//                         format: row => convertChequeStatusCodeToWord(parseInt(row['cheque_status']) || 0)
//                     },
//                     {
//                         key: 'person',
//                         format: (row) => row['person'].name,
//                         label: t('chequeList.table.header.person'),
//                         width: '18%',
//                     },
//                     {
//                         key: 'bank_name',
//                         label: t('chequeList.table.header.bank_name'),
//                         width: '16%',
//                         visible: true,
//                     },
//                 ]}
//                 onOpenMenu={handleSelectChequeWhenOpenMenu}
//                 url={getChequesURL(RECEIVE_AND_PAY_TYPES.receive)}
//                 optionalFilters={[{ fieldName: 'cheque_type', value: RECEIVE_AND_PAY_TYPES.receive, operator: 'eq' }]}
//                 label={'receive-and-pay.receive-cheque-list'}
//                 hasPagination={true}
//                 loading={loading}
//                 operators={{
//                     customs: [
//                             ...(isReceived) ? [{ label: t('chequeList.table.menu.transferToBank'), onClick: handleClickMenu(MENU.toBank), }] : [],
//                             ...(isReceived) ? [{ label: t('chequeList.table.menu.returnCheque'), onClick: handleClickMenu(MENU.toReturned),}] : [],
//                             ...(isReceived || isTransferredToBank) ? [{ label: t('chequeList.table.menu.passCheque'), onClick: handleClickMenu(MENU.toPass), }] : [],
//                             ...(isPassed || isTransferredToBank || isReturned) ? [{ label: t('chequeList.table.menu.returnToReceive'), onClick: handleClickMenu(MENU.toNormal), }] : [],
//                             { label: t('chequeList.table.menu.transactionReceipts'), onClick: handleClickMenu(MENU.receipts), },
//                     ],
//                 }}
//             />
//             <ChangeStateChequeToPassModal
//                 open={modals.toPass}
//                 onCancel={handleCloseModal(MENU.toPass)}
//                 onSave={handleChangeToPass}
//                 loading={loading}
//                 transferredBankAccountCode={selectedCheque && selectedCheque.processing_bank_account_code}
//             />
//             <ChequeReceiptsModal
//                 open={modals.receipts}
//                 onClose={handleCloseModal(MENU.receipts)}
//                 chequeId={selectedCheque && selectedCheque.id}
//                 loading={loading}
//                 onReturnToReceive={handleOpenModal(MENU.toNormal)}
//                 containerLoading={loading}
//             />
//             <ReturnToReceiveModal
//                 open={modals.toNormal}
//                 onClose={handleCloseModal(MENU.toNormal)}
//                 onSave={handleReturnToReceive}
//                 loading={loading}
//             />
//             <ChangeChequeStatusToBankModal
//                 loading={loading}
//                 open={modals.toBank}
//                 onCancel={handleCloseModal(MENU.toBank)}
//                 onSave={handleChangeToBankStatus}
//             />
//             <ChangeChequeStatusToReturnedModal
//                 loading={loading}
//                 open={modals.toReturned}
//                 onCancel={handleCloseModal(MENU.toReturned)}
//                 onSave={handleChangeToReturned}
//             />
//         </React.Fragment>
//
//     )
// }
//
//
// function _ChequeList() {
//     useRouteName({ translation: true, route: 'receive-and-pay.receive-cheque-list' })
//     const { dateFormat, bookId } = useEnv()
//     const { t } = useTranslation()
//     const { cheques, setCheques, anchorEl, unSetAnchorEl, setAnchor, selected, setModalsState, modalsState, filterDrawer, openFilterDrawer, closeFilterDrawer } = useChequeListState()
//     const columns = columnGenerator({ dateFormat, t }, setAnchor)
//     const [req] = useReq()
//     const { loading, stopLoading, playLoading } = useLoading()
//
//     const [filters, setFilters, queryFilters, setAllFilters] = useFilter([
//         { state: 'id', initialState: null, operator: FILTER_OPERATORS.eq, key: 'id' },
//         {
//             state: 'fromChequeDueDate',
//             initialState: null,
//             operator: FILTER_OPERATORS.eq,
//             key: 'cheque_due_date',
//             format: d => moment(d),
//         },
//         {
//             state: 'toChequeDueDate',
//             initialState: null,
//             operator: FILTER_OPERATORS.eq,
//             key: 'cheque_due_date',
//             format: d => moment(d),
//         },
//         {
//             state: 'person',
//             initialState: null,
//             operator: FILTER_OPERATORS.eq,
//             key: 'person_id',
//             format: value => value.metaProperties.id,
//         },
//         { state: 'cheque_number', initialState: null, operator: FILTER_OPERATORS.eq, key: 'cheque_number' },
//         { state: 'bank', initialState: null, operator: FILTER_OPERATORS.cn, key: 'bank_name' },
//         { state: 'description', initialState: null, operator: FILTER_OPERATORS.cn, key: 'description' },
//         { state: 'cheque_status', initialState: null, operator: FILTER_OPERATORS.eq, key: 'cheque_status' },
//     ], {
//         betweenKeys: [{ from: 'fromChequeDueDate', to: 'toChequeDueDate', key: 'cheque_due_date' }],
//     })
//     const filterItems = filterItemGenerator({ setFilters, filters, t })
//
//     const handleGetCheques = () => {
//         playLoading()
//         req(getChequesURL(RECEIVE_AND_PAY_TYPES.receive, bookId), 'post', {
//             filters: [
//                 ...queryFilters,
//                 { fieldName: 'cheque_type', value: RECEIVE_AND_PAY_TYPES.receive, operator: 'eq' },
//             ],
//         })
//             .then(res => {
//                 stopLoading()
//                 setCheques(res.data)
//             })
//             .catch(() => stopLoading())
//     }
//     const handleCloseMenu = () => {
//         unSetAnchorEl()
//     }
//     const handleChangeChequeStatus = ({ type, extra, datetime, status }, successCallback) => {
//         playLoading()
//         req(changeChequeStatusURL(selected.id), 'post', {
//             datetime,
//             extra_account_code: extra && parseInt(extra.code),
//             entrance_type: type,
//             status,
//             book_id: bookId,
//         })
//             .then(() => {
//                 handleGetCheques()
//                 successCallback()
//             })
//             .catch(() => stopLoading())
//
//     }
//     useEffect(() => {
//         handleGetCheques()
//     }, [])
//
//
//     const handleReturnToReceive = () => {
//         handleChangeChequeStatus({ status: CHEQUE_STATUSES.ChequeReceived }, () => {
//             setModalsState.returnToReceive.close()
//         })
//     }
//     const handleChangeToPass = (extra, type, status, datetime) => {
//         handleChangeChequeStatus({ extra, type, status, datetime }, () => {
//             setModalsState.passerModal.close()
//         })
//     }
//     const handleChangeToBankStatus = (extra, type, status, datetime) => {
//         handleChangeChequeStatus({ extra, type, status, datetime }, () => {
//             setModalsState.changeToBank.close()
//         })
//     }
//     const handleChangeToReturned = (status, datetime) => {
//         handleChangeChequeStatus({ status, datetime }, () => {
//             setModalsState.changeToReturned.close()
//         })
//     }
//
//     return (
//         <FilterDrawerProvider open={filterDrawer} onFilter={handleGetCheques} onClose={closeFilterDrawer}
//                               onOpen={openFilterDrawer} filterItems={filterItems}>
//             <Layout>
//                 <GridView targetStyle={{ paddingTop: 10 }} style={{ padding: 10 }} scrollable={false}>
//                     <PageHeader
//                         onClickReport={handleGetCheques}
//                         onClickFilter={openFilterDrawer}
//                         hasChip
//                         onDeleteChip={handleGetCheques}
//                         chipItems={chipItemGenerator({ dateFormat, filters, setFilter: setFilters, setAllFilters, t })}
//                     />
//                     <Paper style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
//                         <LoadingView loading={loading}/>
//                         <CustomTable
//                             columns={columns}
//                             showPagination={false}
//                             userSelectText={true}
//                             rows={cheques.data}
//                             page={cheques.pagination.page}
//                             perPage={cheques.pagination.perPage}
//                             count={cheques.pagination.total}
//                         />
//                     </Paper>
//                 </GridView>
//                 <Menu
//                     anchorEl={anchorEl}
//                     keepMounted
//                     open={Boolean(anchorEl)}
//                     onClose={handleCloseMenu}
//                 >
//                     {(() => {
//                         if (selected) {
//                             switch (selected['cheque_status']) {
//                                 case CHEQUE_STATUSES.ChequeReceived:
//                                     return (
//                                         <React.Fragment>
//                                             <MenuItem
//                                                 onClick={setModalsState.passerModal.openAndCloseMenu}>{t('chequeList.table.menu.passCheque')}</MenuItem>
//                                             <MenuItem
//                                                 onClick={setModalsState.changeToBank.openAndCloseMenu}>{t('chequeList.table.menu.transferToBank')}</MenuItem>
//                                             <MenuItem
//                                                 onClick={setModalsState.changeToReturned.openAndCloseMenu}>{t('chequeList.table.menu.returnCheque')}</MenuItem>
//                                         </React.Fragment>
//                                     )
//                                 case CHEQUE_STATUSES.ChequeTransferredToBank:
//                                     return (
//                                         <React.Fragment>
//                                             <MenuItem
//                                                 onClick={setModalsState.returnToReceive.openAndCloseMenu}>{t('chequeList.table.menu.returnToReceive')}</MenuItem>
//                                             <MenuItem
//                                                 onClick={setModalsState.passerModal.openAndCloseMenu}>{t('chequeList.table.menu.passCheque')}</MenuItem>
//                                         </React.Fragment>
//                                     )
//                                 case CHEQUE_STATUSES.ChequeReturned:
//                                     return <MenuItem
//                                         onClick={setModalsState.returnToReceive.openAndCloseMenu}>{t('chequeList.table.menu.returnToReceive')}</MenuItem>
//                                 case CHEQUE_STATUSES.ChequePassed:
//                                     return <MenuItem
//                                         onClick={setModalsState.returnToReceive.openAndCloseMenu}>{t('chequeList.table.menu.returnToReceive')}</MenuItem>
//                                 default:
//                                     return null
//                             }
//                         }
//                     })()}
//                     <MenuItem
//                         onClick={setModalsState.chequesHistoryModal.openAndCloseMenu}>{t('chequeList.table.menu.transactionReceipts')}</MenuItem>
//                 </Menu>
//                 <ChangeStateChequeToPassModal
//                     open={modalsState.passerModal}
//                     onCancel={setModalsState.passerModal.close}
//                     onSave={handleChangeToPass}
//                     loading={loading}
//                     transferredBankAccountCode={selected && selected.processing_bank_account_code}
//                 />
//                 <ChequeReceiptsModal
//                     open={modalsState.chequesHistoryModal}
//                     onClose={setModalsState.chequesHistoryModal.close}
//                     chequeId={selected && selected.id}
//                     loading={loading}
//                     onReturnToReceive={setModalsState.returnToReceive.open}
//                     containerLoading={loading}
//                 />
//                 <ReturnToReceiveModal
//                     open={modalsState.returnToReceive}
//                     onSave={handleReturnToReceive}
//                     onClose={setModalsState.returnToReceive.close}
//                     loading={loading}
//                 />
//                 <ChangeChequeStatusToBankModal
//                     loading={loading}
//                     onCancel={setModalsState.changeToBank.close}
//                     open={modalsState.changeToBank}
//                     onSave={handleChangeToBankStatus}
//                 />
//                 <ChangeChequeStatusToReturnedModal
//                     loading={loading}
//                     onCancel={setModalsState.changeToReturned.close}
//                     open={modalsState.changeToReturned}
//                     onSave={handleChangeToReturned}
//                 />
//             </Layout>
//         </FilterDrawerProvider>
//     )
// }
//
//
// export function columnGenerator({ dateFormat, t }, onOpenMenu) {
//     const personFormatter = (row, key) => row[key] ? row[key].name || '' : ''
//     const formatDateCel = (row, key) => dateFormat(row[key])
//     const formatChequeStatus = (row, key) => t(`chequeList.table.statuses.${TRANSLATION_KEY_FOR_CHEQUE_STATUS[row[key]]}`)
//     return [
//         { key: 'id', label: t('chequeList.table.header.id'), width: '10%', visible: true },
//         { key: 'cheque_number', label: t('chequeList.table.header.cheque_number'), width: '10%', visible: true },
//         {
//             key: 'cheque_due_date',
//             format: formatDateCel,
//             label: t('chequeList.table.header.created_at'),
//             width: '12%',
//             visible: true,
//         },
//         { key: 'amount', label: t('chequeList.table.header.amount'), width: '16%', visible: true, signedNumber: true },
//         {
//             key: 'cheque_status',
//             format: formatChequeStatus,
//             label: t('chequeList.table.header.cheque_status'),
//             width: '16%',
//             visible: true,
//         },
//         {
//             key: 'person',
//             format: personFormatter,
//             label: t('chequeList.table.header.person'),
//             width: '18%',
//             visible: true,
//         },
//         { key: 'bank_name', label: t('chequeList.table.header.bank_name'), width: '16%', visible: true },
//         {
//             label: t('chequeList.table.header.operator'),
//             align: 'center',
//             type: 'operator',
//             onClick: (e, row) => onOpenMenu(e, row),
//             visible: true,
//             width: 130,
//         },
//     ]
// }
//
// export function chipItemGenerator({ dateFormat, filters, setFilter, setAllFilters, t }) {
//     return [
//         {
//             prefix: 'از تاریخ وصول',
//             value: dateFormat(filters['fromChequeDueDate']),
//             hidden: !filters['fromChequeDueDate'] || (filters['fromChequeDueDate'] && filters['toChequeDueDate']),
//             onDelete: () => setFilter['fromChequeDueDate'].reset(),
//         },
//         {
//             prefix: 'تا تاریخ وصول',
//             value: dateFormat(filters['toChequeDueDate']),
//             hidden: !filters['toChequeDueDate'] || (filters['fromChequeDueDate'] && filters['toChequeDueDate']),
//             onDelete: () => setFilter['toChequeDueDate'].reset(),
//         },
//         {
//             prefix: 'از تاریخ',
//             value: `${dateFormat(filters['fromChequeDueDate'])} تا ${dateFormat(filters['toChequeDueDate'])}`,
//             hidden: !(filters['fromChequeDueDate'] && filters['toChequeDueDate']),
//             onDelete: () => setAllFilters({ ...filters, fromChequeDueDate: null, toChequeDueDate: null }),
//         },
//         {
//             prefix: 'شخص',
//             value: filters.person && filters.person.name,
//             hidden: !(filters.person),
//             onDelete: () => setFilter.person.reset(),
//         },
//         { prefix: 'بانک', value: filters.bank, hidden: !(filters.bank), onDelete: () => setFilter.bank.reset() },
//         {
//             prefix: 'بانک',
//             value: filters.cheque_number,
//             hidden: !(filters.cheque_number),
//             onDelete: () => setFilter.cheque_number.reset(),
//         },
//         {
//             prefix: 'وضعیت چک',
//             value: t(`chequeList.table.statuses.${TRANSLATION_KEY_FOR_CHEQUE_STATUS[filters.cheque_status]}`),
//             hidden: !filters.cheque_status,
//             onDelete: () => setFilter.cheque_status.reset(),
//         },
//     ]
// }
//
// export function filterItemGenerator({ setFilters, filters, t }) {
//     const groupingMethods = {
//         group: i => i,
//         groupName: i => i.name,
//         groupKey: i => i.id,
//     }
//
//     const generateStatusDropDownItems = () => {
//         return Object.values(CHEQUE_STATUSES).map(s => ({
//             value: s,
//             display: t(`chequeList.table.statuses.${TRANSLATION_KEY_FOR_CHEQUE_STATUS[s]}`),
//         }))
//     }
//
//     return [
//         {
//             type: FILTER_DRAWER_ITEM_TYPES.datetime,
//             helperText: 'از تاریخ',
//             value: filters['fromChequeDueDate'],
//             onChange: setFilters['fromChequeDueDate'].set,
//             icon: CalendarTodayIcon,
//         },
//         {
//             type: FILTER_DRAWER_ITEM_TYPES.datetime,
//             helperText: 'تا تاریخ',
//             value: filters['toChequeDueDate'],
//             onChange: setFilters['toChequeDueDate'].set,
//             icon: CalendarTodayIcon,
//         },
//         {
//             type: FILTER_DRAWER_ITEM_TYPES.searchable,
//             helperText: 'شخص',
//             value: filters.person,
//             onChange: setFilters['person'].set,
//             icon: PersonIcon,
//             getURL: getExtraAccountByTypeURL('person'),
//             responseMapper: 'data.data',
//             methods: { ...groupingMethods },
//         },
//         {
//             type: FILTER_DRAWER_ITEM_TYPES.text,
//             helperText: 'بانک',
//             value: filters.bank,
//             onChange: setFilters['bank'].set,
//             icon: AccountBalanceIcon,
//         },
//         {
//             type: FILTER_DRAWER_ITEM_TYPES.number,
//             helperText: 'شماره چک',
//             value: filters.cheque_number,
//             onChange: setFilters['cheque_number'].set,
//             icon: FormatListNumberedIcon,
//         },
//         {
//             type: FILTER_DRAWER_ITEM_TYPES.dropdown,
//             helperText: 'وضعیت',
//             items: [...generateStatusDropDownItems()],
//             value: filters.cheque_status,
//             onChange: setFilters['cheque_status'].set,
//             icon: NoteIcon,
//         },
//     ]
// }
//
//
// // export default _ChequeList
// export default ChequeList
