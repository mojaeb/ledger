import React, { useEffect, useState } from 'react'
import useReq from '../../utils/services/journals/useReq'
import useLoading from '../../utils/hooks/useLoading'
import { fastSearchProductURL } from '../../utils/urls'
import Autocomplete from '@mui/lab/Autocomplete'
import TextField from '../../components/InputFields/TextField'
import { Button } from '@mui/material'
import SearchIcon from '@mui/icons-material/Search'
import CircularProgress from '@mui/material/CircularProgress'
import Fade from '@mui/material/Fade'
import IconButton from '@mui/material/IconButton'
import { Add } from '@mui/icons-material'

const ProductMegaSearchField = ({variant, onChange, value, fullWidth, color, size, onOpenSearchModal, onFilter, label, onAddNew}) => {
    const [open, setOpen] = useState(false)
    const [textValue, setTextValue] = useState('')
    const [req] = useReq()
    const [data, setData] = useState([])
    const {loading, stopLoading, playLoading} = useLoading()

    const handleChangeTextField = (e) => {
        if (e && e.target) {
            if (typeof textValue !== "number"  && textValue !== undefined) {
                setTextValue(e.target.value)
            }
        }
    }

    useEffect(() => {
        let active = true
        if (textValue.length > 1) {
            playLoading()
            req(fastSearchProductURL(textValue, null, true))
                .then(res => {
                    if (active) {
                        setOpen(true)
                        stopLoading()
                        setData(res.data.data)
                    }
                })
        } else {
            if (active) {
                stopLoading()
            }
        }
        return () => {
            active = false
        }
    }, [textValue])

    const handleSelect = (e, v) => {
        setOpen(false)
        onChange(v)
    }
    const handleAddNew = (e) => {
        e.stopPropagation()
        onAddNew(onChange, e)
    }


    return (
        <Autocomplete
            id="asynchronous-demo"
            fullWidth
            clearOnBlur={true}
            open={open}
            onChange={handleSelect}
            onClick={handleSelect}
            getOptionSelected={(option) => option.name}

            getOptionLabel={(option) => `${option.code} ${option.title} ${option.barcodes? option.barcodes.join(":"): ''}`}
            renderOption={(option) => (
                <React.Fragment>
                    {option.code}:{option.title}
                </React.Fragment>
            )}
            options={data}
            value={value}
            onBlur={() => setOpen(false)}
            autoHighlight={true}
            autoSelect={false}
            loading={loading}
            renderInput={(params) => (
                <TextField
                    {...params}
                    autoFocus={true}
                    onChange={handleChangeTextField}
                    label={label}
                    size={'small'}
                    variant="outlined"
                    InputProps={{
                        ...params.InputProps,
                        endAdornment: (
                            <div style={{display: 'flex', flexDirection: 'row-reverse', alignItems: 'center'}}>
                                <Button  autoFocus={false} tabIndex={-1} variant={'contained'} size={'small'} onClick={() => onFilter()} color={'primary'}>
                                    <SearchIcon fontSize={'small'}/>
                                </Button>
                                &nbsp;&nbsp;
                                {!!onAddNew ? (
                                    <IconButton
                                        size={'small'}
                                        style={{margin: 0}}
                                        tabIndex={-1}
                                        onClick={handleAddNew}
                                        color={'primary'}
                                    >
                                        <Add fontSize={'small'} color={'primary'}/>
                                    </IconButton>
                                ) : null}
                                {/* replace the new button in dropdown icon button*/}
                                {/*{params.InputProps.endAdornment.props.children[1]}*/}
                                {params.InputProps.endAdornment.props.children[0]}
                                <Fade in={loading} >
                                    <CircularProgress color={'primary'} size={12} />
                                </Fade>
                            </div>
                        )
                    }}
                />
            )}
        />
    )
}

export default ProductMegaSearchField