import React, { useRef, useState } from 'react'
import { PAYMENT_TYPE_CODE } from '../components/ReceiveAndPay/ReceiveAndPayReport.component'
import { getReceiveAndPayByIdURL, getReceiveAndPayURL } from '../utils/urls'
import { FILTER_OPERATORS } from '../utils/filterGenerator'
import useRedirect from '../utils/hooks/useRedirect'
import GeneralListPage from '../components/shared/GeneralList'
import generateReceiveAndPayListProps from '../commons/receiveAndPayListProps'
import PaymentDetailModal from '../components/modal/PaymentDetailModal'
import { PAYMENT_PAGE_TYPE } from './createPay.page'


export default function ReceiveReportPage() {
    const redirect = useRedirect()
    const listRef = useRef()
    const [selectedRowDetailModal, selectRowDetailModal] = useState(null)
    const openDetailModal = Boolean(selectedRowDetailModal)

    const handleCloseDetailModal = () => selectRowDetailModal(null)
    const handleOpenDetailModal = (row) => selectRowDetailModal(row)
    const handleDeleteFromDetailModal = () => listRef.current.onDelete(selectedRowDetailModal)
    const handleEdit = () => selectedRowDetailModal && redirect('create-receive?id=' + selectedRowDetailModal.id)
    const handleGetPdf = () => listRef.current.onPdfUrl(getReceiveAndPayByIdURL(selectedRowDetailModal && selectedRowDetailModal.id))


    return (
        <React.Fragment>
            <GeneralListPage
                ref={listRef}
                columns={generateReceiveAndPayListProps()}
                url={getReceiveAndPayURL()}
                hasPagination
                onDeleteSucceed={() => handleCloseDetailModal()}
                hasPdf
                optionalFilters={[
                    { fieldName: 'payment_type', value: PAYMENT_TYPE_CODE.receive, operator: FILTER_OPERATORS.eq }
                ]}
                operators={{
                    edit: {onRedirectUrl: (i) => 'create-receive?id=' + i.id},
                    delete: {
                        onDeleteUrl: i => getReceiveAndPayByIdURL(i.id),
                        onMessage: i => `شما قصد حذف دریافت '${i && i.description}' را دارید، آیا مطمئن هستید؟`,
                        onTitle: i => 'حذف دریافت'
                    },
                    pdf: { onUrl: row => getReceiveAndPayByIdURL(row && row.id), },
                }}

                onClickRow={handleOpenDetailModal}
                label={"receive-and-pay.list-of-receive"}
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
