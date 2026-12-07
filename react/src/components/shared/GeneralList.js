import React, { forwardRef, useEffect, useImperativeHandle, useState } from 'react'
import { useTranslation } from 'react-i18next'
import useReq from '../../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../../utils/hooks/useLoading'
import useFilter, { FILTER_TYPES } from '../../utils/hooks/useFilter'
import { FILTER_OPERATORS } from '../../utils/filterGenerator'
import FilterDrawerProvider, { FILTER_DRAWER_ITEM_TYPES } from './FilterDrawer'
import Layout from '../Layout.component'
import GridView from './GridView'
import PageHeader from './PageHeader.component'
import Paper from '@mui/material/Paper'
import CustomTable from './CustomTable'
import usePagination, { INITIAL_LIST_STATE } from '../../utils/hooks/usePagination'
import Menu from '@mui/material/Menu'
import MenuItem from '@mui/material/MenuItem'
import ActionDialog from '../modal/ActionDialog'
import useRedirect from '../../utils/hooks/useRedirect'
import useDate from '../../utils/hooks/useDate'
import AntTabs from '../tabs/AntTabs.component'
import AntTab from '../tabs/AntTab.component'
import useRouteName from '../../utils/hooks/useRouteName'
import useSort from '../../utils/hooks/useSort'
import { useGeneratePdf } from '../PdfGenerator'
import moment from 'moment'
import useEnv from '../../utils/useEnv'
import FooterPaper from './FooterPaper'

/**
 * @param routeName usage {warehouse.inventory}
 * @param onClickRow return {(row) => {}}
 * @param onOperatorClick
 * @param hasOperatorButton usage {true}
 * @param hasMenu usage {true}
 * @param menuItems
 * @param items
 * @param onFormatRows return rows => {}
 * @param onFooterItems return () =>  {return []}
 * @param url usage "URL"
 * @param filterType usage GENERAL_LIST_FILTER_TYPES.param or body
 * @param method usage "POST"
 * @param onFab return () => {}
 * @param fabUrl usage "URL"
 * @returns {JSX.Element}
 * @constructor
 */



export const LABEL_TYPES = {
    text: 'text',
    number: 'number',
    link: 'link',
    price: 'price',
    datetime: 'datetime',
    amount: 'amount',
}

