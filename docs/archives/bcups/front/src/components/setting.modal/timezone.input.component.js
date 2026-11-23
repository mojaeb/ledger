import React from "react"
import {
  Grid,
  Typography,
  FormControl,
  Select,
  MenuItem,
} from "@mui/material"

import { useTranslation } from "react-i18next"
import { useSelector, useDispatch } from "react-redux"
import {
  handleSetSettings,
} from "../../services/actions/view.action"
const zones = [
  {
    value: "Asia/Tehran",
    label: "Iran Standard Time",
  },
  {
    value: "America/Los_Angeles",
    label: "America (Los Angeles)",
  },
]

export default function TimeZoneInput() {
  const dispatch = useDispatch()
  const { t } = useTranslation()
  const { settings } = useSelector(state => state.view)
  function handleChangeTimezone(event) {
    handleSetSettings(dispatch, {
      ...settings,
      timeZone: {
        label: event.currentTarget.getAttribute("label"),
        value: event.target.value,
      },
    })
    // setCountry(event.target.value)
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
          <Typography size="small">{t("modal.zone")}</Typography>
        </Grid>
        <Grid item>
          <FormControl>
            <Select
              value={settings.timeZone.value}
              onChange={handleChangeTimezone}
            >
              {zones.map((zone, index) => (
                <MenuItem value={zone.value} label={zone.label} key={index}>
                  {zone.label}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
        </Grid>
      </Grid>
    </Grid>
  )
}
