import React, { useEffect, useState } from 'react'
import Layout from '../components/Layout.component'
import useRouteName from '../utils/hooks/useRouteName'
import GridView from '../components/shared/GridView'
import Paper from '@mui/material/Paper'
import useReq from '../utils/services/journals/useReq'
import PdfGenerator from '../components/PdfGenerator'
import { getProfitAndLossURL } from '../utils/urls'
import useEnv from '../utils/useEnv'
import Grid from '@mui/material/Grid'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import { makeStyles } from 'tss-react/mui'
import { NegativeNumberWrapper } from '../utils/thousandSeparate'
import { useTranslation } from 'react-i18next'
import CircularProgress from '@mui/material/CircularProgress'


const initialState = {
    expenses: [],
    incomes: [],
    expenses_total: null,
    incomes_total: null,
    result_after_tax: 0,
    result_before_tax: 0,
    tax_total: 0,
}


const useStyles = makeStyles()(theme => ({
    container: {
        display: 'flex',
        marginTop: 10,
        justifyContent: 'flex-end',

        '& div' : {
            fontSize: 15,
            fontWeight: 'bold',
            padding: '15px 20px'
        },
    },
    footerNumber: {
        backgroundColor: theme.palette.lightPrimary,
        padding: '4px 10px',
        borderRadius: theme.shape.borderRadius
    },
}))



function ProfitAndLossPage(props) {
    const {setRouteName} = useRouteName({route: "profit-and-loss", translation: true})
    const taxKeys = ['result_after_tax', 'result_before_tax', 'tax_total']
    const [req] = useReq();
    const {bookId} = useEnv()
    const { classes } = useStyles();
    const {loading, stopLoading, playLoading} = useLoading()
    const [state, setState] = useState(initialState);
    const URL_REQUEST = getProfitAndLossURL(bookId)
    const {t} = useTranslation()
    useEffect(() => {
        playLoading()
        req(URL_REQUEST)
            .then(res => {
                stopLoading()
                console.log(res.data.data)
                setState(res.data.data)
            })
            .catch(() => stopLoading())
    },[])


    return (
        <Layout>
            <GridView index={2/*default*/} scrollable={false} padding={10}>
                <Paper style={{display: 'flex', padding:  '10px 20px'}}>
                    <Grid style={{flex: 1, flexDirection: 'row-reverse', display: 'flex'}}><PdfGenerator url={URL_REQUEST}/></Grid>
                </Paper>
                <Grid style={{padding: '10px 0', height: '100%'}}>
                    <LoadingView loading={loading}/>
                    <Paper style={{height: '100%', overflow: 'auto'}}>
                        {loading ? (
                           <Grid style={{height: '100%', display: 'flex', justifyContent: 'center', alignItems: 'center'}}>
                               <CircularProgress />
                           </Grid>
                        ): null}
                        <ReportGrid
                            title={t("profit_and_loss.titles.incomes")}
                            items={state.incomes}
                            loading={loading}
                            total={state['incomes_total']}
                            totalTitle={t("profit_and_loss.total.incomes")}
                        />
                        <ReportGrid
                            title={t("profit_and_loss.titles.expenses")}
                            items={state.expenses}
                            loading={loading}
                            total={state['expenses_total']}
                            totalTitle={t("profit_and_loss.total.expenses")}
                        />
                        {/*<PdfGenerator url={getProfitAndLossURL(bookId)} />*/}
                    </Paper>
                </Grid>
                <Paper className={classes.container}>
                    {taxKeys.map((key, index) => (
                        <div key={index}>
                            <span>{t(`profit_and_loss.footer.${key}`)} : &nbsp;</span>
                            <NegativeNumberWrapper
                            className={classes.footerNumber}
                            number={state[key]}
                            ltr thousandSeparate
                            />
                        </div>
                    ))}

                </Paper>
            </GridView>
        </Layout>
    )
}

const useReportGridStyles = makeStyles()(theme => ({
    title: {
        backgroundColor: theme.palette.lightPrimary,
        padding: 10,
        fontWeight: 'bold',
        fontSize: 18,
        position: 'sticky',
        top: 0
    },
    item: {
        padding: 5,
    },
    line: {
        borderBottom: `1px solid ${theme.palette.mode === "dark" ? '#515151' : theme.palette.grey[300]}`
    },
    item_name: {
        width: '40%',
        display: 'inline-block',
        // fontWeight: 'bold'
    }
}))

const ReportGrid = ({title, items, total, totalTitle, loading}) => {
    const { classes } = useReportGridStyles();
    if (loading) return null
    return (
        <React.Fragment>
            <Grid className={classes.title}>{title}</Grid>
            {items && items.map((item, index) => {
                return (
                    <div key={index}>
                        <Grid className={classes.item}>
                            <span className={classes.item_name}>{item['account_name']}</span>
                            <NegativeNumberWrapper number={item['balance']} ltr thousandSeparate/>
                        </Grid>
                        <div className={classes.line}/>
                    </div>

                )
            })}
            <Grid className={classes.item}>
                <span className={classes.item_name} style={{fontWeight: 'bold'}}>{totalTitle}</span>
                <NegativeNumberWrapper bold number={total} ltr thousandSeparate/>
            </Grid>
        </React.Fragment>
    )
}


export default ProfitAndLossPage