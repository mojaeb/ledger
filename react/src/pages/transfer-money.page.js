import React, { useState } from 'react'
import Layout from '../components/Layout.component'
import PageHeader from '../components/shared/PageHeader.component'
import Paper from '@mui/material/Paper'
import CustomTable from '../components/shared/CustomTable'
import GridView from '../components/shared/GridView'
import useReq from '../utils/services/journals/useReq'
import { getExtraAccountsURL, getTransferMoneyById, getTransferMoneyURL } from '../utils/urls'
import useEnv from '../utils/useEnv'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import MenuItem from '@mui/material/MenuItem'
import Menu from '@mui/material/Menu'
import ActionDialog from '../components/modal/ActionDialog'
import useRedirect from '../utils/hooks/useRedirect'
import FilterDrawer, { FILTER_DRAWER_ITEM_TYPES } from '../components/shared/FilterDrawer'
import CalendarTodayIcon from '@mui/icons-material/CalendarToday'
import PersonIcon from '@mui/icons-material/Person'
import useFilter from '../utils/hooks/useFilter'
import { FILTER_OPERATORS } from '../utils/filterGenerator'
import moment from 'moment'
import useRouteName from '../utils/hooks/useRouteName'
import MonetizationOnIcon from '@mui/icons-material/MonetizationOn'
import DescriptionIcon from '@mui/icons-material/Description'
import { useGeneratePdf } from '../components/PdfGenerator'


