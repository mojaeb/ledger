import { makeStyles } from 'tss-react/mui'
import { Button, alpha, Typography } from '@mui/material'
import React, { useEffect, useState } from 'react'
import useLoading from '../../utils/hooks/useLoading'
import useReq from '../../utils/services/journals/useReq'
import { fastSearchProductURL, getCategoriesURL } from '../../utils/urls'
import Dialog from '@mui/material/Dialog'
import DialogContent from '@mui/material/DialogContent'
import Paper from '@mui/material/Paper'
import IconButton from '@mui/material/IconButton'
import SearchIcon from '@mui/icons-material/Search'
import Divider from '@mui/material/Divider'
import InputBase from '@mui/material/InputBase'
import CloseIcon from '@mui/icons-material/Close'
import CircularProgress from '@mui/material/CircularProgress'
import Grid from '@mui/material/Grid'
import Fade from '@mui/material/Fade'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import ButtonBase from '@mui/material/ButtonBase'
import MenuList from '@mui/material/MenuList'
import MenuItem from '@mui/material/MenuItem'
import TextClamp from 'react-string-clamp'

const useProductFullSearchStyle = makeStyles()(theme => ({
    body: {
        padding: 0,
        margin: 0,
        backgroundColor: theme.palette.background.default,
        overflow: 'hidden'
    },
    leftSheet: {
        backgroundColor: theme.palette.mode === "dark" ? alpha(theme.palette.background.default, 0.6): theme.palette.grey[100],
        margin: 10,
        borderRadius: theme.shape.borderRadius,
        width: '30%',
        display: 'flex',
        flexDirection: 'column',
        overflow: 'hidden',

    },
    listContainer: {
        flex: 1,
        overflowY: 'auto',
    },
    codeOfListItem: {
        color: alpha(theme.palette.text.primary, 0.6),
    },
    categoryList: {
        display: 'flex',
        // height: '100%',
        flexDirection: 'row',
        flexWrap: 'wrap',
        padding: 5,
    },
    categoryItem: {
        backgroundColor: alpha(theme.palette.primary.main, 0.13),
        color: theme.palette.mode === "dark" ? theme.palette.common.white : theme.palette.primary.main,
        borderRadius: theme.shape.borderRadius,
        margin: 5,
        padding: 7,
        flex: '1 1 auto',
    },
    selectedCategoryItem: {
        backgroundColor: theme.palette.primary.main,
        color: theme.palette.common.white,
    },
    leftSheetHeader: {
        backgroundColor: theme.palette.primary.main,
        color: theme.palette.common.white,
        margin: 5,
        padding: 5,
        borderRadius: theme.shape.borderRadius,
        display: 'flex', flexDirection: 'row',
        alignItems: 'center'
    },
    backArrow: {
        transform: `${theme.direction === "rtl" ? "scale(-1, 1)" : "scale(1, 1)"}`
    }
}))





