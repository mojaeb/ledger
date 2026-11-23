import React, { useEffect, useState } from 'react'
import GridView from './shared/GridView'
import useReq from '../utils/services/journals/useReq'
import { getReceiveAndPayByIdURL } from '../utils/urls'
import { TableRow } from '@mui/material'
import Paper from '@mui/material/Paper'
import Grid from '@mui/material/Grid'
import IconButton from '@mui/material/IconButton'
import CloseIcon from '@mui/icons-material/Close'
import DeleteIcon from '@mui/icons-material/Delete'
import PrintIcon from '@mui/icons-material/Print'
import RefreshIcon from '@mui/icons-material/Refresh'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import TableContainer from '@mui/material/TableContainer'
import Table from '@mui/material/Table'
import TableHead from '@mui/material/TableHead'
import { StyledTableCell } from './shared/CustomTable'
import TableBody from '@mui/material/TableBody'
import FabScroll, { useFabScroll } from './shared/FabScroll'
import EditIcon from '@mui/icons-material/Edit'
import FooterPaper from './shared/FooterPaper'
import { makeStyles } from 'tss-react/mui'
import { HeaderProperty } from './InvoiceDetail'
import { PAYMENT_TYPE_CODE } from './ReceiveAndPay/ReceiveAndPayReport.component'
import useDate from '../utils/hooks/useDate'
import { PAYMENT_TYPES_WITH_CODE } from '../pages/ReceivePay.page'
import ExpandMoreIcon from '@mui/icons-material/ExpandMore'
import Typography from '@mui/material/Typography'
import ButtonBase from '@mui/material/ButtonBase'
import TableCell from '@mui/material/TableCell'
import Collapse from '@mui/material/Collapse'
import ThousandSeparate from '../utils/thousandSeparate'


const useStyles = makeStyles()(theme => {
    return ({
        header: {
            backgroundColor: theme.palette.primary.main,
        },
        descriptionSection: {
            paddingBottom: 0,
            padding: '10px !important',
            borderRadius: theme.shape.borderRadius,
            backgroundColor: '#00000022'
        }
    })
})

const INITIAL_LINE_STATE = {
    amount: 0,
    created_at: null,
    date_time: null,
    description: null,
    extra_account: null,
    line_type: 1,
    /// cheque default values
    bank_branch: "",
    bank_name: "",
    cheque_due_date: null,
    cheque_number: "",
    ref_memo: "",
}


const INITIAL_STATE = {
    person: null,
    id: null,
    payment_type: null,
    created_at: null,
    date_time: null,
    description: '',
    invoice_id: null,
    journal_id: null,
    amount: 0,
}


const getLabelForLineType = (type) => {
    switch (type) {
        case PAYMENT_TYPES_WITH_CODE.bank:
            return "بانک";
        case PAYMENT_TYPES_WITH_CODE.cash:
            return "صندوق";
        case PAYMENT_TYPES_WITH_CODE.cheque:
            return "چک";
        case PAYMENT_TYPES_WITH_CODE.salary:
            return "تخواه گردان";
        default:
            return ""
    }
}



const CHEQUE_STATUS_DETAIL_COLUMNS = [
    {key: "bank_name", label: "نام بانک"},
    {key: "bank_branch", label: "شعبه بانک"},
    {key: "cheque_number", label: "شماره"},
    {key: "cheque_due_date", label: "تاریخ"},
]


/**
 * @param open
 * @param onClose
 * @param onDelete
 * @param onEdit
 * @param id
 * @param style
 * @param isModal
 * @param onPdf
 * @param parentLoading
 * @returns {JSX.Element}
 * @constructor
 */


