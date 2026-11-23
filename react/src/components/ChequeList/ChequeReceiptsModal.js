import useReq from '../../utils/services/journals/useReq'
import React, { useEffect, useState } from 'react'
import useLoading, { LoadingView } from '../../utils/hooks/useLoading'
import { getChequeByIdURL } from '../../utils/urls'
import Dialog from '@mui/material/Dialog'
import DialogContent from '@mui/material/DialogContent'
import CustomTable from '../shared/CustomTable'
import useEnv from '../../utils/useEnv'
import IconButton from '@mui/material/IconButton'
import CloseIcon from '@mui/icons-material/Close'
import ReplayIcon from '@mui/icons-material/Replay'
import { makeStyles } from 'tss-react/mui'
import Fab from '@mui/material/Fab'
import Zoom from '@mui/material/Zoom'
import { CHEQUE_STATUSES } from '../../pages/ReceivePay.page'
// import { TRANSLATION_KEY_FOR_CHEQUE_STATUS } from '../../pages/ChequeList'


export const TRANSLATION_KEY_FOR_CHEQUE_STATUS = {
    [CHEQUE_STATUSES.ChequeTransferredToBank]: 'transferredToBank',
    [CHEQUE_STATUSES.ChequeSpent]: 'spent',
    [CHEQUE_STATUSES.ChequeReturned]: 'returned',
    [CHEQUE_STATUSES.ChequeReceived]: 'received',
    [CHEQUE_STATUSES.ChequePassed]: 'passed',
    undefined: 'undefined',
}




const initialState = {
    history: [],
    id: null,
    bank_name: null,
    cheque_number: null,
    person: {
        name: null
    }
}

const useStyles = makeStyles()(theme => ({
    title_label: {
        color: '#ffffff'
    },
    title_value: {
        color: '#ffffffc4'
    },
    header: {
        fontSize: 14,
        color: '#fff',
        flexDirection: 'column',
        display: 'flex',
        padding: 5,
        backgroundColor: theme.palette.primary.main
    },
    divider: {
        margin: 10,
        width: 1,
        backgroundColor: 'rgba(255,255,255,0.27)',
    },
    closeButton: {
        padding: 3,
        display: 'flex',
        flexDirection: 'row-reverse',
        position: 'absolute',
        right: 0
    }
}))

const ChequeReceiptsModal = ({open, chequeId, onClose, onReturnToReceive, containerLoading}) => {
    const [req] = useReq()
    const {dateFormat, t} = useEnv()
    const { classes } = useStyles()
    const [receipts, setReceipts] = useState(initialState)
    const {loading, stopLoading, playLoading} = useLoading()
    useEffect(() => {
        if (!open) {
            setReceipts(initialState)
        }
        if (chequeId && open && !containerLoading) {
            playLoading()
            req(getChequeByIdURL(chequeId))
                .then(res => {
                    if (open) {
                        setReceipts({...receipts, ...res.data.data})
                    }
                    stopLoading()
                })
                .catch(() => stopLoading())
        }
    }, [open, chequeId, containerLoading])
    return (
        <Dialog open={open} closeAfterTransition onClose={onClose} fullWidth={true} maxWidth={'sm'}>
            <div className={classes.header} style={{position: 'relative'}}>
                <div className={classes.closeButton}>
                    <IconButton onClick={onClose} size={'small'}>
                        <CloseIcon fontSize={'small'} style={{color: '#fff'}}/>
                    </IconButton>
                </div>
                <div style={{display: 'flex', flexDirection: 'row', padding: '10px 10px 10px'}}>
                    <div style={{flex: 1}}>
                        <div style={{padding: 3}}>
                            <span className={classes.title_label}>{t("receive-and-pay-list.receipts-modal.id")}</span>:
                            <span className={classes.title_value}> {receipts.id}</span>
                        </div>
                        <div style={{padding: 3}}>
                            <span className={classes.title_label}>{t("receive-and-pay-list.receipts-modal.bank_name")}</span>:
                            <span className={classes.title_value}> {receipts.bank_name}</span>
                        </div>
                    </div>
                    <div className={classes.divider}/>
                    <div style={{flex: 1}}>
                        <div style={{padding: 3}}>
                            <span className={classes.title_label}>{t("receive-and-pay-list.receipts-modal.cheque_number")}</span>:
                            <span className={classes.title_value}> {receipts.cheque_number}</span>
                        </div>
                        <div style={{padding: 3}}>
                            <span className={classes.title_label}>{t("receive-and-pay-list.receipts-modal.person_name")}</span>:
                            <span className={classes.title_value}> {receipts.person.name}</span>
                        </div>
                    </div>
                </div>
                <Zoom in={receipts.history.length > 1}>
                    <Fab
                        variant="extended"
                        color={'secondary'}
                        size={'small'}
                        onClick={onReturnToReceive}
                        style={{position: 'absolute', bottom: -20, left: 20, zIndex: 2000}}
                    >برگشت به حالت عادی <ReplayIcon fontSize={'small'}/>
                    </Fab>
                </Zoom>
            </div>
            <LoadingView loading={loading || containerLoading}/>
            <DialogContent style={{height: '29vh', padding: 0}}>
                <CustomTable
                    rows={receipts.history}
                    columns={columnGenerator({dateFormat, t})}
                    showPagination={false}
                />
            </DialogContent>
        </Dialog>
    )
}



const columnGenerator = ({dateFormat, t}) => {
    const handleFormatDate = (row, key) => dateFormat(row[key])
    const generateStatusCodeToNotation = (row, key) => t(`chequeList.table.statuses.${TRANSLATION_KEY_FOR_CHEQUE_STATUS[row[key]]}`)
    return [
        { key: 'date_time',format: handleFormatDate, label: t("chequeList.modals.transactionList.datetime"), width: '12%', visible: true },
        { key: 'journal_id', label: t("chequeList.modals.transactionList.journal_id"), width: '15%', visible: true,link: "/panel/detail-journal/%id", linkKeyParam: "journal_id"},
        { key: 'cheque_status', format: generateStatusCodeToNotation, label:  t("chequeList.modals.transactionList.status"), width: '16%', visible: true},
        { key: 'description', label:  t("chequeList.modals.transactionList.description"), visible: true, longText: true, width: '30%' },
    ]
}

export default ChequeReceiptsModal