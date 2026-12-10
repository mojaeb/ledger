import React from 'react'
import Print from '@mui/icons-material/Print'
import IconButton from '@mui/material/IconButton'
import useEnv from '../utils/useEnv'
import axios from 'axios';
import useLoading from '../utils/hooks/useLoading'
import CircularProgress from '@mui/material/CircularProgress'
import Tooltip from '@mui/material/Tooltip';
import { useTranslation } from 'react-i18next'




export const useGeneratePdf = () => {
    const {loading, playLoading, stopLoading} = useLoading()
    const {tenantId, token, zoneAddress, bookId} = useEnv()

    const onClick = ({url, filters, onError, downloadName}) => {
        const urlWithParams = url && url.indexOf('?') > -1 ? (
            `${zoneAddress}/v1/${url}&output=pdf&bookId=${bookId}`
        ) : (
            `${zoneAddress}/v1/${url}?output=pdf&bookId=${bookId}`
        )
        playLoading()
        axios(urlWithParams, {
            method: filters ? 'POST' : 'GET' ,
            responseType: 'blob',
            headers: {
                Authorization: `Bearer ${token}`,
                'Content-Type': 'application/json',
                'X-TenantID': tenantId,
            },
            data: filters ? {
                filters: filters
            } : null

        })
            .then(response => {
                const file = new Blob([response.data], {type: 'application/pdf'});
                const fileURL = URL.createObjectURL(file);
                if (downloadName) {
                    const link = document.createElement('a')
                    link.href = fileURL
                    link.download = downloadName
                    document.body.append(link)
                    link.click()
                    link.remove()
                    window.setTimeout(() => URL.revokeObjectURL(fileURL), 60_000)
                } else {
                    window.open(fileURL, "_blank")
                }
                stopLoading()
            })
            .catch(error => {
                if (onError) onError(error)
                else console.log(error)
                stopLoading()
            });
    }
    return {
        loading,
        onGeneratePdf: onClick,
    }
}













function PdfGenerator({url, filters}) {
    const {t} = useTranslation()
    const {loading, onGeneratePdf} = useGeneratePdf()
    return (
        <Tooltip title={t("buttons.pdf-icon-buttons")}>
            <IconButton size={'small'} onClick={() => onGeneratePdf({ url, filters })} >
                {loading ? (
                    <CircularProgress style={{margin: 5}} size={24}/>
                ): (
                    <Print style={{margin: 5}}  color={'primary'} />
                )}
            </IconButton>
        </Tooltip>
    )
}

export default PdfGenerator
