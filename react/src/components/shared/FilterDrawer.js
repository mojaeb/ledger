import React, { useEffect, useState } from 'react'
import PropTypes from 'prop-types'
import Typography from '@mui/material/Typography'
import IconButton from '@mui/material/IconButton'
import CloseIcon from '@mui/icons-material/Close'
import RotateLeftSharpIcon from '@mui/icons-material/RotateLeftSharp'
import Divider from '@mui/material/Divider'
import Button from '@mui/material/Button'
import { useTheme } from '@mui/material/styles'
import { withStyles } from '../../material/withStyles.compat'
import Drawer from '@mui/material/Drawer'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import { animated, useSpring } from 'react-spring'
import TextField from '@mui/material/TextField'
import { makeStyles } from 'tss-react/mui'
import { DRAWER_WIDTH } from '../../utils/enums'
import MomentDatePicker from '../../material/momentDatePicker'
import NumberFormatCustom, { NumberFormatInputComponent } from './NmberFormatCustom'
import { InputAdornment } from '@mui/material'
import SearchIcons from '@mui/icons-material/Search'
import useReq from '../../utils/services/journals/useReq'
import useLoading from '../../utils/hooks/useLoading'
import CircularProgress from '@mui/material/CircularProgress'
import convertDotNotationString from '../../utils/convertDotNotationString'
import List from '@mui/material/List'
import ListItem from '@mui/material/ListItem'
import { useTranslation } from 'react-i18next'
import Select from '@mui/material/Select'
import MenuItem from '@mui/material/MenuItem'
import FormControl from '@mui/material/FormControl'
import FormLabel from '@mui/material/FormLabel'
import RadioGroup from '@mui/material/RadioGroup'
import FormControlLabel from '@mui/material/FormControlLabel'
import Radio from '@mui/material/Radio'
import InputLabel from '@mui/material/InputLabel'

const StyledDrawer = withStyles({
    paper: {
        transitionDelay: '-150ms !important',
        transitionDuration: '300ms !important',
        transitionTimingFunction: 'ease-out',
    },
})(Drawer)

export const FILTER_DRAWER_ITEM_TYPES = {
    datetime: 'dateTime',
    text: 'text',
    searchable: 'searchable',
    checkbox: 'checkbox',
    number: 'number',
    amount: 'amount',
    select: 'select',
    radio: 'radio',
    dropdown: 'dropdown',
}


// const BootstrapInput = withStyles((theme) => ({
//     root: {
//         'label + &': {
//             marginTop: 10,
//             zIndex: 2,
//         },
//     },
//     input: {
//         borderRadius: 0,
//         position: 'relative',
//         backgroundColor: 'inherit',
//         border: '1px solid #ced4da',
//         fontSize: 16,
//         padding: '10px 26px 10px 12px',
//         // Use the system font instead of the default Roboto font.
//         '&:focus': {
//             borderRadius: 0,
//             'label + &': {
//                 marginTop: 10,
//             },
//             backgroundColor: 'inherit',
//         },
//     },
// }))(InputBase)


const useStyles = makeStyles()(() => {
    return {
        label: {
            left: '15px !important',
            top: -10,
        },
    }
})


