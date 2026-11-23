import React, { useEffect, useState } from 'react'
import { makeStyles } from 'tss-react/mui'
import { blue } from '@mui/material/colors'
import {
    Modal,
    Grid,
    Paper,
    IconButton,
    Fab,
    Button,
    Backdrop,
    CircularProgress, Dialog,
} from '@mui/material'

import CloseIcon from '@mui/icons-material/Close'
import EditIcon from '@mui/icons-material/Edit'
import DeleteIcon from '@mui/icons-material/Delete'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import PropTypes from 'prop-types'
import useEnv from '../utils/useEnv'
import useReq from '../utils/services/journals/useReq'
import { getAccountDetailByIdURL } from '../utils/urls'
import { NegativeNumberWrapper } from '../utils/thousandSeparate'
import useLoading from '../utils/hooks/useLoading'
import useRedirect from '../utils/hooks/useRedirect'
import handleGetIdAndDelete from './modal/dialogs/handlers/handleDeleteAccount'
import DeleteAccountDialog from './modal/dialogs/delete.account.dialog.component'
import CreateAccountModal from './modal/createAccounts.modal.component'




const useStyles = makeStyles()(theme => {
    return {
        header: {
            backgroundColor: theme.palette.mode === "dark" ? theme.palette.grey[800] :theme.palette.primary.main,
            // height: '16vh',
            boxShadow: theme.palette.mode === "dark" ? '1px 3px 7px #00000044': 'unset',
            display: 'flex',
            flexDirection: 'column',
            justifyContent: 'space-between',
            position: 'relative',
        },
        body: {},
        modal: {
            display: 'flex',
            justifyContent: 'center',
            alignItems: 'center',
            outline: "none",
        },

        topSheet: {
            padding: '10px 10px 0',
            color: '#fff',
            display: 'flex',
            flexDirection: 'row-reverse',
            justifyContent: 'flex-start',
        },
        fabIcon: {
            position: 'absolute',
            bottom: 0,
            transform: 'translate(25%, 50%)' ,


        },
        modalCard: {
            outline: "none",
        },

        accountName: {
            color: '#fff',
            padding: '0px 20px 30px',
            fontSize: 18,
            margin: 0,
            '& span': {
                padding: '2px 5px',
                fontSize: 12,
                display: 'inline-block',
                fontWeight: 'bold',
                backgroundColor: '#00000014',
                borderRadius: 5
            },
        },
        listItem: {
            padding: '8px 0',
            display: 'flex',
            flexDirection: 'row',
            alignItems: 'center',

        },
        balance: {
            flexDirection: 'column',
            textAlign: 'center',
            background: theme.palette.lightPrimary,
            padding: 10,
            marginTop: 10,
            borderRadius: theme.shape.borderRadius
        },
        paperSheet: {
            width: 400,
            overflow: 'hidden',
            // backgroundColor: theme.palette.mode === "dark" ? theme.palette.grey[700] : 'unset'
        }
    }
})

const initialState = {
    account: {},
    transaction_count: null,
    turnover: {total_debit: null, total_credit: null, balance: null},
}


