import { LIST_COLUMN_TYPES } from '../../shared/GeneralList'
import moment from 'moment'
import { getAllProductAndServicesURL, getWarehousesURL } from '../../../utils/urls'


const generateProductRecordsListProps = () => {
    const formatSheetType = (type) => {
        return type === 1 ? 'ورود' : 'خروج'
    }
    return [
        {
            label: 'از تاریخ',
            filterable: true,
            type: LIST_COLUMN_TYPES.date,
            key: 'from_date',
            hidden: true,
            formatFilter: i => moment(i.metaProperties).toISOString(),
        },
        {
            label: 'تا تاریخ',
            filterable: true,
            type: LIST_COLUMN_TYPES.date,
            key: 'to_date',
            hidden: true,
            formatFilter: i => moment(i.metaProperties).toISOString(),
        },
        {
            key: 'product_id',
            label: 'شناسه کالا',
            width: '5%',
            labelType: 'text',
        },
        {
            key: 'date_time',
            label: 'تاریخ',
            labelType: 'datetime',
            type: LIST_COLUMN_TYPES.datetime, width: '11%',
        },
        {
            key: 'product_code',
            label: 'کد کالا',
            labelType: 'text',
            width: '5%',
        },
        {
            key: 'product_title',
            label: 'کالا',
            width: '13%',
            filterable: true,
            filterKey: 'product_id',
            filterProps: {
                icon: null,
                responseMapper: 'data.data',
                getURL: getAllProductAndServicesURL,
                methods: {
                    group: i => i,
                    groupName: i => i.title,
                    groupKey: i => i.id,
                },
            },
            type: LIST_COLUMN_TYPES.searchable,
            formatFilter: i => i.metaProperties.id,
            onFormatLabel: i => i && i.metaProperties.title,
        },
        {
            key: 'description',
            label: 'شرح',
            labelType: 'text',
            width: '18%',
        },
        {
            key: 'sheet_name',
            label: 'برگه انبار',
            labelType: 'text',
            width: '11%',
        },
        {
            key: 'sheet_effect',
            label: 'نوع برگه',
            labelType: 'text',
            format: (row, key) => formatSheetType(row[key]), width: '12%',
        },
        {
            key: 'warehouse_name',
            label: 'انبار',
            width: '12%',
            filterable: true,
            filterKey: 'warehouse_id',
            filterProps: {
                icon: null,
                responseMapper: 'data.data',
                getURL: getWarehousesURL,
                methods: {
                    group: i => i,
                    groupName: i => i.name,
                    groupKey: i => i.id,
                },
            },
            type: LIST_COLUMN_TYPES.searchable,
            formatFilter: i => i.metaProperties.id,
            onFormatLabel: i => i && i.metaProperties.name,
        },
        {
            key: 'quantity',
            label: 'مقدار',
            labelType: 'text',
            width: '11%',
            format: (row, key) => `${row[key]} ${row['unit_name']}`,
        },
    ]
}

export default generateProductRecordsListProps