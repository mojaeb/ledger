import React, { useState } from 'react'
import { Button, CircularProgress, TextField, Typography } from '@mui/material'
import { inputBookStyles } from '../../material/styles/initial.style'
import { useTranslation } from 'react-i18next'
import validator from 'validator'
import useReq from '../../utils/services/journals/useReq'
import { getBooksURL } from '../../utils/urls'
import useEnv from '../../utils/useEnv'
import MomentDatePicker from '../../material/momentDatePicker'
import Divider from '@mui/material/Divider'

export default function InputBook({onBack}) {
  const { t } = useTranslation()
  const { classes } = inputBookStyles()
  const [text, setText] = useState("")
  const [date, setDate] = useState({start: null, end: null})
  const [loadStatus, setLoadStatus] = useState(false)
  const [req] = useReq()
  const {successToast, errorToast, redicet} = useEnv()
  function handleSetText(e) {
    setText(e.target.value)
  }
  function handleSaveBook() {
    setLoadStatus(true)
    if (!validator.isEmpty(text) && date.start && date.end) {
      req(getBooksURL, 'post', {
        "name": text,
        "start_date": new Date(date.start).toJSON(),
        "end_date": new Date(date.end).toJSON(),
        "status": "active"
      })
          .then(res => onBack())
          .then(() => {setLoadStatus(false)})
    } else {
      if (validator.isEmpty(text)) errorToast("alarms.set_name_book", true)
      else if (!date.from && !date.to) errorToast("alarms.set_date_book", true)
      setLoadStatus(false)
    }
  }
  return (
    <div
      className={classes.details}
      style={{
        marginTop: 30,
        alignItems: "center",
      }}
    >
      <div style={{ textAlign: "center", marginBottom:10 }}>
        <Typography variant="h5">{t("book.primary")}</Typography>
        <Typography variant="body2" color="textSecondary">
          {t("book.secondary")}
        </Typography>
      </div>
      <div style={{padding: 10, display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', marginBottom: 20}}>
        <div style={{ width: '80%' , marginBottom: 15}}>
          <TextField
              autoFocus={true}
              fullWidth={true}
              variant={'outlined'}
              size={'small'}
              placeholder={t("book.placeholder")}
              onChange={e => handleSetText(e)}
              value={text}
          />
        </div>
        <div style={{ width: '80%', display: 'grid', gridGap: 10, gridTemplateColumns: 'auto auto' }}>
          <MomentDatePicker
              style={{}}
              name={"toDate"}
              isClickable={true}
              value={date.start}
              onDateChange={d => setDate({...date, start: d})}
              label={t("from_date")}
              inputVariant={'outlined'}
              inputSize={'small'}
          />
          <MomentDatePicker
              style={{}}
              name={"toDate"}
              isClickable={true}
              value={date.end}
              inputVariant={'outlined'}
              inputSize={'small'}
              onDateChange={d => setDate({...date, end: d})}
              label={t("to_date")}
          />
        </div>
      </div>
      <Divider/>
      <div style={{ flexGrow: 1, margin: 10, display: 'flex', flexDirection: 'row-reverse' }}>
        <Button
          variant="outlined"
          style={{ marginRight: 10, marginLeft: 10 }}
          onClick={() => handleSaveBook()}
          disabled={loadStatus}
          color="primary"
        >
          <Typography variant="body2">{t("book.save")}</Typography>
          &nbsp;
          {loadStatus ? <CircularProgress size={15} /> : ""}
        </Button>
        <Button variant="text" onClick={() => setText("")}>
          <Typography variant="body2">{t("book.clear")}</Typography>
        </Button>
      </div>
    </div>
  )
}