export const LIST_COLUMN_TYPES = {
    text: { key: 'text', operator: FILTER_OPERATORS.cn, filterDrawerType: FILTER_DRAWER_ITEM_TYPES.text },
    dropdown: { key: 'text', operator: FILTER_OPERATORS.eq, filterDrawerType: FILTER_DRAWER_ITEM_TYPES.text },
    datetime: { key: 'datetime', operator: FILTER_OPERATORS.bt, filterDrawerType: FILTER_DRAWER_ITEM_TYPES.datetime },
    number: { key: 'number', operator: FILTER_OPERATORS.eq, filterDrawerType: FILTER_DRAWER_ITEM_TYPES.number },
    amount: { key: 'amount', operator: FILTER_OPERATORS.eq, filterDrawerType: FILTER_DRAWER_ITEM_TYPES.amount },
    date: { key: 'date', operator: FILTER_OPERATORS.eq, filterDrawerType: FILTER_DRAWER_ITEM_TYPES.datetime },
    searchable: {
        key: 'searchable',
        operator: FILTER_OPERATORS.eq,
        filterDrawerType: FILTER_DRAWER_ITEM_TYPES.searchable,
    },
}
const generateColumnsAndFilterItems = (cols, t, hasOperator, onOpenMenu, dateFormat) => {
    let columns = cols.reduce((a, c) => {
        let format = c.format
        if (c.labelType === LABEL_TYPES.datetime) {
            format = (row, key) => dateFormat(row[key])
        }
        if (!c.hidden) {
            return [...a, {
                key: c.key,
                visible: true,
                label: c.i18nLabel ? t(c.label) : c.label,
                width: c.width,
                minWidth: c.minWidth,
                maxWidth: c.maxWidth,
                format: format,
                to: c.to,
                additionalComponent: c.additionalComponent,
                longText: c.labelType === LABEL_TYPES.text,
                signedNumber: c.labelType === LABEL_TYPES.price,
                isNumber: c.labelType === LABEL_TYPES.number,
                thousandSeparate: c.labelType === LABEL_TYPES.amount,
                sortable: c.sortable,
            }]
        } else {
            return a
        }
    }, [])
    if (hasOperator) {
        columns.push({
            label: 'عملیات',
            align: 'center',
            type: 'operator',
            onClick: onOpenMenu,
            visible: true, width: 130,
        })
    }
    let filterConfigs = { betweenKeys: [] }
    const filterItems = cols.reduce((acc, curr) => {
        if (curr.filterProps || curr.filterable) {
            if (curr.type === LIST_COLUMN_TYPES.datetime) {
                acc.push({
                    state: `from_${curr.key}`,
                    key: curr.key,
                    initialState: null,
                    operator: FILTER_OPERATORS.eq,
                    format: d => moment(d),
                    context: curr,
                    isFrom: true,
                })
                acc.push({
                    state: `to_${curr.key}`,
                    key: curr.key,
                    initialState: null,
                    operator: FILTER_OPERATORS.eq,
                    format: d => moment(d),
                    context: curr,
                    isTo: true,
                })
                filterConfigs.betweenKeys.push({
                    from: `from_${curr.key}`,
                    to: `to_${curr.key}`,
                    key: curr.key,
                })
            } else if (curr.type === LIST_COLUMN_TYPES.date) {
                acc.push({
                    state: `${curr.key}`,
                    key: curr.key,
                    initialState: null,
                    operator: FILTER_OPERATORS.eq,
                    format: d => moment(d).toISOString(),
                    context: curr,
                })
            } else {
                acc.push({
                    state: curr.key,
                    key: curr.filterKey ? curr.filterKey : curr.key,
                    initialState: null,
                    operator: curr.filterOperator ? curr.filterOperator : curr.type.operator,
                    format: curr.formatFilter,
                    onFormatLabel: curr.onFormatLabel,
                    context: curr,
                })
            }
        }
        return acc
    }, [])
    return { columns, filterItems, filterConfigs }
}
const generateFilterAndChipDrawerItems = (filters, setFilters, columnItems, dateFormat) => {
    const filterDrawerItems = columnItems.map(i => {
            return {
                type: i.context.type.filterDrawerType,
                helperText: i.context.label,
                value: filters[i.state],
                onChange: setFilters[i.state].set,
                icon: i.icon || null,
                ...i.context.filterProps,
            }
        },
    )

    const displayLabelInsteadValue = (value, items = []) => {
        return items.reduce((acc, curr) => {
            if (curr.value === value) {
                acc = curr.display
            }
            return acc
        }, '')
    }


    const filterChipItems = columnItems.map(i => {

        return ({
            prefix: i.isFrom ? "از " + i.context.label : i.isTo ? "تا " + i.context.label : i.context.label,
            onDelete: () => setFilters[i.state].reset(),
            value: i.context.type === LIST_COLUMN_TYPES.datetime || i.context.type === LIST_COLUMN_TYPES.date ? (
                dateFormat(filters[i.state])
            ) : i.context.filterProps && i.context.filterProps.items ? (
                displayLabelInsteadValue(filters[i.state], i.context.filterProps.items)
            ) : (
                i.onFormatLabel ? i.onFormatLabel(filters[i.state]) : filters[i.state]
            ),
            hidden: !filters[i.state],
        })
    })
    return [filterDrawerItems, filterChipItems]
}



