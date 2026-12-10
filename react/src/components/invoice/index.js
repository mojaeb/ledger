// import HeaderTab as lazy
import React from 'react'
import { LoadingView } from '../../utils/hooks/useLoading'
import Layout from '../Layout.component'
import GridView from '../shared/GridView'
import AppBar from '@mui/material/AppBar'
import HeaderCreateAndUpdateInvoice from './Header'
import Dialog from '@mui/material/Dialog'
import Toolbar from '@mui/material/Toolbar'
import IconButton from '@mui/material/IconButton'
import CloseIcon from '@mui/icons-material/Close'
import Typography from '@mui/material/Typography'
import { PAYMENT_PAGE_TYPE } from '../../pages/createPay.page'
import ActionDialog from '../modal/ActionDialog'
import { INVOICE_TYPES, UNIT_TYPES } from './utils/enums'
import LoadingFallbackComponent from './components/LoadingFallback'
import styles from './styles/styles'
import ModalTransition from './components/ModalTransition'
import Paper from '@mui/material/Paper'
import Table from '@mui/material/Table'
import Header from './components/InvoiceForm/Header'
import Records from './components/InvoiceForm/Records'
import FormEmptyPlaceholder from '../shared/FormEmptyPlaceholder'
import FabScroll from '../shared/FabScroll'
import ProductAndServiceFullSearchModal from '../inventory/ProductAndServiceFullSearchModal'
import UnitsMenu from './components/UnitsMenu'
import PercentPopover from './components/PercentPopover'
import TableContainer from '@mui/material/TableContainer'
import useInvoice from './hooks/useInvoice'
import InvoiceFooter from './components/InvoiceFooter'
import GeneralModals from '../shared/GeneralModals'
import FormControlLabel from '@mui/material/FormControlLabel'
import Checkbox from '@mui/material/Checkbox'
import useHotkeys from '../../hooks/useHotkeys'
// import Header tabs as lazy
const HeaderTabs = React.lazy(() => import('../../components/HeaderTabs'))
// import Create Receive page as lazy
const CreateReceive = React.lazy(() => import('.././../pages/createReceive.page'))






/**
 * overview:
 * declare form state
 * validation form before save and update changes {handleSave}
 * open payment modal and question modal for save form without payment
 * set payment
 *
 * @param type
 * @param paymentType
 * @param showTab
 * @param label
 * @param ignorePayment
 * @returns {JSX.Element}
 * @constructor
 */

