import React, { useState } from 'react'
import Paper from '@mui/material/Paper'
import Layout from '../Layout.component'
import GridView from '../shared/GridView'
import CustomTable from '../shared/CustomTable'
import Button from '@mui/material/Button'
import { makeStyles } from 'tss-react/mui'
import useEnv from '../../utils/useEnv'
import StyledChip from '../StyledChip'
import FilterChips from '../shared/FilterChips'
import { LoadingView } from '../../utils/hooks/useLoading'
import IconButton from '@mui/material/IconButton'
import { SvgIcon } from '@mui/material'


export function ReceiveAndPayReportContainer({ children }) {
    return (
        <Layout>
            <GridView scrollable={false} padding={10} targetStyle={{ paddingTop: 10 }}>
                {children}
            </GridView>
        </Layout>
    )
}

const useFilterStyles = makeStyles()(theme => {
    return {
        filterContainer: {
            display: 'flex',
            flexDirection: 'row',
            width: '100%',
            padding: '10px 20px',
        },
        filterInputsContainer: {
            flex: 1,
        },
        filterButtonsContainer: {
            display: 'flex',
            flexDirection: 'row-reverse',
            alignItems: 'center',
        },
    }
})

export const useReportFilter = () => {
    const [filter, setFilter] = useState({
        memo: '',
        fromDate: null,
        toDate: null,
        person: null,
        amount: 0,
        number: 0,
    })

    const setFilterObject = {
        memo: (text) => setFilter({ ...filter, memo: text.toString() }),
        fromDate: date => setFilter({ ...filter, fromDate: date }),
        toDate: date => setFilter({ ...filter, toDate: date }),
        person: obj => setFilter({ ...filter, person: obj }),
        amount: amount => setFilter({ ...filter, amount: parseInt(amount) }),
        number: number => setFilter({ ...filter, number: number }),
        fromAndTo: (fromDate, toDate) => setFilter({...filter, fromDate, toDate})
    }

    return [filter, setFilterObject]
}



export const PAYMENT_TYPE_CODE = {
    receive: 1,
    pay: 2
}

//filter items sample
// {
//   placeholder: '',
//   type: 'text'|'date'|'searchable',
//   value: '',
//   onChange: '',
//   metaProperties: '',
// }
export function ReceiveAndPayReportFilter({ onOpenDrawer, onFilter, chipItems }) {
    const { classes } = useFilterStyles()
    const { t } = useEnv()
    return (
        <Paper className={classes.filterContainer}>
            <div className={classes.filterInputsContainer}>
                <FilterChips items={chipItems}/>
            </div>
            <div className={classes.filterButtonsContainer}>
                <Button
                    variant={'contained'}
                    onClick={onFilter}
                    color={'primary'}>
                    {t('receive-and-pay-list.result-button')}
                </Button>
                &nbsp;&nbsp;
                <div>
                    <IconButton size={'small'} onClick={onOpenDrawer}>
                        <SvgIcon style={{margin: 5}} color={'primary'}>
                            <svg xmlns="http://www.w3.org/2000/svg" enable-background="new 0 0 24 24" height="24" viewBox="0 0 24 24" width="24">
                                <g>
                                    <path d="M0,0h24 M24,24H0" fill="none"/>
                                    <path d="M4.25,5.61C6.27,8.2,10,13,10,13v6c0,0.55,0.45,1,1,1h2c0.55,0,1-0.45,1-1v-6c0,0,3.72-4.8,5.74-7.39 C20.25,4.95,19.78,4,18.95,4H5.04C4.21,4,3.74,4.95,4.25,5.61z"/>
                                    <path d="M0,0h24v24H0V0z" fill="none"/>
                                </g>
                            </svg>
                        </SvgIcon>
                    </IconButton>
                </div>
            </div>
        </Paper>
    )
}


export function ReceiveAndPayReportList({ column, rows, loading, pagination, onCreateNew }) {
    return (
        <Paper style={{ height: '100%' , display: 'flex', flexDirection: 'column'}}>
            <LoadingView loading={loading}/>
            <CustomTable
                columns={column}
                rows={rows}
                page={pagination.page}
                perPage={pagination.perPage}
                count={pagination.total}
                onFab={onCreateNew}
            />
        </Paper>
    )
}

ReceiveAndPayReportList.defaultProps = {
    rows: [],
    columns: [],
}

