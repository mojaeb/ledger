import React, { useState } from 'react'
import { useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import GeneralListPage from '../components/shared/GeneralList'
import InvoiceDetailModal from '../components/modal/InvoiceDetailModal'
import { invoiceListColumnsGenerator } from '../components/invoice/listProps'
import { searchInvoiceURL } from '../utils/urls'

export default function OutstandingInvoicesPage() {
    const { direction } = useParams()
    return <OutstandingList key={direction} direction={direction} />
}

function OutstandingList({ direction }) {
    const { t } = useTranslation()
    const [selectedId, setSelectedId] = useState(null)
    const columns = invoiceListColumnsGenerator().map(column => {
        if (column.key !== 'is_cleared') return column
        return {
            ...column,
            key: 'balance',
            sortable: false,
            filterable: false,
            additionalComponent: undefined,
            format: row => Number(row.amount || 0) - Number(row.payed_amount || 0),
        }
    })
    return <>
        <GeneralListPage label={`outstanding-invoices.${direction}`}
            url={searchInvoiceURL()} columns={columns} hasPagination hasFilter isFilterBody
            optionalQueryParams={`custom_outstanding=${encodeURIComponent(direction)}`}
            onClickRow={row => setSelectedId(row.id)}
            onFormatFooterItems={state => ['invoiced', 'paid', 'balance'].map(key => ({
                key: t(`outstanding-invoices.${key}`),
                value: state.totals?.[key] || 0,
            }))}
        />
        {selectedId && <InvoiceDetailModal open id={selectedId} onClose={() => setSelectedId(null)} readOnly />}
    </>
}
