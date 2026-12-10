import React from 'react'
import { alpha, Grid } from '@mui/material'
import { makeStyles } from 'tss-react/mui'
import TextField from '@mui/material/TextField'
import List from '@mui/material/List'
import ListItem from '@mui/material/ListItem'
import ListItemIcon from '@mui/material/ListItemIcon'
import Paper from '@mui/material/Paper'
import PermContactCalendarIcon from '@mui/icons-material/PermContactCalendar'
import Typography from '@mui/material/Typography'
import Divider from '@mui/material/Divider'
import HeightIcon from '@mui/icons-material/Height'
import FormControl from '@mui/material/FormControl'
import FormControlLabel from '@mui/material/FormControlLabel'
import RadioGroup from '@mui/material/RadioGroup'
import Radio from '@mui/material/Radio'

import ChildCareIcon from '@mui/icons-material/ChildCare'
import ChildFriendlyIcon from '@mui/icons-material/ChildFriendly'
import FaceIcon from '@mui/icons-material/Face'
import AccessibilityIcon from '@mui/icons-material/Accessibility'
import PersonIcon from '@mui/icons-material/Person'
import HelperDivision from '../shared/HelperDivision'
import AutocompleteField from '../InputFields/AutocompleteField'
import NumberField from '../InputFields/NumberField'


const useStyles = makeStyles()(theme => ({
    rightSheet: {
        backgroundColor: theme.palette.mode === "dark" ? theme.palette.background.default : theme.palette.grey[100],
        borderRadius: 0,
        maxHeight: '100%',
        minHeight: 500,
        [theme.breakpoints.down('md')]: {
            minHeight: 'unset',
            marginBottom: 15,
            maxHeight: 'none'
        },
    },
    rightSheetContainer: {
        display: 'flex',
        flexDirection: 'column',
        height: '100%',
        [theme.breakpoints.down('md')]: {
            display: 'grid',
            gridTemplateColumns: '33% auto'
        },
        [theme.breakpoints.down('sm')]: {
            display: 'grid',
            gridTemplateColumns: 'auto'
        }
    },
    listHeader: {
        display: 'flex',
        flexDirection: 'row',
        alignItems: 'center',
        padding: 10,
        color: theme.palette.primary.main
    },
    itemListContainer: {
        height: '100%',
        width: '100%'
    },
    paperContainer: {
        width: '100%',
        height: '100%',
    },
    bottomItemContainer: {
        flex: 1,
        paddingTop: 10,
        [theme.breakpoints.down('md')]: {
            paddingTop: 'unset',
            display: 'grid',
            gridTemplateColumns: 'auto auto',
            paddingLeft: 15,
        },
        [theme.breakpoints.down('sm')]: {
            paddingTop: 15,
            display: 'grid',
            gridTemplateColumns: 'auto',
            gridTemplateRows: 'auto auto',
            paddingLeft: 0,
        }
    },





    primaryColored: {
        color: theme.palette.primary.main
    },
    softColoredIcon: {
        padding: 14,
        marginRight: 15,
        lineHeight: 0,
        borderRadius: 0,
        color: theme.palette.primary.main,
        backgroundColor: alpha(theme.palette.primary.main, .2)

    },
}))

export const ENERGY_LABELS = [
    {name: "A+++", value: "A+++"},
    {name: "A++", value: "A++"},
    {name: "A+", value: "A+"},
    {name: "A", value: "A"},
    {name: "B", value: "B"},
    {name: "C", value: "C"},
    {name: "D", value: "D"},
    {name: "E", value: "E"},
    {name: "G", value: "G"},
]
export const AGE_LIST_ITEMS = [
    {label: "تازه متولد شده (تا 3 ماهگی)", id: 1, Icon: ChildCareIcon, value: "newborn"},
    {label: "نوزاد (3 تا 12 ماه)", id: 2, Icon: ChildFriendlyIcon, value: "infant"},
    {label: "کودک نو پا (1 تا 5 سال)", id: 3, Icon: FaceIcon, value: "toddler"},
    {label: "بچه ها (5 تا 12 سال)", id:4, Icon: AccessibilityIcon, value: "kids"},
    {label: "بزرگسال", id: 5, Icon: PersonIcon, value: "adult"},
]
export const SIZE_TYPES = [
    {label: "کوچک", id: 2,},
    {label: "متوسط", id: 1,},
    {label: "بزرگ", id: 3,},
    // {label: "بارداری", id: 4,},
]

export const SIZE_SYSTEM = [
    {name: "IR", value: "IR"},
    {name: "US", value: "US"},
    {name: "AU", value: "AU"},
    {name: "BR", value: "BR"},
    {name: "CN", value: "CN"},
    {name: "DE", value: "DE"},
    {name: "EU", value: "EU"},
    {name: "FR", value: "FR"},
    {name: "JP", value: "JP"},
    {name: "MEX", value: "MEX"},
    {name: "UK", value: "UK"}
]



