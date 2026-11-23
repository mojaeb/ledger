import React, { useEffect, useState } from 'react'
import {
    Card,
    CardContent,
    CssBaseline,
    Divider,
    Fade,
    Grid,
    LinearProgress,
    List,
    ListItem,
    ListItemText,
    Typography,
} from '@mui/material'
import { useDispatch } from 'react-redux'
import { handleSelectionBook, handleSetTenantID } from '../services/actions/view.action'
import TopNavigation from '../components/Topnavigation.component'
import useRedirect from '../utils/hooks/useRedirect'
import useReq from '../utils/services/journals/useReq'
import { getBooksURL, getTenantSettingsURL, getTenantURL } from '../utils/urls'
import useEnv from '../utils/useEnv'
import useRouteName from '../utils/hooks/useRouteName'
import useLoading from '../utils/hooks/useLoading'
import { getService } from '../utils/services/tenant.service'
import viewTypes from '../services/actions/types/view.action.types'


const sleep = time => {
    return new Promise((resolve) => {
        setTimeout(resolve, time)
    })
}


const BusinessesPage = () => {
    useRouteName({ route: 'business', translation: true })
    const redirect = useRedirect()
    const [req] = useReq()
    const [tenants, setTenants] = useState([])
    const { t, token, successToast, tenantId} = useEnv()
    const { loading, stopLoading, playLoading } = useLoading()
    const dispatch = useDispatch()

    async function getBusinesses() {
        playLoading()
        const res = await req(getTenantURL, 'get', {}, false, false)
        res && setTenants(res.data)
        stopLoading()
    }

    async function getBooks(tID, baseURL) {
        playLoading()
        return new Promise((resolve) => {
            getService(getBooksURL, tID, token, baseURL)
                .then(res => {
                    resolve(res.data.data)
                })
                .catch(stopLoading)
        })
    }
    function getTenantSettings(tID, baseURL) {
        return new Promise((resolve) => {
            getService(getTenantSettingsURL, tID, token, baseURL)
                .then((res) => resolve(res.data.data))
                .catch(() => resolve(null))
        })
    }


    const handleChooseBook = (prevTenantId, baseURL) => {
        getBooks(prevTenantId, baseURL)
            .then(async books => {
                if (books.length === 1) {
                    handleSelectionBook(dispatch, books[0].name, books[0].id)
                    await sleep(1000)
                    const settings = await getTenantSettings(prevTenantId, baseURL)
                    dispatch({type: viewTypes.setTenantSettings, settings})
                    redirect("/")
                    successToast(t('alarms.bookSelected').replace(/name/g, books[0].name))
                } else {
                    await sleep(1000)
                    const settings = await getTenantSettings(prevTenantId, baseURL)
                    dispatch({type: viewTypes.setTenantSettings, settings})

                    redirect('/books')
                }
            })
    }

    useEffect(() => {
        getBusinesses()
    }, [])


    const handleRedirect = (business) => () => {
        const selectedTenant = { ...business, id: business['tenantId'], name: business['tenantName']}

        if (business['tenant_id'] === tenantId) {
            handleChooseBook(selectedTenant.id, selectedTenant.zoneAddress)
        } else {
            dispatch(handleSetTenantID(selectedTenant))
            handleChooseBook(selectedTenant.id, selectedTenant.zoneAddress)
        }
    }

    return (
        <React.Fragment>
            <CssBaseline/>
            <TopNavigation name="businesses" position="fixed" showBookButton={false} showTenantButton={false} hasDrawer={false} isBookPage={true}/>
            <Grid container justify="center" alignItems="flex-start" style={{ marginTop: 50 }}>
                <Grid item xs={11} md={4} lg={4}>
                    <Card style={{ marginTop: 80 }}>
                        <CardContent>
                            <Typography variant="h5" style={{ textAlign: 'center', padding: 7 }}>
                                {t('businesses.title')}
                            </Typography>
                            <Divider/>
                            <Fade in={loading}>
                                <LinearProgress/>
                            </Fade>
                            <List component="nav" aria-label="businesses box"
                                  style={{ height: 300, overflow: 'auto', marginTop: 15 }}>
                                {tenants && tenants.map((tenantItem, index) => {
                                    return (
                                        <ListItem button key={index} disabled={loading} onClick={handleRedirect(tenantItem)}>
                                            <Grid justify="space-between" alignItems="center" container>
                                                <Grid item>
                                                    <ListItemText
                                                        primary={tenantItem.tenantName}
                                                        style={{ flexGrow: 1 }}
                                                    />
                                                </Grid>
                                            </Grid>
                                        </ListItem>
                                    )
                                })}
                            </List>
                        </CardContent>
                    </Card>
                </Grid>
            </Grid>
        </React.Fragment>
    )
}

export default BusinessesPage
