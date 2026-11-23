import useRouteName from '../../utils/hooks/useRouteName'
import useEnv from '../../utils/useEnv'
import useReq from '../../utils/services/journals/useReq'
import React, { useEffect, useState } from 'react'
import useLoading, { LoadingView } from '../../utils/hooks/useLoading'
import { dashboardReportURL } from '../../utils/urls'
import Layout from '../Layout.component'
import ScrollableLayout from '../ScrollableLayout'
import { INCOME_EXPENSE } from '../../utils/enums'
import { Divider, alpha, Grid, Paper, Table, TableBody, TableCell, TableContainer, TableHead, TableRow, useTheme } from '@mui/material'
import { withStyles } from '../../material/withStyles.compat'
import ThousandSeparate, { NegativeNumberWrapper } from '../../utils/thousandSeparate'
import useMediaQuery from '@mui/material/useMediaQuery'
import HelperSheetContainer from '../HelperSheetContainer'
import Typography from '@mui/material/Typography'
import { makeStyles } from 'tss-react/mui'
import ChartSheet from '../ChartsSheet'
import TextClamp from 'react-string-clamp'
import jMoment from 'moment-jalaali'
import moment from 'moment'


const useMainStyles = makeStyles()((theme) => {
    return {
        header: {
            backgroundColor: theme.palette.primary.main,
            color: "#fff",
            margin: 10,
            padding: 10,
            display: 'flex',
            flexDirection: 'row',
            alignItems: 'center',
            position: 'relative',
        },
        todayIcon: {
            backgroundColor: '#ffffff22',
            padding: 10,
            margin: 10,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            marginRight: 20,
            borderRadius: theme.shape.borderRadius,
        },
        jalaliDate: {
            padding: "5px 10px",
            margin: 10,
            overflow: 'hidden',
            backgroundColor: alpha(theme.palette.primary.main, 0.1),
            borderRadius: theme.shape.borderRadius,
            borderLeft: "5px solid " + theme.palette.primary.main,
        },
        gregory: {
            padding: "5px 10px",
            margin: 10,
            overflow: 'hidden',
            backgroundColor: alpha(theme.palette.primary.main, 0.1),
            borderRadius: theme.shape.borderRadius,
        }
    }
})



// previous
export default function PreviousCharts() {
    const { classes } = useMainStyles()
    const matches = useMediaQuery('(max-width:1500px)');
    const smallMatches = useMediaQuery('(max-width:1150px)');

    useRouteName({route: "adminpanel", translation: true})
    const {bookId} = useEnv();
    const [req] = useReq();
    const [state, setState] = useState({incomes: [], expenses: [], receivables: [], payables: []});
    const {loading, stopLoading, playLoading} = useLoading()
    useEffect(() => {
        playLoading()
        req(dashboardReportURL(bookId))
            .then((res) => {
                stopLoading()
                setState({...res.data.data})
            })
            .catch(() => {
                stopLoading()
            })
    }, [])

    return (
        <Layout>
            <ScrollableLayout style={{overflow: 'auto', display: 'flex', flexDirection: 'column'}}>

                <div style={{display: 'flex', flexDirection: smallMatches ? "column": 'row'}}>
                    <Paper style={{flex:1, margin: 10}}>
                        <Typography className={classes.jalaliDate} color={"primary"} variant={matches ? 'h5' : 'h4' }>{jMoment().format("dddd jDD jMMMM jYYYY")}</Typography>
                        <Typography className={classes.gregory} color={"primary"} variant={'body1'}>{moment().format("DD MMMM YYYY")}</Typography>
                    </Paper>
                    <Paper style={{flex: matches ? 2 : 1, margin: 10}}>
                        <ReceivablesPaymentsTable loading={loading} receivable={state.receivables} payables={state.payables} />
                    </Paper>
                </div>


                <div style={{display: 'flex', flexDirection: "row", flexWrap: 'wrap'}}>
                    <PieChart loading={loading} data={state.incomes} type={INCOME_EXPENSE.incomes} isNegative={false}/>
                    <PieChart loading={loading} data={state.expenses} type={INCOME_EXPENSE.expenses} isNegative={true}/>
                </div>
            </ScrollableLayout>
        </Layout>
    )
}


const useStyles = makeStyles()(theme => ({
    pieContainer: {
        flex: 1,
        margin: 10,
        padding: 20,
        display: "flex",
        flexDirection: "row"
    },
    coloredHelperBox: {
        width: 10,
        height: 10,
        borderRadius: 2,
        display: 'inline-block',
    }
}))

const StyledTableCell = withStyles(theme => ({
    head: {
        fontWeight: 'bold',
        fontSize: 16,
        backgroundColor: theme.palette.lightPrimary
    }
}))(TableCell)

