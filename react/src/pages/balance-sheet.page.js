import React, { useEffect, useState } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import { Button, Grid, MenuItem, Paper, Select } from '@mui/material'
import useEnv from '../utils/useEnv'
import useReq from '../utils/services/journals/useReq'
import { getBalanceSheetURL } from '../utils/urls'
import { makeStyles } from 'tss-react/mui'
import { NegativeNumberWrapper } from '../utils/thousandSeparate'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import useRouteName from '../utils/hooks/useRouteName'
import PdfGenerator from '../components/PdfGenerator'
import Typography from '@mui/material/Typography'


const useFilterStates = () => {
    const [state, setState] = useState({
        fromDate: null,
        toDate: null,
        level: 1,
    })
    const handleChangeState = (key, value) => setState({...state, [key]: value});
    const setLevel = level => setState({...state, level})
    const setFromDate = date => handleChangeState('fromDate', date);
    const setToDate   = date => handleChangeState('toDate',   date);
    return [state, {setToDate, setFromDate, setLevel}]
}




const useBalanceSheetStyles = makeStyles()(theme => ({
    footerContainer: {
        padding: 5,
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center'
    },
    footerItems: {
        fontSize: 15,
        fontWeight: 'bold',
        flex: 1,
        alignItems: 'center',
        padding: '5px 20px',
        display: 'flex',
        justifyContent:'space-between',
    },
    footerNumber: {
        backgroundColor: theme.palette.lightPrimary,
        padding: '4px 10px',
        borderRadius: 0
    },
    verticalDivider: {
        height: 25,
        backgroundColor: theme.palette.lightPrimary,
        width: 1,
    },
}))


export default function BalanceSheetPage() {
    useRouteName({route: "balance-sheet", translation: true})
    const [req] = useReq()
    const {t, bookId} = useEnv()
    const [{level}, { setLevel }] = useFilterStates();
    const [state, setState] = useState({assets: {hashMap: [], total: 0}, stock_holder_equities: {hashMap: [], total: 0}, liabilities: {hashMap: [], total: 0}})
    const { classes } = useBalanceSheetStyles();
    const {loading, playLoading, stopLoading} = useLoading()
    const getBalanceSheet = () => {
        playLoading()
        req(getBalanceSheetURL(bookId, level))
            .then(res => {
                stopLoading()
                setState(prevState => {
                    return {...prevState, ...groupingColumns(res.data.data)}
                })

            })
    }
    const handleFilter = () => getBalanceSheet()
    // get  data when onLoad page
    useEffect(() => {
        getBalanceSheet();
    }, [])
    return (
        <Layout>
            <GridView scrollable={false} padding={15} targetStyle={{padding: '10px 0'}}>
                <Filter url={getBalanceSheetURL(bookId, level)} onFilter={handleFilter} t={t} level={level} setLevel={setLevel}/>
                <Sheet cols={state} loading={loading}/>

                {/*footer of balance sheet*/}
                <Paper className={classes.footerContainer}>
                    <div className={classes.footerItems}>
                        <Typography variant={'body2'} style={{fontWeight: 'bold'}}>{t("balance-sheet.sheet.footer.assets")}</Typography>
                        <NegativeNumberWrapper className={classes.footerNumber} bold number={state['assets'].total} rtl thousandSeparate/>
                    </div>
                    <div className={classes.verticalDivider}/>
                    <div className={classes.footerItems}>
                        <Typography variant={'body2'} style={{fontWeight: 'bold', display: 'inline'}}>{t("balance-sheet.sheet.footer.liabilities")}</Typography>
                        <NegativeNumberWrapper bold className={classes.footerNumber} number={parseInt(state['liabilities'].total) + parseInt(state['stock_holder_equities'].total)} rtl thousandSeparate/>

                    </div>
                </Paper>
            </GridView>
        </Layout>
    );
}


const Filter = ({onFilter, url, t, level, setLevel}) => {
    return (
        <Paper>
            <Grid container justify={'space-between'} style={{padding: 15}}>
                <Grid item>
                    <Select
                        variant={'outlined'}
                        style={{ width: 200}}
                        value={level}
                        onChange={e => setLevel(e.target.value)}
                    >
                        <MenuItem value={1} >{t("balance-sheet.filter.selectBox.parentAccount")}&nbsp;&nbsp;</MenuItem>
                        <MenuItem value={2}>{t("balance-sheet.filter.selectBox.account")}&nbsp;&nbsp;</MenuItem>

                    </Select>
                </Grid>
                <Grid item>
                    <PdfGenerator url={url}/>
                    &nbsp;&nbsp;&nbsp;
                    <Button onClick={onFilter} variant={'contained'} color={'primary'}>{t("balance-sheet.filter.button")}</Button>
                </Grid>
            </Grid>
        </Paper>
    )
}


