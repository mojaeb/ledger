import React, { useRef, useState } from 'react'
import { getChequesURL } from '../utils/urls'
import { useTranslation } from 'react-i18next'
import GeneralListPage from '../components/shared/GeneralList'
import {
    ChequeModalsProvider,
    generateChequeColumnList,
    generateOperators,
    INITIAL_SELECTED_STATE,
    RECEIVE_AND_PAY_TYPES,
    useChequeBatchSelection,
} from './ChequeList'


export default function ReceiveChequeListPage() {
    const listRef = useRef()
    const modalsRef = useRef()
    const { t } = useTranslation()
    const [selectedRow, setSelectedRow] = useState(null)
    const [selectedCheque, setSelectedCheque] = useState(INITIAL_SELECTED_STATE)
    const { selectionColumn, headerStartAdornment } = useChequeBatchSelection(() => listRef.current && listRef.current.onReload())
    const handleSelectChequeWhenOpenMenu = (row) => setSelectedRow(row)
    const handleClickMenu = (type) => () => {
        setSelectedCheque({ ...selectedRow })
        modalsRef.current.openModal(type)
    }
    return (
        <ChequeModalsProvider
            ref={modalsRef}
            isPayable={true}
            selectedCheque={selectedCheque}
            onReloadList={() => listRef && listRef.current.onReload()}
        >
            <GeneralListPage
                ref={listRef}
                columns={[selectionColumn, ...generateChequeColumnList(t, { isReceive: false })]}
                headerStartAdornment={headerStartAdornment}
                onOpenMenu={handleSelectChequeWhenOpenMenu}
                url={getChequesURL(RECEIVE_AND_PAY_TYPES.pay)}
                optionalFilters={[{ fieldName: 'cheque_type', value: RECEIVE_AND_PAY_TYPES.pay, operator: 'eq' }]}
                label={'receive-and-pay.pay-cheque-list'}
                hasPagination={true}
                operators={generateOperators(t, handleClickMenu, {
                    chequeStatus: selectedRow && selectedRow['cheque_status'],
                    isReceive: false
                })}
            />
        </ChequeModalsProvider>

    )
}
