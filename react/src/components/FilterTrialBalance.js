import React from 'react'
import useEnv from '../utils/useEnv'
import { Button, FormControl, FormHelperText, Grid, MenuItem, Paper, Select, FormControlLabel, Checkbox} from '@mui/material'
import { ACCOUNT_TYPES } from '../utils/enums'
import MomentDatePicker from '../material/momentDatePicker'
import {useStyles} from '../pages/trial-balance.page'
import PdfGenerator from './PdfGenerator'
import Typography from '@mui/material/Typography'




const FilterTrialBalance = (
    {
        level,
        onChangeLevel,
        onFilter,
        onSetAllAccount,
        url,
        showAllAccountsBalance,
        onChangeFromDate,
        onChangeToDate,
        fromDate,
        toDate,
    }) => {
    const {t} = useEnv()
    const { classes } = useStyles();
    return (
        <Paper style={{ padding: '10px 20px'}}>
            <Grid container justify={'space-between'} alignItems={'center'} direction={'row'}>
                <Grid item style={{display: 'flex', flexDirection: 'row', alignItems: 'flex-end'}}>
                    {/*<Typography style={{fontWeight: 'bold', margin: '0 10px'}}>{t('trial-balance.filter.placeholders.accordingBy')}</Typography>&nbsp;&nbsp;*/}
                    <Grid style={{margin: '0 5px'}} container direction={'row'}>
                        <FormControl className={classes.formControl}>
                            <Select
                                variant={"outlined"}
                                labelId="demo-simple-select-helper-label"
                                id="demo-simple-select-helper"
                                value={level}
                                onChange={onChangeLevel}
                            >

                                {ACCOUNT_TYPES.map((accountType, index) => (
                                    <MenuItem value={index}>{t(`trial-balance.filter.placeholders.${accountType.name}`)}</MenuItem>
                                ))}
                            </Select>
                        </FormControl>
                        <Grid item style={{margin: '0 5px'}}>
                            <MomentDatePicker
                                isClickable
                                value={fromDate}
                                inputVariant={"outlined"}
                                inputSize={"small"}
                                style={{width: 150}}
                                onDateChange={onChangeFromDate}
                                name={"fromDate"}
                                id="from-date"
                                label={t("from_date")}
                            />
                        </Grid>
                        <Grid item style={{margin: '0 5px'}}>
                            <MomentDatePicker
                                value={toDate}
                                style={{width: 150}}
                                onDateChange={onChangeToDate}
                                name={"fromDate"}
                                isClickable
                                inputVariant={"outlined"}
                                inputSize={"small"}
                                id="from-date"
                                label={t("from_date")}
                            />
                        </Grid>
                        <Grid item style={{margin: '0 5px', display: 'flex', direction: 'row', alignItems: 'center'}}>
                            <Checkbox
                                checked={showAllAccountsBalance}
                                onChange={onSetAllAccount}
                                name="showAllAccountsBalance"
                            />
                            <Typography variant={'body2'}>{t("trial-balance.filter.placeholders.showAllAccountsBalance")}</Typography>
                        </Grid>
                    </Grid>
                </Grid>
                <Grid item>
                    <PdfGenerator url={url}/>&nbsp;&nbsp;&nbsp;
                    <Button onClick={onFilter} variant={"contained"} color={'primary'}>
                        {t("trial-balance.filter.button")}
                    </Button>
                </Grid>
            </Grid>
        </Paper>
    )
}






export default FilterTrialBalance