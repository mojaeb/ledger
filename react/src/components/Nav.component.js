import React from 'react'
import Drawer from '@mui/material/Drawer'
import Hidden from '@mui/material/Hidden'
import List from '@mui/material/List'
import InsertChart from '@mui/icons-material/LibraryBooks'
import DetailedAccounts from '@mui/icons-material/FlipToBack'
import ListItemButton from '@mui/material/ListItemButton'
import ListItemIcon from '@mui/material/ListItemIcon'
import DescriptionIcon from '@mui/icons-material/Description'
import NoteAddIcon from '@mui/icons-material/NoteAdd'
import AccountTreeIcon from '@mui/icons-material/AccountTree'
import ListItemText from '@mui/material/ListItemText'
import DashboardIcon from '@mui/icons-material/Dashboard'
import SettingsIcon from '@mui/icons-material/Settings'
import AccountsIcon from '@mui/icons-material/TableChart'
import AutoRenew from '@mui/icons-material/Autorenew'
import GridOn from '@mui/icons-material/GridOn'
import LowPriority from '@mui/icons-material/LowPriority'
import InsertChartIcon from '@mui/icons-material/InsertChart'
import Typography from '@mui/material/Typography'
import { Link } from 'react-router-dom'
import MoneyIcon from '@mui/icons-material/MonetizationOn'
import { handleDrawerToggle } from '../services/actions/view.action'
import { useTranslation } from 'react-i18next'
import { useDispatch, useSelector } from 'react-redux'
import { Collapse } from '@mui/material'
import ExpandLess from '@mui/icons-material/ExpandLess'
import ExpandMore from '@mui/icons-material/ExpandMore'
import ZoomOutMapIcon from '@mui/icons-material/ZoomOutMap'
import InputIcon from '@mui/icons-material/Input'
import PlaylistAddIcon from '@mui/icons-material/PlaylistAdd'
import PlaylistAddCheckIcon from '@mui/icons-material/PlaylistAddCheck'
import TodayIcon from '@mui/icons-material/Today'
import TransformIcon from '@mui/icons-material/Transform'
import NoteIcon from '@mui/icons-material/Note'
import NoteTwoToneIcon from '@mui/icons-material/NoteTwoTone'
import Chip from '@mui/material/Chip'
import BusinessCenterIcon from '@mui/icons-material/BusinessCenter'
import LibraryAddIcon from '@mui/icons-material/LibraryAdd'
import CategoryIcon from '@mui/icons-material/Category'
import HomeWorkIcon from '@mui/icons-material/HomeWork'
import DialpadIcon from '@mui/icons-material/Dialpad'
import { ListAltOutlined } from '@mui/icons-material'
import useToggleState from '../utils/hooks/useToggle'
import useStyles from './styles/nav-styles'
import RepeatIcon from '@mui/icons-material/Repeat';
import ShoppingCartIcon from '@mui/icons-material/ShoppingCart';
import MonetizationOnIcon from '@mui/icons-material/MonetizationOn';
import BusinessIcon from '@mui/icons-material/Business';
import ShieldIcon from './icons/ShieldIcon'
import GroupIcon from '@mui/icons-material/Group';
import UsersIcon from './icons/UsersIcon'
import UserAccessIcon from './icons/UserAccessIcon'
import AssignmentIcon from '@mui/icons-material/Assignment'
import { canAccessPhase1Route, resourceForPhase1Route } from '../utils/phase1Access'