function FilterItem({ helperText, Icon, type, onChange, value, onOpenSearchableList, searchableValue, item, items = [] }) {
    const { classes } = useStyles()
    const funcPlaceholder = () => {
    }
    return (
        <div style={{ display: 'flex', flexDirection: 'row', alignItems: 'center' }}>
            {Icon ? <Icon color={'primary'}/> : null} &nbsp;
            <div style={{ width: '100%', padding: '5px 10px' }}>
                {(() => {
                    switch (type) {
                        case FILTER_DRAWER_ITEM_TYPES.datetime:
                            return (
                                <MomentDatePicker
                                    style={{ width: '100%' }}
                                    inputVariant={'outlined'}
                                    inputSize={'small'}
                                    label={helperText}
                                    value={value}
                                    isClickable={true}
                                    onDateChange={onChange || funcPlaceholder}
                                />
                            )
                        case FILTER_DRAWER_ITEM_TYPES.text:
                            return (
                                <TextField
                                    variant={'outlined'}
                                    size={'small'}
                                    label={helperText}
                                    style={{ width: '100%' }}
                                    onChange={onChange ? e => {
                                        onChange(e.target.value)
                                    } : funcPlaceholder}
                                    value={value ? value : null}
                                />
                            )
                        case FILTER_DRAWER_ITEM_TYPES.number:
                            return (
                                <TextField
                                    variant={'outlined'}
                                    size={'small'}
                                    label={helperText}
                                    style={{ width: '100%' }}
                                    onChange={e => {
                                        onChange(e.target.value)
                                    }}
                                    value={value ? value : null}
                                    InputProps={{
                                        inputComponent: NumberFormatInputComponent,
                                    }}
                                />
                            )
                        case FILTER_DRAWER_ITEM_TYPES.amount:
                            return (
                                <TextField
                                    variant={'outlined'}
                                    size={'small'}
                                    label={helperText}
                                    style={{ width: '100%' }}
                                    onChange={e => {
                                        onChange(parseInt(e.target.value))
                                    }}
                                    value={value ? value : null}
                                    InputProps={{
                                        inputComponent: NumberFormatCustom,
                                    }}
                                />
                            )
                        case FILTER_DRAWER_ITEM_TYPES.dropdown:
                            return (
                                <FormControl fullWidth={true}>
                                    <InputLabel
                                        className={classes.label}
                                        id="demo-simple-select-label"
                                    >
                                        {helperText}
                                    </InputLabel>
                                    <Select
                                        fullWidth={true}
                                        labelId="demo-simple-select-label"
                                        value={value}
                                        label={helperText}
                                        onChange={e => onChange(e.target.value)}
                                    >
                                        <MenuItem value={null}>همه</MenuItem>
                                        {items.map(i => <MenuItem key={i.value} value={i.value}>{i.display}</MenuItem>)}
                                    </Select>
                                </FormControl>
                            )
                        case FILTER_DRAWER_ITEM_TYPES.radio:
                            return <div>
                                <FormControl component="fieldset">
                                    <FormLabel component="legend">{helperText}</FormLabel>
                                    <RadioGroup aria-label="gender" name="gender1" value={value}
                                                onChange={(e) => onChange(e.target.value)}>
                                        {items.map(i => <FormControlLabel key={i.value} value={i.value} control={<Radio/>}
                                                                          label={i.display}/>)}
                                    </RadioGroup>
                                </FormControl>
                            </div>
                        case FILTER_DRAWER_ITEM_TYPES.checkbox:
                            return <div>checkbox</div>
                        case FILTER_DRAWER_ITEM_TYPES.searchable: {
                            const style = { width: '100%' },
                                onclickFunction = () => onOpenSearchableList({
                                    methods: item.methods,
                                    url: item.getURL,
                                    responseMapper: item.responseMapper,
                                    stateHandler: item.onChange,
                                })
                            return (
                                <div
                                    style={{ position: 'relative' }}
                                >
                                    <TextField
                                        variant={'outlined'}
                                        size={'small'}
                                        style={style}
                                        label={helperText}
                                        onClick={onclickFunction}
                                        value={searchableValue}
                                    />
                                    <i style={{ position: 'absolute', left: 5 }}>
                                        <IconButton size={'small'} onClick={() => item.onChange(null)}>
                                            <CloseIcon fontSize={'small'}/>
                                        </IconButton>
                                    </i>
                                </div>

                            )
                        }
                        default:
                            return null
                    }
                })()}
            </div>
        </div>
    )
}

FilterItem.defaultProps = {
    helperText: '',
}


const useDrawerStyles = makeStyles()(theme => ({
    drawerMain: {
        width: DRAWER_WIDTH,
        padding: '10px 0',
        display: 'flex',
        flexDirection: 'column',
        height: '100%',
    },
    drawerHeader: {
        width: '100%',
        display: 'flex',
        flexDirection: 'row',
        justifyContent: 'space-between',
        alignItems: 'flex-start',
        padding: '0 10px 10px',
    },
    headerSubtitle: {
        fontSize: 12,
        color: theme.palette.grey[400],
    },
    headerButtonContainer: {
        display: 'flex',
        flexDirection: 'row-reverse',
    },
    body: {
        paddingTop: 10,
        display: 'flex',
        flexDirection: 'column',
        flex: 1,
        position: 'relative',
        overflow: 'auto',
    },

}))


/**
 * sample grouping method
 *
 * const groupingMethods = {
 *  group: i => i.group,
 *  groupName: i => i.group.name,
 *  groupKey: i => i.group.id,
 *  child: i => i,
 *  childName: i => i.name,
 *}
 * @param list
 * @param methods
 * @returns {{arr: any[], hasChild: boolean}}
 */

function grouping(list, methods) {
    let hashMap = new Map()
    for (let item of list) {
        const group = methods.group && methods.group(item)
        const groupKey = methods.groupKey && methods.groupKey(item)
        const groupName = methods.groupName && methods.groupName(item)
        const child = methods.child && methods.child(item)
        const childKey = methods.childKey && methods.childKey(item)
        const childName = methods.childName && methods.childName(item)
        if (!group) {
            hashMap.set(childKey, { name: childName, children: [] })
            continue
        }
        hashMap.has(groupKey) || hashMap.set(groupKey, {
            name: groupName || groupKey,
            metaProperties: group,
            children: [],
        })
        hashMap.get(groupKey).children.push({ name: childName, metaProperties: child })
    }
    return { arr: [...hashMap.values()], hasChild: Boolean(methods.child) }
}

