import React from 'react'
import NumberFormat from 'react-number-format'
import { Typography } from '@mui/material'

export const NegativeNumberWrapper = ({number, thousandSeparate, ltr, className, style, bold}) => {
    if (number < 0) {
        const withoutNegative = Math.abs(number)
        if (thousandSeparate) {
            return (
                <Typography  variant={'body2'} className={className} style={{ ...bold ? {fontWeight: "bold"} : null, display: 'inline', ...style }}>
                    (<NumberFormat
                        value={withoutNegative}
                        style={ltr ? {direction: 'ltr'} : {}}
                        displayType={'text'}
                        thousandSeparator={true}

                    />)
                </Typography>
            )

        } else {
            return (
                <Typography variant={'body2'} className={className} style={{...bold ? {fontWeight: "bold"} : null, display: 'inline', ...style }}>
                ( {withoutNegative} )
                </Typography>
            )
        }

    } else  {
        return (
            <Typography variant={'body2'} className={className} style={{...bold ? {fontWeight: "bold"} : null, display: 'inline',  ...style }}>
                <NumberFormat
                    value={number}
                    style={ltr ? {direction: 'ltr'} : {}}
                    displayType={'text'}
                    thousandSeparator={true}
                />
            </Typography>
        )
    }
}


export default function ThousandSeparate({children, ltr, className}) {
    return(
        <NumberFormat
            value={children}
            className={className}
            style={ltr ? {direction: 'ltr'} : {}}
            displayType={'text'}
            thousandSeparator={true}
        />
    )
}

