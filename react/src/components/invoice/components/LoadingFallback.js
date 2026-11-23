import CircularProgress from '@mui/material/CircularProgress'
import React from 'react'

const LoadingFallbackComponent = () => {
    return (
        <div style={{ padding: '11px 20px' }}>
            <CircularProgress size={20} color={'primary'}/>
        </div>
    )
}
export default LoadingFallbackComponent