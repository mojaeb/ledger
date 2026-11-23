import React, { useContext, useEffect, useState } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import { Paper } from '@mui/material'
import { makeStyles } from 'tss-react/mui'
import useEnv from '../utils/useEnv'
import FilterTrialBalance from '../components/FilterTrialBalance'
import TableTrialBalance from '../components/TableTrialBalance'
import { BreadCrumbContext, useBreadCrumb } from '../components/BreadcrumbsLevels'
import { NegativeNumberWrapper } from '../utils/thousandSeparate'
import useReq from '../utils/services/journals/useReq'
import { getAccountByIdURL, trialBalanceURL } from '../utils/urls'
import useRouteName from '../utils/hooks/useRouteName'
import Typography from '@mui/material/Typography'

// TODO handle null item in trial balance report
export const useStyles = makeStyles()((theme) => ({
    middlePaper: {
        margin: '15px 0',
        flex: 1,
    },
    helperText: {
        textAlign: theme.direction === 'rtl' ? 'right' : 'left',
    },
    formControl: {
        marginLeft: theme.spacing(1),
        marginRight: theme.spacing(1),
        minWidth: 220,
    },
}))


function TrialBalancePage({ sixColumn = false }) {
    const breadCrumbState = useBreadCrumb()

    return (
        <Layout>
            <BreadCrumbContext.Provider value={{ ...breadCrumbState }}>
                <TrialBalanceContainer sixColumn={sixColumn}/>
            </BreadCrumbContext.Provider>
        </Layout>
    )
}

const INITIAL_RESPONSE_STATE = { accounts: [], params: { level: null } }


const TrialBalanceContainer = ({ sixColumn }) => {
    const {
        loading,
        setLoading,
        setStack,
        setCurrentLevel,
        onChangeDropDown,
        stack,
        currentLevel,
        currentId,
        searchWithDropDown,
        targetId,
    } = useContext(BreadCrumbContext)

    const [req] = useReq()
    const { bookId } = useEnv()
    const [showAll, setShowAll] = useState(true)
    const [response, setResponse] = useState(INITIAL_RESPONSE_STATE)
    const [levelDropDown, setLevelDropDown] = useState(0)
    const [dateState, setDateState] = useState({ fromDate: null, toDate: null })
    useRouteName({ route: sixColumn ? 'six-column-trial-balance' : 'trial-balance', translation: true })

    const filter = () => {
        setLoading({ ...loading, list: true })
        setResponse(INITIAL_RESPONSE_STATE)
        const selected = stack.find((s) => s.level === currentLevel)
        const accountId = (selected && selected.level) || ((selected && selected.level) && searchWithDropDown && currentId && currentLevel) ? targetId : currentId
        req(trialBalanceURL(bookId, accountId, currentLevel, showAll, dateState, sixColumn))
            .then(res => {
                setResponse(res.data.data)
                setLoading({ ...loading, list: false })
            })
    }

    useEffect(() => {
        if (searchWithDropDown && currentId && currentLevel) {
            setLoading({ router: true, list: true })
            req(getAccountByIdURL(currentId))
                .then(res => {
                    const { group, parent, id, name, ...otherProps } = res.data.data
                    if (!parent) {
                        setStack([
                            { ...group, account_id: group.id, account_name: group.name, level: 0 },
                            { id, account_id: id, account_name: name, level: 1, ...otherProps },
                        ])
                        setCurrentLevel(1)
                    } else if (parent) {
                        setStack([
                            { ...group, account_id: group.id, account_name: group.name, level: 0 },
                            { ...parent, account_id: parent.id, account_name: parent.name, level: 1 },
                            { id, account_id: id, account_name: name, level: 2, ...otherProps },
                        ])
                        setCurrentLevel(2)
                    }
                    setLoading({ list: false, router: false })
                })
        }
    }, [currentLevel, currentId])

    useEffect(() => {
        filter()
    }, [currentLevel, searchWithDropDown, showAll, sixColumn])
    const onFilter = () => {
        if (levelDropDown !== currentLevel) {
            onChangeDropDown(levelDropDown)
        } else {
            filter()
        }

    }
    const handleChangeLevelDropDown = e => setLevelDropDown(e.target.value)

    return (
        <GridView
            padding={15}
            scrollable={false}
            targetStyle={{ display: 'flex', flexDirection: 'row' }}>
            <FilterTrialBalance
                showAllAccountsBalance={showAll}
                fromDate={dateState.fromDate}
                toDate={dateState.toDate}
                onChangeFromDate={date => setDateState({ ...dateState, fromDate: date })}
                onChangeToDate={date => setDateState({ ...dateState, toDate: date })}
                url={trialBalanceURL(bookId, currentId, currentLevel, showAll, dateState, sixColumn)}
                onSetAllAccount={() => setShowAll(!showAll)}
                level={levelDropDown}
                onChangeLevel={handleChangeLevelDropDown}
                onFilter={onFilter}
            />
            <TableTrialBalance loading={loading.list} response={response} sixColumn={sixColumn || response.is_six_column}/>
            <FooterTrialBalance data={response} sixColumn={sixColumn || response.is_six_column}/>
        </GridView>
    )
}


