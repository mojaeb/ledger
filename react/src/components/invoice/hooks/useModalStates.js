import { useState } from 'react'

const useModalStates = () => {
    const [payModalStatus, setPayModalStatus] = useState(false)
    const [paymentQuestionModal, setPaymentQuestionModal] = useState(false)
    const [notEqualPaymentAndInvoiceMoneyModal, setNotEqualPaymentAndInvoiceMoneyModal] = useState(false)


    const handleOpenNotEqualPaymentAndInvoiceMoneyModal = () => setNotEqualPaymentAndInvoiceMoneyModal(true)
    const handleCloseNotEqualPaymentAndInvoiceMoneyModal = () => setNotEqualPaymentAndInvoiceMoneyModal(false)



    const handleOpenPaymentQuestionModal = () => setPaymentQuestionModal(true)
    const handleClosePaymentQuestionModal = () => setPaymentQuestionModal(false)
    const handleOpenPayModal = () => setPayModalStatus(true)
    const handleClosePayModal = () => setPayModalStatus(false)
    return {
        paymentQuestionModal,
        payModalStatus,
        handleClosePaymentQuestionModal,
        handleOpenPaymentQuestionModal,
        handleOpenPayModal,
        handleClosePayModal,
        notEqualPaymentAndInvoiceMoneyModal,
        handleCloseNotEqualPaymentAndInvoiceMoneyModal,
        handleOpenNotEqualPaymentAndInvoiceMoneyModal,
    }
}

export default useModalStates