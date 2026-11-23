import React from 'react'
import TextField from '@mui/material/TextField'
import Autocomplete from '@mui/lab/Autocomplete'

function AutocompleteField({ onChange, options, value, style, label, getOptionLabel, size, variant, ...props }) {
    return (
        <Autocomplete
            options={options}
            autoHighlight
            freeSolo
            clearOnBlur={true}
            getOptionLabel={getOptionLabel ? getOptionLabel : (option) => option.name}
            onChange={(_ , value) => onChange(value)}
            value={value}
            style={style}
            renderInput={(params) => <TextField {...params} size={size} variant={variant} label={label} />}
            {...props}
        />
    )
}


export default AutocompleteField