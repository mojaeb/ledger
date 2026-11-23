import React from 'react';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import Typography from '@mui/material/Typography'
import CircularProgress from '@mui/material/CircularProgress'

export default function ActionDialog({
    open,
    onClose,
    title,
    content,
    actions = {
        color: 'primary',
        click: '',
        close: '',
    },
    onClick,
    loading,
    adornmentAction = null,
}) {

    return (
        <Dialog open={open} onClose={onClose} fullWidth={true} maxWidth={'sm'}>
            <DialogTitle>
                {title}
            </DialogTitle>
            <DialogContent>
                <Typography>
                    {content}
                </Typography>
            </DialogContent>
            <DialogActions style={{display: 'flex', flexDirection: 'row', alignItems: 'center'}}>
                {adornmentAction}
                <Button onClick={onClose}>
                    {actions.close}
                </Button> &nbsp;&nbsp;
                <Button disabled={loading} onClick={onClick} variant={'contained'} color={actions.color} autoFocus>
                    {actions.click}{loading && <span>&nbsp;&nbsp;<CircularProgress size={10}/></span>}
                </Button>
            </DialogActions>
        </Dialog>
    );
}