const SearchableListSheet = ({ isRTL, getURL, responseMapper, methods, onClick }) => {
    const [req] = useReq()
    const [searchText, setSearchText] = useState('')
    const [listState, setListState] = useState({ arr: [], hasChild: false })
    const { loading, playLoading, stopLoading } = useLoading()
    useEffect(() => {
        let asynchronousRequestHandler = true
        if (getURL) {
            playLoading()
            req(getURL)
                .then(res => {
                    if (asynchronousRequestHandler) {
                        setListState(() => {
                            if (responseMapper) {
                                return grouping(convertDotNotationString(res, responseMapper), methods)
                            }
                            const grouped = grouping(res.data.data, methods)
                            return grouped
                        })
                        stopLoading()
                    }

                })
                .catch(e => {
                    if (asynchronousRequestHandler) {
                        stopLoading()
                    }
                })
        }
        return () => {
            asynchronousRequestHandler = false
        }
    }, [])

    useEffect(() => {
        if (searchText.length > 1) {
            setListState(prevList => {
                const arr = prevList.arr.map(g => {
                    let findInChildren = false
                    let childrenMarked
                    if (prevList.hasChild) {
                        childrenMarked = g.children.map((ch) => {
                            if (ch.name.search(searchText) > -1) {
                                findInChildren = true
                                return { ...ch, hidden: false }
                            } else return { ...ch, hidden: true }
                        })
                    }
                    if (g.name.search(searchText) > -1) {
                        const result = { ...g, hidden: false }
                        if (prevList.hasChild) {
                            result['children'] = childrenMarked
                        }
                        return result
                    } else {
                        const result = { ...g, hidden: !findInChildren }
                        if (prevList.hasChild) {
                            result['children'] = childrenMarked
                        }
                        return result
                    }
                })
                return { ...prevList, arr }
            })
        } else {
            setListState(prevList => {
                const arr = prevList.arr.map(g => {
                    const result = { ...g, hidden: false }
                    if (prevList.hasChild) {
                        result['children'] = g.children.map(ch => ({ ...ch, hidden: false }))
                    }
                    return result
                })
                return { ...prevList, arr }
            })
        }
    }, [searchText])


    const handleOnClick = (i, ch = null) => () => onClick(i, ch)

    return (
        <React.Fragment>
            <div style={{ padding: '5px 10px' }}>
                <TextField
                    style={{ width: '100%' }}
                    autoFocus={true}
                    value={searchText}
                    onChange={(e) => setSearchText(e.target.value)}
                    InputProps={{
                        startAdornment: (
                            <InputAdornment style={{ transform: isRTL ?/*for flip icon*/'scale(-1, 1)' : 'none' }}
                                            position="start">
                                <SearchIcons color={'disabled'}/>
                            </InputAdornment>
                        ),
                    }}
                />
            </div>
            <div style={{ padding: '10px 0', flex: 1, position: 'relative' }}>
                {loading ? (
                    <div style={{ padding: 10, display: 'flex', flexDirection: 'row', justifyContent: 'center' }}>
                        <CircularProgress size={20} color={'primary'}/>
                    </div>
                ) : (
                    <div style={{ position: 'absolute', top: 0, bottom: 0, overflowY: 'auto', width: '100%' }}>
                        <List>
                            {listState.arr.map((item, index) => (
                                <React.Fragment key={item.id || item.code || index}>
                                    {!item.hidden ? (
                                        <ListItem button key={index} onClick={handleOnClick(item)}>
                                            <Typography style={listState.hasChild ? {
                                                fontSize: 15,
                                                fontWeight: 'bold',
                                            } : { fontSize: 13.5 }}>
                                                {item.name}
                                            </Typography>
                                        </ListItem>
                                    ) : null}
                                    {listState.hasChild && item.children.map((ch, chIndex) => (
                                        <React.Fragment key={`${item.id || item.code || index}-${ch.id || chIndex}`}>
                                            {!ch.hidden ? (
                                                <ListItem button key={chIndex} onClick={handleOnClick(ch, item)}>
                                                    <Typography style={{ fontSize: 13.5 }}>
                                                        {ch.name}
                                                    </Typography>
                                                </ListItem>
                                            ) : null}
                                        </React.Fragment>
                                    ))}
                                </React.Fragment>
                            ))}
                        </List>
                    </div>
                )}
            </div>
        </React.Fragment>
    )
}


