import React, { useContext } from 'react'
import { Button, Divider, Grid, Paper, Zoom } from '@mui/material'
import { makeStyles } from 'tss-react/mui'
import CustomTable from './shared/CustomTable'
import useEnv from '../utils/useEnv'
import { LoadingView } from '../utils/hooks/useLoading'
import GridView from './shared/GridView'
import useRedirect from '../utils/hooks/useRedirect'
import { BreadCrumbContext, HeaderBreadcrumbs } from './BreadcrumbsLevels'
import { ACCOUNT_LEVELS } from '../utils/enums'


const useStyles = makeStyles()(() => ({
    container: {
        height: '100%',
        width: '100%',
        padding: '15px 0',
    },
    middlePaper: {
        flex: 1,
    },
}))

function TableTrialBalance({loading, response, sixColumn}) {
    const { classes } = useStyles()
    const { t } = useEnv()
    const redirect = useRedirect();
    const {  onNextRoute, onRowClick, searchWithDropDown, stack, currentLevel} = useContext(BreadCrumbContext);
    const columns = makeColumns(t, sixColumn)
    const selected = stack.find((s) => s.level === currentLevel)
    const accounts = Array.isArray(response?.accounts) ? response.accounts.filter(Boolean) : []
    const rows = accounts.map(a => {
        if (a.balance > 0) {
            return {...a, credits_balance: a.balance, debits_balance: ''}
        } else if (a.balance < 0) {
            return {...a, debits_balance: a.balance, credits_balance: ''}
        }
        return a
    })
    const handleRedirectTurnover = () => {
        if (selected.level === ACCOUNT_LEVELS.parent) {
            redirect("/panel/reports/turnover?parentId=" + selected['account_id'])
        } else if (selected.level === ACCOUNT_LEVELS.general) {
            redirect("/panel/reports/turnover?id=" + selected['account_id'])
        } else if (selected.level === ACCOUNT_LEVELS.extra) {
            const id =  searchWithDropDown ? selected['account_id'] : selected['extra_account_id']
            redirect(`/panel/reports/turnover?extraId=${id}${searchWithDropDown ? '' : `&id=${stack[stack.length - 2]['account_id']}`}`)
        }
    }
    return (
            <div className={classes.container}>
                <GridView scrollable={false} style={{height: '100%'}} targetStyle={{display: 'flex', flexDirection: 'row'}}>
                    <div>
                        <LoadingView loading={loading}/>
                        <Paper>
                            <Grid container direction={'row'} alignItems={'center'} justify={'space-between'} style={{padding: '10px 15px 15px', marginBottom: -5}}>
                                <Grid item><HeaderBreadcrumbs/></Grid>
                                <Grid item>
                                    <Zoom in={Boolean(selected) && selected.level} >
                                        <Button
                                            size={"small"}
                                            variant={'outlined'}
                                            onClick={handleRedirectTurnover}
                                            color={'primary'} >
                                            {t("trial-balance.table.header.router.turnover")}
                                        </Button>
                                    </Zoom>
                                </Grid>
                            </Grid>
                        </Paper>
                    </div>


                    <Paper className={classes.middlePaper}>
                        <Divider/>
                        <CustomTable
                            rows={rows}
                            userSelectText={false}
                            columns={columns}
                            footerVisible={false}
                            onDoubleClick={onNextRoute}
                            showPagination={false}
                            onSelectRow={onRowClick}
                            selectKey={'selected'}
                        />
                    </Paper>
                </GridView>
            </div>


    )
}



function makeColumns(t, sixColumn) {
    const movement = [
        {
            label: t('trial-balance.table.header.account-code'),
            visible: true,
            longText: false,
            key: 'account_code',
            width: 100,
            footer: '',
        },
        {
            label: t('trial-balance.table.header.account-name'),
            visible: true,
            longText: true,
            width: 200,
            key: 'account_name',
            footer: '',
        },
        ...(sixColumn ? [
            {
                label: t('trial-balance.table.header.opening-debit'),
                visible: true,
                direction: 'ltr',
                key: 'opening_debits',
                signedNumber: true,
            },
            {
                label: t('trial-balance.table.header.opening-credit'),
                visible: true,
                direction: 'ltr',
                key: 'opening_credits',
                signedNumber: true,
            },
        ] : []),
        {
            label: t('trial-balance.table.header.debit'),
            visible: true,
            direction: 'ltr',
            longText: false,
            key: 'debits',
            footer: '',
            signedNumber: true
        },
        {
            label: t('trial-balance.table.header.credit'),
            visible: true,
            direction: 'ltr',
            longText: false,
            key: 'credits',
            footer: '',
            signedNumber: true
        },
        {
            label: t('trial-balance.table.header.debit-remind'),
            visible: true,
            direction: 'ltr',
            longText: false,
            key: 'debits_balance',
            footer: '',
            signedNumber: true
        },
        {
            label: t('trial-balance.table.header.credit-remind'),
            visible: true,
            direction: 'ltr',
            longText: false,
            key: 'credits_balance',
            footer: '',
            signedNumber: true
        },
    ]
    return movement
}

export default TableTrialBalance
