import React from 'react'
import { Typography } from '@mui/material'
import useDate from '../../utils/hooks/useDate'



export default function DateLabel({date, component, ...props}) {
    const {formatDate} = useDate()
    return (
        <Typography component={component} {...props}>
            {typeof date === "object" ? (
                formatDate(date)
            ) : ""}
        </Typography>
    )
}