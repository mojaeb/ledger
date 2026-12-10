import React from 'react'
import { useSelector } from 'react-redux'
import momentJalaali from '../setupMoment'
import moment from 'moment'
import { LocalizationProvider } from '@mui/x-date-pickers/LocalizationProvider'
import { DatePicker } from '@mui/x-date-pickers/DatePicker'
import { AdapterMoment } from '@mui/x-date-pickers/AdapterMoment'
import { AdapterMomentJalaali } from '@mui/x-date-pickers/AdapterMomentJalaali'
import { faIR } from '@mui/x-date-pickers/locales'
import AdornmentLabel from '../components/InputFields/AdornmentLabel'
import { Typography } from '@mui/material'

class PersianDateAdapter extends AdapterMomentJalaali {
  constructor(options) {
    super(options)
    const parse = this.parse
    // moment-jalaali reads the Jalali tokens before Moment normalizes localized digits.
    this.parse = (value, format) => {
      const normalized = value.replace(/[۰-۹٠-٩]/g, digit => (
        String(digit.charCodeAt(0) - (digit >= '۰' ? '۰' : '٠').charCodeAt(0))
      ))
      const date = parse(normalized, format)
      if (date?.isValid() && /^jYYYY\/?jMM\/?jDD$/.test(format) &&
          date.clone().locale('en').format(format) !== normalized) {
        return this.moment.invalid()
      }
      return date
    }
  }
}

export const MomentDatePickerProvider = ({ children }) => {
  const isGregorian = useSelector((state) => state.view.settings.dateType === 'miladi')

  return (
    <LocalizationProvider
      dateAdapter={isGregorian ? AdapterMoment : PersianDateAdapter}
      adapterLocale={isGregorian ? 'en' : 'fa'}
      dateLibInstance={isGregorian ? moment : momentJalaali}
      localeText={faIR.components.MuiLocalizationProvider.defaultProps.localeText}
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
  defaultValue,
  fullWidth,
  inputSize,
  label,
  inputVariant = 'outlined',
  inputProps,
  hasIcon = true,
  ...props
}) => {
  const { dateType } = useSelector((state) => state.view.settings)
  const isGregorian = dateType === 'miladi'
  const format = isGregorian ? 'YYYY-MM-DD' : 'jYYYY/jMM/jDD'
  const parseDate = isGregorian ? moment : momentJalaali
  const [uncontrolledValue, setUncontrolledValue] = React.useState(defaultValue ?? null)
  const dateValue = value === undefined ? uncontrolledValue : value
  const currentValue = React.useMemo(
    () => dateValue ? parseDate(dateValue) : null,
    [dateValue, parseDate],
  )

  const handleChangeDate = (nextValue, context) => {
    if (context?.validationError || (nextValue && !nextValue.isValid())) {
      return
    }
    const isoDate = nextValue?.toISOString() ?? null
    if (value === undefined) setUncontrolledValue(isoDate)
    onDateChange?.(isoDate)
  }

  const handleSetNow = (event) => {
    event.stopPropagation()
    handleChangeDate(parseDate())
  }

  return (
    <div
      style={{
        display: 'flex',
        alignItems: 'center',
        flexWrap: 'wrap',
        gap: 8,
        width: fullWidth ? '100%' : undefined,
        ...props.style,
      }}
    >
      <DatePicker
        format={format}
        value={currentValue}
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
          openPickerButton: {
            disabled: !hasIcon,
            sx: { display: hasIcon ? undefined : 'none' },
          },
        }}
        sx={{
          flex: fullWidth ? '1 1 11rem' : '0 1 11rem',
          minWidth: 'min(100%, 11rem)',
          maxWidth: '100%',
        }}
      />
      <AdornmentLabel
        disabled={disabled}
        onClick={handleSetNow}
        adornmentStyle={{ margin: 0, flexShrink: 0 }}
        style={{ padding: '4px 8px', whiteSpace: 'nowrap' }}
      >
        <Typography variant="body2">امروز</Typography>
      </AdornmentLabel>
    </div>
  )
}

export default MomentDatePicker
