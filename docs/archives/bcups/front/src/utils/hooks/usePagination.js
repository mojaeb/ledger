import { useState } from 'react'


export const PAGINATION_EXPORTS_TYPES = {
    join: "join",
    object: "object",
}


export const defaultConfigs = {
    exports: true,
    exportsConfigs: {
        type: PAGINATION_EXPORTS_TYPES.join,
        expression: "&"
    }
}



// used for state that implemented in Component
export const INITIAL_LIST_STATE = { data: [], pagination: {page: 0, perPage: 0, total: 0} }


const usePagination = (configs = defaultConfigs) => {

    const INITIAL_PAGINATION = { page: 1, perPage: 25 }
    const [pagination, setPagination] = useState(INITIAL_PAGINATION)
    const handleChangePage = (_e, value) => {
        setPagination({
            ...pagination,
            page: value + 1
        })
    }
    const handleChangePerPage = (e) => {
        setPagination({
            ...INITIAL_PAGINATION,
            perPage: e.target.value
        })
    }

    // for additional you can use  paginationExport for export pagination with your expressions
    // by default this section generate queryParams style by example "page=1&perPage=25"
    let exports = null
    if (configs.exports) {
        if (configs.exportsConfigs.type === PAGINATION_EXPORTS_TYPES.join) {
            exports = [
                `page=${pagination.page}`,
                `perPage=${pagination.perPage}`
            ].join(configs.exportsConfigs.expression)
        } else if (configs.exportsConfigs.type === PAGINATION_EXPORTS_TYPES.object) {
            return pagination
        }
    }

    return {
        page: pagination.page,
        perPage: pagination.perPage,
        queryPage: pagination.page,
        paginationExports: exports,
        setPage: handleChangePage,
        setPerPage: handleChangePerPage,
    }
}


export default usePagination