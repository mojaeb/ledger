import React, { useRef, useState } from 'react'
import GeneralListPage from '../components/shared/GeneralList'
import { inventoryRecordsURL } from '../utils/urls'
import { INITIAL_LIST_STATE } from '../utils/hooks/usePagination'
import generateProductRecordsListProps from '../components/lists/listProps/product-records-list-props'
import ProductMegaSearchField from '../components/inventory/ProductShearchField'
import ProductAndServiceFullSearchModal from '../components/inventory/ProductAndServiceFullSearchModal'


/**
 * @returns {JSX.Element}
 * @constructor
 */


export default function ProductRecords() {
    const listRef = useRef()
    const [openProductSelectBox, setOpenProductSelectBox] = useState(false)
    const handleOpenProductSelectBox = () => setOpenProductSelectBox(true)
    const handleCloseProductSelectBox = () => setOpenProductSelectBox(false)




    const handleChangeProductFilter = (product) => {
        if (product) {
            listRef.current.setAllFilters(prevState => ({
                ...prevState,
                forceReload: true,
                product_title: {
                    ...product,
                    metaProperties: product,
                    name: product && product.title,
                },
            }))
        } else {
            listRef.current.setAllFilters({
                ...listRef.current.filters,
                forceReload: true,
                product_title: null
            })
        }
    }

    return (
        <React.Fragment>
            <GeneralListPage
                ref={listRef}
                headerStartAdornment={(
                    <div style={{width: 300, display: 'flex', flexDirection: 'row', alignItems: 'center'}}>
                        <ProductMegaSearchField
                            onChange={handleChangeProductFilter}
                            variant={"outlined"}
                            onFilter={handleOpenProductSelectBox}
                            size={"small"}
                        />
                        &nbsp;
                    </div>
                )}
                columns={generateProductRecordsListProps()}
                hasPagination={true}
                responseMapper={(res) => {
                    return {
                        data: res.data && res.data.data && res.data.data.records ? res.data.data.records : [],
                        total: res.data && res.data.data && res.data.data.total ? res.data.data.total : null,
                        pagination: res.data && res.data.pagination ? res.data.pagination : INITIAL_LIST_STATE.pagination,
                    }
                }}
                isFilterBody={false}
                url={inventoryRecordsURL()}
                // setCondition={(filters) => {
                //     return filters.product_title !== null
                // }}
                onShowList={(filters) => Boolean(filters.product_title)}
                label={'warehouse.records'}
                onFormatFooterItems={state => ([
                    { key: 'جمع خروج', value: (state.total && state.total.sum_out) || 0 },
                    { key: 'جمع ورود', value: (state.total && state.total.sum_in) || 0 },
                    { key: 'مانده', value: (parseFloat(state.total && state.total.sum_in ) - parseFloat(state.total && state.total.sum_out)) || 0 },
                ])}
            />
            <ProductAndServiceFullSearchModal
                open={openProductSelectBox}
                onClose={handleCloseProductSelectBox}
                onChange={handleChangeProductFilter}
            />
        </React.Fragment>
    )
}