function FilterDrawerProvider({ children, open, onClose, filterItems, onOpen, onFilter, title }) {
    const theme = useTheme()
    const [searchableListSheet, setSearchableListSheet] = useState(null)
    const { classes } = useDrawerStyles()
    const { t } = useTranslation()
    const isRTL = theme.direction

    const closeSearchableList = () => setSearchableListSheet(null)
    const mainAnimationProps = useSpring({
        config: { friction: 18 },
        width: searchableListSheet ? DRAWER_WIDTH + 50 : DRAWER_WIDTH + 20,
    })
    useEffect(() => {
        const keyboardFunctionListener = (e) => {
            if (e.ctrlKey && e.key === 'f') {
                e.preventDefault()
                onOpen()
            }
        }
        document.addEventListener('keydown', keyboardFunctionListener)
        return () => document.removeEventListener('keydown', keyboardFunctionListener)
    }, [])

    const handleClose = () => {
        closeSearchableList()
        onClose()
    }
    const handleFilter = () => {
        onClose()
        onFilter()
    }

    const handleClickSearchableListItem = (i) => {
        console.log(i)
        setSearchableListSheet(() => {
            searchableListSheet.stateHandler(i)
            return null
        })
    }


    // const filterEnterEvent = (event) => {
    //     if (event.keyCode === 13 && open) {
    //         handleFilter()
    //     }
    // }
    //
    // useEffect(() => {
    //     if (open) {
    //         document.addEventListener('keyup', filterEnterEvent)
    //     } else {
    //         document.removeEventListener('keyup', filterEnterEvent)
    //     }
    //     return () => document.removeEventListener('keyup', filterEnterEvent)
    // }, [open])

    return (
        <React.Fragment>
            {children}
            <StyledDrawer
                anchor={isRTL ? 'right' : 'left'}
                variant={'temporary'}
                open={open}
                onClose={handleClose}
            >
                <animated.div className={classes.drawerMain} style={mainAnimationProps}>
                    <div className={classes.drawerHeader}>
                        <div>
                            <Typography color={'primary'} style={{ fontWeight: 'bold' }}>
                                فیلتر
                            </Typography>
                            <Typography className={classes.headerSubtitle}>{title}</Typography>
                        </div>
                        <div className={classes.headerButtonContainer}>
                            <IconButton color={'primary'} size={'small'}
                                        onClick={searchableListSheet ? closeSearchableList : handleClose}>
                                {searchableListSheet ? (
                                    <ArrowBackIcon fontSize={'small'}/>
                                ) : (<CloseIcon fontSize={'small'}/>)}
                            </IconButton>
                            <IconButton color={'primary'} size={'small'}>
                                <RotateLeftSharpIcon fontSize={'small'}/>
                            </IconButton>
                        </div>
                    </div>
                    <Divider/>

                    <div className={classes.body}>

                        {searchableListSheet ? (
                            <div style={{
                                display: 'flex',
                                flexDirection: 'column',
                                flex: 1,
                                position: 'absolute',
                                top: 0,
                                left: 0,
                                right: 0,
                                bottom: 0,
                            }}>
                                <SearchableListSheet onClick={handleClickSearchableListItem}
                                                     methods={searchableListSheet && searchableListSheet.methods}
                                                     getURL={searchableListSheet && searchableListSheet.url}
                                                     isRTL={isRTL}/>
                            </div>
                        ) : (
                            <div style={{ width: '100%', padding: '0 10px' }}>
                                {filterItems.map((item, index) =>
                                    <FilterItem
                                        key={index}
                                        item={item}
                                        onOpenSearchableList={setSearchableListSheet}
                                        value={item.value}
                                        searchableValue={FILTER_DRAWER_ITEM_TYPES.searchable ? item.value ? item.value.name : '' : ''}
                                        Icon={item.icon}
                                        placeholder={'first'}
                                        type={item.type}
                                        items={item.items}
                                        onChange={item.onChange}
                                        helperText={item.helperText}
                                    />,
                                )}
                            </div>
                        )}
                    </div>
                    {!searchableListSheet ? (
                        <Button
                            variant={'contained'}
                            onClick={handleFilter}
                            style={{ margin: 10 }}
                            color={'primary'}
                        >
                            {t('filterDrawer.filterButton')}
                        </Button>
                    ) : null}
                </animated.div>
            </StyledDrawer>
        </React.Fragment>
    )
}

FilterDrawerProvider.defaultProps = {
    filterItems: [],
}
FilterDrawerProvider.prototype = {
    children: PropTypes.element.isRequired,
    filterItems: PropTypes.array,
}

export default FilterDrawerProvider
