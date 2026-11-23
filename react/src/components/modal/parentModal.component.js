import React from "react"
import { makeStyles } from 'tss-react/mui'
import { Modal, Grid, Card } from "@mui/material"

const styles = makeStyles()(theme => ({
  modalCard: {
    outline: "none",
  },
  modal: {
    display: "flex",
    justifyContent: "center",
    outline: "none",
    alignItems: "center",
  },
}))

export default function ParentModal(props) {
  const { classes } = styles()
  return (
    <div>
      <Modal className={classes.modal} open={props.status}>
        <Grid container justify="center">
          <Grid item xs={10} lg={4}>
            {props.children}
          </Grid>
        </Grid>
      </Modal>
    </div>
  )
}
