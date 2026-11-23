import React from 'react'
import MaterialTextField from '@mui/material/TextField'
import PropTypes from 'prop-types'
import AdornmentLabel from './AdornmentLabel'
import { InputAdornment } from '@mui/material'
import Button from '@mui/material/Button'
import CloseIcon from '@mui/icons-material/Close'


export default function TextField(
    {
        adornmentValue,
        fullWidth,
        autoFocus,
        clearable = false,
        size,
        variant,
        label,
        placeholder,
        value,
        onChange,
        InputProps,
        preventStyle,
        icon,
        inputIcon,
        inputProps,
        readonly,
        ...props
    }) {
    return (
        <MaterialTextField
            fullWidth={fullWidth}
            onChange={onChange}
            size={size}
            // inputProps={{style: {fontSize: 12, paddingTop: 0, paddingBottom: 0}}}
            // inputProps={{style: {fontSize: 12, padding: 10}}}
            // inputProps={{style: {fontSize: 15, padding: '8px 8px'}}}
            autoFocus={autoFocus}
            placeholder={placeholder}
            variant={variant}
            label={label}
            value={value || ""}
            InputProps={{
                startAdornment: ( icon && variant === "outlined") ? (
                    <InputAdornment position={'start'}>
                        {icon}
                    </InputAdornment>
                ) : null,
                endAdornment: clearable && !!value ? (
                    <InputAdornment position={'end'}>
                        <Button
                            size={'small'}
                            onClick={e => onChange &&  onChange({ target: {value: ""}})}
                            variant={'text'}
                            style={{padding: 3, minWidth: 'auto'}}
                            color={'primary'}
                        >
                            <CloseIcon
                                fontSize={'small'}
                                color={'inherit'}
                            />
                        </Button>
                    </InputAdornment>
                ) : Boolean(adornmentValue) ? (
                    <AdornmentLabel style={{padding: 2, maxWidth: 'auto', minWidth: 'auto'}}>
                        {adornmentValue}
                    </AdornmentLabel>
                ): null,
                ...InputProps,
            }}
            inputProps={{
                readOnly: Boolean(readonly),
                disabled: Boolean(readonly),
                ...inputProps,
            }}
            {...props}
        />
    )
}


TextField.propTypes = {
    adornmentLabel: PropTypes.string,
}