const DrawerList = props => {
    const { classes } = useStyles()

    const [state, setState] = useToggleState([
        'accounting',
        'openingAndClosing',
        'receivePay',
        'product',
        'inventory',
        'sale',
        'purchase',
        'reports',
        'access'
    ])

    const navItems = [
        { name: 'adminpanel', icon: <DashboardIcon/>, to: '', }, {
            name: 'invoice.sales.drawer',
            drawerStatus: state.sale,
            onClick: setState.sale.resetAndToggle,
            icon: <MonetizationOnIcon/>,
            // label: t('drawer.expression.new'),
            children: [
                { name: 'invoice.sales.create', icon: <LibraryAddIcon fontSize={'small'}/>, to: 'invoice/sale' },
                { name: 'invoice.sales.list', icon: <ListAltOutlined fontSize={'small'}/>, to: 'invoice/sales' },
                { name: 'outstanding-invoices.receivable', icon: <ListAltOutlined fontSize={'small'}/>, to: 'invoice-balances/receivable' },
                { name: 'orders.title', icon: <ListAltOutlined fontSize={'small'}/>, to: 'orders' },
                { name: 'invoice.sales.create-return', icon: <LibraryAddIcon fontSize={'small'}/>, to: 'invoice/sale-return', },
                { name: 'invoice.sales.returns-list', icon: <ListAltOutlined fontSize={'small'}/>, to: 'invoice/sale-returns' },
                { name: 'invoice.sales.create-pre-sale', icon: <LibraryAddIcon fontSize={'small'}/>, to: 'invoice/per-sale' },
                { name: 'invoice.sales.pre-sales-list', icon: <ListAltOutlined fontSize={'small'}/>, to: 'invoice/per-sales' },
            ],
        }, {
            name: 'invoice.purchase.drawer',
            drawerStatus: state.purchase,
            onClick: setState.purchase.resetAndToggle,
            icon: <ShoppingCartIcon/>,
            children: [
                { name: 'invoice.purchase.create', icon: <LibraryAddIcon fontSize={'small'}/>, to: 'invoice/purchase' },
                { name: 'invoice.purchase.list', icon: <ListAltOutlined fontSize={'small'}/>, to: 'invoice/purchases' },
                { name: 'outstanding-invoices.payable', icon: <ListAltOutlined fontSize={'small'}/>, to: 'invoice-balances/payable' },
                { name: 'invoice.purchase.create-return', icon: <LibraryAddIcon fontSize={'small'}/>, to: 'invoice/purchase-return', },
                { name: 'invoice.purchase.returns-list', icon: <ListAltOutlined fontSize={'small'}/>, to: 'invoice/purchase-returns', },
            ],
        }, {
            name: 'receive-and-pay.drawer',
            drawerStatus: state['receivePay'],
            onClick: setState['receivePay'].resetAndToggle,
            icon: <RepeatIcon/>,
            children: [
                { name: 'receive-and-pay.create-receive', icon: <InputIcon fontSize={'small'}/>, to: 'receive-and-pay/create-receive', },
                { name: 'receive-and-pay.create-pay', icon: <ZoomOutMapIcon fontSize={'small'}/>, to: 'receive-and-pay/create-pay', },
                { name: 'receive-and-pay.list-of-receive', icon: <ListAltOutlined fontSize={'small'}/>, to: 'receive-and-pay/receives', },
                { name: 'receive-and-pay.list-of-pay', icon: <ListAltOutlined fontSize={'small'}/>, to: 'receive-and-pay/pays', },
                { name: 'receive-and-pay.receive-cheque-list', icon: <NoteIcon fontSize={'small'}/>, to: 'receive-and-pay/cheque-list/receive', },
                { name: 'receive-and-pay.pay-cheque-list', icon: <NoteTwoToneIcon fontSize={'small'}/>, to: 'receive-and-pay/cheque-list/pay', },
                { name: 'receive-and-pay.create-transfer-money', icon: <TransformIcon fontSize={'small'}/>, to: 'receive-and-pay/transfer-money', },
                { name: 'receive-and-pay.transfer-money-list', icon: <LowPriority fontSize={'small'}/>, to: 'receive-and-pay/transferred-moneys', },
                { name: 'receive-and-pay.cheque-books', icon: <NoteTwoToneIcon fontSize={'small'}/>, to: 'cheque-books' },
            ],
        }, {
            name: 'warehouse.drawer',
            drawerStatus: state.inventory,
            onClick: setState.inventory.resetAndToggle,
            icon: <HomeWorkIcon/>,
            children: [
                { name: 'warehouse.list', icon: <HomeWorkIcon fontSize={'small'}/>, to: 'warehouse' },
                { name: 'warehouse.inventory', icon: <LibraryAddIcon fontSize={'small'}/>, to: 'warehouse/inventory' },
                { name: 'warehouse.inventories', icon: <ListAltOutlined fontSize={'small'}/>, to: 'warehouse/inventories', },
                { name: "warehouse.records", icon: <PlaylistAddCheckIcon  fontSize={'small'}/>, to: 'warehouse/records'},

            ],
        }, {
            name: 'products.drawer',
            drawerStatus: state.product,
            onClick: setState.product.resetAndToggle,
            icon: <BusinessCenterIcon/>,
            children: [
                { name: 'products.create', icon: <LibraryAddIcon fontSize={'small'}/>, to: 'product' },
                { name: 'products.list', icon: <PlaylistAddIcon fontSize={'small'}/>, to: 'products' },
                { name: 'products.categories', icon: <CategoryIcon fontSize={'small'}/>, to: 'product/categories' },
                { name: 'products.tax', icon: <MoneyIcon fontSize={'small'}/>, to: 'product/tax' },
                { name: 'products.units', icon: <DialpadIcon fontSize={'small'}/>, to: 'product/units' },
            ],
        }, {
            name: 'accounting',
            onClick: setState.accounting.resetAndToggle,
            drawerStatus: state.accounting,
            icon: <AccountsIcon/>,
            children: [
                { name: 'chart-of-accounts', icon: <AccountTreeIcon fontSize={'small'}/>, to: 'chart-of-accounts' },
                { name: 'extra-accounts', icon: <DetailedAccounts fontSize={'small'}/>, to: 'extra-accounts' },
                { name: 'extra-account-types', icon: <CategoryIcon fontSize={'small'}/>, to: 'extra-account-types' },
                { name: 'account-groups', icon: <AccountTreeIcon fontSize={'small'}/>, to: 'account-groups' },
                { name: 'person-groups', icon: <AccountTreeIcon fontSize={'small'}/>, to: 'person-groups' },
                { name: 'price-levels', icon: <MoneyIcon fontSize={'small'}/>, to: 'price-levels' },
                { name: 'journals-create', icon: <NoteAddIcon fontSize={'small'}/>, to: 'create-journal/normal' },
                { name: 'journals', icon: <DescriptionIcon fontSize={'small'}/>, to: 'journals' },
                { name: 'journal-templates', icon: <AssignmentIcon fontSize={'small'}/>, to: 'journal-templates' },
                { name: 'journal-from-template', icon: <LibraryAddIcon fontSize={'small'}/>, to: 'create-journal-from-template' },
                { name: 'journalOperations.opening', icon: <TodayIcon fontSize={'small'}/>, to: 'create-journal/opening', },
                { name: 'opening-period', icon: <TodayIcon fontSize={'small'}/>, to: 'opening-period' },
                { name: 'journalOperations.closing', icon: <TodayIcon fontSize={'small'}/>, to: 'create-journal/closing', },
                { name: 'fiscal-close', icon: <TodayIcon fontSize={'small'}/>, to: 'fiscal-close' },
            ],
        }, {
            name: 'reports',
            drawerStatus: state.reports,
            onClick: setState.reports.resetAndToggle,
            icon: <InsertChartIcon/>,
            children: [
                { name: 'general-journal', icon: <InsertChart fontSize={'small'}/>, to: 'reports/general-journal' },
                { name: 'turnover', icon: <AutoRenew fontSize={'small'}/>, to: 'reports/turnover' },
                { name: 'account-browsing', icon: <LowPriority fontSize={'small'}/>, to: 'reports/trial-balance' },
                { name: 'six-column-trial-balance', icon: <GridOn fontSize={'small'}/>, to: 'reports/six-column-trial-balance' },
                { name: 'balance-sheet', icon: <GridOn fontSize={'small'}/>, to: 'reports/balance-sheet' },
                { name: 'profit-and-loss', icon: <MoneyIcon fontSize={'small'}/>, to: 'reports/profit-and-loss' },
                { name: 'summary-journal', icon: <InsertChart fontSize={'small'}/>, to: 'reports/summary-journal' },
                { name: 'extra-account-summary', icon: <DetailedAccounts fontSize={'small'}/>, to: 'reports/extra-account-summary' },
                { name: 'sale-and-purchase-ledger', icon: <BusinessIcon fontSize={'small'}/>, to: 'reports/ledger' },
                { name: 'warehouse.accumulative', icon: <PlaylistAddIcon fontSize={'small'}/>, to: 'warehouse/aggregate-reports', },
            ],
        },
        {
            name: 'access.drawer',
            drawerStatus: state.access,
            onClick: setState.access.resetAndToggle,
            icon: <UserAccessIcon />,
            children: [
                { name: 'access.users', icon: <UsersIcon color={'primary'} fontSize={'small'}/>, to: 'access/members' },
                { name: 'access.roles', icon: <GroupIcon fontSize={'small'}/>, to: 'access/roles' },
                { name: 'access.permissions', icon: <ShieldIcon fontSize={'small'} color={'primary'}/>, to: 'access/permissions' },
            ],
        }, {
            name: 'settings',
            icon: <SettingsIcon/>,
            to: 'settings',
        },
    ]


    return (
        <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
            <div className={classes.toolbar}/>
            <div className={classes.drawerHeader}>
                <Typography className={classes.drawerTitle}>منوی اصلی</Typography>
                <Typography className={classes.drawerSubtitle}>GoLedger</Typography>
            </div>
            <div style={{ overflowY: 'auto', flex: 1 }}>
                <div>
                    <List>
                        {navItems
                            .map(nav => nav.children ? {
                                ...nav,
                                children: nav.children.filter(child => !resourceForPhase1Route(child.to) ||
                                    canAccessPhase1Route(child.to, props.phase1Policies)),
                            } : nav)
                            .filter(nav => !nav.children || nav.children.length > 0)
                            .map((nav, index) => {
                            if (!nav.children) {
                                const selected = props.location.split('/').slice(2).join('/') === nav.to
                                return <ChildListItem selected={selected} key={index} to={nav.to} label={nav.label}
                                                      icon={nav.icon} name={nav.name}/>
                            } else if (nav.children && nav.children.length) {
                                const hasInPatent = nav.children.findIndex(ch => props.location.split('/').slice(2).join('/') === ch.to)
                                return (
                                    <div key={index}>
                                        <ParentListItem icon={nav.icon} selected={hasInPatent >= 0} label={nav.label}
                                                        name={nav.name} onClick={nav.onClick}
                                                        drawerStatus={nav.drawerStatus}/>
                                        <Collapse in={nav.drawerStatus}>
                                            {nav.children.map((childNav, chIndex) => {
                                                const selected = props.location.split('/').slice(2).join('/') === childNav.to
                                                return (
                                                    <ChildListItem
                                                        selected={selected}
                                                        isChild={true}
                                                        key={chIndex}
                                                        label={childNav.label}
                                                        name={childNav.name}
                                                        icon={childNav.icon}
                                                        to={childNav.to}
                                                    />
                                                )
                                            })}
                                        </Collapse>
                                    </div>
                                )
                            } else {
                                return null
                            }
                        })}
                    </List>
                </div>
            </div>
            {/*<div className={classes.versionContainer}>*/}
            {/*    <Typography style={{ fontSize: 14 }}>نسخه*/}
            {/*        : {props.serverInformation && props.serverInformation.version}</Typography>*/}
            {/*    {props.loadingInformation ? <CircularProgress size={15}/> : <span/>}*/}
            {/*</div>*/}
        </div>
    )
}