export default function TransferMoneyListPage() {
    const {bookId, dateFormat, t} = useEnv()
    const [req] = useReq()
    useRouteName({translation: false, route: "لیست انتقال وجه"})
    const {loading, stopLoading, playLoading} = useLoading()
    const [transferred, setTransferred] = useState([])
    const [menu, setMenu] = useState({anchorEl: null, selectedItem: null})
    const [deleteDialog, setDeleteDialog] = useState(false)
    const {loading: deleteLoading, stopLoading: stopDeleteLoading, playLoading: playDeleteLoading} = useLoading()
    const [filterDrawerStatus, setFilterDrawerStatus] = useState(false)
    const redirect = useRedirect()
    const [filters, setFilters, queryFilters, setAllFilters] = useFilter([
        { state: 'id',            initialState: null, operator: FILTER_OPERATORS.eq, key: 'id'},
        { state: 'fromDate', initialState: null, operator: FILTER_OPERATORS.eq, key: 'datetime', format: d => moment(d)},
        { state: 'toDate', initialState: null, operator: FILTER_OPERATORS.eq, key: 'datetime', format: d => moment(d)},
        { state: 'extra_account_source',        initialState: null, operator: FILTER_OPERATORS.eq, key: 'extra_account_source_id', format: value => value.metaProperties.id},
        { state: 'extra_account_destination',        initialState: null, operator: FILTER_OPERATORS.eq, key: 'extra_account_destination_id', format: value => value.metaProperties.id},
        { state: 'amount',        initialState: null, operator: FILTER_OPERATORS.eq, key: 'amount'},
        { state: 'description',   initialState: null, operator: FILTER_OPERATORS.cn, key: 'description'},
    ], {
        betweenKeys: [{from: 'fromDate', to: 'toDate', key: 'datetime'}, ]
    })

    const {onGeneratePdf, loading: loadingGetPdf} = useGeneratePdf()


    const getTransferredMoney = () => {
        playLoading()
        req(getTransferMoneyURL(bookId), 'post', {filters: queryFilters})
            .then(res => {
                stopLoading()
                setTransferred(res.data.data)
                console.log(res)
            })
            .catch(() => {
                stopLoading()
            })
    }
    const handleDelete = () => {
        playDeleteLoading()
        req(getTransferMoneyById(menu.selectedItem.id), 'delete')
            .then(() => {
                getTransferredMoney()
                handleCloseDeleteDialog()
                stopDeleteLoading()
            })
            .catch(() => stopDeleteLoading())
    }

    React.useEffect(() => {
        getTransferredMoney()
    }, [])
    const handleOpenFilterDrawer = () => {
        setFilterDrawerStatus(true)
    }
    const handleCloseFilterDrawer = () => {
        setFilterDrawerStatus(false)
    }

    const handleFilter = () => {
        getTransferredMoney()
        // handleCloseFilterDrawer()
    }
    const handleOpenMenu = (e, row) => {
        setMenu({anchorEl: e.target, selectedItem: row})
    }
    const handleCloseMenu = () => {
        setMenu({...menu, anchorEl: null})
    }
    const handleOpenDeleteDialog = () => {
        handleCloseMenu()
        setDeleteDialog(true)
    }
    const handleCloseDeleteDialog = () => setDeleteDialog(false)
    const handleEdit = () => {
        redirect(`transfer-money?id=${menu.selectedItem.id}`)
    }

    const handleGeneratePdf = () => {
        onGeneratePdf({url:getTransferMoneyById(menu.selectedItem.id)})
        handleCloseMenu()
    }

    // constant
    const columns = generateColumns({dateFormat, t}, handleOpenMenu)

    return (
        <FilterDrawer
            open={filterDrawerStatus}
            onClose={handleCloseFilterDrawer}
            title={"لیست انتقال وجه"}
            filterItems={filterItemGenerator({filters, setFilters, t})}
            onFilter={handleFilter}
            onOpen={handleOpenFilterDrawer}
        >
            <Layout>
                <GridView index={2} scrollable={false} padding={10} targetStyle={{paddingTop: 10, paddingBottom: 10}}>
                    <PageHeader
                        onDeleteChip={getTransferredMoney}
                        onClickFilter={handleOpenFilterDrawer}
                        onClickReport={getTransferredMoney}
                        chipItems={chipItemGenerator({dateFormat, filters, setFilter: setFilters, setAllFilters})}
                        hasChip={true}
                        hasPdf
                        filters={queryFilters}
                        url={getTransferMoneyURL(bookId)}
                    />
                    <div style={{height: '100%'}}>
                        <Paper style={{height: '100%', display: 'flex', flexDirection: 'column', overflow: 'hidden'}}>
                            <LoadingView loading={loading || loadingGetPdf}/>
                            <CustomTable
                                columns={columns}
                                rows={transferred}
                                showPagination={false}
                            />
                        </Paper>
                    </div>
                </GridView>
                <Menu open={Boolean(menu.anchorEl)} onClose={handleCloseMenu} anchorEl={menu.anchorEl} keepMounted>
                    <MenuItem onClick={handleEdit}>{"ویرایش"}</MenuItem>
                    <MenuItem onClick={handleOpenDeleteDialog}>{"حذف"}</MenuItem>
                    <MenuItem onClick={handleGeneratePdf}>{"چاپ"}</MenuItem>
                </Menu>

                <ActionDialog
                    onClose={handleCloseDeleteDialog}
                    onClick={handleDelete}
                    title={"حذف انتقال وجه"}
                    open={deleteDialog}
                    loading={deleteLoading}
                    actions={{close: "خیر", click: "بله", color: 'primary'}}
                    content={"آیا از حذف برگه انتقال وجه اطمینان دارید؟"}
                />
            </Layout>
        </FilterDrawer>
    )
}



