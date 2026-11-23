import React, { useRef, useState } from 'react'
import { Button, CircularProgress, Tooltip } from '@mui/material'
import axios from 'axios'
import useEnv from '../../utils/useEnv'
import { useSnackbar } from 'notistack'


export default function ExcelImportButton({ url, fieldName, label, helper, onSuccess, disabled }) {
    const inputRef = useRef()
    const { token, tenantId, zoneAddress } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [loading, setLoading] = useState(false)

    const handleSelect = (e) => {
        const file = e.target.files && e.target.files[0]
        e.target.value = ''
        if (!file) {
            return
        }
        const formData = new FormData()
        formData.append(fieldName, file)
        setLoading(true)
        axios.post(`${zoneAddress}/v1/${url}`, formData, {
            headers: {
                Authorization: `Bearer ${token}`,
                'X-TenantID': tenantId,
            },
        })
            .then((res) => {
                setLoading(false)
                enqueueSnackbar((res.data && (res.data.original_message || res.data.message)) || 'فایل با موفقیت وارد شد', { variant: 'success' })
                onSuccess && onSuccess(res)
            })
            .catch((err) => {
                setLoading(false)
                const message = err.response && err.response.data && err.response.data.message
                enqueueSnackbar(message ? String(message) : 'وارد کردن فایل ناموفق بود', { variant: 'error' })
            })
    }

    return (
        <React.Fragment>
            <input ref={inputRef} type="file" accept=".xlsx,.xls" hidden onChange={handleSelect} />
            <Tooltip title={helper || ''}>
                <span>
                    <Button
                        size="small"
                        variant="outlined"
                        color="primary"
                        disabled={disabled || loading}
                        onClick={() => inputRef.current && inputRef.current.click()}
                    >
                        {loading ? <CircularProgress size={16} /> : label}
                    </Button>
                </span>
            </Tooltip>
        </React.Fragment>
    )
}