const useStyles = makeStyles()(theme => ({
    headerSheetText: {
        padding: 10,
        backgroundColor: theme.palette.mode === "dark" ? theme.palette.grey[800] : '#fff',
        color: theme.palette.grey[70],
        textAlign: 'center',
        // backgroundColor: theme.palette.lightPrimary,
        fontSize: 20,
        fontWeight: 'bold',
        position: 'sticky',
        top: 0,
        borderBottom: '1px solid ' + theme.palette.lightPrimary
    },
    verticalDivider: {
        height: '100%',
        // backgroundColor: theme.palette.grey[300],
        backgroundColor: theme.palette.lightPrimary,
        width: 1,
        position: 'sticky',
        top: 0
    },
    groupAccountContainer: {
        backgroundColor: theme.palette.lightPrimary,
        padding: 10,
        fontSize: 16,
        display: 'flex',
        fontWeight: 'bold',
        justifyContent: 'space-between'
        // position: 'sticky',
        // top: 0
    },
    accountContainer: {
        padding: 5,
        paddingLeft: theme.direction === "rtl" ? 5 : 20,
        paddingRight: theme.direction === "rtl" ? 20 : 5,
    },
    accountItem: {
        fontSize: 14,
        padding: 5,
        display: 'flex',
        flexDirection: 'row',
        justifyContent: 'space-between'
    },
    numericText: {

    },
    totalText: {
        fontWeight: 'bold',
        fontSize: '0.9rem',
        color: theme.palette.primary.main
    }
}))
const Sheet = ({cols, loading}) => {
    const { classes } = useStyles();
    const {t} = useEnv();

    return (
        <React.Fragment>
            <LoadingView loading={loading}/>
            <Paper style={{height: '100%', width: '100%',overflow: 'hidden'}}>
                <Grid container direction={"row"} style={{height: '100%', overflow: 'auto'}}>
                    <Grid item style={{flex: 1, display: 'flex', flexDirection: 'column'}}>
                        <div className={classes.headerSheetText}>{t("balance-sheet.sheet.header.assets")}</div>
                        <AccountsContainer t={t} cols={cols} type={'assets'}/>
                    </Grid>
                    <div className={classes.verticalDivider}/>
                    <Grid item style={{flex: 1}}>
                        <div className={classes.headerSheetText}>{t("balance-sheet.sheet.header.liabilities")}</div>
                        <AccountsContainer t={t} cols={cols} type={'liabilities'}/>
                        <div className={classes.accountContainer} style={{fontWeight: 'bold', display: 'flex', flexDirection: 'row', justifyContent: 'space-between'}}>
                            <div style={{padding: '0 5px'}}>{`${t("balance-sheet.sheet.total")} ${t("balance-sheet.sheet.liability")}`}</div>
                            <NegativeNumberWrapper  bold number={cols['liabilities'].total} rtl thousandSeparate/>
                        </div>
                        <AccountsContainer t={t} cols={cols} type={'stock_holder_equities'}/>
                    </Grid>
                </Grid>
            </Paper>
        </React.Fragment>
    )
}

const AccountsContainer = ({cols, type, t}) => {
    const { classes } = useStyles();
    return (
        <React.Fragment>
            {cols[type].hashMap.map((group) => {
                return (
                    <React.Fragment key={group.group_id || group.group_name}>
                        <div className={classes.groupAccountContainer}>
                            <div>{group['group_name']}</div>
                            <div>{t("balance-sheet.sheet.currency")}</div>
                        </div>
                        <div className={classes.accountContainer}>
                            {group.accounts.map((acc) => {
                                return (
                                    <div key={acc.id || acc.account_code} className={classes.accountItem}>
                                        <div>{acc['account_code']} &nbsp;&nbsp;{acc['account_name']}</div>
                                        <NegativeNumberWrapper number={acc['balance']} rtl thousandSeparate/>
                                    </div>
                                )
                            })}
                            <div className={`${classes.accountItem} ${classes.totalText}`}>
                                <div>{`${t("balance-sheet.sheet.total")} ${group['group_name']}`}</div>
                                <NegativeNumberWrapper bold number={group.total} rtl thousandSeparate/>
                            </div>
                        </div>
                    </React.Fragment>
                )
            })}
        </React.Fragment>
    )
}


const groupingColumns = (data) => {
    const {assets, stock_holder_equities, liabilities} = data;
    const groupingAccounts = (type) => {
        let hashMap = new Map()
        let generalTotal = 0;
        if (type) {
            type.sort((curr, prev) => curr.group_id - prev.group_id).forEach((curr) => {
                const {group_id, group_name, balance} =curr;
                hashMap.has(group_id) || hashMap.set(group_id, {group_id, group_name, total: 0, accounts: []})
                hashMap.get(group_id).total += balance
                generalTotal += balance
                hashMap.get(group_id).accounts.push({...curr})
            })
        }
        return {total: generalTotal, hashMap: [...hashMap.values()]}
    }
    return {
        assets: groupingAccounts(assets),
        stock_holder_equities: groupingAccounts(stock_holder_equities),
        liabilities: groupingAccounts(liabilities)
    }
}