const generateColumns = ({dateFormat, t}, onOpenMenu) => {
    const formatDateCel = (row, key) => dateFormat(row[key])
    const formatPersonName = (row, key) => row[key]? row[key].name : null
    return [
        { key: 'id', label: "شناسه", width: '10%', visible: true , longText: false},
        { key: 'journal_id', label: "شماره سند", width: '10%', visible: true , longText: false ,link: "/panel/detail-journal/%id", linkKeyParam: "journal_id"},
        { key: 'datetime', label: "تاریخ", format: formatDateCel, width: '12%', visible: true , longText: false},
        { key: 'description', label: "شرح", width: '15%', visible: true, longText: true},
        { key: 'extra_account_source', label: "حساب مبدا", width: '15%', visible: true, format: formatPersonName, longText: false},
        { key: 'extra_account_destination', label: "حساب مقصد", width: '15%', visible: true, format: formatPersonName, longText: false},
        { key: 'amount', label: "مبلغ", width: '18%', visible: true, signedNumber: true, longText: false},
        { key: 'ref', label: "ارجاع", width: '18%', visible: true, signedNumber: false, longText: true},
        { label: "عملیات",align: 'center', type: 'operator', onClick: (e, row) => onOpenMenu(e, row), visible: true, width: '8%', longText: false}
    ]
}

function chipItemGenerator({dateFormat, filters, setFilter, setAllFilters}) {
    return [
        {prefix: 'از تاریخ', value: dateFormat(filters['fromDate']), hidden: !filters['fromDate'] || (filters['fromDate'] && filters['toDate']), onDelete: () => setFilter['fromDate'].reset()},
        {prefix: 'تا تاریخ', value: dateFormat(filters['toDate']), hidden: !filters['toDate'] || (filters['fromDate'] && filters['toDate']), onDelete: () => setFilter['toDate'].reset()},
        {prefix: 'از تاریخ', value: `${dateFormat(filters['fromDate'])} تا ${dateFormat(filters['toDate'])}`, hidden: !(filters['fromDate'] && filters['toDate'] ), onDelete: () => setAllFilters({...filters, fromDate: null, toDate: null}) },
        {prefix: 'شرح',   value: filters.description, hidden: !(filters.description), onDelete: () => setFilter.description.reset()},
        {prefix: 'حساب مبدا',  value: filters.extra_account_source && filters.extra_account_source.name, hidden: !(filters.extra_account_source), onDelete: () => setFilter.extra_account_source.reset()},
        {prefix: 'حساب مقصد',  value: filters.extra_account_destination && filters.extra_account_destination.name, hidden: !(filters.extra_account_destination), onDelete: () => setFilter.extra_account_destination.reset()},
        {prefix: 'مبلغ',  value: filters.amount, hidden: !(filters.amount), onDelete: () => setFilter.amount.reset()},
    ]
}

function filterItemGenerator({setFilters, filters, t}) {
    const groupingMethods = {
        group: i => i,
        groupName: i => i.name,
        groupKey: i => i.id,
    }
    return [
        { type: FILTER_DRAWER_ITEM_TYPES.datetime,   helperText: 'از تاریخ',     value: filters['fromDate'], onChange: setFilters['fromDate'].set, icon: CalendarTodayIcon},
        { type: FILTER_DRAWER_ITEM_TYPES.datetime,   helperText: 'تا تاریخ',     value: filters['toDate'], onChange: setFilters['toDate'].set, icon: CalendarTodayIcon},
        { type: FILTER_DRAWER_ITEM_TYPES.searchable, helperText: 'حساب مبدا',        value: filters.extra_account_source,   onChange: setFilters['extra_account_source'].set,   icon: PersonIcon, getURL: getExtraAccountsURL(), responseMapper: 'data.data', methods: {...groupingMethods}},
        { type: FILTER_DRAWER_ITEM_TYPES.searchable, helperText: 'حساب مقصد',        value: filters.extra_account_destination,   onChange: setFilters['extra_account_destination'].set,   icon: PersonIcon, getURL: getExtraAccountsURL(), responseMapper: 'data.data', methods: {...groupingMethods}},
        { type: FILTER_DRAWER_ITEM_TYPES.text , helperText: 'شرح',   value: filters.description,   onChange: setFilters['description'].set,   icon: DescriptionIcon},
        { type: FILTER_DRAWER_ITEM_TYPES.amount , helperText: 'مبلغ',   value: filters.amount,   onChange: setFilters['amount'].set,   icon: MonetizationOnIcon},
    ]
}

