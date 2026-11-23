import React from 'react'
import ColoredBox from '../ColoredBox'
import { NegativeNumberWrapper } from '../../utils/thousandSeparate'
import Paper from '@mui/material/Paper'


export default function FooterPaper({items, children, style, className}) {
    return (
        <Paper style={{ padding: '10px 20px', display: 'flex', alignItems: 'center', flexDirection: 'row-reverse', ...style}} className={className}>
            {items && items.map((item, index) => {
                if (item) {
                    return (
                        <b key={index}>
                            {item.key}:
                            &nbsp;
                            <ColoredBox>
                                {typeof item.value === "number" ? (
                                    <NegativeNumberWrapper
                                        ltr
                                        number={item.value}
                                        thousandSeparate
                                    />
                                ) : item.value}
                            </ColoredBox>
                        </b>
                    )
                } else {
                    return null
                }
            })}
            {children}
        </Paper>
    )
}