import React from 'react'
import footerItemsGenerator from '../commons/footerItemGenerator'
import { Button } from '@mui/material'
import CheckCircleIcon from '@mui/icons-material/CheckCircle'
import { PAYMENT_PAGE_TYPE } from '../../../pages/createPay.page'
import FooterPaper from '../../shared/FooterPaper'
import CloseIcon from '@mui/icons-material/Close'
import IconButton from '@mui/material/IconButton'

function InvoiceFooter(
    {
        totalAmounts,
        totalTaxes,
        totalDiscount,
        onClearPayment,
        classes,
        handleOpenPayModal,
        everyRecordFull,
        form,
        paymentType,
        ignorePayment,
        totalTaxesAmount,
    }) {
    const handleClearPayment = (e) => {
        e.stopPropagation()
        onClearPayment()
    }
    return (
        <FooterPaper items={footerItemsGenerator(totalAmounts, totalTaxesAmount, totalDiscount)} className={classes.footer}>
            <div style={{ flex: 1, display: 'flex', flexDirection: 'row', gap: 10 }}>
                {!ignorePayment ? (
                    <Button
                        variant={'contained'}
                        color={'primary'}
                        onClick={handleOpenPayModal}
                        disabled={!(everyRecordFull && form.person && form.warehouse && form.records.length)}
                        startIcon={form.payment ? <CheckCircleIcon/> : null}
                    >
                        {Boolean(form.payment) ? 'ویرایش' : 'ثبت'} {paymentType === PAYMENT_PAGE_TYPE.receive ? 'دریافت' : 'پرداخت'}
                        {Boolean(form.payment) ? (
                            <IconButton onClick={handleClearPayment} color={'inherit'} size={'small'}
                                        style={{ margin: 0, marginRight: 15, marginLeft: -5 }}>
                                <CloseIcon color={'inherit'} fontSize={'small'} style={{ fontSize: 14 }}/>
                            </IconButton>
                        ) : null}
                    </Button>
                ) : null}
            </div>
        </FooterPaper>
    )
}

export default InvoiceFooter