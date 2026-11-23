import { LABEL_TYPES, LIST_COLUMN_TYPES } from '../shared/GeneralList'
import { getExtraAccountByTypeURL, invoiceByIdURL } from '../../utils/urls'
import { FILTER_DRAWER_ITEM_TYPES } from '../shared/FilterDrawer'
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline'
import React from 'react'


export const invoiceListColumnsGenerator = (hiddenPayedAmount = false) => {
    return [
        {
            key: 'id',
            label: 'شناسه',
            filterable: true,
            sortable: true,
            type: LIST_COLUMN_TYPES.number,
            width: '8%',
            link: (id) => {
            },
            filterProps: {
                icon: null,
            },
        }, {
            key: 'journal_id',
            label: 'شناسه سند',
            sortable: true,
            type: LIST_COLUMN_TYPES.number,
            labelType: LABEL_TYPES.number,
            width: '8%',
            to: (row) => `/panel/detail-journal/${row.journal_id}/`,
            filterProps: {
                icon: null,
            },
        }, {
            key: 'date_time',
            label: 'تاریخ',
            sortable: true,
            type: LIST_COLUMN_TYPES.datetime,
            labelType: LABEL_TYPES.datetime,
            width: '10%',
            filterProps: {
                icon: null,
            },
        }, {
            key: 'description',
            label: 'شرح',
            type: LIST_COLUMN_TYPES.text,
            labelType: LABEL_TYPES.text,
            // width: '30%',
            minWidth: 100,
            maxWidth: '10vw',
            filterProps: {
                icon: null,
            },
        }, {
            key: 'person',
            label: 'شخص',
            i18nLabel: '',
            filterable: true,
            type: LIST_COLUMN_TYPES.searchable,
            width: '10%',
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
        }, {
            key: 'discount_amount',
            label: 'تخفیف',
            sortable: true,
            filterable: true,
            type: LIST_COLUMN_TYPES.amount,
            width: '10%',
            labelType: LABEL_TYPES.price,
        }, {
            key: 'tax_amount',
            label: 'مالیات',
            filterable: true,
            sortable: true,
            type: LIST_COLUMN_TYPES.amount,
            width: '10%',
            labelType: LABEL_TYPES.price,
        }, {
            key: 'amount',
            label: 'مبلغ کل',
            sortable: true,
            filterable: true,
            type: LIST_COLUMN_TYPES.amount,
            width: 'auto',
            labelType: LABEL_TYPES.price,
        },

        ...!hiddenPayedAmount ? (
            [
                {
                    key: 'payed_amount',
                    label: 'پرداخت شده',
                    type: LIST_COLUMN_TYPES.amount,
                    width: 'auto',
                    filterable: true,
                    sortable: true,
                    labelType: LABEL_TYPES.amount,
                },
                {
                    sortable: true,
                    filterable: true,
                    filterOperator: 'eq',
                    filterProps: {
                        type: FILTER_DRAWER_ITEM_TYPES.dropdown,
                        icon: null,
                        items: [
                            { display: 'تسویه شده', value: 'true' },
                            { display: 'تسویه نشده', value: 'false' },
                        ],
                    },

                    key: 'is_cleared',
                    label: 'مانده',
                    format: (row) => row['payed_amount'] - row['amount'] ? row['payed_amount'] - row['amount'] : '',
                    type: LIST_COLUMN_TYPES.amount,
                    additionalComponent: (row) => !(row['payed_amount'] - row['amount']) ? (
                        <span style={{ position: 'absolute', top: '20%' }}>
                    <CheckCircleOutlineIcon
                        fontSize={'small'}
                        style={{ fill: '#33ba20' }}
                        color={'primary'}
                    />
                </span>
                    ) : null,
                    width: 'auto',
                    labelType: LABEL_TYPES.amount,
                },
            ]

        ) : [],
    ]
}


export const operatorsGenerator = (handleEditInvoice) => {
    return {
        delete: {
            onDeleteUrl: (row) => invoiceByIdURL(row.id),
            onMessage: () => '',
        },
        edit: {
            onClick: (row) => {
                if (row) {
                    handleEditInvoice(row)
                }
            },
        },
        pdf: {
            onUrl: row => invoiceByIdURL(row && row.id),
        },
    }

}