function PaymentDetail({ open, onClose, onDelete, onEdit, id, style, isModal, onPdf, loading: parentLoading }) {
    const [req] = useReq()
    const [showFab, tableRef, onScrollTable] = useFabScroll()
    const { formatDate } = useDate()
    const [data, setData] = useState(INITIAL_STATE)
    const { loading, stopLoading, playLoading } = useLoading()
    const { classes } = useStyles()

    const handleGetPayment = () => {
        playLoading()
        req(getReceiveAndPayByIdURL(id))
            .then(res => {
                stopLoading()
                setData(res.data && res.data.data)
            })
            .catch(() => {
            })
    }

    useEffect(() => {
        if (id) {
            handleGetPayment()
        }
    }, [id])


    const paymentTypeLabel = data.payment_type && data.payment_type === PAYMENT_TYPE_CODE.pay ? 'پرداخت' : 'دریافت'

    return (
        <GridView
            index={2}
            style={{ padding: 10, ...style }}
            targetStyle={{
                paddingTop: 10,
                paddingBottom: 10,
                height: '100%',
            }}
        >
            <Paper className={isModal ? classes.header : null} >
                <Grid container={true} style={{ padding: '10px 15px' }}>
                    {isModal && false ? (
                        <IconButton
                            style={{ alignSelf: 'self-start', marginLeft: 15, color: '#fff' }}
                            onClick={onClose}
                            size={'small'}>
                            <CloseIcon fontSize={'small'}/>
                        </IconButton>
                    ) : null}
                    <Grid item style={{ flex: 1,}}>
                        <Grid container spacing={4} alignItems={'center'} style={{ paddingBottom:5, paddingTop: 5,}}>
                            {isModal ? (
                                <IconButton style={{ alignSelf: 'self-start', marginLeft: 15, color: '#fff', position: 'absolute', top: 2, right: 2 }} onClick={onClose} size={'small'}><CloseIcon fontSize={'small'}/></IconButton>
                            ) : null}
                            <Grid item><HeaderProperty style={{paddingRight: 20}} isModal={isModal} label={`شناسه ${paymentTypeLabel}`} value={data.id}/></Grid>
                            <Grid item><HeaderProperty isModal={isModal} label={`شخص`} value={data.person && data.person.name}/></Grid>
                            <Grid item><HeaderProperty isModal={isModal} label={`تاریخ`} value={formatDate(data.date_time)}/></Grid>
                            {data.invoice_id ? <Grid item><HeaderProperty isModal={isModal} label={`شناسه فاکتور`} value={data.invoice_id}/></Grid> : null}
                            <Grid item><HeaderProperty isModal={isModal} label={`شناسه سند`} value={data.journal_id}/></Grid>
                            <Grid item style={{ display: 'flex', flex: 1, flexDirection: 'row-reverse', alignItems: 'center', gap: 10, paddingTop: 0, paddingBottom: 10 }}>
                                <IconButton onClick={onDelete} style={isModal ? { color: '#fff' } : null} size={'small'}><DeleteIcon/></IconButton>
                                <IconButton onClick={onPdf} style={isModal ? { color: '#fff' } : null} size={'small'}><PrintIcon/></IconButton>
                                <IconButton onClick={handleGetPayment} style={isModal ? { color: '#fff' } : null} size={'small'}><RefreshIcon/></IconButton>
                            </Grid>
                        </Grid>
                        <Grid><HeaderProperty isModal={isModal} className={classes.descriptionSection} label={`شرح`} value={data.description}/></Grid>
                    </Grid>

                </Grid>
            </Paper>
            <Paper style={{ height: '100%' , overflow: 'hidden'}} >
                <LoadingView loading={loading || parentLoading}/>
                <TableContainer style={{height: '100%', overflow: 'auto'}} onScroll={onScrollTable}>
                    <Table style={{overflow: 'auto'}} stickyHeader size={'small'} ref={tableRef}>
                        <TableHead>
                            <StyledTableCell style={{width: "10%"}}>ردیف</StyledTableCell>
                            <StyledTableCell style={{width: "10%"}}>نوع</StyledTableCell>
                            <StyledTableCell style={{width: "20%"}}>حساب</StyledTableCell>
                            <StyledTableCell style={{width: "10%"}}>تاریخ</StyledTableCell>
                            <StyledTableCell style={{width: "30%"}}>شرح</StyledTableCell>
                            <StyledTableCell style={{width: "20%"}}>مبلغ</StyledTableCell>
                            <StyledTableCell style={{width: "40px"}}>بیشتر</StyledTableCell>
                        </TableHead>
                        <TableBody>
                            {data && data.lines && data.lines
                                .map(line => ({
                                    ...INITIAL_LINE_STATE,
                                    ...line,
                                    date_time: line.date_time && formatDate(line.date_time),
                                    cheque_due_date: line.cheque_due_date && formatDate(line.cheque_due_date)
                                }))
                                .map((line, index) => <PaymentLineRow index={index} line={line}/>)}

                        </TableBody>
                    </Table>
                </TableContainer>
                <FabScroll
                    onClick={onEdit}
                    bottomSpacing={6}
                    isAddButton={false}
                    show={showFab}
                    style={{ zIndex: 2 }}
                    Icon={EditIcon}
                />
            </Paper>
            <FooterPaper items={[
                { key: 'جمع کل', value: data.amount },
            ]}
            />
        </GridView>
    )
}

