import Paper from '@mui/material/Paper'
import ColoredBox from '../ColoredBox'
import { NegativeNumberWrapper } from '../../utils/thousandSeparate'
import React from 'react'

const FooterLabelPaper = ({records}) => {
    const productsQuantity = records.map(i => i.count).reduce((a, b) => parseInt(a) + parseInt(b), 0)
    const productsPrice = records.map(i => i.price).reduce((a, b) => {
        if (b) {
            a = parseInt(a) + parseInt(b)
        }
        return a
    }, 0)
    return (
        <Paper style={{ marginTop: 10, padding: '15px 20px', display: 'flex', flexDirection: 'row-reverse' }}>
            <b>مجموع قیمت ها:
                &nbsp;
                <ColoredBox>
                    <NegativeNumberWrapper
                        ltr
                        number={productsPrice}
                        thousandSeparate
                    />
                </ColoredBox>
            </b>
            &nbsp;&nbsp;
            <b>مجموع کالا:
                &nbsp;
                <ColoredBox>
                    <NegativeNumberWrapper
                        ltr
                        number={productsQuantity}
                        thousandSeparate
                    />
                </ColoredBox>
            </b>
        </Paper>
    )
}
export default FooterLabelPaper