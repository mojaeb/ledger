import { Button } from '@mui/material'
import Paper from '@mui/material/Paper'
import React from 'react'
import TextField from '../InputFields/TextField'
import { makeStyles } from 'tss-react/mui'
import SearchableList from '../searchableList.component'
import { getExtraAccountByTypeURL, getWarehousesURL } from '../../utils/urls'
import MomentDatePicker from '../../material/momentDatePicker'
import SaveIcon from '@mui/icons-material/Save'
import { Person } from '@mui/icons-material'
import BackdropGreyBox from '../shared/BackdropGreyBox'
import useEnv from '../../utils/useEnv'


const useStyles = makeStyles()(theme => ({
    container: {
        padding: '10px 15px',
        display: 'flex',
        flexDirection: 'column'
    },
    inputsContainer: {
        display: 'grid',
        width: '100%',
        gridTemplateColumns: "20% 20% 40% 140px",
        gridGap: 10,
    }
}))



const HeaderCreateAndUpdateInvoice = (
    {
        style,
        onSave,
        form,
        setForm,
        onSuccessFulWarehouseAutoSelect,
        onDangerousWarehouseAutoSelect,
        onLoadWarehouseAutoSelect,
        warehouseAutoSelect,
        onNewWarehouse,
        onNewPerson,
    }) => {
    const { classes } = useStyles()
    const {dateFormat} = useEnv()
    return (
        <Paper className={classes.container} style={style}>
            <div style={{ display: 'flex', flexDirection: 'row',
                justifyContent: 'space-between',
                alignItems: 'center',}}>
                <div className={classes.inputsContainer}>
                    <SearchableList
                        isDefaultStyle={false}
                        variant={'outlined'}
                        size={"small"}
                        fullWidth
                        label={"شخص"}
                        onAddNew={onNewPerson}
                        value={form.person}
                        onChange={setForm.person.set}
                        uri={getExtraAccountByTypeURL}
                        linkParams={"person"}
                        childBy={i => i.name}
                        icon={<Person color={'primary'} fontSize={'small'}  style={{fontSize: 20}} />}
                    />
                    <SearchableList
                        isDefaultStyle={false}
                        variant={'outlined'}
                        size={"small"}
                        fullWidth
                        onAddNew={onNewWarehouse}
                        autoSelect={warehouseAutoSelect}
                        onSuccessFulAutoSelect={onSuccessFulWarehouseAutoSelect}
                        onDangerousAutoSelect={onDangerousWarehouseAutoSelect}
                        onLoadAutoSelect={onLoadWarehouseAutoSelect}
                        label={"انبار"}
                        value={form.warehouse}
                        onChange={setForm.warehouse.set}
                        uri={() => getWarehousesURL}
                        childBy={i => i.name}
                    />
                    <TextField
                        variant={'outlined'}
                        clearable
                        value={form.description}
                        label={"شرح"}
                        size={"small"}
                        onChange={setForm.description.setText}

                    />
                    <MomentDatePicker
                        fullWidth
                        label={"تاریخ"}
                        isClickable
                        onDateChange={setForm.datetime.set}
                        value={form.datetime}
                        inputProps={{variant: 'outlined', size: 'small'}}
                    />
                </div>

                <div style={{display: 'flex', flexDirection: 'row'}}>
                    <Button startIcon={<SaveIcon/>} variant={"contained"} color={'primary'} onClick={onSave}>
                        ذخیره
                    </Button>
                </div>
            </div>
            {form.id && form.context ? (
                <div style={{paddingTop: 10}}>
                    <BackdropGreyBox>
                        <span>شناسه</span>: <p>{form.id}</p>&nbsp;&nbsp;
                        <span>تاریخ ایجاد</span>: <p>{dateFormat(form.context.created_at)}</p>&nbsp;&nbsp;
                        <span>شماره سند</span>: <p>{form.context.journal_id}</p>&nbsp;
                    </BackdropGreyBox>
                </div>
            ) : null}
        </Paper>
    )
}



export default HeaderCreateAndUpdateInvoice