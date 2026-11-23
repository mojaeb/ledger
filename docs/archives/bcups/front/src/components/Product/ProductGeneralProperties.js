import React, { useState } from 'react'
import { alpha, Grid, TextField } from '@mui/material'
import { makeStyles } from 'tss-react/mui'
import ButtonBase from '@mui/material/ButtonBase'
import PhotoCameraIcon from '@mui/icons-material/PhotoCamera'
import Typography from '@mui/material/Typography'
import FormControl from '@mui/material/FormControl'
import FormControlLabel from '@mui/material/FormControlLabel'
import RadioGroup from '@mui/material/RadioGroup'
import Radio from '@mui/material/Radio'
import HelperDivision from '../shared/HelperDivision'
import AppsIcon from '@mui/icons-material/Apps'
import { useTranslation } from 'react-i18next'
import NumberField from '../InputFields/NumberField'
import Popover from '@mui/material/Popover'
import { getUnitsURL } from '../../utils/urls'
import ProductCategories from '../../pages/ProductCategories'
import SearchableList from '../searchableList.component'
import IconButton from '@mui/material/IconButton'
import CloseIcon from '@mui/icons-material/Close'
import AttachMoneyIcon from '@mui/icons-material/AttachMoney'
import PriceField from '../InputFields/PriceField'
import TagField from '../InputFields/TagField'


function ProductGeneralProperties({ form, setForm }) {
    const {t} = useTranslation()
    const prefixTranslation = "product.create.generalProperties"
    return (
        <Grid container spacing={4}>
            <Grid item lg={3} md={4} sm={12} xs={12} >
                <ImageBox
                    image={form.image}
                    onChangeImage={setForm.image.set}
                    title={t(`${prefixTranslation}.imagePlaceholder.title`)}
                    description={t(`${prefixTranslation}.imagePlaceholder.description`)}
                />
            </Grid>

            <Grid item lg={9} md={8} sm={12} xs={12} >
                <Grid container direction={'row'} spacing={3}>
                    <Grid lg={12} item md={12} sm={12} xs={12} >
                        <TextField
                            required={true}
                            autoFocus={true}
                            value={form.title}
                            variant={'outlined'}
                            size={'small'}
                            onChange={setForm.title.setText}
                            fullWidth
                            label={t(`${prefixTranslation}.title`)}
                        />
                    </Grid>
                    <Grid lg={6} item md={6} sm={12} xs={12} >
                        <NumberField
                            value={form.code || null}
                            variant={'outlined'}
                            size={'small'}
                            required={true}
                            fullWidth
                            onChange={setForm.code.setText}
                            label={t(`${prefixTranslation}.code`)}
                        />
                    </Grid>
                    <Grid lg={6} item md={6} sm={12} xs={12} >
                        <TagField
                            value={form.barcode}
                            variant={'outlined'}
                            size={'small'}
                            onChange={setForm.barcode.set}
                            fullWidth
                            label={t(`${prefixTranslation}.barcode`) + t(`${prefixTranslation}.barcode-helper`)}
                        />
                    </Grid>
                    <Grid item lg={12} md={12} sm={12} xs={12} >
                        <FormControl component="fieldset">
                            <RadioGroup row name="type" value={form.type.toString()} onChange={e => setForm.type.set(parseInt(e.target.value))}>
                                <FormControlLabel value="1" control={<Radio/>} label={t(`${prefixTranslation}.type.product`)}/>
                                <FormControlLabel value="2" control={<Radio/>} label={t(`${prefixTranslation}.type.service`)}/>
                            </RadioGroup>
                        </FormControl>
                    </Grid>

                    {/*category input fields */}
                    <Grid lg={6} md={6} item sm={12} xs={12} >
                        <SelectCategory
                            category={form.category}
                            onSelectCategory={setForm.category.set}
                        />
                    </Grid>
                    <Grid lg={6} md={6} item sm={12} xs={12} >
                        <NumberField

                            value={form.groupId}
                            variant={'outlined'}
                            size={'small'}
                            fullWidth
                            onChange={setForm.groupId.setText}
                            label={t(`${prefixTranslation}.groupId`)}
                        />
                    </Grid>


                    {/*units and Conversion factor input fields */}
                    <Grid item lg={12} md={12} style={{ paddingTop: 30}} sm={12} xs={12} >
                        <HelperDivision icon={<AppsIcon/>} title={"مشخصات واحد شمارش"} description={"در این قسمت می توانید واحد شمارش و ضریب تبدیل واحد کوچکتر را انتخاب کنید"}/>
                    </Grid>
                    <Grid lg={4} md={4} item sm={12} xs={12} >
                        <SearchableList
                            required={true}
                            style={{width: '100%'}}
                            onChange={setForm.mainUnit.set}
                            fullWidth={true}
                            uri={() => getUnitsURL}
                            childBy={i => i.name}
                            value={form.mainUnit}
                            variant={'outlined'}
                            size={'small'}
                            label={t(`${prefixTranslation}.mainUnit`)}
                        />
                    </Grid>
                    <Grid lg={4} md={4} item sm={12} xs={12} >
                        <SearchableList
                            style={{width: '100%'}}
                            onChange={setForm.subUnit.set}
                            fullWidth={true}
                            uri={() => getUnitsURL}
                            childBy={i => i.name}
                            value={form.subUnit}
                            variant={'outlined'}
                            size={'small'}
                            label={t(`${prefixTranslation}.subUnit`)}
                        />
                    </Grid>
                    <Grid lg={4} md={4} item sm={12} xs={12} >
                        <NumberField
                            value={form.conversionFactor}
                            variant={'outlined'}
                            size={'small'}
                            onChange={setForm.conversionFactor.setText}
                            fullWidth
                            label={t(`${prefixTranslation}.conversionFactor`)}
                        />
                    </Grid>



                    <Grid item lg={12} md={12} style={{ paddingTop: 30}} sm={12} xs={12} >
                        <HelperDivision
                            icon={<AttachMoneyIcon/>}
                            title={"قیمت گذاری ها"}
                            description={"در این قسمت میتواننید قیمت ها را اضافه کنید"}
                        />
                    </Grid>


                    <Grid lg={6} md={6} item sm={12} xs={12} >
                        <PriceField value={form.mainUnitPrice} label={'قیمت فروش واحد اصلی'} onChange={setForm.mainUnitPrice.setText} variant={'outlined'} size={'small'} fullWidth={true}/>
                    </Grid>
                    <Grid lg={6} md={6} item sm={12} xs={12} >
                        <PriceField label={'قیمت فروش واحد فرعی'} value={form.subUnitPrice} variant={'outlined'} size={'small'} onChange={setForm.subUnitPrice.setText} fullWidth={true}/>
                    </Grid>

                </Grid>
            </Grid>
        </Grid>
    )
}


