import { environments } from '../configs'

import moment from 'moment'

export const getBooksURL = `books`
export const getServerInformation = ''

export const getTenantURL = `${environments.api}tenants/with-zone`

export const getTenantSettingsURL = `settings`
export const createReceiveAndPayURL = `payments`
export const getChequeByIdURL = id => `cheques/${id}`
export const deleteJournalById = id => `journals/${id}`
export const getExtraAccountTypes = `extra-account-types`
export const deleteReceiveAndPayURL = id => `payments/${id}`
export const extraAccountById = id => `extra-accounts/${id}`
export const getExtraAccountTypesURL = `extra-account-types`
export const getReceiveAndPayByIdURL = id => `payments/${id}`
export const deleteTaxURL = (id) => `taxes/${id}`
export const getWarehousesURL = `warehouses`
export const getAllProductAndServicesURL = 'products?page=1&perPage=200'
export const getUnitsURL = `product-units`
export const inventoryURL = `inventory`
export const getTaxesURL = `taxes`
export const searchRolesURL = () => `roles/search`
export const getRulesURL = () => 'roles'
export const membersURL = () => `members/search`
export const getMembers = () => `members`
export const getMemberByIdURL = (id) => `members/${id}`
export const rolesByIdURL = id => `roles/${id}`
export const createJournalURL = (bookId) => `${environments.api}journals?bookId=${bookId}`
// export const getJournalsURL = (bookId, page, perPage, sortParam) => `journals/search?book_id=${bookId}&page=${page}&perPage=${perPage}${sortParam}`
export const getJournalsURL = () => `journals/search`
export const getExtraAccountsByTypeId = `extra-accounts/search`
export const getSaleAndPurchaseLedgerUrl = 'invoices/ledger'
export const getOrCreateInvoiceURL = (forceCash, bookId) => {
    let url = `invoices?force_cash=${forceCash ? 'true' : 'false'}`
    if (bookId) {
        url += `&book_id=${bookId}`
    }
    return url
}
export const searchInvoiceURL = () => `invoices/search`
export const getExtraAccountTypeById = id => `extra-account-types/${id}`
export const getOpeningAccounts =(bookId) =>  `journals?book_id=${bookId}&page=1&perPage=25&orderBy=id:desc&type=1`
export const deleteAccountByAccountIdURL = itemId => `accounts/${itemId}`
export const postExtraAccount = id => `extra-accounts${id ? `/${id}` : ''}`
export const getJournalById = (id, bookId) => `journals/${id}?bookId=${bookId}`
export const getAccountsURL = () => `accounts?page=1&perPage=250&orderBy=id:asc`
export const dashboardReportURL = bookId => `dashboard-reports?bookId=${bookId}`
export const addExtraAccountTypesURL = id => `accounts/${id}/extra-account-types`
export const getAccountsWithParentURL = () => `accounts?page=1&perPage=300&orderBy=id:asc&is_root=true`
export const deleteExtraAccountByAccountIdURL = itemId => `extra-accounts/${itemId}`
export const getExtraAccountsURL = () => `extra-accounts?page=1&perPage=60&orderBy=id:asc`
export const getAccountGroupURL = () => `account-groups?page=1&perPage=250&orderBy=id:asc`
export const getExtraAccountByTypeURL = type => `extra-accounts/find-by-type?type=${type}`
export const getProfitAndLossURL = (bookId) => `reports/profit-and-loss?bookId=${bookId}`
export const saveAndUpdateCategoryURL = (id) => `product-categories${id ? `/${id}` : ''}`
export const getAccountByGroupIdURL = groupId => `accounts?page=1&perPage=120&orderBy=id:asc&group_id=${groupId}`
export const getAccountsByExtraAccountIdURL = (id) => `extra-accounts/${id}/accounts`
export const createTransferMoney = (bookId) => `transfer-money?bookId=${bookId}`
export const createOrUpdateProductURL = (id) => `products${id ? `/${id}` : ''}`
export const getTransferMoneyById = (id) => `transfer-money/${id}`
export const createWarehouseURL = (id) => `warehouses${id ? `/${id}` : ''}`
export const createUnitURL = (id) => `product-units${id ? `/${id}` : ''}`
export const changeChequeStatusURL = id => `cheques/change-status/${id}`
export const createTaxURL = (id) => `taxes${id ? `/${id}` : ''}`
export const deleteWarehouseURL = (id) => `warehouses/${id}`
export const deleteUnitURL = (id) => `product-units/${id}`
export const deleteCategoryURL = (id) => `product-categories/${id}`
export const inventoryTypesURL = `inventory-sheet-types`
export const searchProductURL = () => `products/search`
export const inventoryByIdURL = id => `inventory/${id}`
export const getAccountByIdURL = id => `accounts/${id}`
export const invoiceByIdURL = (id, forceCash = false, bookId) => {
    let url = `invoices/${id}?force_cash=${forceCash ? 'true' : 'false'}`
    if (bookId) {
        url += `&book_id=${bookId}`
    }
    return url
}
export const getExtraAccountTypesByAccountURL = id => `accounts/${id}/extra-account-types`
export const getAllAccountsURL = () => `accounts?page=1&perPage=2500&orderBy=id:asc&is_root=true`
export const getExtraAccountsByAccountIDURL = id => `accounts/${id}/extra-accounts?page=1&perPage=1000`
export const getAccountsByParentURL = parentId => `accounts?page=1&perPage=250&orderBy=id:asc&parent_id=${parentId}`
export const getAccountsWithoutParentURL = () => `accounts?page=1&perPage=250&orderBy=id:asc&is_root=false`
export const getAccountDetailByIdURL = (id, bookId) => `reports/account-overview?accountId=${id}&bookId=${bookId}`
export const getBalanceSheetURL = (bookId, level) => `reports/balance-sheet?level=${level}&bookId=${bookId}`
export const getTransferMoneyURL = (bookId) => `transfer-money/search?book_id=${bookId}&orderBy=id:desc`
export const inventoryRecordsURL = (page = 1, perPage = 25) => `inventory/product-cardex`
export const getExtraAccountById = (id) => `extra-accounts/${id}`
export const getChequesURL = (chequeType, bookId) => `cheques/search`
export const getReceiveAndPayURL = () => `payments/search`
export const getCategoriesURL = (id) => `product-categories?${id ? `parent_id=${id}&` : ''}perPage=1000&page=1&orderBy=id:desc`
export const inventoryFindAllURL = `inventory/search`
export const inventorySearchURL = `inventory/search`
export const getAggregateReportURL = () => `inventory/aggregate-report`
export const getAggregateReportJustFilterURL = ( filters) => `inventory/aggregate-report?${filters}`
export const getGeneralJournalReport = (bookId, fromDate, toDate, perPage, page, memo) => `reports/general-journal?bookId=${bookId}&memo=${memo}&perPage=${perPage}&page=${page}&from=${moment(fromDate).toISOString()}&to=${moment(toDate).toISOString()}`
export const getAccountExtraAccountDetailByIdURL = (extraAccountId, accountId, bookId) => `reports/account-overview?${accountId ? `accountId=${accountId}&` : ''}extraAccountId=${extraAccountId}&bookId=${bookId}`
export const fastSearchProductURL = (filter = null, categoryId = null, excludeServices = false) => `products/fast-search?filter=${filter}${categoryId ? `&category_id=${categoryId}` : ''}&exclude_services=${excludeServices}`
export const trialBalanceURL = (bookId, accountId, level, showAllAccountsBalance, dateTime, isSixColumn = false) => `reports/trial-balance?${dateTime.fromDate ? `fromDate=${moment(dateTime.fromDate).toISOString()}` : ''}&${dateTime.toDate ? `toDate=${moment(dateTime.toDate).toISOString()}` : ''}&showAllAccountsBalance=${showAllAccountsBalance ? 'true' : 'false'}&bookId=${bookId}&level=${level}${accountId ? `&id=${accountId}` : ``}${isSixColumn ? '&isSixColumn=true' : ''}`
export const getSummaryJournalURL = (bookId, fromDate, toDate) => `reports/summary-journal?book_id=${bookId}&from_date=${moment(fromDate).format('YYYY-MM-DD')}&to_date=${moment(toDate).format('YYYY-MM-DD')}`
export const getExtraAccountSummaryURL = (bookId, extraAccountId, fromDate, toDate) => {
    let url = `reports/extra-account-summary?book_id=${bookId}&extra_account_id=${extraAccountId}`
    if (fromDate) {
        url += `&from_date=${moment(fromDate).format('YYYY-MM-DD')}`
    }
    if (toDate) {
        url += `&to_date=${moment(toDate).format('YYYY-MM-DD')}`
    }
    return url
}
/// functions
export const getTurnoverURL = (bookID, filterForm, accountID, perPage, page, memo = '') => {
    const add = (param, value) => value ? `&${param}=${value}` : ''
    const { fromDate, toDate, extraAccount, fromCode, toCode } = filterForm

    return `reports/turnover?bookId=${bookID}&perPage=${perPage}&memo=${memo}&page=${page}` +
        `${add('from', moment(fromDate).toISOString())}${add('to', moment(toDate).toISOString())}${add('accountId', accountID)}` +
        `${add('fromCode', fromCode)}${add('toCode', toCode)}${add('extraAccountId', extraAccount && extraAccount.id)}`
}
// send files to storage
export const storageURL = `storage`

