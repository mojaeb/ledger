import React from "react"
import {
  Typography,
  Grid,
  FormControl,
  Select,
  MenuItem,
} from "@mui/material"
import { useTranslation } from "react-i18next"
import { useSelector, useDispatch } from "react-redux"
import { handleSetSettings } from "../../services/actions/view.action"
export default function DateTypeInput() {
  const { t } = useTranslation()
  const dispatch = useDispatch()
  const { settings } = useSelector(state => state.view)
  function handleChangeDateType(event) {
    // setDateType(event.target.value);
    handleSetSettings(dispatch, { ...settings, dateType: event.target.value })
  }
  return (
    <Grid item style={{ margin: 10 }}>
      <Grid
        container
        direction="row"
        justify="space-between"
        alignItems="center"
      >
        <Grid item>
          <Typography size="small">{t("modal.date")}</Typography>
        </Grid>
        <Grid item>
          <FormControl>
            <Select value={settings.dateType} onChange={handleChangeDateType}>
              <MenuItem value="jalaali">شمسی</MenuItem>
              {/* <MenuItem value="qamari">qamari</MenuItem> */}
              <MenuItem value="miladi">Georgian</MenuItem>
            </Select>
          </FormControl>
        </Grid>
      </Grid>
    </Grid>
  )
}
