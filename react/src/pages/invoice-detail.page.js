import React from 'react'
import Layout from '../components/Layout.component'
import InvoiceDetail from '../components/InvoiceDetail'
import { useRedirectEditInvoice } from './sale-invoices.page'
import useRedirect from '../utils/hooks/useRedirect'

function InvoiceDetailPage({ match, hasTab, ...props }) {
    const redirect = useRedirect()
    const handleGoBack = () => {
        props.history.goBack()
    }
    const {onRedirectToEditPage} = useRedirectEditInvoice('/panel/invoice/sale');

    const handleEdit = (invoice) => {
        if (invoice.invoice_type === 1) {
            onRedirectToEditPage(match.params.id)
        } else {
            redirect()
        }
    }
    return (
        <Layout>
            <InvoiceDetail
                onEdit={handleEdit}
                onSuccessDelete={handleGoBack}
                id={match.params.id}
            />
        </Layout>
    )
}

export default InvoiceDetailPage