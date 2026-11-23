// import React, { useState, useEffect } from "react"
// import {
//     Typography, IconButton, Grid, Card, CardContent, Button, Divider, CircularProgress
// } from "@mui/material"
//
// import { Icon, InlineIcon } from '@iconify/react';
// import fileExcel from '@iconify/icons-mdi/file-excel';
// import SearchIcon from "@mui/icons-material/Search"
// import MomentDatePicker from "../material/momentDatePicker"
//
// import Layout from "../components/Layout.component"
// import { useTranslation } from "react-i18next"
// import { useSelector, useDispatch } from 'react-redux'
// import { useTheme } from '@mui/material/styles'
import { makeStyles } from 'tss-react/mui'
// import StickyHeadTable from "../components/reports/stickyHeadTable"
// import { getGeneralJournalReport, getGeneralJournalExcel } from "../services/apis"
// import _ from 'lodash';
// import { formatDateTime } from "../utils"
// import moment from 'moment-jalaali'
//
// const useStyles = makeStyles()(theme => ({
//
//     root: {
//         padding: 15,
//     },
//     excelButton: {
//         margin: theme.spacing(1),
//         float: "right"
//     },
//     searchButton: {
//         margin: theme.spacing(0),
//         direction: 'ltr'
//     }
//
//
// }))
//
//
// const initialState = {
//     data: {
//         rows: [],
//         before: {
//             debit: 0,
//             credit: 0
//         },
//         total: {
//             debit: 0,
//             credit: 0
//         }
//     },
//     filters: { fromDate: moment(new Date()).subtract(1, 'month').toISOString(), toDate: moment(new Date()).toISOString() },
//     reload: false,
//     loading: false
// }
//
// const GeneralJournalPage = () => {
//     const { t } = useTranslation()
//     const styles = useStyles()
//     const [state, setState] = useState(initialState)
//
//     const { timeZone, dateType } = useSelector(state => state.view.settings)
//     const book = useSelector(state => state.view.selectedBook)
//     const dispatch = useDispatch()
//     const token = useSelector(state => state.oidc.user.access_token)
//
//
//
//     const numberWithCommas = (value) => {
//         return value.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ",");
//     }
//
//     const formatTransactionDate = (value) => {
//         return formatDateTime(new Date(value), timeZone, dateType)
//     }
//
//     const onFromDateChange = (value) => {
//         setState({ ...state, filters: { ...state.filters, fromDate: value } })
//     }
//     const onToDateChange = (value) => {
//         setState({ ...state, filters: { ...state.filters, toDate: value } })
//     }
//
//     let columns = [
//         { id: 'transaction_date', label: t("transaction_date"), minWidth: 70, format: formatTransactionDate },
//         { id: 'journal_id', label: t('journalId'), minWidth: 50 },
//         {
//             id: 'account_code',
//             label: t("account_code"),
//             minWidth: 50,
//         },
//         { id: 'general_account_name', label: t("general_account"), minWidth: 70 },
//         { id: 'account_name', label: t("account"), minWidth: 70 },
//         { id: 'extra_account_name', label: t("extraAccount.title"), minWidth: 70 },
//
//
//         {
//             id: 'description',
//             label: t("description"),
//             minWidth: 300,
//         },
//         { id: 'debit', label: t("debit"), minWidth: 70, format: numberWithCommas },
//         { id: 'credit', label: t("credit"), minWidth: 70, format: numberWithCommas }
//     ];
//
//
//
//     async function onExportExcel() {
//
//         try {
//             const data = await getGeneralJournalExcel(token, book.id)
//             const url = window.URL.createObjectURL(new Blob([data]));
//             const link = document.createElement('a');
//             link.href = url;
//             link.setAttribute('download', 'general-journal.xlsx');
//             document.body.appendChild(link);
//             link.click();
//         }
//         catch (err) { console.log(err) }
//
//     }
//
//     async function fetchData(page, perPage) {
//
//         try {
//             let res = await getGeneralJournalReport(token, book.id, state.filters.fromDate, state.filters.toDate, page, perPage)
//             console.log('result:', res.data)
//             if (res.before) {
//                 res.data.rows = res.data.rows.unshift({
//                     debit: res.before.debit,
//                     credit: res.before.credit,
//                     description: t("prev_ref")
//                 })
//             }
//             setState({ ...state, data: { ...res.data } })
//
//             var result = { ...res, data: res.data.rows }
//             return result
//         } catch (err) {
//             console.log(err)
//         }
//         setState({ ...state, loading: false })
//         return null
//
//     }
//
//     useEffect(() => {
//         console.log('state:', state)
//     }, [state])
//
//
//     return (
//         <Layout>
//             <div className={styles.root}>
//                 <Grid
//                     justify="space-between"
//                     container
//                     spacing={10}>
//                     <Grid item>
//                         <Typography variant="h4" size="small">
//                             {t("generalJournal.title")}
//                         </Typography>
//                     </Grid>
//                     <Grid item>
//                         <IconButton aria-label="excel" className={styles.excelButton} onClick={onExportExcel}>
//                             <Icon icon={fileExcel} color="#09CF36" />
//                         </IconButton>
//                     </Grid>
//                 </Grid>
//
//                 <Grid
//                     container
//                     justify="flex-start"
//                     alignItems="center"
//                     spacing={1}
//                 >
//                     <Grid item >{t('from_date')}:</Grid>
//                     <Grid item>     <MomentDatePicker onDateChange={onFromDateChange} id="from-date" label={t("from_date")} defaultValue={state.filters.fromDate} /></Grid>
//                     <Grid item >{t('to_date')}:</Grid>
//                     <Grid item> <MomentDatePicker onDateChange={onToDateChange} id="to-date" label={t("to_date")} defaultValue={state.filters.toDate} /></Grid>
//                     <Grid item > <Button className={styles.searchButton} variant="contained" color="primary" onClick={() => dispatch({ type: 'RELOAD', payload: true })} startIcon={<SearchIcon />}>{t('search')}</Button></Grid>
//
//                 </Grid>
//                 {state.data.before.debit > 0 || state.data.before.debit > 0 ?
//                     <Grid container justify="flex-end"
//                         direction="row"
//                         alignItems="center"
//                         spacing={2}>
//                         <Grid item>
//                             {t('prev_ref')}:
//                   </Grid>
//                         <Grid item>
//                             {t('debit')}: {numberWithCommas(state.data.before.debit)}
//                         </Grid>
//                         <Grid item>
//                             {t('credit')}: {numberWithCommas(state.data.before.credit)}
//                         </Grid>
//                     </Grid>
//
//                     : ''}
//
//
//
//
//
//
//                 <Grid xs={12} sm={12} md={12} lg={12} xl={12} >
//                     <br />
//                     {/*<StickyHeadTable columns={columns} onLoad={fetchData} />*/}
//                     <br />
//                 </Grid>
//                 <Grid
//
//                     justify="space-between"
//                     container
//                     spacing={2}>
//
//
//                     <Grid item>
//                         <Card>
//                             <CardContent>
//
//                                 <Typography variant="h5">
//                                     {t("page_total")}
//                                 </Typography>
//
//                                 <Divider />
//                                 <br />
//                                 <Typography variant="subtitle2">
//                                     {t("debit") + ": "}
//                                     {numberWithCommas(_.sumBy(state.data.rows, 'debit'))}
//                                 </Typography>
//                                 <br />
//                                 <Typography variant="subtitle2">
//                                     {t("credit") + ": "}
//                                     {numberWithCommas(_.sumBy(state.data.rows, 'credit'))}
//                                 </Typography>
//                             </CardContent>
//                         </Card>
//                     </Grid>
//
//                     <Grid item>
//                         <Card>
//
//                             <CardContent>
//
//                                 <Typography variant="h5">
//                                     {t("total")}
//                                 </Typography>
//                                 <Divider />
//                                 <br />
//                                 <Typography variant="subtitle2">
//                                     {t("debit") + ": "}
//                                     {numberWithCommas(state.data.total.debit)}
//                                 </Typography>
//                                 <br />
//                                 <Typography variant="subtitle2">
//                                     {t("credit") + ": "}
//                                     {numberWithCommas(state.data.total.credit)}
//                                 </Typography>
//                             </CardContent>
//                         </Card>
//                     </Grid>
//                 </Grid>
//             </div>
//
//         </Layout>
//     )
// }
//
// export default GeneralJournalPage;