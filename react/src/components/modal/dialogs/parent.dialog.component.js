import React, { useState } from "react"
import { Dialog } from "@mui/material"

export default function ParentDialog(props) {
  return (
    <Dialog
      open={props.status}
      onClose={props.handleClose}
      aria-labelledby="alert-dialog-title"
      aria-describedby="alert-dialog-description"
    >
      {props.children}
    </Dialog>
  )
}