export default function ProductAttributes({form, setForm}) {
    const { classes } = useStyles()
    return (
        <Grid container spacing={4} style={{height: '100%'}}>
            <Grid item lg={8}>
                <Grid container spacing={3}>
                    <Grid item lg={12} md={12} sm={12} xs={12}><TextField autoFocus={true} value={form.brand} onChange={setForm.brand.setText} fullWidth variant={'outlined'} color={'primary'} label={"برند"} size={'small'}/></Grid>
                    <Grid item lg={6} md={6} sm={6} xs={12}><TextField value={form.color} onChange={setForm.color.setText} fullWidth variant={'outlined'} color={'primary'} label={"رنگ"} size={'small'}/></Grid>
                    <Grid item lg={6} md={6} sm={6} xs={12}><TextField value={form.material} onChange={setForm.material.setText} fullWidth variant={'outlined'} color={'primary'} label={"جنس"} size={'small'}/></Grid>
                    <Grid item lg={6} md={6} sm={12} xs={12}>
                        <AutocompleteField
                            value={form.energyLabel}
                            onChange={setForm.energyLabel.set}
                            fullWidth
                            options={ENERGY_LABELS}
                            variant={'outlined'}
                            color={'primary'}
                            label={"برچسب مصرف انرژی"}
                            size={'small'}
                        />
                    </Grid>
                    <Grid item lg={12} md={12} sm={12} xs={12} style={{ paddingTop: 30}}>
                        <HelperDivision
                            title={"مشخصات اندازه"}
                            description={"در این قسمت اندازه ها طبق کشور و غیره مشخص میشوند"}
                            icon={<HeightIcon/>}
                        />
                    </Grid>
                    <Grid item lg={6} md={6} sm={12} xs={12}><NumberField value={form.size} onChange={setForm.size.setText} fullWidth variant={'outlined'} color={'primary'} label={"اندازه"} size={'small'}/></Grid>
                    <Grid item lg={6} md={6} sm={12} xs={12}>
                        <AutocompleteField
                            value={form.sizeSystem}
                            onChange={setForm.sizeSystem.set}
                            fullWidth
                            options={SIZE_SYSTEM}
                            variant={'outlined'}
                            color={'primary'}
                            label={"سیستم اندازه گیری"}
                            size={'small'}
                        />
                    </Grid>
                </Grid>
            </Grid>







            <Grid item lg={4} md={12} sm={12} xs={12}  className={classes.rightSheet}>
                <div className={classes.rightSheetContainer}>
                    <Paper>
                        <div className={classes.listHeader}>
                            <PermContactCalendarIcon/> &nbsp;&nbsp;
                            <Typography style={{fontWeight: 'bold'}}>انتخاب رده سنی</Typography>
                        </div>
                        <Divider />
                        <ListSheet list={AGE_LIST_ITEMS} state={form.age} setState={setForm.age.set}/>
                    </Paper>
                    <Grid container className={classes.bottomItemContainer} spacing={2}>

                        <Grid item lg={6} className={classes.itemListContainer}>
                            <Paper className={classes.paperContainer}>
                                <FormControl component="fieldset" style={{padding: 15}}>
                                    <RadioGroup aria-label="gender" name="gender1" value={form.gender} onChange={e => setForm.gender.set(parseInt(e.target.value))}>
                                        <FormControlLabel value={1} control={<Radio />} label="مردانه" />
                                        <FormControlLabel value={2} control={<Radio />} label="زنانه" />
                                        <FormControlLabel value={3} control={<Radio />} label="برای همه" />
                                    </RadioGroup>
                                </FormControl>
                            </Paper>
                        </Grid>
                        <Grid item lg={6} className={classes.itemListContainer}>
                            <Paper className={classes.paperContainer} >
                                <div className={classes.listHeader}>
                                    <PermContactCalendarIcon/> &nbsp;&nbsp;
                                    <Typography style={{fontWeight: 'bold'}}>
                                        انتخاب سایز
                                    </Typography>
                                </div>
                                <Divider />
                                <Divider />
                                <ListSheet list={SIZE_TYPES} state={form.sizeType} setState={setForm.sizeType.set}/>
                            </Paper>
                        </Grid>

                    </Grid>
                </div>
            </Grid>




        </Grid>
    )
}










const useAgeListStyles = makeStyles()((theme) => ({
    root: {
        width: '100%',
        maxWidth: 360,
        backgroundColor: theme.palette.background.paper,
    },
    selectedListItems: {
        backgroundColor: alpha(theme.palette.primary.main, .2) + ' !important',
        color: theme.palette.primary.main + ' !important'
    },
    primaryColored: {
        color: theme.palette.primary.main
    }
}));



function ListSheet({list, setState, state}) {
    const { classes } = useAgeListStyles();
    const handleListItemClick = (id) => () =>  {
        setState(id);
    };
    return (
            <List component="nav">
                {list.map(({ Icon, label, id }, index) => {
                    return (
                        <ListItem
                            key={id}
                            button
                            classes={{selected: classes.selectedListItems}}
                            selected={state === id}
                            onClick={handleListItemClick(id)}
                        >
                            {Icon ? (
                                <ListItemIcon color={'primary'}>
                                    <Icon color={'primary'} className={classes.primaryColored} />
                                </ListItemIcon>
                            ) : null}
                            <Typography primary="Inbox" className={classes.primaryColored}>{label}</Typography>
                        </ListItem>
                    )
                })}
            </List>
    );
}
