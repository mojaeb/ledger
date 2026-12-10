import React, { useEffect, useState } from 'react'
import PropTypes from 'prop-types'
import CssBaseline from '@mui/material/CssBaseline'
import { makeStyles } from 'tss-react/mui'
import ProtectedRoute from './routes/protected.route'
import ChartTabs from '../components/ChartTabs.component'
import Panel from '../components/dashboard/panel.component'
import TopNavigation from '../components/Topnavigation.component'
import SettingComponent from '../components/Setting.component'
import CustomNav from '../components/Nav.component'
import JournalsPage from './journals.page'
import CreateJournalPage from './create-journal.page'
import DetailJournalPage from './detail-journal.page'
import TurnoverPage from './turnover.page'
import ExtraAccounts from '../components/ExtraAccounts.page'
import GeneralJournalsPage from '../GeneralJournals.page'
import BalanceSheetPage from './balance-sheet.page'
import TrialBalancePage from './trial-balance.page'
import ProfitAndLossPage from './ProfitAndLoss.page'
import CreateReceivePage from './createReceive.page'
import CreatePayPage from './createPay.page'
import Layout from '../components/Layout.component'
import ReceiveReportPage from './ReceiveReport.page'
import PaysReportPage from './paysReport.page'
import TransferMoneyListPage from './transfer-money.page'
import CreateAndUpdateTransferMoneyPage from './create-and-update-transfer-money.page'
import CreateAndUpdateProduct from './create-and-update-product'
import ProductCategories from './ProductCategories'
import ProductTaxPage from './productTax.page'
import WarehousePage from './productWarehouse.page'
import ProductUnitsPage from './productUnits.page'
import ProductAndServicesPage from './ProductAndServices.page'
import CreateAndUpdateInventory from './create-and-update-inventory'
import InventoryListPage from './inventory-list'
import ProductRecordsPage from './warehouse-records.page'
import AggregateReportPage from './aggregate-report.page'
import SaleInvoicePage from './sale-invoice.page'
import SaleInvoicesPage from './sale-invoices.page'
import PurchaseInvoicePage from './purchase-invoice.page'
import PurchaseInvoicesPage from './purchase-invoices.page'
import ReturnSaleInvoice from './return-sale-invoice.page'
import ReturnSaleInvoices from './return-sale-invoices.page'
import ReturnPurchaseInvoice from './return-purchase-invoice.page'
import ReturnPurchaseInvoices from './return-purchase-invoices.page'
import PerSaleInvoicesPage from './per-sale-invoices.page'
import PerSaleInvoicePage from './per-sale-invoice.page'
import SaleAndPurchaseLedgerPage from './SaleAndPurchaseLedgerPage'
import InvoiceDetailPage from './invoice-detail.page'
import { Typography } from '@mui/material'
import ReceiveChequeListPage from './ReceiveChequeListPage'
import PayChequeListPage from './PayChequeListPage'
import UserManagementPage from './user.management.page'
import PermissionsPage from './permissions.page'
import RolesPage from './roles.page'
import ExtraAccountTypesPage from './extra-account-types.page'
import AccountGroupsPage from './account-groups.page'
import PersonGroupsPage from './person-groups.page'
import PriceLevelsPage from './price-levels.page'
import OrdersPage from './orders.page'
import OutstandingInvoicesPage from './outstanding-invoices.page'
import ChequeBooksPage from './cheque-books.page'
import OpeningPeriodPage from './opening-period.page'
import JournalTemplatesPage from './journal-templates.page'
import CreateAndUpdateJournalTemplatePage from './create-and-update-journal-template.page'
import CreateJournalFromTemplatePage from './create-journal-from-template.page'
import FiscalClosePage from './fiscal-close.page'
import { SixColumnTrialBalancePage } from './trial-balance.page'
import SummaryJournalPage from './summary-journal.page'
import ExtraAccountSummaryPage from './extra-account-summary.page'
import useReq from '../utils/services/journals/useReq'

const drawerWidth = 240
const useStyles = makeStyles()(theme => ({
    customLink: {
        textDecoration: "none",
        color: "#000",
    },
    root: {
        display: "flex",
    },
    drawer: {
        [theme.breakpoints.up("sm")]: {
            width: drawerWidth,
            flexShrink: 0,
        },
    },
    toolbar: theme.mixins.toolbar,
    drawerPaper: {
        width: drawerWidth,
    },
    content: {
        flexGrow: 1,
        padding: theme.spacing(3),
    },
}))

class ErrorBoundary extends React.Component {
    constructor(props) {
        super(props);
        this.state = { hasError: false };
    }
    static getDerivedStateFromError(error) {
        return { hasError: true };
    }
    componentDidCatch(error, errorInfo) {
        console.log(error, errorInfo);
    }
    render() {
        if (this.state.hasError) {
            return (
                <Layout>
                   <div style={{padding: 40}}>
                       <Typography>مشکلی رخ داده است</Typography>
                       <Typography variant={'body2'}>شما میتوانید به بخش پشتیبانی اطلاع بدهید </Typography>
                   </div>
                </Layout>
            )
        }
        return this.props.children;
    }
}