const useImageBoxStyles = makeStyles()(theme => ({
    picContainer: {
        width: '100%',
        borderRadius: theme.shape.borderRadius,
        borderWidth: 2,
        borderStyle: 'dashed',
        borderColor: theme.palette.primary.light,
        transition: '200ms',
        position: 'relative',
        backgroundColor: alpha(theme.palette.primary.main, 0.1),
        '&:hover': {
            borderColor: theme.palette.primary.main,
            backgroundColor: alpha(theme.palette.primary.main, .2),
        },
        '&:after': {
            content: "''",
            paddingBottom: '100%',
            display: 'block',
        },
        [theme.breakpoints.down('sm')]: {
            '&:after': {
                content: '\'\'',
                padding: 40,
                display: 'none',
            },
        }
    },
    picPlaceholder: {
        position: 'absolute',
        padding: 15,
        width: '100%',
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        textAlign: 'center',
        [theme.breakpoints.down('sm')]: {
            position: 'relative',
            flexDirection: 'row',
            justifyContent: 'space-around',
            textAlign: 'auto'
        }
    },
    picTitle: {
        fontWeight: 'bold',
        fontSize: 15,
        margin: 0,
        paddingTop: 10,
        [theme.breakpoints.down('1600')]: {
            fontSize: 11
        }
    },
    picDescription: {
        padding: 0,
        margin: 0,
        fontSize: 12,
        color: theme.palette.grey[500],
        [theme.breakpoints.down('1600')]: {
            fontSize: 9
        }
    },
}))

const ImageBox = ({title, description, onChangeImage, image, progress}) =>{
    const { classes } = useImageBoxStyles()


    const handleLoadFile = e => {
        const files = e.target.files
        if (files && files.length) {
            var fr = new FileReader();
            fr.onload = function () {
                onChangeImage({file: files[0], data: fr.result})
            }
            fr.readAsDataURL(files[0]);
        }
    }

    return (
        <React.Fragment>
            <input onChange={handleLoadFile} name={"image-input"} hidden id={"image-input"} type={"file"} accept="image/*" />
            <ButtonBase className={classes.picContainer} component={"label"} htmlFor={"image-input"} >
                <div className={classes.picPlaceholder}>
                    <PhotoCameraIcon color={'primary'}/>
                    <div>
                        <Typography className={classes.picTitle}>{title}</Typography>
                        <Typography className={classes.picDescription}>{description}</Typography>
                    </div>
                    <div style={{position: 'absolute', top: 0, left: 0, right: 0, bottom: 0, backgroundImage: `url("${image.data}")`, backgroundSize: 'cover'}}/>
                </div>
            </ButtonBase>
        </React.Fragment>
    )
}




const useCategoryStyles = makeStyles()(theme => ({
    paper: {
        marginTop: 10
    }
}))


const SelectCategory = ({onSelectCategory, category}) => {
    const [anchorEl, setAnchorEl] = useState()
    const { classes } = useCategoryStyles()

    const handleClose = () => setAnchorEl(null)
    const handleOpen = e => setAnchorEl(e.currentTarget)
    const handleClear = () => onSelectCategory({ name: '', id: 0 })

    const open = Boolean(anchorEl);
    const id = open ? 'select-category-popover' : undefined;

    return (
        <React.Fragment>
            <div style={{position: 'relative'}}>
                <TextField
                    value={category && category.name}
                    variant={'outlined'}
                    size={'small'}
                    fullWidth
                    onClick={handleOpen}
                    onChange={handleOpen}
                    label={"دسته بندی"}
                />
                <div style={{position: 'absolute', top: 0, left: 0, bottom:0 , padding: 10, display: 'flex', alignItems: 'center' }}>
                    {category && category.name ?  <IconButton size={'small'}  onClick={handleClear}><CloseIcon fontSize={'small'}/></IconButton> : null}
                </div>
            </div>
            <Popover
                id={id}
                classes={{paper: classes.paper}}
                open={open}
                anchorEl={anchorEl}
                onClose={handleClose}
                anchorOrigin={{
                    vertical: 'bottom',
                    horizontal: 'center',
                }}
                transformOrigin={{
                    vertical: 'top',
                    horizontal: 'center',
                }}
            >
                <div
                    hidden={!open}
                    style={{width: anchorEl ? anchorEl.offsetWidth : 200, height: 200, overflow: 'hidden', opacity: open ? 1 : 0 }}
                >
                    <ProductCategories
                        isDropDown={true}
                        onClick={onSelectCategory}
                    />
                </div>
            </Popover>
        </React.Fragment>
    )
}




export default ProductGeneralProperties