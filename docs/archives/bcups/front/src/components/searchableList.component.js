import React, { useEffect, useRef, useState } from 'react'
import { Autocomplete, CircularProgress, InputAdornment, TextField } from '@mui/material'
import { useSelector } from 'react-redux'


import IconButton from '@mui/material/IconButton'
import { Add } from '@mui/icons-material'
import useReq from '../utils/services/journals/useReq'


export default function SearchableList(
    {
        uri,
        onSort,
        required,
        className,
        autofocus = false,
        variant = 'outlined',
        onAdd,
        size = 'small',
        style = null,
        setItem,
        linkParams,
        onChange,
        multiple,
        initialState,
        defaultValue = null,
        value,
        childBy,
        parentBy,
        disabled = false,
        label,
        placeholder,
        isDefaultStyle = true,
        fullWidth = true,
        onAddNew,
        autoSelect,
        onLoad,
        onSuccessFul,
        onDangerous,
        onLoadAutoSelect,
        onSuccessFulAutoSelect,
        onDangerousAutoSelect,
        icon,
        adornment = null,
    }) {
    const token = useSelector(state => state.oidc.user.access_token)
    const { tenant } = useSelector(state => state.view)
    const autoCompleteForwardRef = useRef()
    const [groupOptions, setGroupOptions] = useState([])
    const [open, setOpen] = React.useState(false)
    const loading = open && groupOptions.length === 0
    const [load, setLoad] = useState(false)
    const [req] = useReq()

    const getOptionLabel = (option) => {
        if (option == null || typeof option !== 'object') {
            return ''
        }
        if (typeof childBy === 'function') {
            const labelValue = childBy(option)
            return labelValue == null ? '' : String(labelValue)
        }
        if (option.name != null) {
            return String(option.name)
        }
        if (option.label != null) {
            return String(option.label)
        }
        return ''
    }

    const getData = () => {
        return new Promise((resolve, reject) => {
            req(uri(linkParams))
                .then(res => resolve(res.data.data))
                .catch(err => reject(err))
        })
    }


    const handleSetData = (active) => {
        setLoad(true)
        if (open) {
            onLoad && onLoad()
            getData(active)
                .then(res => {
                    if (active) {
                        setGroupOptions([...res])
                        setLoad(false)
                        onSuccessFul && onSuccessFul()
                    }
                })
                .catch(err => {
                    setLoad(false)
                    onDangerous && onDangerous()
                })
        }
    }
    useEffect(() => {
        let active = true
        if (!loading) {
            return undefined
        }
        handleSetData(active)
        return () => {
            active = false
        }
    }, [loading])

    React.useEffect(() => {
        if (!open) {
            setGroupOptions([])
        }
    }, [open])
    React.useEffect(() => {
        if (autoSelect) {
            onLoadAutoSelect && onLoadAutoSelect()
            setLoad(true)
            getData()
                .then((res) => {
                    if (res.length > 0) {
                         onChange(res[0])
                    }
                    setLoad(false)
                    onSuccessFulAutoSelect && onSuccessFulAutoSelect()
                })
                .catch(() => {
                    setLoad(false)
                    onDangerousAutoSelect && onDangerousAutoSelect()
                })
        }
    }, [])

    const handleAddNew = (e) => {
        e.stopPropagation()
        onAddNew(onChange, e)
    }

    const resolveAutocompleteAdornments = (endAdornment) => {
        if (!endAdornment) {
            return null
        }
        const children = endAdornment.props?.children != null
            ? React.Children.toArray(endAdornment.props.children)
            : React.Children.toArray(endAdornment)
        if (children.length >= 2) {
            return [children[1], children[0]]
        }
        if (children.length) {
            return children
        }
        return endAdornment
    }

    const sortedOptions = onSort ? [...groupOptions].sort(onSort) : groupOptions

    return (
        <React.Fragment>
            <Autocomplete
                ref={autoCompleteForwardRef}
                style={isDefaultStyle ? { width: 250, ...style } : style}
                open={open}
                autoHighlight
                clearOnBlur={true}
                fullWidth={fullWidth}
                noOptionsText={'موردی یافت نشد'}
                onOpen={() => {
                    setOpen(true)
                }}
                onClose={() => {
                    setOpen(false)
                }}

                multiple={multiple}
                loadingText={'در حال بارگذاری'}
                freeSolo
                onChange={(event, newValue) => {
                    if (setItem) {
                        setItem(newValue)
                    } else if (onChange) {
                        onChange(newValue)
                    } else if (onAdd) {
                        onAdd(newValue, groupOptions)
                    } else {
                        return null
                    }
                }}
                disabled={disabled}
                openOnFocus={true}
                options={sortedOptions}
                value={value ? value : null}
                loading={load}
                groupBy={parentBy ? parentBy : null}
                getOptionLabel={getOptionLabel}
                defaultValue={defaultValue}
                slotProps={{ chip: { color: 'primary', size: 'small' } }}
                renderInput={(params) => {
                    const { InputProps, ...textFieldParams } = params
                    return (
                    <TextField
                        {...textFieldParams}
                        dir={'rtl'}
                        size={size}
                        autoFocus={autofocus}
                        required={required}
                        variant={variant}
                        placeholder={placeholder}
                        label={label}
                        fullWidth={fullWidth}
                        style={{ paddingRight: 0, paddingLeft: 0 }}
                        classes={{ root: { paddingRight: 0, paddingLeft: 0 } }}
                        InputProps={{
                            ...InputProps,
                            endAdornment: (
                                <InputAdornment position={'end'}>
                                    {load ? (
                                        <div style={{display: 'flex', alignItems: 'center'}}>
                                            <CircularProgress color="inherit" size={15}/>
                                        </div>
                                    ) : null}
                                    {resolveAutocompleteAdornments(InputProps.endAdornment)}
                                    {!!onAddNew ? (
                                        <IconButton size={'small'} tabIndex={-1} onClick={handleAddNew} color={'primary'}>
                                            <Add fontSize={'small'} color={'primary'}/>
                                        </IconButton>
                                    ) : null}
                                    {adornment}
                                </InputAdornment>
                            ),
                        }}
                    />
                    )
                }}

            />
        </React.Fragment>
    )
}

SearchableList.propTypes = {}