/////////////////////////////////////////////////////////////
const GeneralListPage = forwardRef((
    {
        label,
        rowsMapper,
        initialDataState,
        url,
        responseMapper,
        columns: pureColumns,
        hasPagination,
        operators,
        optionalFilters,
        tabs,
        selectedTab,
        onChangeTab,
        additionalTableComponent,
        enabledRequest,
        loading: parentLoading,
        onGetSuccess,
        onClickRow,
        onAdd,
        hasPdf,
        isFilterBody,
        ignoreBookId,
        children,
        method,
        queryParamFilter,
        onFormatFooterItems,
        headerStartAdornment,
        onDeleteSucceed,
        onShowList,
        optionalQueryParams,
        onOpenMenu,
    }, ref) => {

    // required
    const { t } = useTranslation()
    const [req] = useReq()
    const [menu, setMenu] = useState({ anchorEl: null, row: null })
    const redirect = useRedirect()
    const { formatDate } = useDate()
    const { bookId } = useEnv()
    useRouteName({ route: label, translation: true })
    // prelude generation

    const handleOpenMenu = (e, row) => {
        setMenu({ anchorEl: e.target, row })
        onOpenMenu && onOpenMenu(row, e)
    }
    const { columns, filterItems, filterConfigs } = generateColumnsAndFilterItems(
        pureColumns,
        t,
        Boolean(operators),
        handleOpenMenu,
        formatDate,
    )

    // states
    const INITIAL_STATE = INITIAL_LIST_STATE || initialDataState
    const [data, setData] = useState(INITIAL_STATE)
    const { page, perPage, setPerPage, setPage, paginationExports } = usePagination()
    const [deleteDialog, setDeleteDialog] = useState({ status: false, row: null })
    const { loading, stopLoading, playLoading } = useLoading()
    const [filterDrawer, setFilterDrawer] = useState(false)
    const [filters, setFilters, queryFilters, setAllFilter] = useFilter(
        filterItems,
        {
            ...filterConfigs,
            ...queryParamFilter ? { filterType: FILTER_TYPES.param } : null,
        })
    const initialSortState = columns.reduce((acc, curr) => {
        if (curr && curr.sortable) {
            acc = [...acc, curr.key]
        }
        return acc
    }, [])
    const [sortState, setSortState, sortParam] = useSort(initialSortState)

    // handlers

    const filterBody = [...queryFilters, ...optionalFilters]


    const handleGetReport = () => {

        if (onShowList(filters)) {
            playLoading()
            const generateFiltersWithoutBody = () => {
                return filterBody.reduce((acc, curr) => {
                    if (curr) {
                        return { ...acc, [curr.fieldName]: curr.value }
                    }
                    return acc
                }, {})
            }
            const uri = hasPagination ? `${url}?${paginationExports}${sortParam ? `&${sortParam}` : ''}${queryParamFilter ? `&${queryFilters}` : ''}${ignoreBookId ? '' : `&bookId=${bookId}`}${optionalQueryParams ? `&${optionalQueryParams}` : ''}` : url
            req(uri, method || 'POST', isFilterBody ? { filters: filterBody } : { ...generateFiltersWithoutBody(filterBody) })
                .then(res => {
                    stopLoading()
                    if (onGetSuccess) {
                        onGetSuccess(res)
                    }
                    if (responseMapper) {
                        return setData(responseMapper(res, data, INITIAL_LIST_STATE))
                    } else {
                        return setData({
                            ...INITIAL_LIST_STATE,
                            ...res.data,
                        })
                    }
                })
                .catch(() => {
                    stopLoading()
                })
        } else {
            setData(INITIAL_STATE)
        }
    }


    const resetPaginationAndFilter = () => {
        if (page === 1) {
            handleGetReport()
        } else {
            setPage(null, 0)
        }
    }


    const handleOpenFilterDrawer = () => setFilterDrawer(true)
    const handleCloseFilterDrawer = () => setFilterDrawer(false)
    const handleUnsetAnchorEl = () => setMenu({ ...menu, anchorEl: null })
    const handleEmptyMenu = () => setMenu({...menu, row: null})
    const handleCloseMenu = () => setMenu({ anchorEl: null, row: null })
    const handleEdit = () => {
        if (operators.edit) {
            if (operators.edit.onClick && !operators.edit.onRedirectUrl) {
                operators.edit.onClick(menu.row)
                handleCloseMenu()
            } else if (operators.edit.onRedirectUrl) {
                const url = operators.edit.onRedirectUrl(menu.row)
                redirect(url)
            }
        }
    }
    const handleOpenDeleteDialog = (row) => setDeleteDialog({ status: true, row })
    const handleCloseDeleteDialog = () => setDeleteDialog({ ...deleteDialog, status: false })

    const handleDelete = () => {
        if (operators.delete) {
            if (operators.delete.onClick && !operators.delete.onDeleteUrl) {
                operators.delete.onClick(menu.row)
                handleCloseMenu()
            } else if (operators.delete.onDeleteUrl) {
                handleOpenDeleteDialog(menu.row)
                handleCloseMenu()
            }
        }
    }
    const handleDeleteItem = () => {
        if (deleteDialog.row) {
            const url = operators.delete.onDeleteUrl(deleteDialog.row)
            playLoading()
            req(url, 'DELETE')
                .then(() => {
                    handleGetReport()
                    handleCloseDeleteDialog()
                    onDeleteSucceed && onDeleteSucceed()
                })
                .catch(stopLoading)
        }

    }

    // variables
    const rows = rowsMapper ? rowsMapper(data) : data.data
    const [filterDrawerItems, filterChipItems] = generateFilterAndChipDrawerItems(
        filters,
        setFilters,
        filterItems,
        formatDate,
    )
    // menu required add minimum one item in children if not have yet throw error and does not run
    const hasMinimumOperatorItem = operators && Object.keys(operators).length > 0

    // lifetime and useEffects
    useEffect(() => {
        if (url && enabledRequest) {
            handleGetReport()
        }
    }, [enabledRequest, page, perPage, sortParam])
    const { loading: generatePdfLoading, onGeneratePdf } = useGeneratePdf()
    const handleRedirectDetailPage = () => {
        redirect(operators.detail && operators.detail.onRedirect(menu.row))
    }
    const handleClickCustomMenuButton = (c, i) => () => {
        c.onClick(menu.row)
        handleCloseMenu()
    }
    const handleGeneratePdf = () => {
        const urlByParams = operators.pdf.onUrl(menu.row)
        onGeneratePdf({ url: urlByParams })
        handleCloseMenu()
    }

    useEffect(() => {
        if (filters && filters.forceReload) {
            resetPaginationAndFilter()
            setAllFilter({ ...filters, forceReload: false })
        }
    }, [filters])


    // declare the forward refs  for handle parent
    useImperativeHandle(ref, () => ({
        onReload() {
            resetPaginationAndFilter()
        },
        setAllFilters(filters) {
            setAllFilter(filters)
        },
        filters: filters,
        onDelete(row) {
            handleOpenDeleteDialog(row)
        },
        loading: loading,
        onPdfUrl: (url) => onGeneratePdf({ url }),
        setFilters: setFilters,
        menuState: menu,
    }))


    return (
        <FilterDrawerProvider
            onClose={handleCloseFilterDrawer}
            open={Boolean(filterDrawer)}
            onFilter={resetPaginationAndFilter}
            onOpen={handleOpenFilterDrawer}
            filterItems={filterDrawerItems}
            title={t('drawer.' + label)}
        >
            <Layout>
                <GridView scrollable={false} padding={10} targetStyle={{ paddingTop: 10, paddingBottom: 10 }}>
                    <PageHeader
                        onClickReport={resetPaginationAndFilter}
                        onClickFilter={handleOpenFilterDrawer}
                        hasChip
                        startAdornment={headerStartAdornment}
                        hasPdf={hasPdf}
                        url={url}
                        filters={filterBody}
                        onDeleteChip={resetPaginationAndFilter}
                        chipItems={filterChipItems}
                    />
                    <Paper
                        style={{
                            height: '100%',
                            display: 'flex',
                            flexDirection: 'column',
                            width: '100%',
                            overflowX: 'auto',
                        }}>
                        <LoadingView loading={loading || parentLoading || generatePdfLoading}/>
                        {additionalTableComponent}
                        {tabs ? (
                            <TableTabs
                                tabs={tabs}
                                disabled={loading || parentLoading}
                                selected={selectedTab}
                                onChange={onChangeTab}
                            />
                        ) : null}
                        <CustomTable
                            rows={rows}
                            pointerHover={Boolean(onClickRow)}
                            onSelectRow={onClickRow}
                            showPagination={true}
                            page={data.pagination.page}
                            onChangePerPage={setPerPage}
                            count={data.pagination.total}
                            perPage={data.pagination.perPage}
                            onChangePage={setPage}
                            columns={columns}
                            onFab={onAdd}
                            loading={loading}
                            sortItems={sortState}
                            onSort={s => setSortState(s)}
                        />
                    </Paper>
                    {onFormatFooterItems ? <FooterPaper items={onFormatFooterItems(data)}/> : null}
                </GridView>
            </Layout>
            {hasMinimumOperatorItem ? (
                <Menu
                    anchorEl={menu.anchorEl}
                    keepMounted
                    open={Boolean(menu.anchorEl)}
                    onAnimationEnd={handleEmptyMenu}
                    onClose={handleUnsetAnchorEl}
                >
                    {operators.delete ? (
                        <MenuItem style={{ width: 100 }} onClick={handleDelete}>حذف</MenuItem>
                    ) : null}
                    {operators.edit ? (
                        <MenuItem onClick={handleEdit}>ویرایش</MenuItem>
                    ) : null}
                    {operators.pdf && operators.pdf.onUrl ? (
                        <MenuItem onClick={handleGeneratePdf}>چاپ</MenuItem>
                    ) : null}
                    {operators.detail ? operators.detail.onRedirect ? (
                        <MenuItem onClick={handleRedirectDetailPage}>جزییات</MenuItem>
                    ) : null : null}

                    {operators.customs && operators.customs.length ? (
                        operators.customs.map((c, i) => (
                            <MenuItem key={i} onClick={handleClickCustomMenuButton(c, i)}>{c.label}</MenuItem>
                        ))
                    ) : null }
                </Menu>
            ) : null}
            <ActionDialog
                onClick={handleDeleteItem}
                onClose={handleCloseDeleteDialog}
                loading={loading}
                open={deleteDialog.status}
                title={(operators && operators.delete && operators.delete.onTitle) ? operators.delete.onTitle(deleteDialog.row) : 'حذف'}
                content={(operators && operators.delete && operators.delete.onMessage) ? operators.delete.onMessage(deleteDialog.row) : 'آیا مطمئنید؟'}
                actions={{
                    close: t('receive-and-pay-list.delete-dialog.no'),
                    click: t('receive-and-pay-list.delete-dialog.yes'),
                    color: 'secondary',
                }}
            />
        </FilterDrawerProvider>
    )
})
GeneralListPage.displayName = 'GeneralListPage'

GeneralListPage.defaultProps = {
    optionalFilters: [],
    additionalTableComponent: null,
    enabledRequest: true,
    parentLoading: false,
    isFilterBody: true,
    ignoreBookId: false,
    onShowList: () => true,
}


////////////////////////////////
/**
 * tab components
 * this sections
 */


const TableTabs = ({ tabs, selected, onChange, disabled }) => {
    return (
        <AntTabs
            // textColor={'primary'}
            // indicatorColor={'primary'}
            disabled={disabled}
            style={{ marginTop: -5 }}
            value={selected}
            onChange={(_event, value) => onChange(value)}
        >
            {tabs.map((item, index) => (
                <AntTab key={index} disabled={disabled} label={item.name} value={item.key} on/>
            ))}
        </AntTabs>

    )
}


export default GeneralListPage