const useRowStyles = makeStyles()({
    root: {
        '& > *': {
            borderBottom: 'unset',
        },
    },
});


const PaymentLineRow = ({index, line}) => {
    const { classes } = useRowStyles()
    const [collapseStatus, setCollapseStatus] = useState(false)
    const toggleCollapseStatus = () => setCollapseStatus(!collapseStatus)
    return (
        <React.Fragment>
            <TableRow key={index} className={!collapseStatus ? classes.root : null}>
                <StyledTableCell>{index + 1}</StyledTableCell>
                <StyledTableCell>{getLabelForLineType(line.line_type)}</StyledTableCell>
                <StyledTableCell>{line.extra_account.name}</StyledTableCell>
                <StyledTableCell>{line.date_time}</StyledTableCell>
                <StyledTableCell>{line.description}</StyledTableCell>
                <StyledTableCell>
                    <Typography variant={'body2'}><ThousandSeparate>{line.amount}</ThousandSeparate></Typography>
                </StyledTableCell>
                <StyledTableCell >
                    <div style={{display: 'flex', justifyContent: 'center'}}>
                        <ButtonBase onClick={toggleCollapseStatus} color={"primary"} style={{borderRadius: '50%'}} size={'small'}>
                            <ExpandMoreIcon />
                        </ButtonBase>
                    </div>
                </StyledTableCell>
            </TableRow>
                <TableRow>
                    <TableCell colSpan={7} style={{padding: 0}}>
                        <Collapse in={collapseStatus} unmountOnExit={true} timeout="auto">
                            <Table size={'small'} >
                                <TableHead>
                                    <TableRow>
                                        {line.line_type !== PAYMENT_TYPES_WITH_CODE.cheque ? (
                                            <StyledTableCell style={{fontSize: '0.72rem'}}>ارجاع</StyledTableCell>
                                        ) :  CHEQUE_STATUS_DETAIL_COLUMNS.map((chd) => (
                                            <StyledTableCell key={chd.key}>{chd.label}</StyledTableCell>
                                        ))}

                                    </TableRow>
                                </TableHead>
                                <TableBody>
                                    <TableRow className={classes.root}>
                                        {line.line_type !== PAYMENT_TYPES_WITH_CODE.cheque ? (
                                            <TableCell>{line.ref_memo || '-'}</TableCell>
                                        ) :  CHEQUE_STATUS_DETAIL_COLUMNS.map((chd) => (
                                            <TableCell key={chd.key}>{line[chd.key] || '-'}</TableCell>
                                        ))}
                                    </TableRow>
                                </TableBody>
                            </Table>
                        </Collapse>
                    </TableCell>
                </TableRow>

        </React.Fragment>
    )
}

export default PaymentDetail