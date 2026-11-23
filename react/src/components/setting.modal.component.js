import React from "react"
import { Modal } from "@mui/material"
import DateTypeInput from "./setting.modal/datetype.input.component"
import TimeZoneInput from "./setting.modal/timezone.input.component"
import LanguageInput from "./setting.modal/language.input.component"
import DarkModeInput from "./setting.modal/darkmode.input.component"
import { Paper, Grid } from "@mui/material"

import { paperModal } from "../material/styles/initial.style"
import { useSelector, useDispatch } from "react-redux"
import { modalCloseDispatch } from "../services/actions/view.action"

export default function SettingModal() {
  const { modalStatus } = useSelector(state => state.view)
  const dispatch = useDispatch()
  const { classes } = paperModal()
  return (
    <Modal
      aria-labelledby="simple-modal-title"
      aria-describedby="simple-modal-description"
      open={modalStatus}
      onClose={() => modalCloseDispatch(dispatch)}
      style={{
        display: "flex",
        justifyContent: "center",
        alignItems: "center",
      }}
    >
      <Paper className={classes.paper}>
        <Grid container style={{ height: "100%" }} direction="column">
          <Grid item className={classes.Grid1}>
            <Grid
              container
              justify="space-between"
              direction={"column"}
              className={classes.Grid2}
            >
              <LanguageInput />
              <DarkModeInput />
              <TimeZoneInput />
              <DateTypeInput />
            </Grid>
          </Grid>
        </Grid>
      </Paper>
    </Modal>
  )
}
