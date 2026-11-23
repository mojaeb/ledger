import { useEffect, useRef, useState } from 'react'
import useRouteName from '../../../utils/hooks/useRouteName'
import { useHistory } from 'react-router-dom'
import useLoading from '../../../utils/hooks/useLoading'
import useReq from '../../../utils/services/journals/useReq'
import useGetQueryParams from '../../../utils/hooks/useGetQueryParams'
import useEnv from '../../../utils/useEnv'
import useModalStates from './useModalStates'
import { useDispatch, useSelector } from 'react-redux'
import { useSnackbar } from 'notistack'
import useFormState from '../../../utils/hooks/useFormState'
import useSaleInvoiceTabState from './useSaleInvoiceTabState'
import { INITIAL_FORM_STATE, RECORD_MODEL } from '../commons/initialProps'
import { formMixins } from '../commons/formMixins'
import bindResponsesIntoState from '../commons/bindResponseIntoState'
import { invoiceByIdURL } from '../../../utils/urls'
import { setInvoiceAction } from '../../../services/actions/forms.action'
import validationForm, { ERROR_TYPES } from '../commons/validationForm'
import { PAYMENT_TYPE_CODE } from '../../ReceiveAndPay/ReceiveAndPayReport.component'
import { PAYMENT_PAGE_TYPE } from '../../../pages/createPay.page'
import amountToPercentDiscount from '../commons/discountToPercent'
import { saveInvoice } from '../commons/saveInvoice'
import { generateUnitInfos } from '../commons/generateUnitInfos'
import { INVOICE_TYPES, UNIT_TYPES } from '../utils/enums'
import changeProduct from '../commons/changeProduct'
import { EXTRA_ACCOUNT_TYPES } from '../../../utils/enums'

const INITIAL_PERCENT_MODAL_STATE = {
    anchorEl: null,
    context: {
        row: null,
        index: null,
        percent: null,
    },
}


