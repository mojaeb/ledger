import React, { useEffect, useState } from 'react'
import { useTheme } from '@mui/material/styles'
import { Button, CircularProgress, Grid, IconButton, ListItem, Paper, Snackbar, Tooltip } from '@mui/material'
import Typography from '@mui/material/Typography'
import AddIcon from '@mui/icons-material/Add'
import HelpIcon from '@mui/icons-material/HelpOutline'
import CustomBtn from './CustomBtn.component'
import { useDispatch, useSelector } from 'react-redux'
import { getAccountsByGroupId, getGroupAccounts } from '../services/actions/datas.action'
import CreateAccountModal from './modal/createAccounts.modal.component'
import AntTab from './tabs/AntTab.component'
import useStyles from '../material/styles/chartTabs.style'
import AntTabs from './tabs/AntTabs.component'
import { useTranslation } from 'react-i18next'
import Layout from './Layout.component'
import GridView from './shared/GridView'
import useEnv from '../utils/useEnv'
import TextClamp from 'react-string-clamp'
import useRouteName from '../utils/hooks/useRouteName'
import DetailAccountDialog from './DetailAccountDialog'
import useLoading, { LoadingView } from '../utils/hooks/useLoading'

function tabProps(index) {
    return {
        id: `${index}`,
        'aria-controls': `simple-tabpanel-${index}`,
    }
}


