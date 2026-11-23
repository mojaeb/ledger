import React from 'react'
import { makeStyles } from 'tss-react/mui'
import DarkModeInput from './setting.modal/darkmode.input.component'
import TimeZoneInput from './setting.modal/timezone.input.component'
import LanguageInput from './setting.modal/language.input.component'
import DateTypeInput from './setting.modal/datetype.input.component'
import { Grid, Typography } from '@mui/material'
import { paperModal } from '../material/styles/initial.style'
import useRouteName from '../utils/hooks/useRouteName'
import Slider from '@mui/material/Slider'
import Layout from './Layout.component'
import { useDispatch, useSelector } from 'react-redux'
import BusinessSettingsPanel from './business.settings.component'

const useStyles = makeStyles()(theme => ({
  root: {
    display: "flex",
  },
  toolbar: theme.mixins.toolbar,
  content: {
    flexGrow: 1,
    // padding: theme.spacing(3),
  },
  paper: {
    width: "100%",
    // backgroundColor: theme.palette.background.paper,
  },
}))


let fontSizeNumber


export default function SettingComponent() {
  const { classes } = useStyles()
  useRouteName({route: "settings", translation: true})
  const { classes: classes2 } = paperModal()
  const { fontSize } = useSelector(state => state.view)
  const dispatch = useDispatch()


  const handleChangeFontSize = () => {
      dispatch({type: "SET_FONT_SIZE", fontSize: fontSizeNumber})
  }
  const handleChangeNumber = (e, value) => {
    fontSizeNumber = value
  }

  return (
    <Layout>
      <div className={classes.paper}>
        <Grid container style={{ height: "100%" }} direction="column">
          <Grid item xs={12} sm={12} md={6} className={classes2.Grid1}>
            <Grid
                container
                justify="space-between"
                direction={"column"}
                className={classes2.Grid2}
            >
              <LanguageInput />
              {/* <Divider/> */}
              <DarkModeInput />
              {/* <Divider/> */}
              <TimeZoneInput />
              {/* <Divider/> */}
              <DateTypeInput />
              {/*<Grid*/}
              {/*    container*/}
              {/*    direction="row"*/}
              {/*    justify="space-between"*/}
              {/*    alignItems="center"*/}
              {/*>*/}
              {/*  <Grid item>*/}
              {/*    <Typography size="small">اندازه قلم</Typography>*/}
              {/*  </Grid>*/}
              {/*  <div style={{width: 300}}>*/}
              {/*    <Slider*/}
              {/*        defaultValue={fontSize}*/}
              {/*        onChange={handleChangeNumber}*/}
              {/*        onMouseUp={handleChangeFontSize}*/}
              {/*        // getAriaValueText={() => "2"}*/}
              {/*        valueLabelDisplay="auto"*/}
              {/*        step={1}*/}
              {/*        marks*/}
              {/*        min={10}*/}
              {/*        max={20}*/}
              {/*    />*/}
              {/*  </div>*/}
              {/*</Grid>*/}

            </Grid>
          </Grid>
          <Grid item xs={12}>
            <BusinessSettingsPanel />
          </Grid>
        </Grid>
      </div>
    </Layout>
  )
}
