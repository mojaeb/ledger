import { useTranslation } from 'react-i18next'
import { Button, Grid, Paper, Typography, Tooltip} from '@mui/material'
import CheckCircleOutline from '@mui/icons-material/CheckCircleOutline'
import ErrorOutlineIcon from '@mui/icons-material/ErrorOutline'
import NumberFormat from "react-number-format"
import React from 'react'


export default function JournalFooter({journals, onCreate, memo}) {
    const totalDebit = journals.reduce((acc, curr) => acc + (parseInt(curr.debit) || 0), 0)
    const totalCredit = journals.reduce((acc, curr) => acc + (parseInt(curr.credit) || 0), 0)
    const haveAccounts = journals.filter(i => (i.account && (i.account.id || i.account.name))).length === journals.length
    const haveMemo = Boolean(memo.length)
    const balance = totalCredit === totalDebit && (totalDebit !== 0 && totalCredit !== 0);
    const {t} = useTranslation();


    return (
        <Grid item>
            <br />
            <Grid container justify="space-between" alignItems={'flex-end'}>
                <Grid item>
                    <Button
                        variant="contained"
                        color="primary"
                        onClick={onCreate}
                        disabled={!(balance && haveMemo && haveAccounts)}
                    >
                        {t("save")}
                    </Button>
                </Grid>
                <Grid item>
                    <Paper style={{padding: '10px 20px'}}>
                        <Grid container alignItems={'center'} justify={'center'}>
                            <Grid item style={{lineHeight: 0}}>
                                <Tooltip title={balance ? t("create-journal.help.success") : t("create-journal.help.error")}>
                                    {balance ? (<CheckCircleOutline fontSize={'small'} color={'primary'}/>) :
                                        (<ErrorOutlineIcon fontSize={'small'} color={'error'}/>)}
                                </Tooltip>
                            </Grid>
                            &nbsp;&nbsp;
                            <Grid item>
                                <label>
                                    {t('total_debit')}: &nbsp;
                                    <Typography style={{fontWeight: 'bold', fontSize: 16}}  variant={'b'}>
                                        <NumberFormat
                                            value={totalDebit}
                                            allowLeadingZeros={false}
                                            displayType={'text'}
                                            thousandSeparator
                                            isNumericString
                                        />
                                    </Typography>
                                </label>
                            </Grid>
                            &nbsp;&nbsp;
                            <Grid item>
                                <label>
                                    {t('total_credit')}: &nbsp;
                                    <Typography style={{fontWeight: 'bold', fontSize: 16}} variant={'b'}>
                                        <NumberFormat
                                            value={totalCredit}
                                            allowLeadingZeros={false}
                                            displayType={'text'}
                                            thousandSeparator
                                            isNumericString
                                        />
                                    </Typography>
                                </label>
                            </Grid>
                        </Grid>
                    </Paper>
                </Grid>
            </Grid>
        </Grid>
    )
}