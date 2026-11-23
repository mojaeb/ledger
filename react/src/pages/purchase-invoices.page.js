import React, { useRef, useState } from 'react'
import GeneralListPage from '../components/shared/GeneralList'
import { FILTER_TYPES } from '../utils/hooks/useFilter'
import { invoiceByIdURL, searchInvoiceURL } from '../utils/urls'
import { INVOICE_TYPES } from '../components/invoice/utils/enums'
import { invoiceListColumnsGenerator } from '../components/invoice/listProps'
import useRedirect from '../utils/hooks/useRedirect'
import InvoiceDetailModal from '../components/modal/InvoiceDetailModal'


export default function PurchaseInvoicesPage() {
    const cols = invoiceListColumnsGenerator()
    const [openDetailModal, setDetailModal] = useState(null)
    const listRef = useRef()

    const redirect = useRedirect()
    const operators = {
        delete: {
            onDeleteUrl: (row) => invoiceByIdURL(row.id),
            onMessage: (item) => `شما قصد حذف فاکتور ' ${item && item.description} ' را دارید، آیا مطمئن هستید؟`,
            onTitle: () => 'حذف فاکتور خرید'
        },
        edit: {
            onRedirectUrl: ({ id }) => "purchase?id=" + id
        },
        detail: { onRedirect: (row) => 'detail/' + row['id'] },
        // pdf: {
        //     onUrl: row => invoiceByIdURL(row && row.id),
        // },
    }
    const optionalFilters = [
        {
            fieldName: 'invoice_type',
            value: INVOICE_TYPES.purchase,
            operator: 'eq'
        }
    ]

    const handleAfterDelete = () => {
        listRef.current.onReload()
        setDetailModal(null)
    }

    return (
        <React.Fragment>
            <GeneralListPage
                ref={listRef}
                label={"invoice.purchase.list"}
                routeName={'invoice.sales.list'}
                columns={cols}
                hasPdf
                hasAddNewButton={true}
                hasPagination={true}
                hasFilter={true}
                onClickRow={i => setDetailModal({ id: i.id })}
                url={searchInvoiceURL()}
                filterType={FILTER_TYPES.body}
                operators={operators}
                optionalFilters={optionalFilters}
            />
            <InvoiceDetailModal
                onClose={() => setDetailModal(null)}
                open={Boolean(openDetailModal)}
                id={openDetailModal && openDetailModal.id}
                onDeleteSuccess={handleAfterDelete}
                onEdit={(i) => redirect(operators.edit.onRedirectUrl(i))}
            />
        </React.Fragment>
    )
}