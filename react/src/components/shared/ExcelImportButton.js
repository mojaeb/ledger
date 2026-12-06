import React, { useRef, useState } from 'react'
import { Button, CircularProgress, Dialog, DialogActions, DialogContent, DialogTitle, Table, TableBody, TableCell, TableHead, TableRow, Tooltip } from '@mui/material'
import axios from 'axios'
import useEnv from '../../utils/useEnv'
import { useSnackbar } from 'notistack'


export default function ExcelImportButton({ url, fieldName, label, helper, onSuccess, disabled, preview = false }) {
    const inputRef = useRef()
    const { token, tenantId, zoneAddress } = useEnv()
    const { enqueueSnackbar } = useSnackbar()
    const [loading, setLoading] = useState(false)
    const [pending, setPending] = useState(null)

    const upload = (file, previewOnly = false) => {
        const formData = new FormData()
        formData.append(fieldName, file)
        setLoading(true)
        const path = previewOnly ? url + (url.includes('?') ? '&' : '?') + 'preview=true' : url
        axios.post(`${zoneAddress}/v1/${path}`, formData, {
            headers: {
                Authorization: `Bearer ${token}`,
                'X-TenantID': tenantId,
            },
        })
            .then((res) => {
                if (previewOnly) {
                    setPending({ file, rows: res.data.data || [] })
                    return
                }
                setPending(null)
                enqueueSnackbar((res.data && (res.data.original_message || res.data.message)) || 'فایل با موفقیت وارد شد', { variant: 'success' })
                onSuccess && onSuccess(res)
            })
            .catch((err) => {
                const message = err.response && err.response.data && err.response.data.message
                enqueueSnackbar(message ? String(message) : 'وارد کردن فایل ناموفق بود', { variant: 'error' })
            })
            .finally(() => setLoading(false))
    }

    const handleSelect = (event) => {
        const file = event.target.files?.[0]
        event.target.value = ''
        if (file) upload(file, preview)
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
            <Dialog open={Boolean(pending)} onClose={() => !loading && setPending(null)} fullWidth maxWidth="sm">
                <DialogTitle>پیش‌نمایش ورود اشخاص</DialogTitle>
                <DialogContent>
                    <p>{pending?.file.name} · {pending?.rows.length ?? 0} ردیف قابل پردازش</p>
                    <Table size="small">
                        <TableHead><TableRow><TableCell>نام شخص</TableCell><TableCell>کد خارجی</TableCell></TableRow></TableHead>
                        <TableBody>{pending?.rows.map(row => (
                            <TableRow key={row.external_code}><TableCell>{row.name}</TableCell><TableCell>{row.external_code}</TableCell></TableRow>
                        ))}</TableBody>
                    </Table>
                </DialogContent>
                <DialogActions>
                    <Button disabled={loading} onClick={() => setPending(null)}>انصراف</Button>
                    <Button disabled={loading || !pending?.rows.length} variant="contained" onClick={() => upload(pending.file)}>تأیید ورود</Button>
                </DialogActions>
            </Dialog>
        </React.Fragment>
    )
}
