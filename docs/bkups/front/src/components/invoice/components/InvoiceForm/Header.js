import React from 'react'
import { StyledTableCell, StyledTableRow } from '../../../shared/CustomTable'
import TableHead from '@mui/material/TableHead'


// TODO change absolute font size and get font size from theme configs

export default function Header() {
    return (
        <TableHead>
            <StyledTableRow>
                <StyledTableCell align={'center'} style={{ width: 30, fontSize: 13}}>ردیف</StyledTableCell>
                <StyledTableCell style={{ width: '30%', fontSize: 13}}>کالا / خدمات</StyledTableCell>
                <StyledTableCell style={{ width: '15%', fontSize: 13}}>تعداد</StyledTableCell>
                <StyledTableCell style={{ width: '12%', fontSize: 13}}>مبلغ واحد</StyledTableCell>
                <StyledTableCell style={{ width: '15%', fontSize: 13}}>تخفیف</StyledTableCell>
                <StyledTableCell style={{ width: 'auto', fontSize: 13}}>مالیات</StyledTableCell>
                <StyledTableCell style={{ width: '17%', fontSize: 13}}>مبلغ کل</StyledTableCell>
                <StyledTableCell style={{ width: 60, fontSize: 13}}/>
            </StyledTableRow>
        </TableHead>
    )
}





