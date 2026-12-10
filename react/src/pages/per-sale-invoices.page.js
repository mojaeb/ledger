import { invoiceListColumnsGenerator } from '../components/invoice/listProps'
import { invoiceByIdURL, searchInvoiceURL } from '../utils/urls'
import { INVOICE_TYPES } from '../components/invoice/utils/enums'
import GeneralListPage from '../components/shared/GeneralList'
import { FILTER_TYPES } from '../utils/hooks/useFilter'
import React, { useRef, useState } from 'react'
import useRedirect from '../utils/hooks/useRedirect'
import InvoiceDetailModal from '../components/modal/InvoiceDetailModal'
import { Button } from '@mui/material'
import { useHistory } from 'react-router-dom'
import { useTranslation } from 'react-i18next'


export default function PerSaleInvoicesPage() {
    let cols = invoiceListColumnsGenerator(true)
    const redirect = useRedirect()
    const history = useHistory()
    const { t } = useTranslation()
    const [openDetailModal, setDetailModal] = useState(null)
    const listRef = useRef()
    const handleAfterDelete = () => {
        listRef.current.onReload()
        setDetailModal(null)
    }
    const convert = source => {
        const draft = {
            ...source,
            id: undefined,
            invoice_type: INVOICE_TYPES.sale,
            date_time: new Date().toISOString(),
            payment: null,
            lines: source.lines.map(line => ({ ...line, id: undefined })),
            proforma_conversion: { invoice_id: source.id, version: source.version },
        }
        setDetailModal(null)
        history.push('/panel/invoice/sale', { invoiceDraft: draft })
    }
    const operators = {
        delete: {
            onDeleteUrl: (row) => invoiceByIdURL(row.id),
            onMessage: (item) => `شما قصد حذف فاکتور ' ${item && item.description} ' را دارید، آیا مطمئن هستید؟`,
            onTitle: () => 'حذف پیش فاکتور'
        },
        edit: {
            onRedirectUrl: ({ id }) => "per-sale?id=" + id
        },
        detail: { onRedirect: (row) => 'detail/' + row['id'] },
        pdf: {
            onUrl: row => invoiceByIdURL(row && row.id),
        },
    }
    const optionalFilters = [
        {
            fieldName: 'invoice_type',
            value: INVOICE_TYPES.perSale,
            operator: 'eq'
        }
    ]


    return (
        <React.Fragment>
            <GeneralListPage
                label={'invoice.sales.pre-sales-list'}
                routeName={'invoice.sales.list'}
                hasPdf
                ref={listRef}
                columns={cols}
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
                actions={source => source.invoice_type === INVOICE_TYPES.perSale &&
                    <Button color="inherit" variant="contained" size="small" onClick={() => convert(source)}>{t('orders.convert')}</Button>}
            />
        </React.Fragment>
    )
}
