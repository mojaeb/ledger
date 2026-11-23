import React from 'react'
import { useSelector } from 'react-redux'
import momentJalaali from '../setupMoment'
import { LocalizationProvider } from '@mui/x-date-pickers/LocalizationProvider'
import { DatePicker } from '@mui/x-date-pickers/DatePicker'
import { AdapterMomentJalaali } from '@mui/x-date-pickers/AdapterMomentJalaali'
import AdornmentLabel from '../components/InputFields/AdornmentLabel'
import { Typography } from '@mui/material'

export const MomentDatePickerProvider = ({ children }) => {
  return (
    <LocalizationProvider
      dateAdapter={AdapterMomentJalaali}
      adapterLocale="fa"
      dateLibInstance={momentJalaali}
    >
      {children}
    </LocalizationProvider>
  )
}

const MomentDatePicker = ({
  onDateChange,
  disabled,
  placeholder,
  value,
  fullWidth,
  inputSize,
  label,
  inputVariant = 'outlined',
  inputProps,
  hasIcon = true,
  ...props
}) => {
  const { dateType } = useSelector((state) => state.view.settings)
  const format = dateType === 'jalaali' ? 'jYYYY/jMM/jDD' : 'YYYY-MM-DD'
  const parsedValue = value
    ? momentJalaali(value)
    : props.defaultValue
      ? momentJalaali(props.defaultValue)
      : null

  const handleChangeDate = (nextValue) => {
    if (!onDateChange) {
      return
    }
    onDateChange(nextValue ? momentJalaali(nextValue).toISOString() : null)
  }

  const handleSetNow = (event) => {
    event.stopPropagation()
    onDateChange?.(new Date().toISOString())
  }

  return (
    <div
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 8,
        width: fullWidth ? '100%' : undefined,
        ...props.style,
      }}
    >
      <DatePicker
        format={format}
        value={parsedValue}
        onChange={handleChangeDate}
        disabled={disabled}
        label={label}
        slotProps={{
          textField: {
            id: props.id,
            placeholder,
            fullWidth,
            size: inputSize || 'small',
            variant: inputVariant || 'outlined',
            ...inputProps,
          },
          field: {
            clearable: true,
          },
        }}
        sx={{ flex: fullWidth ? 1 : undefined, minWidth: 0 }}
      />
      <AdornmentLabel
        disabled={disabled}
        onClick={handleSetNow}
        adornmentStyle={{ margin: 0 }}
        style={{ padding: '4px 8px', whiteSpace: 'nowrap' }}
      >
        <Typography variant="body2">امروز</Typography>
      </AdornmentLabel>
    </div>
  )
}

export default MomentDatePicker
