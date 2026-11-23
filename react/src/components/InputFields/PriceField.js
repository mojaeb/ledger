import React from 'react'
import NumberFormatCustom from '../shared/NmberFormatCustom'
import TextField from '../../components/InputFields/TextField'
import { Button } from '@mui/material'
import AdornmentLabel from './AdornmentLabel'
import Typography from '@mui/material/Typography'
import ArrowDropDownIcon from '@mui/icons-material/ArrowDropDown'


export default function PriceField(
    {
        label,
        variant,
        readonly,
        onClickAdornmentDropDown,
        adornmentButtonLabel,
        onClickAdornmentButton,
        size,
        adornmentValue,
        adornmentStyle,
        inputProps,
        value,
        adornmentButtonProps,
        ...props
    }) {

    return (
        <TextField
            label={label}
            variant={variant}
            size={size}
            value={value}
            InputProps={{
                inputComponent: NumberFormatCustom,
                endAdornment: (!!onClickAdornmentButton) ? (
                    <div style={{ display: 'flex', flexDirection: 'row-reverse', alignItems: 'center' }}>
                        <Button
                            autoFocus={false}
                            tabIndex={-1}
                            variant={'contained'}
                            size={'small'}
                            onClick={onClickAdornmentButton}
                            color={'primary'}
                            {...adornmentButtonProps}
                        >
                            {adornmentButtonLabel}
                        </Button>
                    </div>
                ) : (adornmentValue || onClickAdornmentDropDown) ? (
                    <AdornmentLabel
                        adornmentButtonProps={adornmentButtonProps}
                        onClick={onClickAdornmentDropDown}
                        position={'end'}
                        in={adornmentValue}
                        style={adornmentStyle}
                    >
                        <Typography variant={'body2'} style={{overflow: 'hidden', textOverflow: 'ellipsis',}}>
                            {adornmentValue}
                        </Typography>
                        {!!onClickAdornmentDropDown ? (
                            <ArrowDropDownIcon style={{ marginLeft: -5 }} fontSize={'small'}/>
                        ) : null}
                    </AdornmentLabel>
                ) : null,
            }}
            readonly={readonly}
            inputProps={inputProps}
            {...props}
        />
    )

}