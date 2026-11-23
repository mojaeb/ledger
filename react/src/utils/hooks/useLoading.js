import React, { useState } from 'react'
import { Fade, LinearProgress } from '@mui/material'
import PropTypes from 'prop-types'

export default function useLoading(initialState=false) {
    const [loading, setLoading] = useState(initialState);
    const playLoading = () => {
        setLoading(() => {
            return true
        });
    }

    const stopLoading = () => {
        setLoading(() => {
            return false
        });
    }
    const autoStop = (timeout) => {
        setTimeout(() => setLoading(false), timeout)
    }
    return {loading, playLoading, stopLoading, autoStop}
}

export const LoadingView = ({loading}) => {
    return (
        <Fade in={loading}>
            <LinearProgress/>
        </Fade>
    )
}
LoadingView.propTypes = {
    loading: PropTypes.bool.isRequired,
}