const ProductAndServiceFullSearchModal = ({open, onClose, onChange}) => {
    const { classes } = useProductFullSearchStyle()
    const [searchText, setSearchText] = useState('')
    const [categoryData, setCategoryData] = useState({data : [], filters: {value: ""}} )
    const categories = categoryData.data
    const currentCategoryId = parseInt(categoryData.filters && categoryData.filters[0] && categoryData.filters[0].value || null)
    const [list, setList] = useState([])
    const [categoryStackHistory, setCategoryStackHistory] = useState([]);
    const categoryStackHistoryLength = categoryStackHistory.length
    const {loading, playLoading, stopLoading} = useLoading()
    const [req] = useReq()
    const {loading: loadingCategory, playLoading: playLoadingCategory, stopLoading: stopLoadingCategory} = useLoading()
    const selectedCategoryId = categoryStackHistoryLength > 0 ? categoryStackHistory[categoryStackHistoryLength - 1].id : null
    const selectedCategory = categoryStackHistoryLength > 0 ? categoryStackHistory[categoryStackHistoryLength - 1] : null


    const handleGetCategories = () => {
        playLoadingCategory()
        req(getCategoriesURL(selectedCategoryId))
            .then(res => {
                setCategoryData({ ...categoryData, ...res.data })
                stopLoadingCategory()
            })
            .catch()
    }
    const handleChangeText = e => {
        const text = e.target.value;
        setSearchText(text)
    }
    const handleSetCategory = (item) => {
        if (!loadingCategory && !loading) {
            setTimeout(() => setCategoryStackHistory([...categoryStackHistory, item]), 0)
        }
    };
    const clearCategoryHistory = () => setCategoryStackHistory([])
    const handleBackCategory = () => {
        setCategoryStackHistory(prevState => {
            if (prevState.length <= 1) {
                return []
            }
            return prevState.slice(0, -1);
        })
    }

    useEffect(() => {
        if (open) {
            if (searchText.length > 1 || searchText.length === 0) {
                playLoading()
                req(fastSearchProductURL(searchText, selectedCategoryId, true))
                    .then(res => {
                        setList(res.data.data)
                        stopLoading()
                    })
                    .catch(console.log)
            }
            handleGetCategories()
        }

    }, [searchText, open, categoryStackHistory])


    // reset all states to initial state
    useEffect(() => {
     if (!open && (categoryStackHistoryLength || searchText)) {
         setCategoryStackHistory([])
         setSearchText('')
     }
    }, [open])


    const handleSelect = item => {
        onChange(item)
        onClose()
    }
    const handleResetSearchInput = () => {
        setSearchText('')
    }

    return (
        <Dialog transitionDuration={0} open={open} onClose={onClose} fullWidth={true} maxWidth={'md'}>
            <DialogContent className={classes.body} style={{padding: 8}}>
                <Paper style={{padding: 5, marginBottom: 10, paddingLeft: 8, display: 'flex', flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center'}}>
                    &nbsp;
                    <IconButton size={'small'} color={'primary'}><SearchIcon/></IconButton>
                    &nbsp;&nbsp;&nbsp;
                    <Divider orientation={'vertical'} flexItem={true}/>
                    <InputBase value={searchText} onChange={handleChangeText} placeholder={"جستجو با نام و کد کالا"} style={{flex: 1, marginRight: 15}} />
                    <div style={{display: 'flex', flexDirection: 'row-reverse', alignItems: 'center'}}>
                        <Button variant={'contained'} color={'primary'} onClick={onClose}>بستن</Button>
                        &nbsp;&nbsp;&nbsp;
                        <Divider orientation={'vertical'} flexItem={true}/>
                        &nbsp;&nbsp;&nbsp;
                        <IconButton size={'small'} onClick={handleResetSearchInput}><CloseIcon fontSize={'small'}/></IconButton>
                        &nbsp;&nbsp;&nbsp;
                        {loading ? <CircularProgress size={15} color={'primary'}/> : null}
                    </div>
                </Paper>
                <Grid item style={{width: '100%', height: 480, display: 'flex', flexDirection: 'row'}}>
                    <Paper style={{height: '100%', width: '100%', display: 'flex', flexDirection: 'row', overflow: 'hidden'}}>
                        <div className={classes.leftSheet}>
                            <div className={classes.leftSheetHeader}>
                                <Fade in={Boolean(categoryStackHistoryLength)}>
                                    <IconButton
                                        disabled={loadingCategory}
                                        color={'inherit'}
                                        onClick={handleBackCategory}
                                        size={'small'}
                                    >
                                        <ArrowBackIcon style={{fontSize: 15}} className={classes.backArrow} fontSize={'small'}/>
                                    </IconButton>
                                </Fade>
                                &nbsp;
                                <TextClamp text={!categoryStackHistoryLength ? "دسته بندی" : `${selectedCategory && selectedCategory.name}`} />
                                <div style={{display: 'flex', flexDirection: 'row-reverse', flex: 1, alignItems: 'center', width: 20}}>
                                    {loadingCategory ? <CircularProgress color={'inherit'} size={14}/> : categoryStackHistoryLength > 0 ? (
                                        <IconButton
                                            disabled={loadingCategory}
                                            color={'inherit'}
                                            onClick={clearCategoryHistory}
                                            size={'small'}
                                        >
                                            <CloseIcon style={{fontSize: 15}} fontSize={'small'}/>
                                        </IconButton>
                                    ) : null}
                                </div>
                            </div>
                            <div style={{flex: 1, overflow: 'auto', }}>
                                <div className={classes.categoryList}>
                                    {categories.map((c, i) => {
                                        if (!c.is_root  && !currentCategoryId) return null
                                        return (
                                            <ButtonBase
                                                key={i}
                                                className={classes.categoryItem}
                                                onClick={() => handleSetCategory(c)}
                                            >
                                                <Typography style={{fontSize: 14}}>{c.name}</Typography>
                                            </ButtonBase>
                                        )
                                    })}
                                </div>
                            </div>
                        </div>
                        <div className={classes.listContainer}>
                            <MenuList style={{paddingLeft: 10}}>
                                {list.map((p, index) => (
                                    <MenuItem
                                        divider
                                        key={index}
                                        onClick={() => handleSelect(p)}
                                        style={{display: 'flex', flexDirection: 'row'}}>
                                        <span className={classes.codeOfListItem}>{p.code} :</span>
                                        &nbsp;&nbsp;
                                        <Typography variant="inherit">{p.title}</Typography>
                                    </MenuItem>
                                ))}
                            </MenuList>
                        </div>
                    </Paper>
                </Grid>
            </DialogContent>
        </Dialog>
    )
}


export default ProductAndServiceFullSearchModal