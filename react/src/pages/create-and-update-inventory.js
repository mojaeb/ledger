import React, { useEffect, useState } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import Paper from '@mui/material/Paper'
import { Button, alpha } from '@mui/material'
import TextField from '@mui/material/TextField'
import { makeStyles } from 'tss-react/mui'
import SearchableList from '../components/searchableList.component'
import useFormState from '../utils/hooks/useFormState'
import { getExtraAccountByTypeURL, getWarehousesURL, inventoryByIdURL, inventoryURL } from '../utils/urls'
import DateField from '../components/InputFields/DateField'
import Table from '@mui/material/Table'
import TableBody from '@mui/material/TableBody'
import TableHead from '@mui/material/TableHead'
import TableRow from '@mui/material/TableRow'
import { StyledTableCell, StyledTableRow } from '../components/shared/CustomTable'
import TableContainer from '@mui/material/TableContainer'
import TableCell from '@mui/material/TableCell'
import { HelperReplacement } from './ReceivePay.page'
import FabScroll, { useFabScroll } from '../components/shared/FabScroll'
import IconButton from '@mui/material/IconButton'
import DeleteIcon from '@mui/icons-material/Delete'
import NumberField from '../components/InputFields/NumberField'
import useReq from '../utils/services/journals/useReq'
import Fade from '@mui/material/Fade'
import ArrowUpwardIcon from '@mui/icons-material/ArrowUpward'
import ArrowDownwardIcon from '@mui/icons-material/ArrowDownward'
import Tooltip from '@mui/material/Tooltip'
import moment from 'moment'
import ProductAndServiceFullSearchModal from '../components/inventory/ProductAndServiceFullSearchModal'
import InventoryTypeModal, {
    StyledPrimaryColorAvatar,
    StyledSecondaryColorAvatar,
} from '../components/inventory/InventoryTypeModal'
import ProductMegaSearchField from '../components/inventory/ProductShearchField'
import { useSnackbar } from 'notistack'
import useGetQueryParams from '../utils/hooks/useGetQueryParams'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import useRouteName from '../utils/hooks/useRouteName'
import { useTranslation } from 'react-i18next'
import BackdropGreyBox from '../components/shared/BackdropGreyBox'
import useDate from '../utils/hooks/useDate'
import { UNIT_TYPES } from '../components/invoice/utils/enums'
import UnitsMenu from '../components/invoice/components/UnitsMenu'
import useEnv from '../utils/useEnv'


const useStyles = makeStyles()(theme => {
    return ({
        headerContainer: {
            display: 'flex',
            flexDirection: 'row',
            justifyContent: 'space-between',
            padding: '10px 15px',
            alignItems: 'flex-start',
        },
        headerForm: {
            flex: 1,
            display: 'grid',
            gridGap: 10,
            gridTemplateColumns: '20% 20% 20% 30%',
            gridTemplateAreas: '"datetime-area person-area warehouse-area description-area"',
            [theme.breakpoints.down('md')]: {
                gridTemplateColumns: '30% 30% 30%',
                gridTemplateAreas: '"datetime-area person-area warehouse-area" "description-area description-area description-area"'
            }
        },
        numberOfRowLabel: {
            padding: 5,
            backgroundColor: alpha(theme.palette.primary.main, 0.1),
            borderRadius: 0,
            textAlign: 'center',
            color: theme.palette.primary.main
        }
    })
})


function validationForm (form, successCallback, errorCallBack) {
    const {records, person, datetime, description, warehouse, type} = form
    const uncompleted = Boolean(records.findIndex(i => {
        return !i.product
    })+1)

    if (records.length <= 0) return errorCallBack("هیچ رکوردی وارد نشده")
    if (uncompleted) return errorCallBack("اطلاعات رکورد ها باید کامل وارد شود")
    if (!description) return errorCallBack("فیلد شرح خالی است")
    if (!person) return errorCallBack("فیلد شخص خالی است")
    if (!datetime) return errorCallBack("فیلد تاریخ خالی است")
    if (!warehouse) return errorCallBack("فیلد انبار خالی است")
    if (!type) return errorCallBack("نوع رسید و حواله انتخاب نشده است")
    return successCallback(form)
}



