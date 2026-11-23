import React, { useState } from "react"
import { Snackbar, SnackbarContent, IconButton } from "@mui/material"
import clsx from "clsx"
import CloseIcon from "@mui/icons-material/Close"
import CheckCircleIcon from "@mui/icons-material/CheckCircleOutlineSharp"
import WarningIcon from "@mui/icons-material/Warning"
import ErrorIcon from "@mui/icons-material/Error"
import InfoIcon from "@mui/icons-material/Info"
import { makeStyles } from 'tss-react/mui'
import { green, amber } from "@mui/material/colors"
import { useSelector, useDispatch } from "react-redux"
import { handleCloseToast } from "../services/actions/events.action"
const variantIcon = {
  success: CheckCircleIcon,
  warning: WarningIcon,
  error: ErrorIcon,
  info: InfoIcon,
}

const useStyles1 = makeStyles()(theme => ({
  success: {
    backgroundColor: green[600],
  },
  error: {
    backgroundColor: theme.palette.error.dark,
  },
  info: {
    backgroundColor: theme.palette.primary.main,
  },
  warning: {
    backgroundColor: amber[700],
  },
  icon: {
    fontSize: 20,
  },
  iconVariant: {
    opacity: 0.9,
    marginRight: theme.spacing(1),
    marginLeft: theme.spacing(1),
  },
  message: {
    display: "flex",
    alignItems: "center",
  },
}))

function MySnackbarContentWrapper(props) {
  const { classes } = useStyles1()
  const { className, message, onClose, variant, ...other } = props
  const Icon = variantIcon[variant]

  return (
    <SnackbarContent
      className={clsx(classes[variant], className)}
      aria-describedby="client-snackbar"
      message={
        <span id="client-snackbar" className={classes.message}>
          <Icon className={clsx(classes.icon, classes.iconVariant)} />
          {message}
        </span>
      }
      {...other}
    />
  )
}

export default function Toasts() {
  const { toast } = useSelector(state => state.events)
  const { displayDirection } = useSelector(state => state.view)
  const dispatch = useDispatch()
  function handleClose() {
    handleCloseToast(dispatch)
  }

  return (
    <Snackbar
      anchorOrigin={{
        vertical: "bottom",
        horizontal: displayDirection ? "left" : "right",
      }}
      open={toast.open}
      autoHideDuration={6000}
      onClose={handleClose}
    >
      <MySnackbarContentWrapper
        onClose={handleClose}
        variant={toast.type}
        message={toast.message}
      />
    </Snackbar>
  )
}
