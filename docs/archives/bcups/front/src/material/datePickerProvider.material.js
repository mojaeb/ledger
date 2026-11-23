import React, { useMemo, useState } from 'react'
import momentJalaali from '../setupMoment'
import { useSelector } from 'react-redux'
import { LocalizationProvider } from '@mui/x-date-pickers/LocalizationProvider'
import { DatePicker } from '@mui/x-date-pickers/DatePicker'
import { AdapterMomentJalaali } from '@mui/x-date-pickers/AdapterMomentJalaali'
import TextField from '@mui/material/TextField'

export default function DatePickerCustom() {
  const { dateType } = useSelector((state) => state.view.settings)
  const [selectedDate, setSelectedDate] = useState(momentJalaali())
  const format = dateType === 'miladi' ? 'YYYY-MM-DD' : 'jYYYY/jMM/jDD'

  return (
    <LocalizationProvider
      dateAdapter={AdapterMomentJalaali}
      adapterLocale="fa"
      dateLibInstance={momentJalaali}
    >
      <DatePicker
        value={selectedDate}
        onChange={setSelectedDate}
        format={format}
        slots={{ textField: TextField }}
      />
    </LocalizationProvider>
  )
}
