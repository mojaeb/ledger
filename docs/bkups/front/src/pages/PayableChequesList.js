// import React, { useEffect, useState } from 'react'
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
// import useFilter from '../utils/hooks/useFilter'
// import { FILTER_OPERATORS } from '../utils/filterGenerator'
// import { TRANSLATION_KEY_FOR_CHEQUE_STATUS } from './ChequeList'
// import useRouteName from '../utils/hooks/useRouteName'
// import PageHeader from '../components/shared/PageHeader.component'
// import CalendarTodayIcon from '@mui/icons-material/CalendarToday'
// import PersonIcon from '@mui/icons-material/Person'
// import AccountBalanceIcon from '@mui/icons-material/AccountBalance'
// import FormatListNumberedIcon from '@mui/icons-material/FormatListNumbered'
// import NoteIcon from '@mui/icons-material/Note'
//
// const useChequeListState = () => {
//     const [cheques, setCheques] = useState([])
//     const [anchor, setAnchor] = useState({ selected: null, anchor: null })
//     const [filterDrawer, setFilterDrawer] = useState(false)
//     const [modalsState, setModalState] = useState({
//         passerModal: false,
//         chequesHistoryModal: false,
//         returnToReceive: false,
//         changeToBank: false,
//         changeToReturned: false,
//     })
//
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
//
//
//     const modalsStateHandlers = Object.keys(modalsState).reduce((acc, curr) => {
//         acc[curr] = {
//             open: () => setModalState({ ...modalsState, [curr]: true }),
//             close: () => setModalState({ ...modalsState, [curr]: false }),
//             openAndCloseMenu: () => {
//                 setModalState({ ...modalsState, [curr]: true })
//                 handleUnsetAnchorEl()
//             },
//         }
//         return acc
//     }, {})
//
//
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
// export default function PayableChequesList() {
//     useRouteName({ translation: true, route: 'receive-and-pay.pay-cheque-list' })
//     const { dateFormat, bookId } = useEnv()
//     const { t } = useTranslation()
//     const { cheques, setCheques, anchorEl, unSetAnchorEl, setAnchor, selected, setModalsState, modalsState, filterDrawer, openFilterDrawer, closeFilterDrawer } = useChequeListState()
//     const columns = columnGenerator({ dateFormat, t, hasBank: true }, setAnchor)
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
//     const filterItems = filterItemGenerator({ setFilters, filters, t, hasBank: true })
//
//     const handleGetCheques = () => {
//         playLoading()
//         req(getChequesURL(RECEIVE_AND_PAY_TYPES.receive, bookId), 'post', {
//             filters: [
//                 ...queryFilters,
//                 { fieldName: 'cheque_type', value: RECEIVE_AND_PAY_TYPES.pay, operator: 'eq' },
//             ],
//         })
//             .then(res => {
//                 stopLoading()
//                 setCheques(res.data.data)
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
//                     <Paper style={{ height: '100%' }}>
//                         <LoadingView loading={loading}/>
//                         <CustomTable
//                             columns={columns}
//                             showPagination={false}
//                             userSelectText={true}
//                             rows={cheques}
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
//                                                 onClick={setModalsState.changeToReturned.openAndCloseMenu}>{t('chequeList.table.menu.returnCheque')}</MenuItem>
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
//                     isPayable={true}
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
//             label: "بانک",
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
//             prefix: 'بانک',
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
//             helperText: 'بانک',
//             value: filters.person,
//             onChange: setFilters['person'].set,
//             icon: PersonIcon,
//             getURL: getExtraAccountByTypeURL('bank'),
//             responseMapper: 'data.data',
//             methods: { ...groupingMethods },
//         },
//         {
//             type: FILTER_DRAWER_ITEM_TYPES.text,
//             helperText: 'نام بانک',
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
//
