import React, { useEffect, useRef, useState } from 'react'
import useReq from '../utils/services/journals/useReq'
import { invoiceByIdURL, invoicePrintTemplatesURL } from '../utils/urls'
import GridView from './shared/GridView'
import Paper from '@mui/material/Paper'
import FooterPaper from './shared/FooterPaper'
import TableContainer from '@mui/material/TableContainer'
import Table from '@mui/material/Table'
import TableHead from '@mui/material/TableHead'
import TableBody from '@mui/material/TableBody'
import { StyledTableCell } from './shared/CustomTable'
import { alpha, Menu, MenuItem, TableRow, Typography } from '@mui/material'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import Grid from '@mui/material/Grid'
import IconButton from '@mui/material/IconButton'
import RefreshIcon from '@mui/icons-material/Refresh'
import useDate from '../utils/hooks/useDate'
import FabScroll, { useFabScroll } from './shared/FabScroll'
import EditIcon from '@mui/icons-material/Edit'
import PrintIcon from '@mui/icons-material/Print'
import { useGeneratePdf } from './PdfGenerator'
import DeleteActionDialog from './shared/DeleteActionDialog'
import CloseIcon from '@mui/icons-material/Close'
import useTheme from '@mui/material/styles/useTheme'
import DeleteIcon from '@mui/icons-material/Delete'
import { makeStyles } from 'tss-react/mui'
import ThousandSeparate from '../utils/thousandSeparate'
import { useTranslation } from 'react-i18next'
import { useSnackbar } from 'notistack'


const INVOICE_GROUPS = {
    '1': { label: 'فروش', editRoute: '', paymentLabel: 'دریافت', hasPdf: true },
    '2': { label: 'پیش فروش', editRoute: 'return-sale?=id=%id%', paymentLabel: '', hasPdf: true },
    '3': { label: 'برگشت از فروش', editRoute: 'per-sale?=id=%id%', paymentLabel: 'پرداخت', hasPdf: true },
    '4': { label: 'خرید', editRoute: 'purchase?id=%id%', paymentLabel: 'پرداخت', hasPdf: false },
    '5': { label: 'برگشت از خرید', editRoute: 'return-purchase?id=%id%', paymentLabel: 'دریافت', hasPdf: false },
}

const useStyles = makeStyles()((theme) => {
    return {
        description: {
            paddingBottom: 0,
            padding: '10px !important',
            borderRadius: 0,
        },
        descriptionBackgroundGrey: {
            backgroundColor: '#00000022',
        },
        descriptionBackgroundPrimary: {
            backgroundColor: alpha(theme.palette.primary.main, 0.2)
        }
    }
})