const ReceivablesPaymentsTable = ({ receivable, payables, loading}) => {

    const {align, t} = useEnv();
    const theme = useTheme();
    return (
        <Paper style={{display: 'flex', flexDirection: 'column', padding: 20}}>
            <div style={{padding: 10, fontSize: 18}}>
                <b>{t("dashboard.receivableAndPayments.title")}</b>
            </div>
            <Divider/>
            <div style={{display: 'flex', flexDirection: 'row'}}>
                <LoadingView loading={loading}/>
                <TableContainer >
                    <Table size={"small"}>
                        <TableHead>
                            <StyledTableCell align={align} colSpan={2}>{t("dashboard.receivableAndPayments.receiveIn")}</StyledTableCell>
                        </TableHead>
                        <TableReceivableAndPayable report={receivable} align={align} t={t}/>
                    </Table>
                </TableContainer>
                <div style={{width: 1, backgroundColor: theme.palette['lightPrimary']}}/>
                <TableContainer >
                    <Table size={"small"}>
                        <TableHead>
                            <StyledTableCell align={align} colSpan={2}>{t("dashboard.receivableAndPayments.paymentTo")}</StyledTableCell>
                        </TableHead>
                        <TableReceivableAndPayable report={payables} align={align} t={t}/>
                    </Table>
                </TableContainer>
            </div>
        </Paper>
    )
}


const TableReceivableAndPayable = ({report, align, t}) => {
    return (
        <TableBody>
            {report.map((account, index) => {
                const day = index * 30;
                const nextMonth = (index + 1) * 30
                return (
                    <TableRow key={index}>
                        <TableCell align={align}>{day + 1} {report.length - 1 !== index ? `- ${nextMonth} ${t("dashboard.receivableAndPayments.nextDays")}` : t("dashboard.receivableAndPayments.continueDays")}</TableCell>
                        <TableCell align={align}>
                            <NegativeNumberWrapper number={account.balance} ltr thousandSeparate/>
                        </TableCell>
                    </TableRow>
                )
            })}
        </TableBody>
    )
}

const PieChart = ({data: receiveData, isNegative, type, loading}) => {
    // check for null data and handle error
    const data = receiveData || []
    const { classes } = useStyles();
    const {align, t} = useEnv();
    const theme = useTheme();
    const limit = 3;
    const t_other = t("dashboard.pieChart-table.other")
    let totalBalances = 0
    let hasOther = false
    const tableData = data.sort((prev, curr) => Math.abs(curr.balance) - Math.abs(prev.balance)).reduce((acc, curr, currentIndex) => {
        totalBalances += curr.balance;
        if (currentIndex < limit) {
            acc.push(curr)
        } else if (currentIndex > limit) {
            hasOther = true;
            acc[limit] = {account_name: t_other, balance: !acc[limit] ? curr.balance : acc[limit].balance + curr.balance, isOther: true}
        } else  {
            acc.push(curr)
        }
        return acc
    }, [])

    const chartColors = [
        theme.palette.primary.main,
        '#36A2EB',
        '#D81B60',
        hasOther ? "#E8EAED" : "#FF9800",
    ]
    return (
        <Paper className={classes.pieContainer}>
            <div style={{flex: 1, display: 'flex', flexDirection: 'column', maxHeight: 300}}>
                <div style={{display: 'flex', flexDirection: 'row', fontSize: 17,padding: '0 15px', paddingBottom: 6, justifyContent: 'space-between'}}>
                    <b>{t(`dashboard.pieChart-table.${type}`)}</b>
                    <b>{type === INCOME_EXPENSE.incomes ? <ThousandSeparate ltr>{totalBalances}</ThousandSeparate> : <NegativeNumberWrapper number={totalBalances} ltr thousandSeparate/>} </b>
                </div>
                <Divider/>
                <LoadingView loading={loading}/>
                {tableData.length > 0 ? (
                    <div style={{width: '100%', display: 'flex', flexDirection: 'row', paddingTop: 20}}>
                        <div style={{width: '30%'}}>
                            <ChartSheet colors={chartColors} data={tableData} isNegative={isNegative} hasOther={hasOther}/>
                        </div>
                        <TableContainer style={{width: '70%'}}>
                            <Table size={"small"}>
                                <TableHead>
                                    <StyledTableCell align={align}>{t("dashboard.pieChart-table.account-name")}</StyledTableCell>
                                    <StyledTableCell align={align}>{t("dashboard.pieChart-table.balance")}</StyledTableCell>
                                </TableHead>
                                <TableBody style={{}}>
                                    {tableData.map((account, index) => (
                                        <TableRow key={index}>
                                            <TableCell style={{paddingLeft: 5, paddingRight: 5, display: 'flex', flexDirection: 'row', alignItems: 'center'}} align={align}>
                                                <span className={classes.coloredHelperBox} style={{backgroundColor: chartColors[index]}}/>
                                                <div>&nbsp;&nbsp;{account['account_code'] ? `${account['account_code']}: ` : null}&nbsp;</div>
                                                <div style={{flex: 1}}><TextClamp text={account.account_name} /></div>

                                            </TableCell>
                                            <TableCell align={align}>
                                                <NegativeNumberWrapper style={(isNegative && account.balance > 0 ) || (!isNegative && account.balance < 0) ? {color: 'red'} : null} number={account.balance} ltr thousandSeparate/>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </TableContainer>
                    </div>
                ) : !loading && (
                    <Grid style={{margin: 50}}>
                        <HelperSheetContainer>
                            {type === INCOME_EXPENSE.incomes ? t("alarms.dashboard.empty-income") : t("alarms.dashboard.empty-expense")}
                        </HelperSheetContainer>
                    </Grid>
                )}
            </div>

        </Paper>
    )
}