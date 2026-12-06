import React, { useEffect, useState } from 'react'
import Layout from '../components/Layout.component'
import GridView from '../components/shared/GridView'
import Paper from '@mui/material/Paper'
import { Button } from '@mui/material'
import useFormState from '../utils/hooks/useFormState'
import AntTab from '../components/tabs/AntTab.component'
import AntTabs from '../components/tabs/AntTabs.component'
import PropTypes from 'prop-types'
import ProductGeneralProperties from '../components/Product/ProductGeneralProperties'
import { makeStyles } from 'tss-react/mui'
import { grey } from '@mui/material/colors'
import Zoom from '@mui/material/Zoom'
import { useTranslation } from 'react-i18next'
import ProductAttributes, { AGE_LIST_ITEMS } from '../components/Product/ProductAttributes'
import ProductPricing from '../components/Product/ProductPricing'
import ProductLevelPrices from '../components/Product/ProductLevelPrices'
import ProductInventory, { AVAILABILITY_ITEMS } from '../components/Product/ProductInventory'
import useRouteName from '../utils/hooks/useRouteName'
import { createOrUpdateProductURL, storageURL } from '../utils/urls'
import useReq from '../utils/services/journals/useReq'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'
import moment from 'moment'
import useGetQueryParams from '../utils/hooks/useGetQueryParams'
import { useSnackbar } from 'notistack'
import axios from 'axios'
import useEnv from '../utils/useEnv'


const useStyles = makeStyles()(theme => ({
    footer: {
        borderTop: "1px solid",
        borderTopColor: theme.palette.mode === "dark" ? grey[700] :  grey[300],
        padding: '15px 20px',
        display: 'flex',
        flexDirection: 'row-reverse'
    }
}))

const PRODUCT_TYPES = {
    product: 1,
    service: 2,
}


const INITIAL_FORM_STATE = {
    title: "",
    description: "",
    code: 0,
    image: { file: null, data: null },
    barcode: [],
    groupId: null,
    category: {
        name: '',
        id: 0
    },
    mainUnit: null,
    subUnit: null,
    type: PRODUCT_TYPES.product,
    conversionFactor: null,

    // attribute
    color: '',
    material: '',
    gender: 3,
    status: null,
    energyLabel: null,
    brand: '',
    age: null,
    size: null,
    measurementSystem: null,
    sizeType: null,
    sizeSystem: null,
    // pricing
    taxes: [],
    mainUnitPrice: null,
    subUnitPrice: null,
    validityDateOfSalePrice: null,
    warehouse: null,
    saleUnitPrice: null,
    saleBigUnitPrice: null,
    // inventory
    minimumInventory: null,
    availability: null,
}


function createProductOrService(request, form, id=null, thumbnail=null) {

    const formData = {
        title: form.title,
        description: form.description,
        code: form.code,
        barcodes: form.barcode,
        category_id: form.category && form.category.id,
        is_service: form.type === PRODUCT_TYPES.service,
        taxes: form.taxes.map(t => ({id: t.id})),
        big_unit_id: form.subUnit && form.subUnit.id,
        unit_id: form.mainUnit && form.mainUnit.id,
        unit_price: parseInt(form.mainUnitPrice),
        big_unit_price: parseInt(form.subUnitPrice),
        unit_ratio: parseInt(form.conversionFactor),
        availability_date: moment(form.validityDateOfSalePrice).toISOString,
        brand: form.brand,
        energy_efficiency_class: form.energyLabel && form.energyLabel.value,
        color: form.color,
        gender: form.gender === 1 ? "male" : form.gender === 2 ? "female" : form.gender === 3 ? "unisex" : null,
        material: form.material,
        size: form.size,
        item_group_id: form.groupId && (form.groupId).toString(),
        size_type: AGE_LIST_ITEMS.find(s => s.id === form.sizeType) && AGE_LIST_ITEMS.find(s => s.id === form.sizeType).value,
        age_group: AGE_LIST_ITEMS.find(a => a.id === form.age) && AGE_LIST_ITEMS.find(a => a.id === form.age).value,
        availability:form.availability && form.availability.value,
        minimum_inventory: parseInt(form.minimumInventory),
        size_system: form.sizeSystem && form.sizeSystem.value,
        sale_big_unit_price: parseInt(form.saleBigUnitPrice),
        sale_unit_price: parseInt(form.saleUnitPrice),
        thumbnail: thumbnail || undefined,
        thumbnail_id: (thumbnail && thumbnail.id) || undefined,

        // loyalty_points
        // gtin
        // mpn
        // sale_unit_price
        // sale_big_unit_price
        // sale_effective_date

    }
    return new Promise((resolve, reject) => {
        if (!form.title)
            return  reject({messageText:  'عنوان وارد نشده است' })
        if (!form.code)
            return  reject({messageText:  'کد وارد نشده است' })
        if (!form.mainUnit)
            return  reject({messageText:  'واحد اصلی وارد نشده است' })
        if (form.subUnit && !form.conversionFactor )
            return  reject({messageText:  'واحد فرعی را انتخاب شده ولی ضریب تبدیل خالی است' })

        request(createOrUpdateProductURL(id), id ? 'put': 'post', formData)
            .then((res) => resolve(res))
            .catch(() => reject())
    })
}


