import React, { useEffect } from 'react'
import {
    editSerializer,
    ReceiveAndPayHeader,
    ReceiveAndPayRecords,
    ReceivePayContainer,
    saveSerializer,
    useReceiveAndPayState,
} from './ReceivePay.page'
import useRouteName from '../utils/hooks/useRouteName'
import useReq from '../utils/services/journals/useReq'
import { createReceiveAndPayURL, getReceiveAndPayByIdURL } from '../utils/urls'
import useEnv from '../utils/useEnv'
import { PAYMENT_TYPE_CODE } from '../components/ReceiveAndPay/ReceiveAndPayReport.component'
import useGetQueryParams from '../utils/hooks/useGetQueryParams'
import useLoading from '../utils/hooks/useLoading'
import useRedirect from '../utils/hooks/useRedirect'
import { useSnackbar } from 'notistack'
import FooterPaper from '../components/shared/FooterPaper'
import { PAYMENT_PAGE_TYPE } from './createPay.page'

// {setDescription, setDatetime, setPerson, setArticle, setGridMode}


export const saveReceiveOrPayService = ({ state, req, bookId, paymentType, id, t, remainder, isModal }) => {
    //validation forms


    return new Promise((resolve, reject) => {
        const requiredFields = state.articles.find((a) => {
            return a.fields.find(f => {
                if (f.required && !f.data && (paymentType !== PAYMENT_PAGE_TYPE.receive && f.key !== 'chequeExtra')) {
                    return true
                } else {
                    return false
                }
            })
        })

        if (!state.description && !isModal)
            return reject({ message: 'descriptionEmpty' })
        else if (!state.person.extraAccount)
            return reject({ message: 'personIsEmpty' })
        else if (requiredFields)
            return reject({ message: 'requiredFieldsIsEmpty' })


        if (isModal) {
            return resolve(state)
        }
        req(id ? getReceiveAndPayByIdURL(id) : createReceiveAndPayURL, id ? 'PUT' : 'POST',
            saveSerializer(state, paymentType, bookId, id))
            .then(() => {
                resolve()
            })
            .catch(() => reject())//toast handled with "req" hook method
    })
}

export const handleGetById = (req, queryId, allStates, setStateCallback, handleErrorCallback) => {
    req(getReceiveAndPayByIdURL(queryId))
        .then(response => {
            const newState = editSerializer(allStates, response.data.data)
            setStateCallback(newState, response.data.data)
        })
        .catch(() => {
            handleErrorCallback()
        })
}


export default function CreateReceivePage({ isModal, onSave, open, description, person, state: initialState, datetime, totalAmount, paymentType }) {
    const { setRoute } = useRouteName()
    const [state, setState, allStates, setAllStates, resetState, initializeData] = useReceiveAndPayState(paymentType || 'receive', totalAmount)
    const { bookId, t } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const { loading, stopLoading, playLoading } = useLoading()
    const [req] = useReq()
    const redirect = useRedirect()
    const queryId = useGetQueryParams('id')
    useEffect(() => {
        if (queryId && !isModal) {
            playLoading()
            handleGetById(req, queryId, allStates, (s, response) => {
                initializeData(response, s)
                stopLoading()
            }, () => stopLoading())
        } else if (!isModal) {
            resetState()
        }

    }, [queryId])
    const handleSave = () => saveReceiveOrPayService({
        remainder: state.remainder,
        state,
        req,
        bookId,
        paymentType: paymentType ? (
            paymentType === PAYMENT_PAGE_TYPE.receive ? PAYMENT_TYPE_CODE.receive : PAYMENT_TYPE_CODE.pay
        ) : PAYMENT_TYPE_CODE.receive,
        id: queryId,
        isModal,
    })
        .then((res) => {
            if (isModal) {
                return onSave(res, state)
            }
            if (queryId)
                redirect('/panel/receive-and-pay/receives')
            else
                resetState()
        })
        .catch(err => {
            if (err && err.message)
                enqueueSnackbar(t(`receive-and-pay.validation-errors.${err.message}`), { variant: 'error' })
        })
    useEffect(() => {
        if (open && isModal) {
            setAllStates({
                ...state,
                ...initialState,
                person: { extraAccount: person, amount: totalAmount },
                description: description,
                datetime,
            })
        }
        if (!isModal) {
            setRoute({ route: 'receive-and-pay.create-receive', translation: true })
        }
    }, [open])
    return (

        <ReceivePayContainer isModal={isModal}>
            <ReceiveAndPayHeader
                isModal={isModal}
                description={state.description}
                onSetDescription={setState.setDescription}
                person={state.person}//person state object
                onSetPerson={setState.setPerson}
                datetime={state.datetime}
                onSetDatetime={setState.setDatetime}
                onSave={handleSave}
                onSelectPerson={p => setState.setPerson.extra(p)}
                isEditMode={Boolean(queryId)}
                receivedData={state.receivedData}
            />
            <ReceiveAndPayRecords
                loading={loading}
                pageType={paymentType ? paymentType : PAYMENT_PAGE_TYPE.receive}
                gridMode={state.gridMode}
                onDeleteArticle={setState.setArticle.remove}
                onAddArticle={setState.setArticle.add}
                articles={state.articles}
                onUpdateArticle={setState.setArticle.update}
            />
            <FooterPaper
                items={[
                    { key: 'مجموع', value: state.totalArticlesAmount },
                    ...(totalAmount || isModal) ? [
                        { key: 'مبلغ فاکتور', value: totalAmount },
                        { key: 'باقی مانده', value: (totalAmount - state.totalArticlesAmount) },
                    ] : [],
                ]}
            />
        </ReceivePayContainer>

    )
}