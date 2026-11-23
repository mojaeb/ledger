import { LABEL_TYPES, LIST_COLUMN_TYPES } from '../components/shared/GeneralList'
import { getExtraAccountByTypeURL } from '../utils/urls'


const generateReceiveAndPayListProps = () => {
    return [
        {
            key: 'id',
            sortable: true,
            label: 'شناسه',
            width: '7%',
            type: LIST_COLUMN_TYPES.number,
            filterable: true,
        },
        {
            key: 'journal_id',
            sortable: true,
            label: 'شناسه سند',
            to: (row) => `/panel/detail-journal/${row.journal_id}/`,
            width: '9%',
            type: LIST_COLUMN_TYPES.number,
            filterable: true,
        },
        {
            key: 'date_time',
            sortable: true,
            label: 'تاریخ',
            labelType: LABEL_TYPES.datetime,
            width: '12%',
            type: LIST_COLUMN_TYPES.datetime,
            filterable: true,
        },
        {
            key: 'person',
            label: 'شخص',
            type: LIST_COLUMN_TYPES.searchable,
            formatFilter: i => i.metaProperties.id,
            onFormatLabel: i => i && i.metaProperties.name,
            filterKey: 'person_id',
            format: (row, key) => row[key] && row[key].name,
            filterProps: {
                icon: null,
                responseMapper: 'data.data',
                getURL: getExtraAccountByTypeURL('person'),
                methods: {
                    group: i => i,
                    groupName: i => i.name,
                    groupKey: i => i.id,
                },
            },
        },
        {
            key: 'description',
            label: 'شرح',
            minWidth: 200,
            maxWidth: "18vh",
            labelType: "text",
            type: LIST_COLUMN_TYPES.text,
            filterable: true,
        },
        {
            key: 'amount',
            label: 'مبلغ',
            width: '16%',
            type: LIST_COLUMN_TYPES.amount,
            filterable: true,
            labelType: LABEL_TYPES.amount,
        },
    ]
}


export default generateReceiveAndPayListProps