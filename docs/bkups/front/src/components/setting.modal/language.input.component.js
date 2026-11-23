import React from "react"
import {
  Grid,
  Typography,
  FormControl,
  Select,
  MenuItem,
} from "@mui/material"
import languages from "../../configs/languages.config"
import { useSelector, useDispatch } from "react-redux"
import { handleSetSettings } from "../../services/actions/view.action"
import { useTranslation } from "react-i18next"

export default function LanguageInput() {
  const { settings } = useSelector(state => state.view)
  const dispatch = useDispatch()
  const { i18n } = useTranslation()
  const { t } = useTranslation()
  async function handleChangeLang(event) {
    const { value } = event.target
    handleSetSettings(dispatch, { ...settings, lang: value })
    await i18n.changeLanguage(value)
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
          <Typography size="small">{t("modal.lang")}</Typography>
        </Grid>
        <Grid item>
          <FormControl>
            <Select value={settings.lang} onChange={handleChangeLang}>
              {languages.map((param, index) => (
                <MenuItem value={param.index} key={index}>
                  {param.value}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
        </Grid>
      </Grid>
    </Grid>
  )
}