const useFooterStyles = makeStyles()(theme => ({
    container: {
        display: 'flex',
        justifyContent: 'space-between',
        '& div': {
            fontSize: 15,
            fontWeight: 'bold',
            padding: '15px 20px',
        },
    },
    footerNumber: {
        backgroundColor: theme.palette.lightPrimary,
        padding: '4px 10px',
        borderRadius: theme.shape.borderRadius,
    },
}))

const FooterTrialBalance = ({ data, sixColumn }) => {

    const { t } = useEnv()
    const { classes } = useFooterStyles()

    const totals = data.accounts && data.accounts.reduce((acc, curr) => {
        if (curr && curr['balance'] > 0) {
            acc.total_credits += curr['balance']
        } else if (curr && curr['balance'] < 0) {
            acc.total_debits += curr['balance']
        }
        return acc
    }, { total_debits: 0, total_credits: 0 })
    return (
        <Paper className={classes.container}>
            <div style={{ flex: 1 }}>{t('trial-balance.footer.totalLabel')}</div>
            <div>
                <Typography variant={'body2'} style={{
                    fontWeight: 'bold',
                    display: 'inline',
                }}>{t('trial-balance.footer.totalDebit')}:</Typography> &nbsp;
                <NegativeNumberWrapper className={classes.footerNumber} ltr number={data['total_debit']} bold
                                       thousandSeparate/>
            </div>
            <div>
                <Typography variant={'body2'} style={{
                    fontWeight: 'bold',
                    display: 'inline',
                }}>{t('trial-balance.footer.totalCredit')}:</Typography> &nbsp;
                <NegativeNumberWrapper className={classes.footerNumber} number={data['total_credit']} bold ltr
                                       thousandSeparate/>
            </div>
            <div>
                <Typography variant={'body2'} style={{
                    fontWeight: 'bold',
                    display: 'inline',
                }}>{t('trial-balance.footer.totalDebitRemind')}</Typography>: &nbsp;
                <NegativeNumberWrapper ltr number={totals && totals.total_debits} thousandSeparate bold
                                       className={classes.footerNumber}/>
            </div>
            <div>
                <Typography variant={'body2'} style={{
                    fontWeight: 'bold',
                    display: 'inline',
                }}>{t('trial-balance.footer.totalCreditRemind')}:</Typography> &nbsp;
                <NegativeNumberWrapper className={classes.footerNumber} number={totals && totals.total_credits} bold
                                       thousandSeparate ltr/>
            </div>
            {sixColumn ? (
                <div>
                    <Typography variant={'body2'} style={{ fontWeight: 'bold', display: 'inline' }}>
                        {t('trial-balance.footer.openingDebit')}:
                    </Typography> &nbsp;
                    <NegativeNumberWrapper className={classes.footerNumber} number={data['opening_total_debit']} bold ltr thousandSeparate/>
                </div>
            ) : null}
            {sixColumn ? (
                <div>
                    <Typography variant={'body2'} style={{ fontWeight: 'bold', display: 'inline' }}>
                        {t('trial-balance.footer.openingCredit')}:
                    </Typography> &nbsp;
                    <NegativeNumberWrapper className={classes.footerNumber} number={data['opening_total_credit']} bold ltr thousandSeparate/>
                </div>
            ) : null}
        </Paper>
    )
}


export function SixColumnTrialBalancePage() {
    return <TrialBalancePage sixColumn />
}

export default TrialBalancePage