const handleFillStatesForEditMode = ( req, id) => {
    return new Promise((resolve, reject) => {
        req(createOrUpdateProductURL(id))
            .then(res => {
                const data = res.data.data
                resolve({
                    title: data.title,
                    description: data.description,
                    code: data.code,
                    barcode: data.barcodes ? data.barcodes : [],
                    // category: data.category,
                    type: data.is_service ? PRODUCT_TYPES.service : PRODUCT_TYPES.product,
                    taxes: data.taxes || [],
                    groupId: data.item_group_id,
                    conversionFactor: data.unit_ratio,
                    brand: data.brand,
                    color: data.color,
                    material: data.material,
                    sizeSystem: {name: data.size_system, value: data.size_system},
                    energyLabel: {name: data.energy_efficiency_class, value: data.energy_efficiency_class},
                    category: data.category,
                    size: data.size,
                    minimumInventory: data.minimum_inventory,
                    mainUnit: data.unit,
                    subUnit: data.big_unit,
                    availability: AVAILABILITY_ITEMS.find(i => i.value === data.availability),
                    sizeType: AGE_LIST_ITEMS.find(i => i.value === data.size_type) && AGE_LIST_ITEMS.find(i => i.value === data.size_type).id,
                    gender: data.gender === "male"  ? 1 : data.gender === "female" ? 2 : data.gender === "unisex" ?  3 : null,
                    age: AGE_LIST_ITEMS.find(a => a.value === data.age_group) && AGE_LIST_ITEMS.find(a => a.value === data.age_group).id,
                    mainUnitPrice: data.unit_price,
                    subUnitPrice: data.big_unit_price,
                    validityDateOfSalePrice: data.validityDateOfSalePrice,
                    saleBigUnitPrice: data.sale_big_unit_price,
                    saleUnitPrice: data.sale_unit_price,
                    image: data.thumbnail && data.thumbnail.url ? { file: null, data: data.thumbnail.url, meta: data.thumbnail } : { file: null, data: null },
                })
            })
            .catch(() => reject())
    })
}


