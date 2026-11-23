import React, { useEffect, useState } from 'react'
import { Backdrop, Button, CircularProgress, Fab, Grid, IconButton, Modal, Paper } from '@mui/material'
import CloseIcon from '@mui/icons-material/Close'
import EditIcon from '@mui/icons-material/Edit'
import DeleteIcon from '@mui/icons-material/Delete'
import ContactPageIcon from '@mui/icons-material/ContactPage'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import PropTypes from 'prop-types'
import useEnv from '../utils/useEnv'
import useReq from '../utils/services/journals/useReq'
import { getAccountExtraAccountDetailByIdURL, getAccountsByExtraAccountIdURL } from '../utils/urls'
import { NegativeNumberWrapper } from '../utils/thousandSeparate'
import useLoading from '../utils/hooks/useLoading'
import useRedirect from '../utils/hooks/useRedirect'
import useDetailExtraAccountStyles from './styles/DetailExtraAccountStyles'
import ActionDialog from './modal/ActionDialog'
import CreateExtraAccountModal from './modal/create.extra.account.modal.component'
import SearchableList from './searchableList.component'


const initialState = {
    account: {},
    transaction_count: null,
    turnover: {total_debit: null, total_credit: null, balance: null},
}



const REPLACEMENT_DATA = {
    code: '',
    name: '',
    id: null
}


function DetailExtraAccountDialog({onDelete, onSuccessEdit, onPersonDetails, isPerson, onClose, data, open, ...props}) {
    const { classes } = useDetailExtraAccountStyles()
    const selected = data || REPLACEMENT_DATA
    const [state, setState] = useState(initialState);
    const [openDeleteDialog, setOpenDeleteDialog] = useState(false)
    const [openEditExtraAccountModal, setOpenExtraAccountModal] = useState(false);
    const [account, setAccount] = useState(null)


    const {t, bookId} = useEnv()
    const redirect = useRedirect()
    const [req] = useReq();
    const {loading, stopLoading, playLoading} = useLoading()

    const handleClose = () => onClose();
    const handleCloseDeleteDialog = () => setOpenDeleteDialog(false);

    useEffect(() => {
        if (!open) {
            setAccount(null)
        }
        if (selected && selected.id && open) {
            playLoading()
            req(getAccountExtraAccountDetailByIdURL(selected.id, account && account.id, bookId))
                .then(res => {
                    setState(() => {
                        return {...res.data.data}
                    })
                    stopLoading()
                })
        }
    }, [open, selected, account])

    const handleGoToTurnover = () => {
        redirect(`/panel/reports/turnover?extraId=${selected && selected.id}${account ? `&id=${account.id}` : ''}`)
    }
    const handleSuccessEditExtraAccount = (...d) => {
        onClose()
        onSuccessEdit(...d)
    }
    const handleDelete = () => {
        onDelete();
        onClose();
        setOpenDeleteDialog(false);
    }
    return (
        <div>
            <Modal
                fullWidth={true}
                maxWidth={'xs'}
                onClose={handleClose}
                className={classes.modal}
                closeAfterTransition
                BackdropComponent={Backdrop}
                BackdropProps={{
                    transitionDuration: 100,
                }}
                open={open}>
                <Paper className={classes.paperSheet}>
                    <div className={classes.header}>
                        <div className={classes.topSheet}>
                            <IconButton size={'small'} color={'inherit'} onClick={handleClose}><CloseIcon/></IconButton>
                            &nbsp;&nbsp;
                            <IconButton size={'small'} onClick={() => setOpenDeleteDialog(!openDeleteDialog)} color={'inherit'}><DeleteIcon/></IconButton>
                            {isPerson && <IconButton size={'small'} color={'inherit'} aria-label={t('person-details.title')} onClick={() => onPersonDetails(selected.id)}><ContactPageIcon /></IconButton>}
                            {loading ? (
                                <div style={{flex: 1, padding: '0 10px'}}>
                                    <CircularProgress color={'inherit'} size={12}/>
                                </div>
                            ): null}
                        </div>
                        <p className={classes.accountName}><span>{selected.code}</span>&nbsp;{selected.name}</p>
                        <Fab
                            className={classes.fabIcon}
                            onClick={() => setOpenExtraAccountModal(true)}
                            color={'secondary'} size={'small'}><EditIcon/></Fab>
                    </div>

                    <div style={{ padding: '40px 20px 20px', display: 'flex', flexDirection: 'column'}}>
                        <div className={classes.listItem}>
                            <b>حساب های معین مرتبط</b> :&nbsp;
                            <div style={{justifyContent: 'flex-end',display: 'flex',flex: 1 }}>
                                <SearchableList
                                    uri={getAccountsByExtraAccountIdURL}
                                    linkParams={selected && selected.id}
                                    childBy={i => `${i.code} ${i.name}`}
                                    value={account}
                                    variant={'outlined'}
                                    size={"small"}
                                    style={{width: '90%'}}
                                    // variant={'outlined'}
                                    // size={'small'}

                                    placeholder={"حساب معین"}
                                    onChange={value => setAccount(value)}
                                />
                            </div>
                        </div>
                        <div className={classes.listItem} style={{padding: '8px 0'}}>
                            <b>{t("detail-accounts.journal-list")}</b> : {state.transaction_count}
                        </div>
                        <div className={classes.listItem}>
                            <b>{t("detail-accounts.total-debit")}</b> :&nbsp;
                            <NegativeNumberWrapper number={state.turnover.total_debit} ltr thousandSeparate/>
                            <div style={{justifyContent: 'flex-end',display: 'flex',flex: 1 }}>
                                <Button
                                    color={'primary'}
                                    variant={'outlined'}
                                    onClick={handleGoToTurnover}
                                    size={"small"}>
                                    {t("detail-accounts.see-turnover")}
                                    <ArrowBackIcon fontSize={'small'} />
                                </Button>
                            </div>
                        </div>
                        <div className={classes.listItem}>
                            <b>{t("detail-accounts.total-credit")}</b> :&nbsp;
                            <NegativeNumberWrapper number={state.turnover.total_credit} ltr thousandSeparate />
                        </div>
                        <div className={[classes.listItem, classes.balance].join(" ")}>
                            <b style={{fontSize: 20}}>{t("detail-accounts.reminder")}: </b>
                            <NegativeNumberWrapper style={{fontSize: 25, fontWeight: 'bold'}} ltr number={state.turnover.balance} thousandSeparate/>
                        </div>
                    </div>

                </Paper>
            </Modal>


            <CreateExtraAccountModal
                open={openEditExtraAccountModal}
                onClose={() => setOpenExtraAccountModal(false)}
                onSuccess={handleSuccessEditExtraAccount}
                datas={{ extra: selected, isEdit: true}}
            />

            <ActionDialog
                onClick={handleDelete}
                onClose={handleCloseDeleteDialog}
                open={Boolean(openDeleteDialog)}
                title={t("extra-accounts.modal.delete.title")}
                content={t("extra-accounts.modal.delete.message").replace(/{s}/, `' ${selected && selected.name} '`)}
                actions={{close: t("extra-accounts.modal.delete.buttons.no"), click: t("extra-accounts.modal.delete.buttons.yes"), color: 'secondary'}}
            />
        </div>
    )
}

DetailExtraAccountDialog.propTypes = {
    onClose: PropTypes.func.isRequired,
    open: PropTypes.bool.isRequired,
}


export default DetailExtraAccountDialog
