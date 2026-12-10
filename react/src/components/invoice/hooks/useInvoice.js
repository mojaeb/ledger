import { useEffect, useRef, useState } from 'react'
import useRouteName from '../../../utils/hooks/useRouteName'
import { useHistory, useLocation } from 'react-router-dom'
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
import { invoiceByIdURL, invoiceFormSettingsURL } from '../../../utils/urls'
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
    const { state: routeState } = useLocation()
    const { loading, stopLoading, playLoading } = useLoading()
    const [req] = useReq()
    const generalModalRef = useRef()
    const queryId = useGetQueryParams('id')
    const { bookId, t } = useEnv()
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
    const [invoiceSettings, setInvoiceSettings] = useState(null)
    useEffect(() => {
        let current = true
        setInvoiceSettings(null)
        req(invoiceFormSettingsURL(type)).then(({ data }) => {
            if (current) setInvoiceSettings(data.data)
        }).catch(() => {})
        return () => { current = false }
    }, [req, type])
    const { everyRecordFull, totalAmounts: lineTotal, totalTaxes, totalTaxesAmount, totalDiscount } = formMixins(form, invoiceSettings?.decimal_round_type)
    const additionalCharge = type === INVOICE_TYPES.purchase ? form.extraCostAmount :
        [INVOICE_TYPES.sale, INVOICE_TYPES.perSale].includes(type) ? form.shippingAmount : 0
    const totalAmounts = lineTotal + Math.round(Number(additionalCharge) || 0)
    const [unitPriceAnchorEl, setUnitPriceAnchorEl] = useState({ anchor: null, rowInfos: null })
    const priceLevelRequest = useRef(0)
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
    const loadProductPrice = async (productID, priceLevelID) => {
        const response = await req(`products/${productID}/prices`)
        return (response.data || []).find(price => String(price.price_level_id) === String(priceLevelID))
    }
    const applyPriceToRecord = (index, productID, priceLevelID) => {
        loadProductPrice(productID, priceLevelID).then(price => {
            if (!price) return
            setAllFormState(prevState => ({
                ...prevState,
                records: prevState.records.map((row, rowIndex) => rowIndex === index &&
                    row.product?.id === productID && String(prevState.priceLevelId) === String(priceLevelID)
                    ? {
                        ...row,
                        unitPrice: price.price,
                        bigUnitPrice: price.big_unit_price,
                        amount: row.unitType === UNIT_TYPES.bigUnit ? price.big_unit_price : price.price,
                    } : row),
            }))
        }).catch(() => {})
    }
    const handleChangeProductRecord = index => value => {
        changeProduct(index, value, setAllFormState)
        if (value && form.priceLevelId) applyPriceToRecord(index, value.id, form.priceLevelId)
    }
    const handlePriceLevelChange = async priceLevelID => {
        setForm.priceLevelId.set(priceLevelID || '')
        const requestID = ++priceLevelRequest.current
        if (!priceLevelID) {
            setAllFormState(prevState => ({
                ...prevState,
                records: prevState.records.map(row => row.product ? {
                    ...row,
                    unitPrice: row.product.unit_price || 0,
                    bigUnitPrice: row.product.big_unit_price || 0,
                    amount: row.unitType === UNIT_TYPES.bigUnit
                        ? (row.product.big_unit_price || 0) : (row.product.unit_price || 0),
                } : row),
            }))
            return
        }
        const productIDs = [...new Set(form.records.map(row => row.product?.id).filter(Boolean))]
        try {
            const prices = await Promise.all(productIDs.map(async productID => [
                productID,
                await loadProductPrice(productID, priceLevelID),
            ]))
            if (requestID !== priceLevelRequest.current) return
            const pricesByProduct = new Map(prices)
            setAllFormState(prevState => ({
                ...prevState,
                records: prevState.records.map(row => {
                    if (String(prevState.priceLevelId) !== String(priceLevelID) || !pricesByProduct.has(row.product?.id)) return row
                    const price = pricesByProduct.get(row.product.id)
                    const unitPrice = price?.price ?? row.product.unit_price ?? 0
                    const bigUnitPrice = price?.big_unit_price ?? row.product.big_unit_price ?? 0
                    return {
                        ...row,
                        unitPrice,
                        bigUnitPrice,
                        amount: row.unitType === UNIT_TYPES.bigUnit ? bigUnitPrice : unitPrice,
                    }
                }),
            }))
        } catch (error) {
            enqueueSnackbar(t('price-levels.load-prices-error'), { variant: 'error' })
        }
    }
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

    const handleSave = async (saveWithoutPayment = false, quickSale = false) => {
        playLoading()
        try {
            const checksCredit = [INVOICE_TYPES.sale, INVOICE_TYPES.perSale].includes(type) && form.person?.id &&
                (form.person.is_blacklisted || Number(form.person.credit_limit) > 0)
            const checksStock = [INVOICE_TYPES.sale, INVOICE_TYPES.returnPurchase].includes(type)
            const guardLines = form.records.filter(row => row.product).map(row => ({
                product_id: row.product.id,
                warehouse_id: form.warehouse?.id || 0,
                quantity: Number(row.quantity || 0) * (row.unitType === UNIT_TYPES.bigUnit
                    ? Number(row.product.unit_ratio || 1) : 1),
            }))
            if ((checksCredit || checksStock) && guardLines.length) {
                const guardResponse = await req(`invoice-guards/check?bookId=${bookId}`, 'post', {
                    person_id: form.person?.id || 0,
                    invoice_id: form.id || 0,
                    invoice_type: type,
                    amount: totalAmounts,
                    lines: guardLines,
                    stock_mode: 'warn',
                })
                const guard = guardResponse.data
                if (!guard.allowed) {
                    enqueueSnackbar(t(guard.blacklisted
                        ? 'invoice-guards.person-blacklisted'
                        : (checksCredit ? 'invoice-guards.credit-limit-blocked' : 'invoice-guards.stock-blocked')), { variant: 'error' })
                    return
                }
                if (guard.checked_credit && guard.credit?.warning) {
                    enqueueSnackbar(t('invoice-guards.credit-limit-warning'), { variant: 'warning' })
                }
                if (guard.stock?.some(item => item.decision?.warning)) {
                    enqueueSnackbar(t('invoice-guards.stock-warning'), { variant: 'warning' })
                }
            }
            await saveInvoice(
                req,
                form,
                { totalAmounts, bookId, type, quickSale },
                paymentType === PAYMENT_PAGE_TYPE.receive ? PAYMENT_TYPE_CODE.receive : PAYMENT_TYPE_CODE.pay,
                saveWithoutPayment,
            )
            if (form.context?.order_conversion) {
                history.replace('/panel/orders')
            } else if (form.context?.proforma_conversion) {
                history.replace('/panel/invoice/per-sales')
            } else if (form.id) {
                history.goBack()
            } else if (showTab) {
                onRemoveSelectedTab()
            } else {
                resetFormState()
            }
        } catch (error) {
            enqueueSnackbar(error.response?.data?.message || error.response?.data?.error || error.message, { variant: 'error' })
        } finally {
            stopLoading()
        }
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
    const handleQuickSale = () => {
        if (totalAmounts <= 0) {
            enqueueSnackbar(t('quick-sale.positive-total'), { variant: 'error' })
            return
        }
        return validationForm(form, totalAmounts, type, false)
            .then(() => handleSave(true, true))
            .catch(error => enqueueSnackbar(error.message, { variant: 'error' }))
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
        if (routeState?.invoiceDraft && String(routeState.invoiceDraft.book_id) === String(bookId) &&
            routeState.invoiceDraft.invoice_type === type && !queryId) {
            dispatch(setInvoiceAction(null))
            setAllFormState(previous => bindResponsesIntoState(previous, routeState.invoiceDraft))
            return
        }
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
        handleQuickSale,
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
        invoiceSettings,
        handleClosePayModal,
        totalTaxes,
        handleChangeRecordText,
        handlePriceLevelChange,
        handleChangeProductRecord,
        invoiceId,
        totalTaxesAmount,
        handleContinueWithNotEqual,
        handleOpenProductModal,
        handleCloseNotEqualPaymentAndInvoiceMoneyModal,
        notEqualPaymentAndInvoiceMoneyModal,
    }
}
