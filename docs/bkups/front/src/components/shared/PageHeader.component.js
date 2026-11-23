import React from 'react'
import FilterChips from './FilterChips'
import Button from '@mui/material/Button'
import IconButton from '@mui/material/IconButton'
import { SvgIcon } from '@mui/material'
import Paper from '@mui/material/Paper'
import { useTranslation } from 'react-i18next'
import propTypes from 'prop-types'
import PdfGenerator from '../PdfGenerator'
import BackdropGreyBox from './BackdropGreyBox'


export default function PageHeader(
    {
        hasChip,
        chipItems,
        onClickReport,
        onClickFilter,
        onDeleteChip,
        style,
        url,
        filters,
        hasPdf,
        startAdornment,
    },
) {
    const { t } = useTranslation()
    return (
        <Paper style={{ padding: '10px 20px', display: 'flex', flexDirection: 'row', ...style }}>
            {startAdornment ? startAdornment : null}
            <div style={{ flex: 1, display: 'flex', alignItems: 'center'}}>
                {hasChip ? (
                    <FilterChips items={chipItems} onFilter={onDeleteChip}/>
                ) : null}
            </div>
            <div style={{ display: 'flex', flexDirection: 'row-reverse', alignItems: 'center' }}>
                <Button variant={'contained'} color={'primary'}
                        onClick={onClickReport}>{t('chequeList.header.filter')}</Button>
                &nbsp;&nbsp;
                {Boolean(onClickFilter) ? (
                    <div>
                        <IconButton size={'small'} onClick={onClickFilter}>
                            <SvgIcon style={{ margin: 5 }} color={'primary'}>
                                <svg xmlns="http://www.w3.org/2000/svg" enableBackground="new 0 0 24 24" height="24"
                                     viewBox="0 0 24 24" width="24">
                                    <g>
                                        <path d="M0,0h24 M24,24H0" fill="none"/>
                                        <path
                                            d="M4.25,5.61C6.27,8.2,10,13,10,13v6c0,0.55,0.45,1,1,1h2c0.55,0,1-0.45,1-1v-6c0,0,3.72-4.8,5.74-7.39 C20.25,4.95,19.78,4,18.95,4H5.04C4.21,4,3.74,4.95,4.25,5.61z"/>
                                        <path d="M0,0h24v24H0V0z" fill="none"/>
                                    </g>
                                </svg>
                            </SvgIcon>
                        </IconButton>

                    </div>
                ) : null}
                {hasPdf ? <PdfGenerator url={url} filters={filters}/> : null}
            </div>
        </Paper>
    )
}

PageHeader.propTypes = {
    hasChip: propTypes.bool.isRequired,
    onClickReport: propTypes.func.isRequired,
    onClickFilter: propTypes.func.isRequired,
    chipItems: propTypes.array.isRequired,
}