export default function CreateAndUpdateProduct({ isModal, onCreate, ...props }) {
    const {setRoute} = useRouteName()
    const [form, setForm, resetForm, setAllFormStates] = useFormState(INITIAL_FORM_STATE)
    const {loading, stopLoading, playLoading} = useLoading()
    const queryId = useGetQueryParams('id')
    const {enqueueSnackbar} = useSnackbar()

    const [req] = useReq()
    const [tab, setTab] = useState(0)
    const { classes } = useStyles()
    const {t} = useTranslation()
    const { token, tenantId, zoneAddress } = useEnv()

    const uploadProductImage = (file) => {
        const formData = new FormData()
        formData.append('file', file, `${Date.now()}-${file.name}`)
        return axios.post(`${zoneAddress}/v1/${storageURL}`, formData, {
            headers: {
                Authorization: `Bearer ${token}`,
                'X-TenantID': tenantId,
            },
        }).then(res => {
            const info = (res.data && res.data.data) || {}
            const fileName = info.Key || info.key || file.name
            const bucket = info.Bucket || info.bucket || 'images'
            return {
                name: file.name,
                original_file_name: file.name,
                bucket_name: bucket,
                url: info.Location || info.location || `https://storage.darikcloud.ir/${bucket}/${fileName}`,
            }
        })
    }

    const handleCreateProductOrService = () => {
        playLoading()
        const afterUpload = form.image && form.image.file
            ? uploadProductImage(form.image.file)
            : Promise.resolve((form.image && form.image.meta) || null)
        afterUpload
            .then((thumbnail) => createProductOrService(req, form, queryId, thumbnail))
            .then((res) => {
                onCreate && onCreate(res)
                if (!isModal){
                    resetForm()
                    if (queryId) {
                        props.history.goBack()
                    }
                }
                stopLoading()
            })
            .catch((err) => {
                if (err && err.messageText) {
                    enqueueSnackbar(err.messageText, {variant: 'error'})
                }
                stopLoading()
            })
    }
    const tabs = form.type === PRODUCT_TYPES.service ? [0, 2] : [0, 1, 2, 3]
    if (queryId && !isModal) tabs.push(4)
    const moveTab = offset => () => {
        const nextTab = tabs[tabs.indexOf(tab) + offset]
        if (nextTab !== undefined) setTab(nextTab)
    }

    useEffect(() => {
        if (queryId && !isModal) {
            playLoading()
            handleFillStatesForEditMode( req, queryId)
                .then(data => {
                    setAllFormStates({...form, ...data})
                    stopLoading()
                })
                .catch(() => stopLoading())
        }
        if (!isModal) {
            setRoute({route: "products.create", translation: true})
        }
    }, [queryId])
    if (isModal) {
        return (
            <GridView scrollable={false} targetStyle={{paddingTop: 10}} padding={10}>
                <Paper style={{padding: '10px 15px', display: 'flex', flexDirection: 'row-reverse'}}>
                    <Button variant={'contained'} color={'primary'} onClick={handleCreateProductOrService} >ذخیره</Button>
                </Paper>
                <Paper style={{height: '100%', display: 'flex', flexDirection: 'column'}}>
                    <LoadingView loading={loading}/>
                    <AntTabs textColor={'primary'} indicatorColor={'primary'}  variant="scrollable" value={tab} onChange={(_event, value) => setTab(value)}>
                        <AntTab label={t("product.create.tabs.generalProps")} value={0}/>
                        <AntTab label={t("product.create.tabs.attribute")} value={1} disabled={form.type === PRODUCT_TYPES.service} />
                        <AntTab label={t("product.create.tabs.taxAndSale")} value={2}/>
                        <AntTab label={t("product.create.tabs.Inventory")} value={3} disabled={form.type === PRODUCT_TYPES.service}/>
                    </AntTabs>

                    {/*tab containers*/}
                    <TabPanel value={tab} index={0}>
                        <ProductGeneralProperties form={form} setForm={setForm} />
                    </TabPanel>
                    <TabPanel value={tab} index={1}>
                        <ProductAttributes form={form} setForm={setForm} />
                    </TabPanel>
                    <TabPanel value={tab} index={2}>
                        <ProductPricing form={form} setForm={setForm}/>
                    </TabPanel>
                    <TabPanel value={tab} index={3}>
                        <ProductInventory form={form} setForm={setForm}/>
                    </TabPanel>
                    {/*general footer of tabs */}
                    <div className={classes.footer}>
                        <Button variant={'contained'} onClick={moveTab(1)} disabled={tab === tabs.at(-1)} color={'primary'}>{t("product.create.nextButton")}</Button>
                        &nbsp;&nbsp;
                        <Zoom in={tab}>
                            <Button onClick={moveTab(-1)} color={'primary'}>{t("product.create.prevButton")}</Button>
                        </Zoom>
                    </div>
                </Paper>
            </GridView>
        )
    }
    return (
        <Layout>
            <GridView scrollable={false} targetStyle={{paddingTop: 10}} padding={10}>
                <Paper style={{padding: '10px 15px', display: 'flex', flexDirection: 'row-reverse'}}>
                    <Button variant={'contained'} color={'primary'} onClick={handleCreateProductOrService}>ذخیره</Button>
                </Paper>
                <Paper style={{height: '100%', display: 'flex', flexDirection: 'column'}}>
                    <LoadingView loading={loading}/>
                    <AntTabs textColor={'primary'} indicatorColor={'primary'}  variant="scrollable" value={tab} onChange={(_event, value) => setTab(value)}>
                        <AntTab label={t("product.create.tabs.generalProps")} value={0}/>
                        <AntTab label={t("product.create.tabs.attribute")} value={1} disabled={form.type === PRODUCT_TYPES.service} />
                        <AntTab label={t("product.create.tabs.taxAndSale")} value={2}/>
                        <AntTab label={t("product.create.tabs.Inventory")} value={3} disabled={form.type === PRODUCT_TYPES.service}/>
                        {queryId && <AntTab label={t("price-levels.product-prices")} value={4}/>}
                    </AntTabs>

                    {/*tab containers*/}
                    <TabPanel value={tab} index={0}>
                        <ProductGeneralProperties form={form} setForm={setForm} />
                    </TabPanel>
                    <TabPanel value={tab} index={1}>
                        <ProductAttributes form={form} setForm={setForm} />
                    </TabPanel>
                    <TabPanel value={tab} index={2}>
                        <ProductPricing form={form} setForm={setForm}/>
                    </TabPanel>
                    <TabPanel value={tab} index={3}>
                        <ProductInventory form={form} setForm={setForm}/>
                    </TabPanel>
                    {queryId && <TabPanel value={tab} index={4}>
                        <ProductLevelPrices key={queryId} productID={queryId} />
                    </TabPanel>}
                    {/*general footer of tabs */}
                    <div className={classes.footer}>
                        <Button variant={'contained'} onClick={moveTab(1)} disabled={tab === tabs.at(-1)} color={'primary'}>{t("product.create.nextButton")}</Button>
                        &nbsp;&nbsp;
                        <Zoom in={tab}>
                            <Button onClick={moveTab(-1)} color={'primary'}>{t("product.create.prevButton")}</Button>
                        </Zoom>
                    </div>
                </Paper>
            </GridView>
        </Layout>
    )
}



function TabPanel(props) {
    const { children, value, index, ...other } = props;

    return (
        <div
            role="tabpanel"
            style={{flex: 1, overflowY: 'auto', padding: 30, overflowX: 'hidden'}}
            hidden={value !== index}
            aria-labelledby={`simple-tab-${index}`}
            {...other}
        >
            {value === index && children}
        </div>
    );
}

TabPanel.propTypes = {
    children: PropTypes.node,
    index: PropTypes.any.isRequired,
    value: PropTypes.any.isRequired,
};
