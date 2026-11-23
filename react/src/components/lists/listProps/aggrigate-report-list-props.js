import { LIST_COLUMN_TYPES } from '../../shared/GeneralList'
import moment from 'moment'
import { getAllProductAndServicesURL, getWarehousesURL } from '../../../utils/urls'

const generateAggregateReportListProps = () => {
    return [
        {
            label: 'از تاریخ' ,
            filterable: true,
            type: LIST_COLUMN_TYPES.date,
            key: 'from_date',
            hidden: true,

        },
        {
            label: 'تا تاریخ' ,
            filterable: true,
            type: LIST_COLUMN_TYPES.date,
            key: 'to_date', hidden: true,
            // formatFilter: i => moment(i.metaProperties).toISOString()
        },
        { key: 'product_id', label: 'شناسه کالا', width: '12%'},
        { key: 'product_code', label: 'کد کالا' },
        {
            key: 'product_title',
            label: 'کالا',
            width: '12%',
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
        { key: 'unit_name', label: 'واحد' },
        { key: 'sum_in', label: 'ورود' },
        { key: 'sum_out', label: 'خروج' },
        {
            key: 'sum_in',
            label: 'مانده',
            format: (row, key) => parseFloat(row['sum_in']) - parseFloat(row['sum_out']),
            type: LIST_COLUMN_TYPES.number,
            labelType: 'number',
        },
    ]
}


export default generateAggregateReportListProps