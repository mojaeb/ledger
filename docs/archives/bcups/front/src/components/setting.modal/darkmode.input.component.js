import React from "react"
import { Switch, Grid, Typography } from "@mui/material"
import { useTranslation } from "react-i18next"
import { useSelector, useDispatch } from "react-redux"

export default function DarkModeInput() {
    const { t } = useTranslation()
    const dispath = useDispatch()
    const { darkMode } = useSelector(state => state.view)
    const handleSetThemeMode = () => {
        if (darkMode) {
            dispath({ type: "SET_LIGHT" })
        } else {
            dispath({ type: "SET_DARK" })
        }
    }
    return (
        <Grid item style={{ margin: 10 }}>
            <Grid container direction="row" justify="space-between" alignItems="center">
                <Grid item>
                    <Typography size="small">{t("modal.dark")}</Typography>
                </Grid>
                <Grid item>
                    <Switch color="primary" onChange={handleSetThemeMode} checked={darkMode} />
                </Grid>
            </Grid>
        </Grid>
    )
}
