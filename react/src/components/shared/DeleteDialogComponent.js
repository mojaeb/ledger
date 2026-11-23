import React from 'react';
import { Button, DialogActions, DialogContent, DialogContentText, DialogTitle } from '@mui/material'



export default function DeleteDialogComponent({titleText, contentText, agreeText, cancelText, onAgree, onClose, loading}) {
    return (
        <React.Fragment>
            <DialogTitle id="alert-dialog-title">{titleText}</DialogTitle>
            <DialogContent>
                <DialogContentText id="alert-dialog-description">{contentText}</DialogContentText>
            </DialogContent>
            <DialogActions>
                <Button onClick={onClose} color="secondary" disabled={loading}>
                    {cancelText}
                </Button> &nbsp;&nbsp;
                <Button onClick={onAgree} color="secondary" variant="contained" disabled={loading}>
                    {agreeText}
                </Button>
            </DialogActions>
        </React.Fragment>
    )
}