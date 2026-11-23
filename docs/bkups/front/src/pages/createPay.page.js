import React, { useEffect } from 'react'
import {
    ReceiveAndPayFooter,
    ReceiveAndPayHeader,
    ReceiveAndPayRecords,
    ReceivePayContainer,
    useReceiveAndPayState,
} from './ReceivePay.page'
import useRouteName from '../utils/hooks/useRouteName'
import { PAYMENT_TYPE_CODE } from '../components/ReceiveAndPay/ReceiveAndPayReport.component'
import { handleGetById, saveReceiveOrPayService } from './createReceive.page'
import useEnv from '../utils/useEnv'
import useReq from '../utils/services/journals/useReq'
import { useSnackbar } from 'notistack'
import useLoading from '../utils/hooks/useLoading'
import useRedirect from '../utils/hooks/useRedirect'
import useGetQueryParams from '../utils/hooks/useGetQueryParams'


export const  PAYMENT_PAGE_TYPE = {
    receive: "receive",
    pay: "pay"
}

export default function CreatePayPage() {
    useRouteName({route: "receive-and-pay.create-pay", translation: true})
    const [state, setState, allStates, _setAllStates, resetState, initializeData] = useReceiveAndPayState("pay")
    const {bookId, t} = useEnv()
    const {enqueueSnackbar} = useSnackbar()
    const {loading, stopLoading, playLoading} = useLoading()
    const [req] = useReq()
    const redirect = useRedirect()
    const queryId = useGetQueryParams('id')
    useEffect(() => {
        if (queryId) {
            playLoading()
            handleGetById(req, queryId, allStates, (s, response) => {
                initializeData(response, s)
                stopLoading()
            }, () => stopLoading())
        } else {
            resetState()
        }

    },[queryId])
    const handleSave = () => saveReceiveOrPayService({
        remainder: state.remainder,
        state,
        req,
        bookId,
        paymentType: PAYMENT_TYPE_CODE.pay,
        id: queryId,
    })
        .then(() => {
            if (queryId)
                redirect("/panel/receive-and-pay/pays")
            else
                resetState()
        })
        .catch(err => {
            if (err && err.message)
                enqueueSnackbar(t(`receive-and-pay.validation-errors.${err.message}`), {variant: 'error'})
        })
    return (

        <ReceivePayContainer>
            <ReceiveAndPayHeader
                description={state.description}
                onSetDescription={setState.setDescription}
                person={state.person}//person state object
                onSetPerson={setState.setPerson}
                datetime={state.datetime}
                onSetDatetime={setState.setDatetime}
                onSave={handleSave}
                onSelectPerson={p =>setState.setPerson.extra(p)}
                isEditMode={Boolean(queryId)}
                receivedData={state.receivedData}
            />
            <ReceiveAndPayRecords
                loading={loading}
                pageType={PAYMENT_PAGE_TYPE.pay}
                gridMode={state.gridMode}
                onDeleteArticle={setState.setArticle.remove}
                onAddArticle={setState.setArticle.add}
                articles={state.articles}
                onUpdateArticle={setState.setArticle.update}
            />
            <ReceiveAndPayFooter
                totalArticlesAmount={state.totalArticlesAmount}
                remainder={state.remainder}
            />
        </ReceivePayContainer>

    )
}