const ParentListItem = ({ onClick, name, drawerStatus, label, icon, selected }) => {
    const { classes } = useStyles()
    const { t } = useTranslation()
    return (
            <ListItemButton selected={selected && !drawerStatus} onClick={onClick}
                  classes={{ selected: classes.selected }}>
            <ListItemIcon className={selected && !drawerStatus ? classes.selectedIcon : classes.icon}>{icon}</ListItemIcon>
            <ListItemText style={{ display: 'flex', position: 'relative' }}>
                <Typography>{t(`drawer.${name}`)}</Typography>
                {label ? <Chip color="primary" size="small" label={label} style={{
                    fontSize: 10,
                    height: 16,
                    position: 'absolute',
                    top: '25%',
                    left: 10,
                }}/> : null}
            </ListItemText>
            {drawerStatus ? <ExpandLess/> : <ExpandMore/>}
        </ListItemButton>
    )
}




export default function CustomNav({ container, ...props }) {
    const { classes } = useStyles()

    function handlerToggle() {
        handleDrawerToggle(dispatch, false)
    }

    const dispatch = useDispatch()
    const { drawerToggle } = useSelector(state => state.view)

    return (
        <nav className={classes.drawer} aria-label="mailbox folders">
            <Hidden smUp implementation="css">
                <Drawer
                    container={container}
                    variant="temporary"
                    open={drawerToggle}
                    onClose={handlerToggle}
                    classes={{
                        paper: classes.drawerPaper,
                    }}
                    ModalProps={{
                        keepMounted: true, // Better open performance on mobile.
                    }}
                >
                    <DrawerList
                        loadingInformation={false}
                        serverInformation={null}
                        location={props.location}
                        phase1Policies={props.phase1Policies}
                        handleClose={handlerToggle}
                    />
                </Drawer>
            </Hidden>
            <Hidden xsDown implementation="css">
                <Drawer
                    classes={{
                        paper: classes.drawerPaper,
                    }}
                    variant="permanent"
                    open
                >
                    <DrawerList loadingInformation={false} serverInformation={null} phase1Policies={props.phase1Policies}
                                location={props.location} handleClose={handlerToggle}/>
                </Drawer>
            </Hidden>
        </nav>
    )
}



function ChildListItem({ handler, selected, name, icon: ListIcon, to, label, isChild }) {
    const { classes } = useStyles()
    const { t } = useTranslation()

    return (
        <Link to={`/panel/${to}`} className={classes.customLink}>
            <ListItemButton onClick={handler} selected={selected}
                      className={isChild ? classes.nested_list : null} classes={{ selected: classes.selected }}>
                <ListItemIcon className={selected ? classes.selectedIcon : classes.icon}>{ListIcon}</ListItemIcon>
                <ListItemText style={{ display: 'flex' }}><Typography
                    style={{ fontSize: '0.9rem' }}>{t(`drawer.${name}`)}</Typography></ListItemText>
                {label ? <Chip color="primary" size="small" label={label} style={{ fontSize: 10, height: 16 }}/> : null}
            </ListItemButton>
        </Link>
    )
}
