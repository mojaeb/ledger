import React, { forwardRef, useEffect, useImperativeHandle, useState } from 'react'
import Dialog from '@mui/material/Dialog'
import TextField from '@mui/material/TextField'
import { Button } from '@mui/material'
import CreateExtraAccountDialog from '../modal/createExtraAccount'
import { EXTRA_ACCOUNT_TYPES } from '../../utils/enums'
import { CreateWarehouse } from '../../pages/productWarehouse.page'
import CreateAndUpdateProduct from '../../pages/create-and-update-product'



const INITIAL_MODAL_STATE = {
    handler: null,
    props: null
}



const useModalStates = () => {
    const [extraAccount, setExtraAccount] = useState(INITIAL_MODAL_STATE)
    const [warehouse, setWarehouse] = useState(INITIAL_MODAL_STATE)
    const [product, setProduct] = useState(INITIAL_MODAL_STATE)

    const onCloseExtraAccount = () => setExtraAccount(INITIAL_MODAL_STATE)
    const onReturnExtraAccount = (res) => extraAccount.handler(res.data.data)
    const onOpenExtraAccount = (handler, props) => setExtraAccount({handler, props})

    const onCloseWarehouse = () => setWarehouse(INITIAL_MODAL_STATE)
    const onReturnWarehouse = (w) => {onCloseWarehouse();warehouse.handler(w);}
    const onOpenWarehouse = (handler, props) => setWarehouse({handler, props})

    const onCloseProduct = () => setProduct(INITIAL_MODAL_STATE)
    const onReturnProduct = (w) => {
        onCloseProduct();
        product.handler(product.props && product.props.index)(w);
    }
    const onOpenProduct = (handler, props) => setProduct({handler, props})


    return {
        ////////////////// warehouse
        warehouse,
        onOpenWarehouse,
        onCloseWarehouse,
        onReturnWarehouse,
        //////////////// extra account
        extraAccount,
        onOpenExtraAccount,
        onCloseExtraAccount,
        onReturnExtraAccount,
        //////////////// product
        product,
        onOpenProduct,
        onCloseProduct,
        onReturnProduct,
    }
}





const GeneralModals = forwardRef((
    {
        children,
        hasExtraAccount,
        modalProps,
        hasWarehouse,
        hasProduct,
    },
    ref,
    ) => {

    const {
        extraAccount,
        onOpenExtraAccount,
        onCloseExtraAccount,
        onReturnExtraAccount,
        warehouse,
        onOpenWarehouse,
        onCloseWarehouse,
        onReturnWarehouse,
        product,
        onOpenProduct,
        onCloseProduct,
        onReturnProduct,
    } = useModalStates()




    useImperativeHandle(ref, () => ({
        onOpenExtraAccount,
        onOpenWarehouse,
        onOpenProduct,
    }))


    return (
        <React.Fragment>
            {children}
            {hasExtraAccount ? (
                <CreateExtraAccountDialog
                    defaultType={extraAccount.props && extraAccount.props.defaultType}
                    onSuccess={onReturnExtraAccount}
                    open={Boolean(extraAccount.handler)}
                    onClose={onCloseExtraAccount}
                />
            ) : null}
            {hasWarehouse ? (
                <CreateWarehouse
                    onCreate={onReturnWarehouse}
                    onClose={onCloseWarehouse}
                    open={Boolean(warehouse.handler)}
                />
            ): null}
            {hasProduct ? (
                <Dialog
                    open={Boolean(product.handler)}
                    fullWidth={true}
                    onClose={onCloseProduct}
                    maxWidth={'lg'}
                >
                    <CreateAndUpdateProduct
                        isModal={true}
                        onCreate={(res) => onReturnProduct(res.data.data)}
                    />
                </Dialog>
            ) : null}
        </React.Fragment>
    )
})

export default GeneralModals