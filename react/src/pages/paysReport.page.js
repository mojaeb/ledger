import GeneralListPage from '../components/shared/GeneralList'
import generateReceiveAndPayListProps from '../commons/receiveAndPayListProps'
import { getReceiveAndPayByIdURL, getReceiveAndPayURL } from '../utils/urls'
import { PAYMENT_TYPE_CODE } from '../components/ReceiveAndPay/ReceiveAndPayReport.component'
import { FILTER_OPERATORS } from '../utils/filterGenerator'
import React, { useRef, useState } from 'react'
import useRedirect from '../utils/hooks/useRedirect'
import { PAYMENT_PAGE_TYPE } from './createPay.page'
import PaymentDetailModal from '../components/modal/PaymentDetailModal'

export default function PayReportPage() {
    const redirect = useRedirect()
    const listRef = useRef()
    const [selectedRowDetailModal, selectRowDetailModal] = useState(null)
    const openDetailModal = Boolean(selectedRowDetailModal)

    const handleCloseDetailModal = () => selectRowDetailModal(null)
    const handleOpenDetailModal = (row) => selectRowDetailModal(row)
    const handleDeleteFromDetailModal = () => listRef.current.onDelete(selectedRowDetailModal)
    const handleEdit = () => selectedRowDetailModal && redirect('create-pay?id=' + selectedRowDetailModal.id)
    const handleGetPdf = () => listRef.current.onPdfUrl(getReceiveAndPayByIdURL(selectedRowDetailModal && selectedRowDetailModal.id))

    return (
        <React.Fragment>
            <GeneralListPage
                columns={generateReceiveAndPayListProps()}
                url={getReceiveAndPayURL()}
                hasPagination
                hasPdf
                ref={listRef}
                optionalFilters={[
                    { fieldName: 'payment_type', value: PAYMENT_TYPE_CODE.pay, operator: FILTER_OPERATORS.eq }
                ]}
                operators={{
                    edit: {onRedirectUrl: (i) => 'create-pay?id=' + i.id},
                    delete: {
                        onDeleteUrl: i => getReceiveAndPayByIdURL(i.id),
                        onMessage: i => `شما قصد حذف پرداخت '${i && i.description}' را دارید، آیا مطمئن هستید؟`,
                        onTitle: i => 'حذف پرداخت'
                    },
                    pdf: { onUrl: row => getReceiveAndPayByIdURL(row && row.id), },
                }}
                onClickRow={handleOpenDetailModal}
                label={"receive-and-pay.list-of-pay"}
            />
            <PaymentDetailModal
                open={openDetailModal}
                id={selectedRowDetailModal && selectedRowDetailModal.id}
                onClose={handleCloseDetailModal}
                type={PAYMENT_PAGE_TYPE.receive}
                onDelete={handleDeleteFromDetailModal}
                onPdf={handleGetPdf}
                onEdit={handleEdit}
                // loading={listRef && listRef.current && listRef.current.loading}
            />
        </React.Fragment>
    )
}
