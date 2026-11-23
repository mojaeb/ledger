import { useState } from 'react'
import { UNIT_TYPES } from '../utils/enums'
import { generateUnitInfos } from '../commons/generateUnitInfos'
import changeProduct from '../commons/changeProduct'
import discountToPercent from '../commons/discountToPercent'


const INITIAL_PERCENT_MODAL_STATE = {
    anchorEl: null,
    context: {
        row: null,
        index: null,
        percent: null,
    },
}

export default function useRecordPopovers(form, setForm, setAllFormState){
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
        setForm.records.edit(unitPriceAnchorEl.rowInfos.index, 'unitType', unit)
        setAllFormState(prevState => {
            const records = prevState.records.map((r, i) => {
                if (unitPriceAnchorEl.rowInfos.index === i) {
                    return {
                        ...r,
                        amount: unit === UNIT_TYPES.bigUnit ? r.bigUnitPrice : r.unitPrice,
                    }
                }
                return r
            })
            return { ...prevState, records }
        })
        handleCloseUnitPriceMenu()
    }

    const {
        productUnitName,
        productBigUnitName,
        unitRatio,
        selectedUnitType,
    } = generateUnitInfos(unitPriceAnchorEl, form)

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
        const percentOfDiscount = discountToPercent({ amount, quantity, percent })
        handleChangeRecordText(percentModal.context.index, 'discount')(percentOfDiscount)
        handleClosePercentModal()
    }


    return {
        unitPriceAnchorEl,
        openUnitPriceMenu,
        handleCloseUnitPriceMenu,
        handleOpenUnitPriceMenu,
        percentModal,
        openPercentModal,
        handleClosePercentModal,
        handleOpenPercentModal,
        handleChangePercentOfModal,
        searchMenu,
        openSearchMenu,
        handleOpenSearchMenu,
        handleCloseSearchMenu,
        handleChangeRecordText,
        handleChangeDiscount,
        handleChangeQuantity,
        handleChangeDiscountWithPercent,
        productUnitName,
        productBigUnitName,
        unitRatio,
        selectedUnitType,
        handleSelectInFilterDrawer,
        onSelectUnitMenu,
        handleChangeProductRecord
    }
}