export default function ChartTabs(props) {
    useRouteName({ route: 'chart-of-accounts', translation: true })
    const [hasError, setError] = useState(false)
    const { t } = useTranslation()
    const [anchorElAccountMenu, setAnchorElAccountMenu] = useState({
        anchor: null,
        selected: { itemId: null, parentId: null, accountName: null },
    })

    const theme = useTheme()
    const [value, setValue] = React.useState(0)
    const token = useSelector(state => state.oidc.user.access_token)
    const { loading, stopLoading, playLoading } = useLoading()
    const { tenant } = useSelector(state => state.view)
    const { classes } = useStyles()
    const { accountsGroup, accountsTable } = useSelector(state => state.datas)
    const dispatch = useDispatch()
    const { align, zoneAddress } = useEnv()


    const handleOpenAccountMenu = (event, selected, parentSelected) => {
        setAnchorElAccountMenu({
            ...anchorElAccountMenu,
            anchor: event.currentTarget,
            selected: {
                itemId: selected.itemId,
                parentId: selected.parentId,
                accountName: selected.accountName,
                parentSelected: { ...parentSelected },
                ...selected,
            },
        })
    }
    const handleCloseAccountMenu = () => {
        setAnchorElAccountMenu({ ...anchorElAccountMenu, anchor: null })
    }

    function handleChange(event, newValue) {
        setValue(newValue)
    }

    const getAccountsData = id => {
        playLoading()
        getAccountsByGroupId(
            dispatch,
            id,
            token,
            tenant.id,
            zoneAddress,
            () => {
                stopLoading()
                console.log('get data')
            },
            err => {
                setError(true)
            },
        )
    }
    const handleCloseError = () => setError(false)

    useEffect(() => {
        playLoading()
        getGroupAccounts(
            dispatch,
            token,
            tenant.id,
            zoneAddress,
            groups => {
                getAccountsData(groups[value].id)
            },
            () => {
                setError(true)
            },
        )
    }, [])

    return (
        <Layout>
            <GridView scrollable={false} style={{ padding: 5, paddingBottom: 20 }}>
                <div
                    style={{
                        display: 'flex',
                        flexDirection: 'row-reverse',
                        padding: '10px 20px',
                    }}
                >
                    <CustomBtn variant="contained" data={{ isEdited: false }} color="primary" ismodal={'true'}
                               btnType={Button} com={CreateAccountModal}>
                        {t('chartofAccount.creatAccount')}
                    </CustomBtn>
                </div>
                <Paper style={{ margin: 10, height: '100%', overflow: 'auto' }}>
                    <LoadingView loading={loading}/>
                    <AntTabs
                        className={classes.Tab_container}
                        value={value}
                        variant="scrollable"
                        scrollButtons="auto"
                        textColor="default"
                        onChange={handleChange}
                    >
                        {accountsGroup.map((item, index) => {
                            return (
                                <AntTab
                                    label={item.name}
                                    {...tabProps(item.id)}
                                    onClick={() => getAccountsData(item.id)}
                                    key={index}
                                />
                            )
                        })}
                    </AntTabs>

                    <div>
                        {hasError ? (
                            <Snackbar
                                open={hasError}
                                onClose={handleCloseError}
                                // TransitionComponent={transition}
                                variant="error"
                                ContentProps={{
                                    'aria-describedby': 'message-id',
                                }}
                                message={<span id="message-id">check your internet connection</span>}
                            />
                        ) : null}
                        {loading ? (
                            <Grid container justify="center" style={{ paddingTop: 80 }}>
                                <Grid item>
                                    <CircularProgress/>
                                </Grid>
                            </Grid>
                        ) : (
                            accountsTable.map((account, index) => {
                                return (
                                    <div className={classes.accountItem} key={index}>
                                        <Typography style={{ fontSize: 17 }} className={classes.item}>
                                            {account.code} &nbsp; {account.name} &nbsp;{' '}
                                            <Tooltip title={account.description}>
                                                <IconButton size="small">
                                                    <HelpIcon/>
                                                </IconButton>
                                            </Tooltip>
                                        </Typography>
                                        {account && account.children ? (
                                            account.children.map((childAccount, index) => (
                                                <ListItem
                                                    button
                                                    style={{
                                                        margin: 0,
                                                        padding: 5,
                                                        paddingLeft: align !== 'right' ? 20 : 0,
                                                        paddingRight: align === 'right' ? 20 : 0,
                                                    }}
                                                    key={index}
                                                    onClick={e => handleOpenAccountMenu(e, {
                                                        itemId: childAccount.id,
                                                        parentId: account.id,
                                                        accountName: childAccount.name, ...childAccount,
                                                        parentSelected: account,
                                                    })}
                                                >
                                                    <div
                                                        style={{
                                                            width: '100%',
                                                            display: 'grid',
                                                            // padding: 5,
                                                            textAlign: 'center',
                                                            gridTemplateColumns: '10% 30% 50% 10%',
                                                        }}
                                                    >
                                                        <div
                                                            style={{
                                                                display: 'flex',
                                                                alignItems: 'center',
                                                                marginLeft: 10,
                                                                marginRight: 10,
                                                            }}
                                                        >
                                                            <Typography>{childAccount.code}</Typography>
                                                        </div>
                                                        <div
                                                            style={{
                                                                display: 'flex',
                                                                alignItems: 'center',
                                                                marginLeft: 10,
                                                                marginRight: 10,
                                                            }}
                                                        >
                                                            <div title={childAccount.name} style={{
                                                                display: 'flex',
                                                                width: '50%',
                                                                textAlign: align,
                                                            }}>
                                                                <TextClamp text={childAccount.name}/>
                                                            </div>
                                                        </div>
                                                        <div title={childAccount.description} style={{
                                                            display: 'flex',
                                                            alignItems: 'center',
                                                            textAlign: align,
                                                        }}>
                                                            <TextClamp text={childAccount.description}/>
                                                        </div>
                                                    </div>
                                                    {/*<div style={{ display: 'flex', marginLeft: 10, marginRight: 10 , justifyContent: 'flex-end'}}>*/}
                                                    {/*    <IconButton size={"small"} onClick={e => handleOpenAccountMenu(e, {itemId: childAccount.id, parentId: account.id, accountName: childAccount.name, ...childAccount, parentSelected: account})}>*/}
                                                    {/*        <KeyboardArrowDown/>*/}
                                                    {/*    </IconButton>*/}
                                                    {/*</div>*/}
                                                </ListItem>
                                            ))
                                        ) : (
                                            <span/>
                                        )}
                                        <div style={{ padding: 10 }}>
                                            <CustomBtn
                                                variant="outlined"
                                                color={theme.palette.mode === 'dark' ? 'default' : 'primary'}
                                                size="small"
                                                ismodal={'true'}
                                                btnType={Button}
                                                datas={{ selectedAccount: account }}
                                                com={CreateAccountModal}
                                            >
                                                <AddIcon/>
                                                {t('chartofAccount.creatAccount')}
                                            </CustomBtn>
                                        </div>
                                    </div>
                                )
                            })
                        )}
                    </div>
                </Paper>

            </GridView>

            <DetailAccountDialog
                open={Boolean(anchorElAccountMenu.anchor)}
                data={anchorElAccountMenu}
                onClose={handleCloseAccountMenu}
                handleCloseAccountMenu={handleCloseAccountMenu}
                accountsTable={accountsTable}
            />
        </Layout>
    )
}