export const journalTemplatesURL = `journal-templates`
export const searchJournalTemplatesURL = () => `journal-templates/search`
export const getJournalTemplatesURL = () => `journal-templates?page=1&perPage=200&orderBy=id:desc`
export const journalTemplateByIdURL = id => `journal-templates/${id}`
export const createJournalByTemplateURL = (bookId) => `journals/template${bookId ? `?bookId=${bookId}` : ''}`
export const closeFiscalYearURL = `books/close/all`
export const closeTemporaryAccountsURL = `books/close/temps`
export const closePermanentAccountsURL = `books/close/permanents`
export const sixColumnTrialBalanceURL = (bookId, accountId, level, showAllAccountsBalance, dateTime) =>
    `reports/six-column-trial-balance?${dateTime.fromDate ? `fromDate=${moment(dateTime.fromDate).toISOString()}` : ''}&${dateTime.toDate ? `toDate=${moment(dateTime.toDate).toISOString()}` : ''}&showAllAccountsBalance=${showAllAccountsBalance ? 'true' : 'false'}&bookId=${bookId}&level=${level}${accountId ? `&id=${accountId}` : ``}`
export const summaryJournalURL = () => `reports/summary-journal`
export const extraAccountSummaryURL = () => `reports/extra-account-summary`
export const settingsBusinessURL = `settings/business`
export const settingsAccountsURL = `settings/accounts`
export const updateSettingsAccountsURL = id => `settings/${id}/accounts`
export const updateSettingsBusinessURL = id => `settings/${id}/business`
export const currencyTypesURL = `commons/currency-types`
export const createProductsByExcelURL = `products/create-by-excel`
export const createExtraAccountsByExcelURL = (typeKey) => `extra-accounts/create-by-excel?extraAccountTypeKey=${encodeURIComponent(typeKey)}`
export const generateInventoryJournalsURL = (bookId) => `inventory/generate-journals${bookId ? `?bookId=${bookId}` : ''}`
export const extraAccountTypesURL = `extra-account-types`
export const extraAccountTypeByIdURL = id => `extra-account-types/${id}`
export const searchAccountGroupsURL = () => `account-groups/search`
export const accountGroupsURL = `account-groups`
export const accountGroupByIdURL = id => `account-groups/${id}`
export const getPoliciesURL = () => `policies`
export const rolePoliciesURL = role => `policies/role/${encodeURIComponent(role)}`