const routes = [
    {path:"/panel", exact:true,  component: Panel},
    {path: "/panel/chart-of-accounts" ,component: ChartTabs},
    {path: "/panel/journals", component: JournalsPage},
    {path: "/panel/detail-journal/:id", component: DetailJournalPage},
    {path: "/panel/create-journal/:type", component: CreateJournalPage},
    {path: "/panel/journal-templates", component: JournalTemplatesPage, exact: true},
    {path: "/panel/journal-templates/create", component: CreateAndUpdateJournalTemplatePage},
    {path: "/panel/create-journal-from-template", component: CreateJournalFromTemplatePage},
    {path: "/panel/fiscal-close", component: FiscalClosePage},
    {path: "/panel/extra-accounts", component: ExtraAccounts},
    {path: "/panel/extra-account-types", component: ExtraAccountTypesPage},
    {path: "/panel/account-groups", component: AccountGroupsPage},
    {path: "/panel/person-groups", component: PersonGroupsPage, permissionRoute: 'person-groups'},
    {path: "/panel/price-levels", component: PriceLevelsPage, permissionRoute: 'price-levels'},
    {path: "/panel/orders", component: OrdersPage, permissionRoute: 'orders'},
    {path: "/panel/invoice-balances/:direction(receivable)", component: OutstandingInvoicesPage, permissionRoute: 'invoice-balances/receivable'},
    {path: "/panel/invoice-balances/:direction(payable)", component: OutstandingInvoicesPage, permissionRoute: 'invoice-balances/payable'},
    {path: "/panel/cheque-books", component: ChequeBooksPage, permissionRoute: 'cheque-books'},
    {path: "/panel/opening-period", component: OpeningPeriodPage, permissionRoute: 'opening-period'},
    {path: "/panel/reports/general-journal", component: GeneralJournalsPage},
    {path: "/panel/reports/turnover", component: TurnoverPage},
    {path: "/panel/reports/balance-sheet", component: BalanceSheetPage},
    {path: "/panel/reports/ledger", component: SaleAndPurchaseLedgerPage},
    {path: "/panel/reports/trial-balance", component: TrialBalancePage},
    {path: "/panel/reports/six-column-trial-balance", component: SixColumnTrialBalancePage},
    {path: "/panel/reports/summary-journal", component: SummaryJournalPage},
    {path: "/panel/reports/extra-account-summary", component: ExtraAccountSummaryPage},
    {path: "/panel/reports/profit-and-loss", component: ProfitAndLossPage},
    {path: "/panel/receive-and-pay/create-receive", component: CreateReceivePage},
    {path: "/panel/receive-and-pay/create-pay", component: CreatePayPage},
    {path: "/panel/receive-and-pay/receives", component: ReceiveReportPage},
    {path: "/panel/receive-and-pay/pays", component: PaysReportPage},
    {path: "/panel/receive-and-pay/cheque-list/receive", component: ReceiveChequeListPage},
    {path: "/panel/receive-and-pay/cheque-list/pay", component: PayChequeListPage},
    {path: "/panel/receive-and-pay/transferred-moneys", component: TransferMoneyListPage},
    {path: "/panel/product", component: CreateAndUpdateProduct, exact: true},
    {path: "/panel/products", component: ProductAndServicesPage},
    {path: "/panel/product/categories", component: ProductCategories},
    {path: "/panel/product/tax", component: ProductTaxPage},
    {path: "/panel/product/units", component: ProductUnitsPage},
    {path: "/panel/receive-and-pay/transfer-money", component: CreateAndUpdateTransferMoneyPage},
    {path: "/panel/product/warehouse", component: WarehousePage},
    {path: "/panel/warehouse", component: WarehousePage, exact: true},
    {path: "/panel/warehouse/inventory", component: CreateAndUpdateInventory},
    {path: "/panel/warehouse/records", component: ProductRecordsPage},
    {path: "/panel/warehouse/aggregate-reports", component: AggregateReportPage},
    {path: "/panel/invoice/sale", component: SaleInvoicePage},
    {path: "/panel/invoice/sales", component: SaleInvoicesPage},
    {path: "/panel/invoice/sale-return", component: ReturnSaleInvoice},
    {path: "/panel/invoice/sale-returns", component: ReturnSaleInvoices},
    {path: "/panel/invoice/per-sale", component: PerSaleInvoicePage},
    {path: "/panel/invoice/per-sales", component: PerSaleInvoicesPage},
    {path: "/panel/invoice/purchase", component: PurchaseInvoicePage},
    {path: "/panel/invoice/purchases", component: PurchaseInvoicesPage},
    {path: "/panel/invoice/purchase-return", component: ReturnPurchaseInvoice},
    {path: "/panel/invoice/purchase-returns", component: ReturnPurchaseInvoices},
    {path: "/panel/invoice/detail/:id", component: InvoiceDetailPage},
    {path: "/panel/warehouse/inventories", component: InventoryListPage},
    {path: "/panel/access/members", component: UserManagementPage},
    {path: "/panel/access/permissions", component: PermissionsPage},
    {path: "/panel/access/roles", component: RolesPage},
    {path: "/panel/settings", component: SettingComponent, name: "settings"},
]
export default function Dashboard(props) {
    const { classes } = useStyles();
    const [req] = useReq()
    const [phase1Policies, setPhase1Policies] = useState(null)
    const [phase1PolicyError, setPhase1PolicyError] = useState(false)

    useEffect(() => {
        let active = true
        req('policies', 'get')
            .then(response => {
                if (active) setPhase1Policies(response.data?.data?.policies || [])
            })
            .catch(() => {
                if (active) setPhase1PolicyError(true)
            })
        return () => { active = false }
    }, [])

    return (
        <div className={classes.root}>
                <CssBaseline />
                <TopNavigation name="panel" position="fixed" hasDrawer={true} />
                <CustomNav container={props.container} location={props.history.location.pathname} phase1Policies={phase1Policies} />
                <ErrorBoundary>
                    {routes.map((route, key) => (
                        <ProtectedRoute {...route} key={key} phase1Policies={phase1Policies} phase1PolicyError={phase1PolicyError} />
                    ))}
                </ErrorBoundary>
        </div>
    )
}
Dashboard.propTypes = {
    container: PropTypes.instanceOf(typeof Element === "undefined" ? Object : Element),
}
