import React from 'react'
import GeneralListPage, { LABEL_TYPES, LIST_COLUMN_TYPES } from '../components/shared/GeneralList'
import {
    getAllProductAndServicesURL,
    getExtraAccountByTypeURL,
    getSaleAndPurchaseLedgerUrl,
    getWarehousesURL,
} from '../utils/urls'
import { FILTER_DRAWER_ITEM_TYPES } from '../components/shared/FilterDrawer'
import { INVOICE_TYPES } from '../components/invoice/utils/enums'


/**
 *
 amount: 109000000
 amount_after: 100000000
 amount_before: 100000000
 amount_discount: 0
 amount_tax: 9000000
 big_unit_id: 0
 big_unit_name: ""
 big_unit_price: 0
 big_unit_quantity: 0
 contact_name: ""
 contact_phone: ""
 datetime: "2020-09-06T08:51:00Z"
 description: "فروش اقلام فاکتور به کایزن"
 invoice_id: 55
 invoice_type: 1
 is_cleared: true
 payed_amount: 109695000
 person_code: 1000011
 person_name: "شرکت کایزن"
 product_id: 41
 product_name: "گوشی سامسونگ A12"
 quantity: 1
 ref_number: ""
 unit_id: 0
 unit_name: ""
 unit_price: 100000000
 unit_quantity: 1
 unit_ratio: 0
 warehouse_id: 0
 warehouse_name: ""
 * @param props
 * @returns {JSX.Element}
 * @constructor
 */


const matchInvoiceType = (type) => {
    switch (type) {
        case INVOICE_TYPES.sale:
            return 'فروش'
        case INVOICE_TYPES.perSale:
            return 'پیش فاکتور'
        case INVOICE_TYPES.returnSale:
            return 'برگشت از فروش'
        case INVOICE_TYPES.purchase:
            return 'خرید'
        case INVOICE_TYPES.returnPurchase:
            return 'برگشت از خرید'
        default:
            return ''
    }
}


const getColumns = function() {
    return [

        {
            key: 'invoice_id',
            label: 'شناسه فاکتور',
            type: LIST_COLUMN_TYPES.text,
            to: i => `/panel/invoice/detail/${i.invoice_id}`,
            width: '8%',
        },
        {
            key: 'datetime',
            label: 'تاریخ',
            type: LIST_COLUMN_TYPES.datetime,
            labelType: LABEL_TYPES.datetime,
            width: '8%',
        },
        {
            hidden: true,
            label: "از تاریخ",
            key: "from_date",
            type: LIST_COLUMN_TYPES.date,
            filterable: true,
        },
        {
            hidden: true,
            key: "to_date",
            label: "تا تاریخ",
            type: LIST_COLUMN_TYPES.date,
            filterable: true,
        },
        {
            key: 'invoice_type',
            label: 'نوع',
            type: LIST_COLUMN_TYPES.text,
            labelType: LABEL_TYPES.text,
            format: (row, key) => matchInvoiceType(row[key]),
            width: '10%',
            filterProps: {
                type: FILTER_DRAWER_ITEM_TYPES.dropdown,
                icon: null,
                items: [
                    { display: 'فروش', value: INVOICE_TYPES.sale },
                    { display: 'برگشت از فروش', value: INVOICE_TYPES.returnSale },
                    { display: 'پیش فاکتور', value: INVOICE_TYPES.perSale },
                    { display: 'خرید', value: INVOICE_TYPES.purchase },
                    { display: 'برگشت از خرید', value: INVOICE_TYPES.returnPurchase },
                ],
            },
        },
        {
            key: 'product_name',
            label: 'کالا',
            width: '10%',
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
            key: 'person_name',
            label: 'شخص',
            filterable: true,
            type: LIST_COLUMN_TYPES.searchable,
            formatFilter: i => i.metaProperties.id,
            onFormatLabel: i => i && i.metaProperties.name,
            filterKey: 'person_id',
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
            key: 'warehouse_name',
            label: 'انبار',
            type: LIST_COLUMN_TYPES.searchable,
            formatFilter: i => i.metaProperties.id,
            onFormatLabel: i => i && i.metaProperties.name,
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
        },
        {
            key: 'description',
            label: 'شرح',
            filterable: true,
            type: LIST_COLUMN_TYPES.text,
            labelType: "text",
            minWidth: 100,
            maxWidth: '10vw',
        },
        {
            key: 'quantity',
            label: 'تعداد',
            format: (row) => `${row['big_unit_quantity'] || row['unit_quantity']} ${row['big_unit_quantity']  ? row['big_unit_name'] : row['unit_name']}` },
        {
            key: 'unit_price',
            label: 'مبلغ واحد',
            format: (row) => row.unit_quantity ?  row['unit_price'] : row['big_unit_price'],
            type: LIST_COLUMN_TYPES.amount,
            labelType: LABEL_TYPES.amount,
        },
        {
            key: 'amount_discount',
            label: 'تخفیف',
            format: row => row['amount_discount'] || "0" ,
            type: LIST_COLUMN_TYPES.amount,
            labelType: 'amount',
        },
        {
            key: 'amount_tax',
            label: 'مالیات',
            labelType: 'amount',
            type: LIST_COLUMN_TYPES.amount
        },
        {
            key: 'amount',
            label: 'مبلغ',
            type: LIST_COLUMN_TYPES.amount,
            labelType: LABEL_TYPES.amount,
        },
    ]
}


function SaleAndPurchaseLedgerPage() {
    return (
        <GeneralListPage
            columns={getColumns()}
            hasPagination
            url={getSaleAndPurchaseLedgerUrl}
            label={'sale-and-purchase-ledger'}
            operators={null}
            isFilterBody={false}
        />
    )
}

export default SaleAndPurchaseLedgerPage