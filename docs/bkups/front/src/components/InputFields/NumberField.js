import React from 'react'
import TextField from '../../components/InputFields/TextField'
import { NumberFormatInputComponent } from '../shared/NmberFormatCustom'
import { Button, InputAdornment } from '@mui/material'
import AdornmentLabel from './AdornmentLabel'
import SearchIcon from '@mui/icons-material/Search'
import Fade from '@mui/material/Fade'
import CircularProgress from '@mui/material/CircularProgress'
import IconButton from '@mui/material/IconButton'
import ArrowDropDownIcon from '@mui/icons-material/ArrowDropDown'
import Typography from '@mui/material/Typography'


export default function NumberField(
    {
        readonly,
        adornmentValue,
        adornmentStyle,
        value,
        onChange,
        prefix,
        onClickAdornmentButton,
        onClickAdornmentDropDown,
        adornmentButtonLabel,
        ...props
    }) {
    return (
        <TextField
            onChange={onChange}
            value={value}
            readonly={readonly}
            InputProps={{
                inputComponent: NumberFormatInputComponent,
                endAdornment: (!!onClickAdornmentButton) ? (
                    <div style={{ display: 'flex', flexDirection: 'row-reverse', alignItems: 'center' }}>
                        <Button autoFocus={false} tabIndex={-1} variant={'contained'} size={'small'}
                                onClick={onClickAdornmentButton} color={'primary'}>
                            {adornmentButtonLabel}
                        </Button>
                    </div>
                ) : (adornmentValue || onClickAdornmentDropDown || prefix) ? (
                    <AdornmentLabel onClick={onClickAdornmentDropDown} position={'end'} in={adornmentValue || prefix}
                                    style={adornmentStyle}>
                        <Typography variant={'body2'} style={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>
                            {prefix || adornmentValue}
                        </Typography>
                        {!!onClickAdornmentDropDown ? (
                            <ArrowDropDownIcon style={{ marginLeft: -5 }} fontSize={'small'}/>
                        ) : null}
                    </AdornmentLabel>
                ) : null,
            }}
            {...props}
        />
    )
}