function DetailAccountDialog(props) {
    const { classes } = useStyles()
    const { data: { selected }, handleCloseAccountMenu, accountsTable} = props
    const [openDeleteDialog, setOpenDeleteDialog] = useState(false)
    const [openEditAccountModal, setOpenEditAccountModal] = useState(false)
    const [openEditExtraAccountModal, setOpenEditExtraAccountModal] = useState(false)
    const {t, bookId} = useEnv()
    const redirect = useRedirect()
    const [req] = useReq();
    const {loading, stopLoading, playLoading} = useLoading()
    const { onClose, selectedValue, open } = props
    const handleClose = () => {
        onClose(selectedValue)
    }
    const handleCloseModal = () => {
        handleCloseAccountMenu();
        setOpenDeleteDialog(false)
        setOpenEditAccountModal(false)
        setOpenEditExtraAccountModal(false)
    }
    const [state, setState] = useState(initialState)

    useEffect(() => {
        if (props.data.selected && props.data.selected.id && open) {
            playLoading()
            req(getAccountDetailByIdURL(props.data.selected && props.data.selected.id, bookId))
                .then(res => {
                    setState({...res.data.data})
                    stopLoading()
                })
        }
    }, [open, selected])

    const handleGoToTurnover = () => {
        redirect(`/panel/reports/turnover?id=${props.data.selected && props.data.selected.id}`)
    }
    const handleGoJournalsList = () => {
        redirect(`/panel/reports/turnover?id=${props.data.selected && props.data.selected.id}&name=${props.data.selected && props.data.selected.name}`)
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
                            <IconButton size={'small'} color={'inherit'} onClick={props.onClose}><CloseIcon/></IconButton>
                            &nbsp;&nbsp;
                            <IconButton size={'small'} onClick={() => setOpenDeleteDialog(!openDeleteDialog)} color={'inherit'}><DeleteIcon/></IconButton>
                            {loading ? (
                                <div style={{flex: 1, padding: '0 10px'}}>
                                    <CircularProgress color={'inherit'} size={12}/>
                                </div>
                            ): null}
                        </div>
                        <p className={classes.accountName}><span>{selected.code}</span>&nbsp;{selected.accountName}</p>
                        <Fab
                            className={classes.fabIcon}
                            onClick={() => setOpenEditAccountModal(true)}
                            color={'secondary'} size={'small'}><EditIcon/></Fab>
                    </div>
                    <div style={{ padding: '40px 20px 20px', display: 'flex', flexDirection: 'column'}}>
                        <div className={classes.listItem} style={{padding: '8px 0'}}>
                            {/*<SubjectIcon color={'action'}/>&nbsp;&nbsp;*/}
                            <b>{t("detail-accounts.journal-list")}</b> : {state.transaction_count}
                            <div style={{justifyContent: 'flex-end',display: 'flex',flex: 1 }}>
                                {/*<Button*/}
                                {/*    color={'primary'}*/}
                                {/*    variant={'outlined'}*/}
                                {/*    onClick={handleGoJournalsList}*/}
                                {/*    size={"small"}>*/}
                                {/*    {t("detail-accounts.see-journal-list")}*/}
                                {/*    <ArrowBackIcon fontSize={'small'} />*/}
                                {/*</Button>*/}
                            </div>
                        </div>
                        <div className={classes.listItem}>
                            <b>{t("detail-accounts.related-extra-account")}</b>
                            <div style={{justifyContent: 'flex-end',display: 'flex',flex: 1 }}>
                                <Button
                                    color={'primary'}
                                    variant={'outlined'}
                                    onClick={() => setOpenEditExtraAccountModal(true)}
                                    size={"small"}>
                                    {t("detail-accounts.edit-related-extra-account")}
                                    <ArrowBackIcon fontSize={'small'} />
                                </Button>
                            </div>
                        </div>
                        <div className={classes.listItem}>
                            {/*<PlaylistAddIcon color={'action'}/>&nbsp;&nbsp;*/}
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
                            {/*<PlaylistAddIcon color={'action'}/>&nbsp;&nbsp;*/}
                            <b>{t("detail-accounts.total-credit")}</b> :&nbsp;
                            <NegativeNumberWrapper number={state.turnover.total_credit} ltr thousandSeparate/>
                        </div>

                        <div className={[classes.listItem, classes.balance].join(" ")}>
                            <b style={{fontSize: 20}}>{t("detail-accounts.reminder")}: </b>
                            <NegativeNumberWrapper style={{fontSize: 25, fontWeight: 'bold'}} ltr number={state.turnover.balance} thousandSeparate/>
                        </div>

                    </div>
                </Paper>
            </Modal>




            {/*dialogs for manage selected account */}
            <Dialog
                open={openDeleteDialog}
                onClose={handleCloseAccountMenu}
            >
                <DeleteAccountDialog
                    handleClose={() => setOpenDeleteDialog(!openDeleteDialog)}
                    handleCloseWhenSucceed={handleCloseModal}
                    datas={{
                        id: selected.itemId,
                        parentId: selected.parentId,
                        accountsTable: accountsTable,
                        name: selected.accountName,
                        handler: handleGetIdAndDelete,
                    }}
                />
            </Dialog>

            <Modal className={classes.modal} open={openEditExtraAccountModal}>
                <Grid container justify="center">
                    <Grid item xs={10} lg={4}>
                        <CreateAccountModal
                            handleClose={handleCloseModal}
                            datas={{ isEdited: true, index: 1, id: selected.itemId, selected}}
                        />
                    </Grid>
                </Grid>
            </Modal>

            <Modal className={classes.modal} open={openEditAccountModal}>
                <Grid container justify="center">
                    <Grid item xs={10} lg={4}>
                        <CreateAccountModal
                            handleClose={handleCloseModal}
                            datas={{ isEdited: true, index: 0, id: selected.itemId, selected}}
                        />
                    </Grid>
                </Grid>
            </Modal>


        </div>
    )
}





DetailAccountDialog.propTypes = {
    onClose: PropTypes.func.isRequired,
    open: PropTypes.bool.isRequired,
}


export default DetailAccountDialog