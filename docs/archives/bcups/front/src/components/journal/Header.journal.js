import { Grid, Input, Paper} from '@mui/material'
import MomentDatePicker from '../../material/momentDatePicker'
import React, { useEffect } from 'react'
import {useStyles} from './../../pages/create-journal.page';
import {Typography, Button} from '@mui/material'
import { formatDateTime } from '../../utils'
import useEnv from '../../utils/useEnv'
import TextField from '@mui/material/TextField'

export default function JournalHeader({date, onMemoChange, onDateChange, t, memo, disabledCreateButton, isEdit, journalSelectedForEdit, onCreate}) {
    const { classes } = useStyles();
    const {dateFormat} = useEnv();
    console.log(journalSelectedForEdit)
    const detailEditableJournal = [
        {key: 'id'},
        {key: 'seq'},
        {key: 'created_at', isDate: true},
        {key: 'updated_at', isDate: true},
    ]


    return (

            <Paper style={{padding: '10px 20px', marginBottom: -5}}>
                <Grid container direction={"row"} alignItems={'center'} spacing={2}>
                    <Grid item style={{flexGrow: 1}} >
                        <TextField
                            variant={"outlined"}
                            size={"small"}
                            id="standard-full-width"
                            placeholder={t("journals.description")}
                            fullWidth
                            value={memo}
                            onChange={onMemoChange}
                        />
                    </Grid>
                    <Grid item>
                        <MomentDatePicker
                            onDateChange={onDateChange}
                            id="journal-date"
                            label={t("date")}
                            inputVariant={'outlined'}
                            inputSize={"small"}
                            isClickable={true}
                            value={date}
                            InputProps={{className: classes.datePicker, style: {backgroundColor: 'red'}}}
                        />
                    </Grid>
                    <Grid item>
                        <Button disabled={disabledCreateButton} variant={'contained'} color={'primary'} onClick={onCreate}>
                            <Typography>{t("save")}</Typography>
                        </Button>
                    </Grid>
                </Grid>
                {isEdit && journalSelectedForEdit ? (
                    <div className={classes.editHeader}>
                        {detailEditableJournal.map((item, index) => (
                            <p key={index}>
                                <span>
                                    {t(`journal_details.${item.key}`)}
                                </span>: &nbsp;
                                {item.isDate ? (
                                    dateFormat(journalSelectedForEdit[item.key])
                                ) : journalSelectedForEdit[item.key]}
                            </p>
                        ))}
                    </div>
                ): null}
            </Paper>

    )
}