export default function Invoice({
    type = INVOICE_TYPES.sale,
    paymentType = PAYMENT_PAGE_TYPE.receive,
    showTab,
    label,
    ignorePayment = false,
}) {
    const { classes } = styles()
    const {
        handleAddRecord,
        loading,
        tabs,
        onAddTab,
        unitRatio,
        onSelectUnitMenu,
        handleSelectInFilterDrawer,
        productUnitName,
        productBigUnitName,
        totalTaxesAmount,
        selectedUnitType,
        handleChangeDiscount,
        handleChangeQuantity,
        handlePriceLevelChange,
        handleChangeDiscountWithPercent,
        handleOpenPayModal,
        payModalStatus,
        paymentQuestionModal,
        handleOpenSearchMenu,
        handleCloseSearchMenu,
        openSearchMenu,
        handleChangePercentOfModal,
        openPercentModal,
        handleOpenPercentModal,
        openUnitPriceMenu,
        handleOpenUnitPriceMenu,
        onSelectTab,
        onRemoveTab,
        everyRecordFull,
        handleContinuePaymentAndSave,
        handleSavePayment,
        handleValidation,
        handleQuickSale,
        queryId,
        playLoading,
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
        handleChangeProductRecord,
        invoiceId,
        generalModalRef,
        handleContinueWithNotEqual,
        handleOpenWarehouseModal,
        handleOpenPersonModal,
        handleCloseNotEqualPaymentAndInvoiceMoneyModal,
        handleOpenProductModal,
        onClearPayment,
        totalDiscount,
        notEqualPaymentAndInvoiceMoneyModal,
    } = useInvoice({ type, paymentType, showTab, label })

    // keyboard shortcuts: F2 / Ctrl+S = validate & save, F7 / Alt+N = add item row
    useHotkeys({
        F2: () => handleValidation(),
        'Ctrl+S': () => handleValidation(),
        F7: () => handleAddRecord(),
        'Alt+N': () => handleAddRecord(),
    })


    return (
        <GeneralModals
            hasWarehouse
            hasExtraAccount
            hasProduct
            ref={generalModalRef}
        >
            <Layout disabled={loading}>
                <GridView index={showTab ? 3 : 2} targetClassName={classes.fullFluidGridView}>
                    {showTab ? (
                        <AppBar
                            color={'inherit'}
                            position={'static'}
                            variant={'outlined'}
                            style={{ overflow: 'hidden' }}
                        >
                            <React.Suspense fallback={<LoadingFallbackComponent/>}>
                                <HeaderTabs
                                    disableAddButton={loading || form.id}
                                    items={tabs}
                                    onAdd={onAddTab}
                                    onRemove={onRemoveTab}
                                    onClick={onSelectTab}
                                    limit={5}
                                />
                            </React.Suspense>
                        </AppBar>
                    ) : null}
                    <HeaderCreateAndUpdateInvoice
                        onSave={handleValidation}
                        onQuickSale={handleQuickSale}
                        style={{ margin: 10 }}
                        form={form}
                        type={type}
                        onPriceLevelChange={handlePriceLevelChange}
                        onNewPerson={handleOpenPersonModal}
                        onNewWarehouse={handleOpenWarehouseModal}
                        setForm={setForm}
                        onLoadWarehouseAutoSelect={playLoading}
                        warehouseAutoSelect={!(Boolean(invoiceId) || Boolean(queryId))}
                        onDangerousWarehouseAutoSelect={stopLoading}
                        onSuccessFulWarehouseAutoSelect={stopLoading}
                    />

                    <TableContainer component={Paper} style={{ marginBottom: 10 }} className={classes.container}>
                        <LoadingView loading={loading}/>
                        {form.records.length ? (
                            <Table size={'small'}>
                                <Header/>
                                <Records
                                    form={form}
                                    decimalRoundType={invoiceSettings?.decimal_round_type}
                                    onAddNewProduct={handleOpenProductModal}
                                    onChangeText={handleChangeRecordText}
                                    onChangeQuantity={handleChangeQuantity}
                                    onChangeProduct={handleChangeProductRecord}
                                    onFilterProduct={handleOpenSearchMenu}
                                    onOpenPercentPopover={handleOpenPercentModal}
                                    onOpenUnitMenu={handleOpenUnitPriceMenu}
                                    onRemove={index => setForm.records.remove(index)}
                                    onChangeDiscount={handleChangeDiscount}
                                />
                            </Table>
                        ) : (
                            <FormEmptyPlaceholder
                                title={'هیچ سطری برای فاکتور وجود ندارد'}
                                description={'برای افزودن سطر از دکمه + استفاده نمایید'}
                            />
                        )}
                        <FabScroll
                            onClick={handleAddRecord}
                            bottomSpacing={5}
                            isAddButton={true}
                            show={true}
                        />
                    </TableContainer>



                    <InvoiceFooter
                        classes={classes}
                        form={form}
                        onClearPayment={onClearPayment}
                        paymentType={paymentType}
                        everyRecordFull={everyRecordFull}
                        handleOpenPayModal={handleOpenPayModal}
                        totalAmounts={totalAmounts}
                        ignorePayment={ignorePayment}
                        totalTaxes={totalTaxes}
                        totalTaxesAmount={totalTaxesAmount}
                        totalDiscount={totalDiscount}
                    />
                    {invoiceSettings?.footer_message && <div style={{ padding: '4px 12px', whiteSpace: 'pre-wrap' }}>{invoiceSettings.footer_message}</div>}
                </GridView>
                <Dialog style={{transitionDelay: -200}}  fullScreen open={payModalStatus} TransitionComponent={ModalTransition}>
                    <AppBar className={classes.appBar}>
                        <Toolbar>
                            <IconButton size={'medium'} edge="start" color="inherit" onClick={handleClosePayModal}
                                        aria-label="close">
                                <CloseIcon/>
                            </IconButton>
                            &nbsp;&nbsp;
                            <Typography variant="h6" className={classes.title}>
                                ثبت {paymentType === PAYMENT_PAGE_TYPE.receive ? 'دریافت' : 'پرداخت'}
                            </Typography>
                        </Toolbar>
                    </AppBar>
                    <React.Suspense fallback={<LoadingView loading={true}/>}>
                        <CreateReceive
                            isModal={true}
                            onSave={handleSavePayment}
                            state={form.payment}
                            paymentType={paymentType}
                            paymentTypeCode={paymentType}
                            open={payModalStatus}
                            description={form.description}
                            datetime={form.datetime}
                            person={form.person}
                            warehouse={form.warehouse}
                            totalAmount={totalAmounts}
                        />
                    </React.Suspense>
                </Dialog>
                <ActionDialog
                    actions={{
                        close: 'لغو',
                        click: 'ادامه',
                        color: 'primary',
                    }}
                    onClick={handleContinuePaymentAndSave}

                    title={`فرم ${paymentType === PAYMENT_PAGE_TYPE.receive ? 'دریافت' : 'پرداخت'} خالی است`}
                    open={paymentQuestionModal}
                    adornmentAction={(
                        <div style={{justifySelf: 'center', flex: 1, padding: '0 20px'}}>
                            <FormControlLabel
                                control={
                                    <Checkbox
                                        checked={form.forceCash}
                                        onChange={() => setForm.forceCash.set(!form.forceCash)}
                                        name="checkedB"
                                        color="primary"
                                    />
                                }
                                label={`${paymentType === PAYMENT_PAGE_TYPE.receive ? 'دریافت' : 'پرداخت'} نقدی`}
                            />
                        </div>
                    )}
                    onClose={handleClosePaymentQuestionModal}
                    content={`فرم ${paymentType === PAYMENT_PAGE_TYPE.receive ? 'دریافت' : 'پرداخت'} تکمیل نشده و خالی است شما میتوانید با زدن دکمه ادامه فاکتور خود را بدون ${paymentType === PAYMENT_PAGE_TYPE.receive ? 'دریافت' : 'پرداخت'} ثبت کنید`}
                />


                <ActionDialog
                    actions={{
                        close: 'لغو',
                        click: 'ادامه',
                        color: 'primary',
                    }}
                    onClick={handleContinueWithNotEqual}
                    title={`مبلغ برگه ${paymentType === PAYMENT_PAGE_TYPE.receive ? 'دریافت' : 'پرداخت'} با مبلغ فاکتور برابر نیست `}
                    open={notEqualPaymentAndInvoiceMoneyModal}
                    onClose={handleCloseNotEqualPaymentAndInvoiceMoneyModal}
                    content={`اگر میخواهید با این مقادیر ثبت شود برو روی دکمه ادامه کلیک کنید`}
                />


                <ProductAndServiceFullSearchModal
                    open={openSearchMenu}
                    onChange={handleSelectInFilterDrawer}
                    onClose={handleCloseSearchMenu}
                />
                <UnitsMenu
                    onClose={handleCloseUnitPriceMenu}
                    open={openUnitPriceMenu}
                    anchorEl={unitPriceAnchorEl.anchor}
                    selected={selectedUnitType}
                    onClickBigUnit={onSelectUnitMenu(UNIT_TYPES.bigUnit)}
                    onClickUnit={onSelectUnitMenu(UNIT_TYPES.unit)}
                    ratio={unitRatio}
                    unitName={productUnitName}
                    bigUnitName={productBigUnitName}
                />
                <PercentPopover
                    open={openPercentModal}
                    anchorEl={percentModal.anchorEl}
                    onClose={handleClosePercentModal}
                    onSubmit={handleChangeDiscountWithPercent}
                    onChange={handleChangePercentOfModal}
                    value={percentModal.context.percent}
                />
            </Layout>
        </GeneralModals>
    )
}