const INVENTORY_RECORD_MODEL = {
    product: null,
    unit: null,
    description: '',
    bigUnit: null,
    quantity: 0,
    unitType: UNIT_TYPES.unit,
}


const INITIAL_STATE = {
    person: null,
    description: '',
    datetime: new Date(),
    warehouse: null,
    records: [],
    type: null,
    createdAt: null,
    journalId: null,
    id: null,
}
export default function CreateAndUpdateInventory(props) {
    const id = useGetQueryParams("id")
    const { setRouteName } = useRouteName({route: "warehouse.inventory", translation: true})
    const { classes } = useStyles()
    const [form, setForm, resetForm, setAllFormState] = useFormState(INITIAL_STATE)
    const [showFab, tableRef, onScrollTable] = useFabScroll()
    const [searchMenu, setSearchMenu] = useState(null)
    const [selectTypeDialog, setSelectTypeDialog] = useState(!id)
    const {enqueueSnackbar} = useSnackbar()
    const [req] = useReq();
    const {bookId} = useEnv()
    const {formatDate} = useDate()
    const { loading, stopLoading, playLoading } = useLoading()
    const {t} = useTranslation()
    const [unitMenu, setUnitMenu] = useState({ row: null, index: null, anchor: null })

    const handleOpenUnitMenu = (e, row, index) => {
        setUnitMenu({anchor: e.target, row, index})
    }
    const handleCloseUnitMenu = () => {
        setUnitMenu({ ...unitMenu, anchor: null })
    }

    const handleChangeUnitType = (type) => () => {
        setForm.records.edit(unitMenu.index, 'unitType', type)
        handleCloseUnitMenu()
    }

    const handleSelectType = (type) => {
        setForm.type.set(type)
        setRouteName(`${t("drawer.warehouse.inventory")} : ${type && type.title}`)
        setSelectTypeDialog(false)
    }

    const handleSave = () => {
        validationForm(form, () => {
            playLoading()
            req(id ? inventoryByIdURL(id) : inventoryURL, id ? 'PUT' : 'POST', {
                records: form.records.map(r => ({
                    product_id: r.product.id,
                    description: r.description,
                    quantity_unit: r.unitType === UNIT_TYPES.unit ? parseFloat(r.quantity) : 0,
                    quantity_big_unit: r.unitType === UNIT_TYPES.bigUnit ? parseFloat(r.quantity) : 0,
                    unit_id: r.unit && r.unit.id,
                    big_unit_id: r.bigUnit && r.bigUnit.id,

                })),
                sheet_type_id: form.type.id,
                warehouse_id: form.warehouse.id,
                person_id: form.person.id,
                book_id: bookId,
                inventory_effect: form.type.effect,
                description: form.description,
                date_time: moment(form.datetime).toISOString(),
            })
                .then(() => {
                    if (id) {
                        props.history.goBack()
                    } else {
                        stopLoading()
                        resetForm()
                        setSelectTypeDialog(true)
                    }
                })
                .catch(() => stopLoading())
        }, err => enqueueSnackbar(err, {variant: 'error'}))
    }
    const handleAddRecord = () => setForm.records.add(INVENTORY_RECORD_MODEL)

    const handleOpenSearchMenu = selectedItem => setSearchMenu(selectedItem)
    const handleCloseSearchMenu = () => setSearchMenu(null)
    const openSearchMenu = Boolean(searchMenu)



    useEffect(() => {
        if (id) {
            playLoading()
            req(inventoryByIdURL(id))
                .then(res => {
                    stopLoading()
                    const { person, warehouse, sheet_type, date_time,  records, description, id, created_at, journal_id} = res.data.data
                    setAllFormState({
                        ...INITIAL_STATE,
                        person,
                        description,
                        warehouse,
                        type: sheet_type,
                        datetime: date_time,
                        id,
                        createdAt: created_at,
                        journalId: journal_id,
                        records: records.map(i => ({
                            product: i.product,
                            description: i.description,
                            unitType: i.quantity_unit ? UNIT_TYPES.unit : UNIT_TYPES.bigUnit,
                            quantity: i.quantity_unit ? i.quantity_unit : i.quantity_big_unit,
                            unit: i.unit,
                            bigUnit: i.big_unit,
                        }))
                    })
                    setRouteName(`${t("drawer.warehouse.inventory")}${sheet_type && sheet_type.title ? ` : ${sheet_type.title}` : null}`)
                })
                .catch(() => stopLoading())
        }
    }, [id])

    const handleChangeProduct = (index, product) => {
        setAllFormState(prevState => {
            const newState = prevState
            if (product) {
                newState.records[index] = {
                    ...INVENTORY_RECORD_MODEL,
                    product: product,
                    unit: product.unit,
                    bigUnit: product.big_unit,
                };
            } else {
                newState.records[index] = {
                    ...INVENTORY_RECORD_MODEL,
                    product: null,
                    unit: null,
                    bigUnit: null,
                    unitType: UNIT_TYPES.unit,
                };
            }
            return { ...newState }
        })
    }

    const handleSelectWithFilterDrawer = (v) => {
        if (searchMenu) {
            handleChangeProduct(searchMenu.index, v)
        }
    }


    return (
        <Layout>
            <GridView padding={10} targetStyle={{height: '100%', paddingTop: 10, paddingBottom: 10}}>
                <Paper>
                    <div className={classes.headerContainer}>
                        <div className={classes.headerForm}>
                            <div style={{gridArea: 'datetime-area'}}>
                                <DateField style={{width: '100%'}} value={form.datetime} placeholder={'تاریخ'} onChange={setForm.datetime.set}  />
                            </div>
                            <div style={{gridArea: 'person-area'}}>
                                <SearchableList
                                    fullWidth
                                    value={form.person}
                                    placeholder={'شخص'}
                                    onChange={setForm.person.set}
                                    style={{ width: '100%'}}
                                    uri={getExtraAccountByTypeURL}
                                    cursorPagination
                                    childBy={i => `${i.code} ${i.name}`}
                                    linkParams={"person"}
                                />
                            </div>
                            <div style={{gridArea: 'warehouse-area'}}>
                                <SearchableList fullWidth value={form.warehouse} onChange={setForm.warehouse.set} placeholder={'انبار'} style={{ width: '100%'}} childBy={i => i.name} uri={() => getWarehousesURL} />
                            </div>
                            <div style={{gridArea: 'description-area'}}>
                                <TextField fullWidth={true} value={form.description} onChange={setForm.description.setText} placeholder={'شرح'}  />
                            </div>
                        </div>
                        <div style={{display: 'flex', flexDirection: 'row', alignItems: 'center', overflow: 'hidden'}}>
                            <Fade timeout={400} direction={form.type && form.type.effect === -1 ? "up": "down"} in={Boolean(form.type)}>
                                {form.type && form.type.effect === -1 ? (
                                    <Tooltip title={form.type && form.type.title}>
                                        <StyledSecondaryColorAvatar ><ArrowUpwardIcon/></StyledSecondaryColorAvatar>
                                    </Tooltip>
                                ) : (
                                    <Tooltip title={form.type && form.type.title}>
                                        <StyledPrimaryColorAvatar ><ArrowDownwardIcon/></StyledPrimaryColorAvatar>
                                    </Tooltip>
                                )}
                            </Fade>
                            &nbsp;&nbsp;&nbsp;
                            <Button onClick={handleSave} color={'primary'} variant={'contained'}>ذخیره</Button>
                        </div>
                    </div>
                    {id && !loading ? (
                        <div style={{padding: 10}}>
                            <BackdropGreyBox>
                                <span>شناسه</span>: <p>{form.id}</p>&nbsp;&nbsp;
                                <span>تاریخ ایجاد</span>: <p>{formatDate(form.createdAt)}</p>&nbsp;&nbsp;
                                <span>شماره سند</span>: <p>{form.journalId}</p>&nbsp;
                            </BackdropGreyBox>
                        </div>
                    ) : null}
                </Paper>
                <Paper style={{height: '100%', display: 'flex', flexDirection: 'column', overflow: 'hidden', position: 'relative'}}>
                    <LoadingView loading={loading}/>
                    <TableContainer style={{width: '100%'}} onScroll={onScrollTable}>
                        <Table size={'small'} ref={tableRef}>
                            <TableHead>
                                <StyledTableRow>
                                    <StyledTableCell style={{width: '5%'}} align={'center'}>ردیف</StyledTableCell>
                                    <StyledTableCell style={{width: '20%', padding: '6px 8px 6px 8px'}}>کالا</StyledTableCell>
                                    <StyledTableCell style={{width: '15%', padding: '6px 8px 6px 8px'}}>تعداد / مقدار</StyledTableCell>
                                    <StyledTableCell style={{width: '40%'}}>شرح</StyledTableCell>
                                    <StyledTableCell style={{width: '5%'}} align={'center'}/>
                                </StyledTableRow>
                            </TableHead>
                            <TableBody>
                                {form.records.map((record, index) => (
                                    <TableRow key={index}>
                                        <TableCell style={{width: '5%'}}><div className={classes.numberOfRowLabel}>{index + 1}</div></TableCell>
                                        <TableCell style={{padding: '6px 8px 6px 8px'}}>
                                            <ProductMegaSearchField
                                                variant={'outlined'}
                                                onFilter={() => handleOpenSearchMenu({ index: index, selected: record.product})}
                                                value={record.product}
                                                onChange={value => handleChangeProduct(index, value)}
                                                fullWidth={true}
                                                label={'کالا'}
                                                size={'small'}
                                            />
                                        </TableCell>
                                        <TableCell style={{padding: '6px 8px 6px 8px'}}>
                                            <NumberField
                                                value={record.quantity|| null}
                                                variant={'outlined'}
                                                fullWidth={true}
                                                onChange={e => setForm.records.edit(index, 'quantity', parseFloat(e.target.value))}
                                                color={'primary'}
                                                size={'small'}
                                                disabled={!record.product}
                                                label={"تعداد"}
                                                onClickAdornmentDropDown={record.bigUnit ? (e) => handleOpenUnitMenu(e, record, index, ) : null}
                                                adornmentValue={(record.unitType === UNIT_TYPES.unit) ? record.unit && record.unit.name : record.bigUnit && record.bigUnit.name}
                                            />
                                        </TableCell>
                                        <TableCell style={{padding: '6px 8px 6px 8px'}} >
                                            <TextField
                                                value={record.description}
                                                variant={'outlined'}
                                                fullWidth={true}
                                                color={'primary'}
                                                size={'small'}
                                                label={"شرح"}
                                                onChange={e => setForm.records.edit(index, 'description', e.target.value)}
                                            />
                                        </TableCell>
                                        <TableCell align={'right'} style={{padding: '6px 8px 6px 8px'}}>
                                            <IconButton color={'secondary'} onClick={() => setForm.records.remove(index)}><DeleteIcon/></IconButton>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </TableContainer>
                    {form.records.length <= 0 ? (
                        <div style={{flex: 1, display: 'flex', alignItems: 'center', justifyContent: 'center'}}>
                            <HelperReplacement
                                title={"می توانید رکورد حواله یا رسید خود را اضافه کنید "}
                                loading={false}
                                onAdd={handleAddRecord}
                            />
                        </div>
                    ) : null}
                    {form.records.length > 0 ? (<FabScroll onClick={handleAddRecord} isAddButton={true} bottomSpacing={4} show={showFab}  />) : null}
                </Paper>
            </GridView>
            <ProductAndServiceFullSearchModal
                open={openSearchMenu}
                onChange={handleSelectWithFilterDrawer}
                onClose={handleCloseSearchMenu}
            />
            <InventoryTypeModal
                open={selectTypeDialog}
                onClick={handleSelectType}
            />
            <UnitsMenu
                onClose={handleCloseUnitMenu}
                open={Boolean(unitMenu.anchor)}
                anchorEl={unitMenu.anchor}
                selected={unitMenu.row && unitMenu.row.unitType}
                onClickBigUnit={handleChangeUnitType(UNIT_TYPES.bigUnit)}
                onClickUnit={handleChangeUnitType(UNIT_TYPES.unit)}
                // TODO make this ratio
                ratio={3}
                unitName={unitMenu.row && unitMenu.row.unit && unitMenu.row.unit.name}
                bigUnitName={unitMenu.row && unitMenu.row.bigUnit && unitMenu.row.bigUnit.name}
            />
        </Layout>
    )
}






