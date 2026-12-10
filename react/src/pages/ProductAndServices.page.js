import React from 'react'
import { createOrUpdateProductURL, searchProductURL, createProductsByExcelURL } from '../utils/urls'
import useRedirect from '../utils/hooks/useRedirect'
import { FILTER_DRAWER_ITEM_TYPES } from '../components/shared/FilterDrawer'
import GeneralListPage, { LABEL_TYPES, LIST_COLUMN_TYPES } from '../components/shared/GeneralList'
import ExcelImportButton from '../components/shared/ExcelImportButton'
import { useTranslation } from 'react-i18next'
import Checkbox from '@mui/material/Checkbox'
import BulkProductUpdate from '../components/Product/BulkProductUpdate'


export default function ProductsAndServicesPage() {
    const redirect = useRedirect()
    const listRef = React.useRef()
    const { t } = useTranslation()
    const [selectedIDs, setSelectedIDs] = React.useState([])
    const toggleSelected = id => setSelectedIDs(current => current.includes(id)
        ? current.filter(selected => selected !== id) : [...current, id])
    return (
        <GeneralListPage
            ref={listRef}
            columns={[
                {
                    key: 'bulk-select',
                    label: 'انتخاب',
                    width: '5%',
                    type: LIST_COLUMN_TYPES.text,
                    filterable: false,
                    additionalComponent: row => <Checkbox
                        size="small"
                        checked={selectedIDs.includes(row.id)}
                        onClick={event => event.stopPropagation()}
                        onChange={() => toggleSelected(row.id)}
                    />,
                },
                {
                    key: 'id',
                    label: 'شناسه',
                    width: '10%',
                    type: LIST_COLUMN_TYPES.number,
                    sortable: true,
                    filterable: true,
                },
                {
                    key: 'code',
                    label: 'کد',
                    width: '10%',
                    type: LIST_COLUMN_TYPES.number,
                    sortable: true,
                    filterable: true,
                },
                {
                    key: 'item_group_id',
                    width: '10%',
                    label: 'شناسه گروه',
                    type: LIST_COLUMN_TYPES.number,
                    filterable: true,
                },
                {
                    key: 'title',
                    label: 'عنوان',
                    type: LIST_COLUMN_TYPES.text,
                    filterable: true,
                },
                {
                    key: 'category',
                    label: 'دسته بندی',
                    width: '14%',
                    format: (row, key) => row[key] && row[key].name,
                    type: LIST_COLUMN_TYPES.text,
                },
                {
                    key: 'is_service',
                    label: 'نوع',
                    sortable: true,
                    filterable: true,
                    filterOperator: 'eq',
                    filterProps: {
                        type: FILTER_DRAWER_ITEM_TYPES.dropdown,
                        icon: null,
                        items: [
                            { display: 'کالا', value: 'false' },
                            { display: 'خدمت', value: 'true' },
                        ],
                    },
                    width: '12%',
                    type: LIST_COLUMN_TYPES.text,
                    labelType: LABEL_TYPES.text,
                    format: (row, key) => row['is_service'] ? 'خدمت' : 'کالا',
                },
            ]}
            hasPagination={true}
            operators={{
                edit: {
                    onRedirectUrl: ({id}) => `product?id=${id}`,
                },
                delete: {
                    onDeleteUrl: (row) => createOrUpdateProductURL(row.id),
                    onTitle:() =>  'حذف کالا / خدمت',
                    onMessage: (row) =>  `شما قصد حذف کالا/خدمت ' ${row && row.title} ' را دارید، آیا مطمئن هستید؟`,
                }
            }}
            onClickRow={({id}) => redirect(`product?id=${id}`)}
            url={searchProductURL()}
            ignoreBookId={true}
            onAdd={() => redirect('/panel/product')}
            headerStartAdornment={(
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    <BulkProductUpdate
                        ids={selectedIDs}
                        onDone={() => {
                            setSelectedIDs([])
                            listRef.current && listRef.current.onReload()
                        }}
                    />
                    <ExcelImportButton
                        url={createProductsByExcelURL}
                        fieldName="productsFile"
                        label={t('excel-import.products.label')}
                        helper={t('excel-import.products.helper')}
                        onSuccess={() => listRef.current && listRef.current.onReload()}
                    />
                </div>
            )}
            label={'products.list'}
        />
    )
}