function InvoiceDetail({ id, onSuccessDelete, onEdit, style, isModal, onClose, actions, readOnly }) {
    const [req] = useReq()
    const { t } = useTranslation()
    const { enqueueSnackbar } = useSnackbar()
    const [printMenu, setPrintMenu] = useState(null)
    const [printPresets, setPrintPresets] = useState([])
    const deleteRef = useRef()
    const { classes } = useStyles();
    const theme = useTheme()
    const { formatDate } = useDate()
    const { stopLoading, playLoading, loading } = useLoading()
    const [showFab, tableRef, onScrollTable] = useFabScroll()
    const { onGeneratePdf, loading: loadingGeneratePdf } = useGeneratePdf()
    const [data, setData] = useState({
        created_at: null,
        date_time: null,
        invoice_type: null,
        description: null,
        id: null,
        inventory_sheet_id: null,
        journal_id: null,
        payment_id: null,
        person: null,
        warehouse: null,
        lines: [],
        amount: 0,
        discount_amount: 0,
        is_cleared: true,
        unit: null,
        big_unit: null,
        payed_amount: 0,
        tax_amount: 0,
    })

    const getInvoice = () => {
        playLoading()
        req(invoiceByIdURL(id))
            .then(res => {
                setData(res.data.data)
                stopLoading()
            })
            .catch(() => {
                stopLoading()
            })
    }

    useEffect(() => {
        if (id) {
            getInvoice()
        }
    }, [id])


    const { invoiceName, payLabel, hasPdfGenerator } = (() => {
        let invoiceName = ''
        let editRoute = ''
        let payLabel
        let hasPdfGenerator = false

        if (data && data.invoice_type) {
            const { label, editRoute: editRouteAddress, paymentLabel, hasPdf } = INVOICE_GROUPS[data.invoice_type]
            invoiceName = label
            payLabel = paymentLabel
            editRoute = editRouteAddress
            hasPdfGenerator = hasPdf
        }
        return { invoiceName, editRoute, payLabel, hasPdfGenerator }
    })()
    const openPrintMenu = event => {
        setPrintMenu(event.currentTarget)
        req(invoicePrintTemplatesURL).then(({ data }) => setPrintPresets(data.data || [])).catch(() => setPrintPresets([]))
    }
    const handleGeneratePdf = (paper, templateId) => {
        setPrintMenu(null)
        const layout = templateId ? `template_id=${templateId}` : `template=${paper}`
        const url = paper ? `invoices/${id}/print?${layout}` : invoiceByIdURL(id, false)
        onGeneratePdf({
            url,
            downloadName: paper ? `invoice-${id}-${paper}.pdf` : undefined,
            onError: () => enqueueSnackbar(t('invoice-print.error'), { variant: 'error' }),
        })
    }
    const handleRemove = () => {
        deleteRef.current.onOpen()
    }
    const handleEdit = () => onEdit(data)

    return (
        <GridView
            index={2}
            style={{ padding: 10, ...style }}
            targetStyle={{ paddingTop: 10, paddingBottom: 10, height: '100%' }}
        >
            <Paper style={{ ...isModal ? { backgroundColor: theme.palette.primary.main } : null }}>
                <Grid container={true} style={{ padding: '10px 15px', paddingBottom: 0 }}>
                    {isModal ? (
                        <IconButton
                            style={{ alignSelf: 'self-start', marginLeft: 15, color: '#fff' }}
                            onClick={onClose}
                            size={'small'}>
                            <CloseIcon fontSize={'small'}/>
                        </IconButton>
                    ) : null}
                    <Grid item style={{ flex: 1 }}>
                        <Grid container spacing={5}>
                            <Grid item>
                                <HeaderProperty isModal={isModal} label={'نوع فاکتور'} value={invoiceName}/>
                                <HeaderProperty isModal={isModal} label={'شناسه فاکتور'} value={data.id}/>
                            </Grid>
                            <Grid item>
                                <HeaderProperty isModal={isModal} label={'تاریخ ایجاد'}
                                                value={formatDate(data.created_at)}/>
                                <HeaderProperty isModal={isModal} label={'تاریخ فاکتور'}
                                                value={formatDate(data.date_time)}/>
                            </Grid>
                            <Grid item>
                                <HeaderProperty isModal={isModal} label={'شناسه سند'} value={data.journal_id}/>
                                <HeaderProperty isModal={isModal} label={'شناسه دریافت / پرداخت'}
                                                value={data.payment_id}/>
                            </Grid>
                            <Grid item>
                                <HeaderProperty isModal={isModal} label={'شخص'}
                                                value={data.person && data.person.name}/>
                                <HeaderProperty isModal={isModal} label={'انبار'}
                                                value={data.warehouse && data.warehouse.name}/>
                            </Grid>
                            <Grid item>
                                <HeaderProperty isModal={isModal} label={'شناسه برگه انبار'}
                                                value={data.inventory_sheet_id}/>
                            </Grid>
                        </Grid>

                    </Grid>
                    <Grid item
                          style={{ display: 'flex', flexDirection: 'row-reverse', alignItems: 'flex-start', gap: 10 }}>
                        {!loading && id === data.id && actions?.(data)}
                        {!readOnly && <IconButton onClick={handleRemove} style={isModal ? { color: '#fff' } : null}
                                    size={'small'}><DeleteIcon/></IconButton>}
                        {data.id === id && <IconButton onClick={openPrintMenu} style={isModal ? { color: '#fff' } : null}
                            aria-label={t('invoice-print.title')} disabled={loadingGeneratePdf} size="small"><PrintIcon /></IconButton>}
                        <IconButton onClick={getInvoice} style={isModal ? { color: '#fff' } : null}
                                    size={'small'}><RefreshIcon/></IconButton>
                    </Grid>

                </Grid>
                <Grid item style={{padding: 10, paddingTop: 0}}>
                    <HeaderProperty
                        className={`${classes.description} ${isModal ? classes.descriptionBackgroundGrey : classes.descriptionBackgroundPrimary}`}
                        isModal={isModal}
                        label={'شرح'}
                        value={data.description}
                    />
                    {data.visitor && <HeaderProperty isModal={isModal} label={t('invoice-commission.visitor')} value={data.visitor.name} />}
                </Grid>
            </Paper>
            <Menu anchorEl={printMenu} open={Boolean(printMenu)} onClose={() => setPrintMenu(null)}>
                {hasPdfGenerator && <MenuItem onClick={() => handleGeneratePdf(null)}>{t('invoice-print.standard')}</MenuItem>}
                <MenuItem onClick={() => handleGeneratePdf('a4')}>A4</MenuItem>
                <MenuItem onClick={() => handleGeneratePdf('a5')}>A5</MenuItem>
                <MenuItem onClick={() => handleGeneratePdf('thermal')}>{t('invoice-print.thermal')}</MenuItem>
                {printPresets.map(preset => <MenuItem key={preset.id} onClick={() => handleGeneratePdf(preset.paper, preset.id)}>{preset.name}</MenuItem>)}
            </Menu>
            <Paper style={{ height: '100%', overflow: 'hidden' }}>
                <LoadingView loading={loading || loadingGeneratePdf}/>
                <TableContainer style={{ height: '100%', overflow: 'auto' }} onScroll={onScrollTable}>
                    <Table size={'small'} style={{ overflow: 'auto' }} stickyHeader ref={tableRef}>
                        <TableHead>
                            <StyledTableCell>ردیف</StyledTableCell>
                            <StyledTableCell>کالا</StyledTableCell>
                            <StyledTableCell>تعداد</StyledTableCell>
                            <StyledTableCell>مبلغ واحد</StyledTableCell>
                            <StyledTableCell>تخفیف</StyledTableCell>
                            <StyledTableCell>مالیات</StyledTableCell>
                            <StyledTableCell>مبلغ کل</StyledTableCell>
                        </TableHead>
                        <TableBody>
                            {data && data.lines.map((l, index) => (
                                <TableRow key={index}>
                                    <StyledTableCell>{index + 1}</StyledTableCell>
                                    <StyledTableCell>{l.product && l.product.title}</StyledTableCell>
                                    <StyledTableCell>{l.quantity_unit ? (
                                        `${l.quantity_unit} ${l.unit && l.unit.name ? l.unit.name : ''}`
                                    ) : (
                                        `${l.quantity_big_unit} ${l.big_unit && l.big_unit.name}`
                                    )}</StyledTableCell>
                                    <StyledTableCell><ThousandSeparate>{l.quantity_unit ? l.unit_price : l.big_unit_price}</ThousandSeparate></StyledTableCell>
                                    {/*<StyledTableCell>{l.quantity_unit ? l.unit_price : l.big_unit_price}</StyledTableCell>*/}
                                    <StyledTableCell><ThousandSeparate >{l.discount_amount || 0}</ThousandSeparate></StyledTableCell>
                                    <StyledTableCell><ThousandSeparate>{l.tax_amount}</ThousandSeparate></StyledTableCell>
                                    <StyledTableCell><ThousandSeparate>{l.amount}</ThousandSeparate></StyledTableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </TableContainer>
                {!readOnly && <FabScroll
                    onClick={handleEdit}
                    bottomSpacing={6}
                    isAddButton={false}
                    show={showFab}
                    style={{ zIndex: 2 }}
                    Icon={EditIcon}
                />}
            </Paper>
            <FooterPaper items={[
                { key: 'جمع کل', value: data.amount },
                payLabel ? { key: 'مبلغ ' + payLabel, value: data.payed_amount } : null,
                { key: 'جمع مالیات', value: data.tax_amount },
                { key: "جمع تخفیف", value: data.discount_amount },
                data.commission_percent != null ? { key: t('invoice-commission.amount'), value: data.commission_amount } : null,
            ]}
            />
            {!readOnly && <DeleteActionDialog
                ref={deleteRef}
                url={invoiceByIdURL(id)}
                name={'فاکتور'}
                placeholder={data.description}
                onSuccessDelete={onSuccessDelete}
            />}
            {data.meta?.config?.footer_message && <Typography sx={{ px: 1, whiteSpace: 'pre-wrap' }}>{data.meta.config.footer_message}</Typography>}
        </GridView>
    )
}


export const HeaderProperty = ({ label, value, isModal, style, className }) => {
    return (
        <div style={{ display: 'flex', flexDirection: 'row', paddingBottom: 8, ...style }} className={className}>
            <Typography
                variant={'body2'}
                style={{ fontWeight: 'bold', ...isModal ? { color: '#ffffffee' } : null }}
            >{label} : &nbsp; </Typography>
            <Typography variant={'body2'} style={isModal ? { color: '#fff' } : null}>{value}</Typography>
        </div>
    )
}

export default InvoiceDetail
