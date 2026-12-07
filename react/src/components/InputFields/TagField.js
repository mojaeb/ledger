import React, { useState } from 'react'
import TextField from '../../components/InputFields/TextField'
import InputAdornment from '@mui/material/InputAdornment'
import { Chip } from '@mui/material'
import { makeStyles } from 'tss-react/mui'

const useStyles = makeStyles()(theme => ({
    inputRoot: {
        // flexWrap: 'wrap',
    },

}))
// TODO handle styles when overflow from input field

export default function TagField({value, onChange, variant, size, regexCondition, ...props}) {
    const { classes } = useStyles()
    const [textState, setTextState] = useState('')
    const handleChange = (e) => {
        const condition = regexCondition ? regexCondition:  / |\n|,|;/
        const slicedValue = e.target.value.toString().split(condition)
        const valueWithoutTags = slicedValue[slicedValue.length - 1]

        const tags = slicedValue.slice(0, -1).filter(i => i !== '')
        if (tags.length > 0) {
            onChange([...value, ...tags])
        }
        setTextState(valueWithoutTags)
        // onChange({...e, target: {...e.target, value: e.target.value + firstValue}})
    }
    const handleDeleteItem = index => () => {
        onChange(value.filter((_, i) => i !== index))
    }
    const handleAddWhenBlur = () => {
        if (textState !== '') {
            onChange([...value, textState])
            setTextState('')
        }
    }

    return (
        <TextField
            value={textState}
            onChange={handleChange}
            variant={variant}
            size={size}
            multiline={true}
            onBlur={handleAddWhenBlur}
            InputProps={{
                className: classes.inputRoot,
                startAdornment: (
                    <InputAdornment position={'start'} >

                            {value.map((i, index) => {
                                return (
                                    <Chip
                                        key={`${i}-${index}`}
                                        label={i}
                                        style={{marginRight: 5}}
                                        onDelete={handleDeleteItem(index)}
                                        color="primary"
                                        size={'small'}
                                    />
                                )
                            })}

                    </InputAdornment>
                )
            }}
            {...props}
        />

    )
}
