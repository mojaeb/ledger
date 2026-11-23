import React, { useEffect, useRef, useState } from 'react'
import GeneralListPage from '../components/shared/GeneralList'
import { FILTER_TYPES } from '../utils/hooks/useFilter'
import { invoiceByIdURL, searchInvoiceURL } from '../utils/urls'
import { useDispatch, useSelector } from 'react-redux'
import useRedirect from '../utils/hooks/useRedirect'
import { setInvoiceAction } from '../services/actions/forms.action'
import { INVOICE_TYPES } from '../components/invoice/utils/enums'
import { invoiceListColumnsGenerator } from '../components/invoice/listProps'
import InvoiceDetailModal from '../components/modal/InvoiceDetailModal'


export const useRedirectEditInvoice = (url) => {
    const dispatch = useDispatch()
    const redirect = useRedirect()
    const invoiceId = useSelector(state => state.forms.page.saleInvoice.id)
    useEffect(() => {
        if (invoiceId) {
            redirect(url)
        }
    }, [invoiceId])
    const onRedirectToEditPage = (id) => dispatch(setInvoiceAction(id))
    return { onRedirectToEditPage }
}


export default function SaleInvoicesPage() {
    const { onRedirectToEditPage } = useRedirectEditInvoice('sale')
    const [openDetailModal, setDetailModal] = useState(null)
    const listRef = useRef()
    const cols = invoiceListColumnsGenerator()

    const operators = {
        delete: {
            onDeleteUrl: (row) => invoiceByIdURL(row.id),
            onMessage: (item) => `شما قصد حذف فاکتور ' ${item && item.description} ' را دارید، آیا مطمئن هستید؟`,
            onTitle: () => 'حذف فاکتور فروش',
        },
        detail: { onRedirect: (row) => 'detail/' + row['id'] },
        edit: {
            onClick: (row) => {
                row && onRedirectToEditPage(row.id)
            },
        },
        pdf: { onUrl: row => invoiceByIdURL(row && row.id) },
    }

    const optionalFilters = [
        {
            fieldName: 'invoice_type',
            value: INVOICE_TYPES.sale,
            operator: 'eq',
        },
    ]
    const handleAfterDelete = () => {
        listRef.current.onReload()
        setDetailModal(null)
    }

    return (
        <React.Fragment>
            <GeneralListPage
                hasPdf
                ref={listRef}
                label={'invoice.sales.list'}
                columns={cols}
                hasAddNewButton={true}
                hasPagination={true}
                onClickRow={(row) => setDetailModal({ id: row.id })}
                hasFilter={true}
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
                onEdit={(i) => onRedirectToEditPage(i.id)}
            />
        </React.Fragment>
    )
}
