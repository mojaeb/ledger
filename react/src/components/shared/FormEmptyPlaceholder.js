import React from 'react'
import Icon from '@mui/material/Icon'
import ErrorOutlineIcon from '@mui/icons-material/ErrorOutline';
import { Typography } from '@mui/material'

export default function FormEmptyPlaceholder({title, description, children}) {
    return (
        <div style={{display: 'flex', flex: 1, justifyContent: 'center', alignItems: 'center'}}>
            <div style={{display: 'flex', flexDirection: 'column', alignItems: 'center'}}>
                <div>
                    <ErrorOutlineIcon style={{fontSize: 80, color: '#dad7d7' }}/>
                </div>
                <Typography variant={'body1'} color={'primary'} >{title}</Typography>
                <Typography variant={'body2'} color={'textSecondary'}>{description}</Typography>
                {children}
            </div>
        </div>
    )
}