export default function useInvoice({ type, paymentType, showTab, label }) {
    useRouteName({ route: label, translation: true })
    const history = useHistory()
    const { loading, stopLoading, playLoading } = useLoading()
    const [req] = useReq()
    const generalModalRef = useRef()
    const queryId = useGetQueryParams('id')
    const { bookId } = useEnv()
    const {
        paymentQuestionModal,
        payModalStatus,
        handleClosePaymentQuestionModal,
        handleOpenPaymentQuestionModal,
        handleOpenPayModal,
        handleClosePayModal,
        handleCloseNotEqualPaymentAndInvoiceMoneyModal,
        handleOpenNotEqualPaymentAndInvoiceMoneyModal,
        notEqualPaymentAndInvoiceMoneyModal,
    } = useModalStates()
    const { enqueueSnackbar } = useSnackbar()
    const invoiceId = useSelector(state => state.forms.page.saleInvoice.id)
    const [form, setForm, resetFormState, setAllFormState, resetOtherThan] = useFormState(INITIAL_FORM_STATE)
    const { tabs, onAddTab, onRemoveTab, onSelectTab, onRemoveSelectedTab } = useSaleInvoiceTabState({
        state: form,
        setState: setAllFormState,
        initialState: INITIAL_FORM_STATE,
        reset: resetFormState,
        resetOtherThan,
    }, { resetOtherThan: 'warehouse' })
    const dispatch = useDispatch()
    const { everyRecordFull, totalAmounts, totalTaxes, totalTaxesAmount, totalDiscount } = formMixins(form)
    const [unitPriceAnchorEl, setUnitPriceAnchorEl] = useState({ anchor: null, rowInfos: null })
    const [percentModal, setPercentModal] = useState(INITIAL_PERCENT_MODAL_STATE)
    const [searchMenu, setSearchMenu] = useState(null)
    const openUnitPriceMenu = Boolean(unitPriceAnchorEl.anchor)
    const openPercentModal = Boolean(percentModal.anchorEl)
    const openSearchMenu = Boolean(searchMenu)
    const handleOpenSearchMenu = selectedItem => setSearchMenu(selectedItem)
    const handleCloseSearchMenu = () => setSearchMenu(null)
    const handleCloseUnitPriceMenu = () => setUnitPriceAnchorEl({ ...unitPriceAnchorEl, anchor: null })
    const handleOpenUnitPriceMenu = d => setUnitPriceAnchorEl({ ...unitPriceAnchorEl, ...d })
    const handleClosePercentModal = () => setPercentModal({ ...percentModal, anchorEl: null })
    const handleOpenPercentModal = (r, index, price) => (e) => setPercentModal({
        ...percentModal,
        anchorEl: e.target,
        context: { row: r, index, price },
    })
    const handleChangePercentOfModal = ({ target }) => setPercentModal({
        ...percentModal,
        context: { ...percentModal.context, percent: target.value },
    })
    const handleChangeRecordText = (index, key) => (text) => {
        if (form.records[index].product && text && text >= 0) {
            setForm.records.edit(index, key, text)
        }
    }
    const handleSelectInFilterDrawer = (v) => {
        if (searchMenu) {
            handleChangeProductRecord(searchMenu.index)(v)
        }
    }
    const onSelectUnitMenu = (unit) => () => {
        // setForm.records.edit(unitPriceAnchorEl.rowInfos.index, 'unitType', unit)
        setAllFormState(prevState => {
            const records = prevState.records.map((r, i) => {
                if (unitPriceAnchorEl.rowInfos.index === i) {
                    return {
                        ...r,
                        unitType: unit,
                        amount: unit === UNIT_TYPES.bigUnit ? r.bigUnitPrice : r.unitPrice,
                    }
                }
                return r
            })
            return { ...prevState, records }
        })
        handleCloseUnitPriceMenu()
    }
    const { productUnitName, productBigUnitName, unitRatio, selectedUnitType } = generateUnitInfos(unitPriceAnchorEl, form)
    const handleChangeProductRecord = (index) => value => changeProduct(index, value, setAllFormState)
    const handleChangeQuantity = (index, key) => (quantity) => {
        handleChangeRecordText(index, key)(quantity)
    }
    const handleChangeDiscount = (index) => (discount) => {
        const amount = parseInt(form.records[index]['amount']) || 0
        const quantity = parseInt(form.records[index]['quantity'])
        if (discount <= (amount * quantity) && discount > 0) {
            handleChangeRecordText(index, 'discount')(discount)
        } else {
            setForm.records.edit(index, 'discount', 0)
        }
    }

    const handleChangeDiscountWithPercent = () => {
        const amount = parseInt(percentModal.context.row.amount) || 0
        const quantity = parseInt(percentModal.context.row.quantity) || 0
        const percent = parseInt(percentModal.context.percent) || 0
        const percentOfDiscount = amountToPercentDiscount({ amount, quantity, percent })
        handleChangeRecordText(percentModal.context.index, 'discount')(percentOfDiscount)
        handleClosePercentModal()
    }

    const handleSave = (saveWithoutPayment = false) => {
        playLoading()
        saveInvoice(
            req,
            form,
            { totalAmounts, bookId, type },
            paymentType === PAYMENT_PAGE_TYPE.receive ? (
                PAYMENT_TYPE_CODE.receive
            ) : PAYMENT_TYPE_CODE.pay,
            saveWithoutPayment,
        )
            .then(() => {
                if (form.id) {
                    history.goBack()
                } else {
                    if (showTab) {
                        stopLoading()
                        onRemoveSelectedTab()
                    } else {
                        stopLoading()
                        resetFormState()
                    }
                }

            })
            .catch(stopLoading)
    }
    const handleValidation = () => {
        validationForm(form, totalAmounts, type)
            .then(() => handleSave(type === INVOICE_TYPES.perSale))
            .catch(e => {
                if (e.type && e.type === ERROR_TYPES.notEqualPaymentAndInvoiceMoney) {
                    return handleOpenNotEqualPaymentAndInvoiceMoneyModal()
                }
                if (e.type && e.type === ERROR_TYPES.notFoundPayment) {
                    return handleOpenPaymentQuestionModal()
                } else {
                    enqueueSnackbar(e.message, { variant: 'error' })
                }
            })
    }
    const handleSavePayment = (payment, paymentState) => {
        setAllFormState(prevState => {
            handleClosePayModal()
            return {
                ...prevState,
                payment,
                paymentAmount: paymentState.totalArticlesAmount
            }
        })
    }
    const handleContinuePaymentAndSave = () => {
        handleSave(true)
        handleClosePaymentQuestionModal()
    }
    const handleAddRecord = () => setForm.records.add(RECORD_MODEL)

    const handleContinueWithNotEqual = () => {
        handleSave()
        handleCloseNotEqualPaymentAndInvoiceMoneyModal()
    }
    const handleOpenWarehouseModal = () => generalModalRef.current.onOpenWarehouse(setForm.warehouse.set)

    const handleOpenProductModal = (index) => generalModalRef.current.onOpenProduct(handleChangeProductRecord, {index})
    const handleOpenPersonModal = () => {
        generalModalRef.current.onOpenExtraAccount(
            setForm.person.set,
            { defaultType: EXTRA_ACCOUNT_TYPES.person },
        )
    }
    const onClearPayment = () => {
        setForm.payment.set(null)
    }


    // get invoice by id
    ////////////////////
    useEffect(() => {
        if (invoiceId || queryId) {
            playLoading()
            let id = invoiceId || queryId
            if (invoiceId) {
                dispatch(setInvoiceAction(null))
            }
            req(invoiceByIdURL(id))
                .then(res => {
                    setAllFormState((prevState) => {
                        const i = res.data.data
                        stopLoading()
                        return bindResponsesIntoState(prevState, i)
                    })
                })
                .catch(() => stopLoading())
        }
    }, [])


    return {
        handleChangeDiscountWithPercent,
        handleChangeDiscount,
        openUnitPriceMenu,
        openPercentModal,
        openSearchMenu,
        tabs,
        onAddTab,
        paymentQuestionModal,
        payModalStatus,
        handleOpenPayModal,
        onRemoveTab,
        onSelectTab,
        handleOpenSearchMenu,
        handleCloseSearchMenu,
        handleOpenUnitPriceMenu,
        handleOpenPercentModal,
        handleChangePercentOfModal,
        handleSelectInFilterDrawer,
        handleChangeQuantity,
        onSelectUnitMenu,
        productUnitName,
        productBigUnitName,
        unitRatio,
        loading,
        totalDiscount,
        selectedUnitType,
        handleValidation,
        handleOpenPersonModal,
        handleOpenWarehouseModal,
        generalModalRef,
        handleAddRecord,
        handleContinuePaymentAndSave,
        handleSavePayment,
        everyRecordFull,
        queryId,
        playLoading,
        onClearPayment,
        stopLoading,
        form,
        setForm,
        percentModal,
        handleClosePercentModal,
        handleCloseUnitPriceMenu,
        handleClosePaymentQuestionModal,
        unitPriceAnchorEl,
        totalAmounts,
        handleClosePayModal,
        totalTaxes,
        handleChangeRecordText,
        handleChangeProductRecord,
        invoiceId,
        totalTaxesAmount,
        handleContinueWithNotEqual,
        handleOpenProductModal,
        handleCloseNotEqualPaymentAndInvoiceMoneyModal,
        notEqualPaymentAndInvoiceMoneyModal,
    }
}