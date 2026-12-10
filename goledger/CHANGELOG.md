## [Unreleased]

### Foundation
- Omit the PostgreSQL password parameter when the configured password is empty, and use the extended protocol required by Casbin's parameterized queries.
- Remove the database password from the test environment helper and move Compose credentials to required environment variables.
- Stop copying `.env` into the API image, ignore local environment files, and provide blank example files.
- Return database open errors before using the GORM connection pool and stop tenant migrations at the first failure.
- Add unauthenticated liveness and build-version endpoints.
- Add a database-backed readiness endpoint and use it in the local Compose health check.
- Include the readiness endpoint and its 503 response in the checked-in Swagger assets.
- Return database initialization errors to the process entry point and exit non-zero on API startup failure.
- Align the module's minimum Go version with the toolchain pinned by CI and the production image.
- Run the same Go printf analyzer in the GitHub Actions workflow as in GitLab CI.
- Validate journal balance with decimal arithmetic and reject negative, non-finite, empty, and double-sided transaction lines.
- Return domain errors instead of panicking when invoice or inventory journal inputs lack product or linked account data.
- Build the API and migration CLI in a multi-stage Docker image without copying local environment files.
- Add a local-only Compose stack that starts PostgreSQL, migrates/seeds, and binds to localhost.
- Regenerate Swagger documentation and correct invalid or mismatched route annotations.
- Add GitLab CI checks for Swagger drift, `go vet`, tests, and build; document local setup and architecture decisions.

### Phase 3
- Convert trust cheques to normal receivable/payable cheques with a balanced accounting journal, status update, and history entry in one transaction.

### Phase 1
- Add tenant-scoped hierarchical person groups with CRUD endpoints and cycle/deletion guards.
- Allow person extra accounts to carry a group assignment and validate the group belongs to a person account.
- Add an idempotent `seed-default-roles` command to apply missing default role policies to every existing tenant.
- Add sale and purchase price levels, product price ranges, and person credit/commission/default-level fields.
- Add cheque books with generated leaves, bank-account validation, leaf listing, voiding, and guarded deletion.
- Add opening-period state/date to books and national ID/company name to tenant settings.
- Reject a new cheque book whose number range overlaps another book of the same bank account and series (leaf numbers are only unique per book).
- Extract opening-journal totals, price-level normalization, product-price and cheque-book range validation into pure functions with unit tests.
- Allow unauthenticated-tenant members to read person groups and price levels (read-only) like other master data lists.
- Frontend: flat design system with zero border radius and no shadows, compact zebra tables, keyboard shortcuts (F2/Ctrl+S save, F7/Alt+N add row) in journal and invoice forms, cheque number auto-filled from the selected cheque leaf.
- Enforce configured minimum/maximum unit prices on sale invoices when a price level is supplied; retain the ten-level cap and validate each product's range.
- Add person blacklist and warn/block credit-limit controls to person records; enforce blacklist and block-mode credit rules for sales and pre-sales.
- Add tenant-scoped bulk editing of selected products' category, minimum inventory, brand, availability, and selected-level prices/ranges.
- Add transactional category-subtree cloning with new product/account records, excluding stock, costs, and prices.
- Add a permissions-page action to apply additive default-role policies for the current company, with confirmation and per-role additions reported.
- Enforce period-lock and permanent-journal guards before direct transactional deletion of invoice, payment, transfer, inventory, and cheque-history journals.
- Allow invoice-owned automatic inventory sheets to be removed inside the caller's transaction; retain the API guard for standalone deletion.
- Add PostgreSQL integration coverage for lock and permanent-journal checks on shared transaction paths.
- Lock a fiscal book through its end date in the same transaction when `CloseFiscalYear` completes.
- Cover opening and operating balances in trial balance, balance sheet, and profit/loss PostgreSQL integration tests; handle an unused tax account with a zero-valued aggregate.
- Verify rollback after an injected mid-operation failure while replacing opening inventory sheets.
- Ignore null rows in trial-balance details and totals so incomplete report entries do not break rendering.
- Add tenant route registration checks and a PostgreSQL test proving tenant schema data stays isolated.
- Add ESLint, React/Hook and unused-import checks; remove unused frontend imports and orphaned service worker modules.
- Remove unused Go handlers, data types, fields and helpers identified by Staticcheck.

### Phase 2
- Connect sale invoice price levels to person defaults and refresh line prices when the selected level changes.
- Show pre-save credit and stock advisories for sales and purchase returns; add printed counterparty, shipping, and purchase extra-cost fields to invoice forms.
- Apply missing default Casbin permissions to the standard roles without deleting company-specific policies; apply date filters to six-column trial-balance movements while retaining opening-journal totals.
- Add person blacklist and warn/block credit-limit modes; enforce blocked sales and manual journals on the backend, with a pre-save warning in the invoice form.

### Phase 2
- Add Order, OrderLine, OrderInvoice and PrintTemplate models and register them in the tenant migration.
- Add orders API (list/get/create/update/cancel, `convert-to-invoice` draft, `mark-converted`) with server-side amount calculation, per-book serials and partial conversion that preserves the remaining quantity.
- Add pure, tested business rules: landed-cost allocation that always sums exactly, order status derivation, credit-limit and stock guards, optimistic-lock check.
- Add `price_level_id`, `shipping_amount`, `extra_cost_amount`, `counterparty_name` and `version` to invoices and `landed_cost_share` to invoice lines; invoice update now rejects stale versions with HTTP 409 and persists the new header fields.
- Fix invoice totals: service/goods totals were accumulated on top of previous values on update and were never saved; remove a debug print of every invoice line.
- Fix compile errors where `schemaHelper.Commit` (returns `*gorm.DB`) was used as an `error` in the opening and person-details services.
- Convert orders and proformas from the invoice form and save source links in the invoice transaction. Reject stale or repeated conversions.
- Add one-step cash sales with a receipt and accounting journals in the same transaction.
- Allocate purchase landed cost, post sales shipping to its configured account, and record representative commissions on invoices.
- Add outstanding invoice totals, per-type invoice form settings, and HTML/PDF printing with saved templates and A4, A5 and thermal layouts.

### Phase 3
- Add a cheque status state machine (`ChequeService.ChangeStatus`), batch status change endpoint and a block on status changes of trust cheques; the single change-status endpoint now goes through the same rules.
- Fix the cheque status controller: the counter account created from an external code was lost (passed by value) and an error response was followed by the accounting operation anyway.
- Fix swallowed errors in cheque services (a failed status update returned `nil` after rolling back).
- Add trust (amanati) cheques without any journal, Sayad id validation, payment allocations (`/payment-allocations`) with exact decimal math and row locks, bank fees and POS settlement with balanced journals (`/treasury`).
- Protect invoices: an invoice with payment allocations or order links cannot be deleted, and editing an invoice keeps the allocated amounts.
- Add `bank_fee_account_code` to settings.

### Phase 4
- Add warehouse transfers (issue on create, receipt on receive, no journal), consignments with partial returns, expensed goods, stock takes that book surplus/shortage, and barcode helpers (scale barcode parsing, EAN-13 check digit), exposed under `/inventory-ops`.
- Operations reuse `InventoryService.Create` in one shared transaction with product row locks; their sheet types are chosen in the settings.
- Add pure, tested rules: transfer validation, consignment return planning, stock-take differences, reorder suggestion.

### Phase 5
- Add installment contracts (receivable/payable) with a tested schedule engine (total, annual simple and reducing-balance interest; the last installment absorbs rounding so the items always add up exactly), late penalty and status derivation.
- Add `/installment-contracts` (CRUD, preview) and `/installment-items` (pay, overdue). Paying links a real payment/receipt to installments with row locks; money used for installments is excluded from invoice allocations.
- Interest is booked once as its own journal when the contract is created (requires `installment_income_account_code` / `installment_expense_account_code` in settings; creation is rejected instead of skipping the interest).

### Phase 6 (partial)
- Add period locks: `JournalService` create/update/delete now reject journals dated on or before the book's lock date (opening/closing journals are exempt), so every module that posts through journals is covered.
- Permanent (`absolute`) journals can no longer be edited or deleted through `JournalService`; `POST /journal-ops/finalize` makes accepted/pending journals permanent up to a date (dry run unless `confirm=true`).
- Add a report-only reconciliation engine with six rules (unbalanced journal, journal without lines, orphan line, invoice without journal, overpaid invoice, installment total mismatch) under `/reconciliation`.

### Phase 7 (partial)
- Add read-only reports on the existing `/reports` group: sales by customer/visitor/product/category/invoice, sold products, visitors with commission, monthly sales on the Jalali calendar, profit per invoice/product/customer, price list, stock valuation and per-user saved reports. All are paged server-side and default to the current Jalali month.
- Profit uses the cost recorded on the inventory records of the sale (the invoice line `cost_price` field is never filled) and reports how many records still have no calculated cost.
- Add a dependency-free Jalali calendar conversion with tests and `mahak-roadmap/tools/check_go_duplicates.py`, a duplicate-declaration scan for use without a Go toolchain.

### Phase 8 (partial)
- Add reminders generated from cheque due dates, installments and notes (idempotent key per source and due date, snooze/done, ghost reminders closed automatically), personal notes, per-user settings and dashboard layout.
- Add per-company database backups with `pg_dump` (custom format, the password goes through `PGPASSWORD`), validated file names that cannot escape the backup directory or cross tenants, download, delete and a retention policy. Restoring is deliberately not automated.
- Add invoice due dates (`due_date`, saved on update) and person birth dates; reminders now also cover unsettled invoices and birthdays, and the look-ahead days default to the user's `reminder_days_before` setting.
- Add `GET /phonebook` (phone numbers from person addresses, wildcard-safe search).
- Add backup restore (`POST /backups/{name}/restore`): requires the file name as confirmation, takes a safety backup of the current data first, runs `pg_restore --single-transaction` and refreshes the backup list afterwards.
- Add an opt-in daily backup scheduler (`BACKUP_AUTO_ENABLED=true`) with the retention policy; add `postgresql-client` to the Docker image.

### Phase 9 (partial)
- Add an audit trail: `AuditMiddleware` on `/v1` records every POST/PUT/PATCH/DELETE (user, route, redacted body, status, IP); invoice edits also store before/after snapshots and the changed fields. `GET /audit-logs` filters by user, resource, record and date. The application has no method that edits or deletes audit entries.
- Add a login log in the public schema (successful and failed attempts) and `GET /login-logs`.
- Add per-user limits (max discount percent, max invoice amount, max age of an editable invoice) enforced when creating and editing invoices, managed through `/member-limits`.
- Add the permission matrix (`/permissions/matrix/{role}`, evaluated with the same Casbin key-match functions) and default roles (accountant, storekeeper, seller) via `/permissions/seed-default-roles`, which never changes a role that already has policies.

### Phase 10 (backend)
- Add production: versioned formulas (editing saves the next version and retires the old one; loops and over-deep nesting are rejected), alternative materials, allowed material waste, multi-level expansion of semi-finished products, estimates with shortages and cost, and production orders.
- Finalizing an order books everything in one transaction: materials leave the warehouse, labor and overhead are charged to work in process, and the finished goods are received at their full cost (which also updates the product's mean cost). Fixed analysis books the formula consumption, variable analysis the real one.
- Add `GET /reports/production` with the cost per product and the planned-vs-actual consumption per material.

### Phase 11 (backend)
- Add fixed assets: groups with their accounts, an editable depreciation-rate table (no legal rates are shipped), assets linkable to their purchase invoice, and a monthly depreciation run on the Jalali calendar with preview (straight-line, declining balance, sum-of-years-digits, units produced; part-months are prorated by days and the last month of the life absorbs rounding so the total is exactly cost minus salvage).
- A run books one journal for all assets (per-group expense/accumulated lines); an asset is depreciated at most once per period and periods must be run in order.
- Add capital and ordinary repairs (capital repairs raise the cost), disposal by sale or scrap with gain/loss and depreciation up to the disposal date, `GET /reports/asset-statement` and the `asset_depreciation_mismatch` reconciliation rule.

### Phase 12 (backend)
- Add payroll: employees, pay decrees (no overlap), attendance (present, absent, paid/unpaid leave, mission, holiday), bonuses and penalties, configurable pay items with formulas, and the monthly payroll run.
- Formulas use a small safe expression language with exact decimals (arithmetic, comparisons, min, max, round, floor, ceil, abs, if) that cannot call anything else and is limited in size and nesting; it is validated when a pay item is saved.
- No legal value is built in: insurance rates, the insurable ceiling, overtime multiplier, tax exemption and the progressive tax brackets are yearly editable data. A payroll run fails with a clear message when a required parameter is missing; everything must be confirmed by an HR/tax expert before use.
- A run can be previewed, recalculated while it is a draft, locked (posts the payroll journal with a per-employee payable and locks attendance, bonuses and payslips of the month) and paid (debits the payables, credits the bank). Payslips and the monthly insurance list are available as data.
- Add a Persian, English, and Arabic person-group management page.
- Add price-level management and cheque-book/leaf management screens in Persian, English, and Arabic.
- Add cheque-book updates and leaf issuance to an existing cheque, with checks against reusing a cheque or leaf.
- Expose the national ID in business settings and persist it with the company details.
- Seed default sale and purchase price levels for newly initialized tenants and add the cost-center extra-account type to both seed sets.
- Add group, credit limit, default price levels, and commission fields to the person account form.
- Add a per-product grid for sale price levels with unit, bulk, minimum, and maximum prices.
- Start newly created books in the opening period, block regular journal posting until finalization, and lock the opening journal after transition to running.
- Add opening-period summary and finalize endpoints plus a page to review balances and finish setup.
- Enforce the chosen opening date as the earliest date for regular journals.
- Add tenant-scoped person roles, multiple addresses, and multiple bank accounts with a replaceable details API and editor.
- Add cheque-book and unused-leaf selection to cheque entry in journal transactions, linking and releasing leaves with cheque lifecycle changes.

### Doc
- update swagger doc
- update swagger doc
- update swagger doc
- update swagger doc
- store times with utc format
- add swagger comments to reportsController's trialBalanceReport and balanceSheetReport function
- add swagger comments to extraAccountTypesController and accountsController
- refactor swagger documentations
- refactor swagger documentations
- add swagger comments to accountGroupsController's functions
- add swagger comments to accountGroupsController's functions
- add swagger comments to reportsController's functions
- add swagger comments to membersController's functions
- add swagger comments to journalsController's functions
- add swagger comments to extraAccountTypesController's functions
- add swagger comments to extraAccountsController's functions
- refactor swagger comments form booksController's functions
- refactor swagger comments form accountsController's functions
- refactor swagger comments form accountGroupsController's
- add swagger comments to templatesController's functions
- add swagger comments to settingsController's functions
- add swagger comments to reportsController's functions
- add swagger comments to membersController's functions
- add swagger comments to journalsController's functions
- add swagger comments to accountGroupsController's functions
- add swagger comments to accountsController's functions
- add swagger comments to extraAccountTypesController's functions
- add comment to create function in journalService
- add comment to goledger-api's README file
- add comment to goledger-api's README file
- add comment to goledger-api's README file
- add comment to accountsController

### Feat
- add balance field to account struct and update balance fields in journalService's create and update function
- add new fields to generalJournal report records
- add bookMiddleware to createByTemplateGroup function in journalsController
- add bookMiddleware to createByTemplate function in journalsController
- implement HasEnoughBalance function in accountService
- add and calculate tax total in profitAndLossReportManager
- add profitAndLossReportManager
- add ProfitAndLoss struct
- add ProfitAndLossReportManager
- add templateArrayDTO
- add unique name and tenant_id constraint to templates table
- add IsActive field to template and check template activation in create journal by template
- create ExtraAccountMetaProperties json file
- create ExtraAccountMetaProperties json file
- add ExtraAccountMetaProperties struct
- add database index to models properties
- add turnover data to account overview
- add turnover data to account overview
- implement account details function in accountService and accountsController
- prevent to update extra account's code with transaction [#82](https://gitlab.com/dariksoft/goledger/issues/82)
- implement excel output for journals list report
- implement excel output for journals list report
- implement excel output for journals list report
- implement generalJournal report grpc request
- convert dates to jalali datetime in grpc requests
- implement GetTurnoverPdfReport function
- add extra account meta properties in func by id function in extraAccountTypeService
- implement GetJournalDetailsPdfReport function
- implement GetJournalDetailsPdfReport function
- implement GetJournalDetailsPdfReport function
- implement GetGeneralJournalPdfReport function
- create journlasList proto structs
- add tenant object to balance sheet report
- add tenant object to balance sheet report
- add tenant object to trial balance report
- add AccountDescriptionMaxLength and AccountNameMaxLength fields to setting struct
- send pdf report request in balanceSheetReport in reportsController
- add pdf report download to balanceSheetReport and trialBalance report endpoint
- regenerate balanceSheet protobuf's golang strcuts
- create ability to send error parameter to localization error messages from service layer
- implement grpc client in utils package
- implement grpc client in utils package
- implement grpc client in utils package
- add MaxDecimalNumberToShow field to setting
- generate grpc files for protobuf files
- generate grpc files for protobuf files
- implement FindByHash function in tenantService
- implement SetHash function in tenantService
- add hash field to tenant struct
- create turnover protobuf file
- create trialBalance protobuf file
- create tenants protobuf file
- create journalsList protobuf file
- create journalsDetails protobuf file
- create balanceSheet protobuf file
- prevent to remove account in special conditions and show specified error message
- add simple json files to crest grpc models
- implement FindAllWithoutPagination function in accountService
- add Receivables and Payable query to IncomeAndExpenseReportManager
- implement GetSettings function in tenantService
- check extraAccountType transactions and add check CanModify field by extraAccountType's extraAccount transactions count in accountsController
- check extraAccountType transactions and add check CanModify field by extraAccountType's extraAccount transactions count
- implement CurrencyTypesController
- implement CurrencyTypesController
- implement currencyTypeService
- implement GetExpenseReport function in incomeAndExpenseReportManager
- implement dashboardReportsController
- implement incomeAndExpense report manager
- add or condition to findAllParams inputs
- add fromDate and toDate filter to trialBalanceReport
- implement query for sub levels trialBalanceReport report in TrialBalanceReportManager
- fill TrialBalanceReportInput fields with request query params in trialBalanceReport function in reportsController
- create TrialBalanceInput dto in dtos package
- add trialBalanceReportManager to core service layer
- add datetime field to BalanceSheet model
- implement and add meta properties to extraAccountType model
- implement BalanceSheetReport
- implement BalanceSheet and BalanceSheetDTO in dtos package
- prevent to repeat persist opening and closing journal in create function in journalService
- add getCacheFlowReport function to reportsController
- reminder filed to GeneralJournalRecordDTO
- add account object to GeneralJournalDto
- preload group and parent in FindAllWithoutPagination function in accountService
- implement find all accounts without pagination function in accountService
- implement edit journal operation in journalService
- add bookId foreign key tag to journal model
- add journal and member foreign key tag to history model
- add journal and member foreign key tag to history model
- add extra_account_type_id foreign key to extraAccount model
- add account_groups foreign key reference to account model
- add custom error messages to extraAccountService
- add custom error messages to journalService
- create custom message errors
- add validator to update function in accountGroupsController
- add unique constraints query to autoMigrationService
- add default journal type to journalService's update function
- add default journal type to journalService's create method
- create journalTypes enum in enums package
- add type field to journal model
- add accountValidator to accountsController;s update method
- implement templateValidator and add to update and create function in templatesController
- implement settingValidator and add to update and create function in settingsController
- implement memberValdator and add to update and create function in membersController
- implement extraAccountTypeValidator and add to update and create function in extraAccountTypesController
- implement extraAccountValidator and add to update and create function in extraAccountsController
- add bookValidator to booksController's update and create function
- implement bookValidator
- add accountValidator to accountsController
- add accountValidator
- add accountGroupValidator to accountGroupsController's create method
- implement accountGroupValidator
- implement validators package for validate models
- generate swagger document for new and points
- implement updateAccounts function in accountService and accountService
- implement updateAccounts function in extraAccountTypeService and extraAccountTypesController
- check error in bookMiddleware
- add fromCeo and toCode filter to generalJournalQuery function in reportService and reportsController
- add accountId filter to generalJournalQuery function in reportService and reportsController
- add account id filter to journals list
- add swaggertype tag to models
- add OAuth2Password authentication to swagger documentation
- add swagger comments to tenantsController's functions
- add swagger to project
- add swagger to project
- add swagger to project
- save userActionLogs in accountsController's functions
- save userActionLogs in extraAccountTypesController's functions
- save userActionLogs in settingsController's functions
- add userActionLogs to tenantsController functions
- add accountName filter to generalJournalQuery function in reportService and reportsController
- add fromCode and toCode to generalJournalQuery function in reportService and reportsController
- create AccountTurnoverReport function in reportService
- create accountTurnoverDTO
- implement convertInterfaceToInt function in utils package
- add datetime format to project config
- check book start date and end date value in booksController
- add start date and end date field to books json file
- add start date and end date field to books json file
- prevent to remove and update extraAccountType Code with children
- prevent to remove and update extraAccountTypeCode with children
- implement function ExtraAccountsCount in extraAccountTypeService
- prevent to remove and update account's code with children
- create function childrenCount in accountService
- prevent to update and delete account group code with children
- find template keys accountId by given account code and tenantId and set template key accountId in seederService
- check extraAccountType code length in extraAccountTypeService's create function
- check extraAccountType code length in extraAccountTypeService's create function
- append parentAccount code to account in accountService
- append accountGroup code to first index of account code in in accountService's create method
- check accountGroup code length in accountGroupService update method
- check accountGroup code length in accountGroupService create method
- add implement countDigits function in utils
- create accounts code length config file
- add end date and start date to books json file
- add book with request datetime to bookMiddleware
- implement GetByCode function in accountService
- check journal's transaction's account hasChildren and account's parent's transactions count
- check extraAccountTypeId and accountId relation in journalService
- check journal datetime is between journal's book's startDate and endDate
- prevent to create journal with datetime bigger than book's endDate and lower than book's startDate
- set default bookId to journals on empty bookId in journalService by journal datetime
- log from errors in services
- implement GetExtraAccounts function in extraAccountTypeService and extraAccountTypesController
- implement GetAccounts function in extraAccountTypeService and extraAccountTypesController
- implement GetExtraAccountTypes function in accountService and accountsController
- implement GetAccounts function in extraAccountService
- implement GetExtraAccounts function in accountService
- implement GetByIdWithAccounts function in extraAccountTypeService
- check not found error in AddAccountRelation function extraAccountTypeService
- implement AddAccountRelation and RemoveAccountRelation function in extraAccountTypeService
- implement manageExtraAccountsTypes function in accountsController
- add relation between extraAccountType and account model
- add default datetime to journal with empty datetime field in journalsController
- create tenants json file
- create account_types json file
- implement update function in accountTypeService
- implement delete function in accountTypeService
- implement findAll function in accountTypeService
- implement findById function in accountTypeService
- implement create function in accountTypesController
- implement feat: create function in accountTypesController
- create accountTypesController
- add update function to accountTypeController
- add create function to accountTypeController
- create accountType model
- implement findByTenant function in settingsController
- add FindByTenantId function to settingService
- prevent to persist duplicate setting for tenant in settingsController
- implement update method in settingsController
- create settingsController and implement create method
- implement manageExtraAccounts in accountsController
- implement RemoveExtraAccountRelation and AddExtraAccountRelation in accountService
- implement RemoveMember function in tenantsController
- implement AddMember function in tenantsController
- add GetMembers function to tenantsController
- add GetMembers function to tenantService
- add checkAuthMemberTenant
- add loadMemberTenants function to membersController and memberService
- add update delete function to tenantsController
- add update function to tenantsController
- initialize tenantsController in application
- create tenantsController
- create tenantService
- add valid function to tenant model
- create tenant model in models package
- write query errors in log file in transactionService
- write query errors in log file in settingService
- write query errors in log file in paymentTypeService
- write query errors in log file in paymentService
- write query errors in log file in memberService
- write query errors in log file in journalService
- write query errors in log file in historyService
- write query errors in log file in extraAccountService
- write query errors in log file in departmentService
- write query errors in log file in accountService
- write query errors in log file in accountJournalService
- write query errors in log file in accountGroupService
- add list empty message to find all function in membersController
- add list empty message to find all function in journalsController
- add list empty message to find all function in extraAccountsController
- add list empty message to find all function in booksController
- add list empty message to find all function in accountsController
- add list empty message to find all function in accountGroupsController
- add unit test for delete method in accountJournalService test
- add unit test to accountJournalService
- add tenant id to request header in rest api tests
- add tenant id to request header in rest api tests
- add tenant id to request header in seeder controller api test
- add tenant id to historyService's crud operations
- add tenant id to bankTransactionService's crud operations
- add tenant id to paymentTypeService's crud operations
- add tenant id to paymentService's crud operations
- add tenant id to settingService unit test
- add tenant id to department service uni test
- add tenant id to department service crud operations
- add tenant id to logService in templatesController
- add tenant id to logService in membersController
- add tenant id to logService in journalsController
- add tenant id to logService in extraAccountsController
- add tenant id to logService in booksController
- add tenant id to logService in accountsController
- add tenant id userLogService
- add tenant id to templateService
- add generatePartition query in seederService
- add generatePartition query in seederService
- create generate for reports method in accountJournalService
- create generate for reports method in accountJournalService
- save journalBook model in transactionService's create method
- add validate function to account journal model
- create accountJournal model and accountJournalService
- create seederController too seed json files .
- add tenantId field to findAll and delete method in templateService
- add tenantId field to findAll and delete method in templateService
- create seederController too seed json files .
- create seederController too seed json files .
- add tenantId field to findAll and delete method in templateService
- add tenantId field to findAll and delete method in memberService
- add tenantId field to findAll and delete method in journalService
- add tenantId field to findAll method in extraAccountService
- add tenantId field to findAll method in bookService
- add tenantId field to findAll method in accountService
- add tenantId field to findAll method in accountGroupService
- add tenantId field to findById method in memberService
- add tenantId field to findById method in extraAccountService
- add tenant id findById and DeleteById method in accountService
- add tenant id find by id method in accountGroupService
- add tenant id to controllers
- add pdf reportGenerator
- Dockerfile
- impltement check mamber middleware
- add pagination, total  and previous data for generalJournal report
- add bookId, from date and end date parameters to general journal report service
- implement general journal basic report

### Fix
- convert tax balance to absolute value in profitAndLossReportManager
- convert tax balance to absolute value in profitAndLossReportManager
- remove hours form datetime filter in trialBalance query
- remove hours form datetime values in filter queries
- fix reminder calculation query in reportService
- fix accountNotFound error in general journal endpoint
- fix extra account code bug in zero codes
- fix account update code
- fix create and update accounts with code start with zero [#74](https://gitlab.com/dariksoft/goledger/issues/74)
- fix reminder query bug in turnover query
- convert from and to date to jalali datetime in general journal pdf report
- convert from and to date to jalali datetime in general journal pdf report
- convert from and to date to jalali datetime in general journal pdf report
- fix extra accounts query in trial balance manager
- nil pointer panic for tenant settings in create function account service
- fix reminder calculation problem in ternOver query
- fix reminder query bug in general journal function
- fix reminder query bug in general journal function
- prevent to auto create and auto update account associations in update function in accountService
- fix bug in preload account's parent
- fix journal's accosiation create problem in update function in journalService
- prevent to update parent's code in create function in account service
- replace general_account_id with default_account_id in check account's parent has transaction query
- check account's parent id value in create function in journalService
- fix account's code problem in update function in accountService
- fix pq to many connections error in accountService
- prevent to repeat check tenant id id findAllJournals function in journalService
- fill journal's transactions tenant id by journal's tenant id
- fix create partition for tenants in seederService
- check error nullity in bookMiddleware and prevent to panic
- cleanup
- general journal report total query issue
- general report export to excel issue
- date range filer in general journal report
- build script for windows updated

### Refactor
- send parameter to errors in journalService
- fill ExtraAccountType in account overview report
- fill ExtraAccountType in account overview report
- remove template's children in remove function in templateService
- change update process to transactional query in update function in templateService
- add templateId to transaction struct in template parser function
- comment some extra codes
- change id datatype from uint to uint64 in base model
- fill limit message field in journal details report
- change fromAccountCode and toAccountCode fields data type to string in trialBalance proto file
- change fromAccountCode and toAccountCode fields data type to string in trialBalance proto file
- add level field to trial balance proto
- add level field to trial balance proto
- add new fields to trialBalanceDto
- refactor grpc request for trial balance pdf report
- fill some fields in trial balance report
- refactor balanceSheetReportManager report query
- refactor balanceSheetReportManager report query
- add company_name and limit_string fields to trialBalance proto file
- add 777 chmod to executable file in api.dockerfile file
- remove some comments from reportsController
- add file_name and file_size field to balanceSheet proto file
- add pointer to datetime filed in journal struct
- refactor balanceSheet protobuf file field names
- refactor balanceSheet protobuf file
- add fromDate , toDate and companyName fields to  balanceSheet protobuf file
- refactor generalJournalQuery's totalQuery and beforeQuery
- refactor bookMiddleware codes
- send errors to client in tenantMiddleware
- refactor protoc files fields name
- refactor search query for or condition in queryHelper
- log from errors in seederService
- add payable and receviable accounts code to tenants seed json file
- check parent code validation in seederService for seed accounts json file
- add payableAccountId and ReceivableAccountId to tenant_settings model
- add line to pdf report generator
- add pointer to times field in base model
- add gorm foreign key to models relations
- prevent to update and delete accounts with children and transaction
- refactor ParseFiltering function to check or condition in search queries
- refactor ParseFiltering function to check or condition in search queries
- remove gorm unscoped from database in services layer
- check soft delete enabled in application
- refactor trialBalance report query
- add query for grouping query in trialBalanceReportManager
- implement trialBalance report by default level
- add tenantId to balanceSheetReportManager
- add tenantId to balanceSheetReportManager
- add sql sum for debit and credit report query in balanceSheetReportManager
- add extraAccount table's join query to generalJournalQuery function in reportService
- store exceptions's logs in journalService's update function
- add recover exception to GetLocalizedDatabaseError function in localization package
- fill account's nature field in seederService and update and create functions in accountService
- change api version in swagger docs
- refactor update function in journalService
- ignore tenantMiddleware in tenants route
- ignore tenantMiddleware in tenants route
- ignore tenantMiddleware in tenants route
- change swagger's api version to 0.0.10
- add bad request response to tenantMiddleware
- add bad request response to tenantMiddleware
- add goledger name to gitignore file
- check tenant exists in database in tenantMiddleware
- send bad request response in tenantMiddleware when request's header's not contain X-TenantID header
- pass database object to external services in some services
- add tenantId to generalJournalQuery's function input
- change update function's output to template type and error in templatesController
- change update function's output to member type and error in memberService
- change create function's output to member type and error in memberService
- change update function's output to journal type and error in journalService
- change create function's output to journal type and error in journalService
- change update function's output to extraAccount and error in extraAccountService
- change u  create function's output to extraAccount and error in extraAccountService
- change update and create function's output to book and error in bookService
- change update and create function's output to account and error in accountService
- change update and create function's output to accountGroup and error in accountGroupService
- rename main file to api-server
- add swagger comments to extraAccountTypesController's functions
- refactor get member tenants function
- add build file name to gitignore file
- prevent to update extraAccount with empty type in extraAccountService
- prevent to save extraAccount with empty type in extraAccountService
- check account's group nullity in create function in accountService
- concat extraAccount's type code with extraAccount's code in update function in extraAccountService
- change accounts code length values
- change accounts code length values
- rename reportDto package to dtos and move to root of goledger-core project directory
- set current datetime on error for binding request datetime value
- use from ConvertInterfaceToInt function in templatesController's functions
- use from ConvertInterfaceToInt function in settingsController's functions
- use from ConvertInterfaceToInt function in reportsController's functions
- use from ConvertInterfaceToInt function in membersController's functions
- use from ConvertInterfaceToInt function in journalsController's functions
- use from ConvertInterfaceToInt function in extraAccountTypesController's functions
- use from ConvertInterfaceToInt function in extraAccountsController's functions
- use from ConvertInterfaceToInt function in booksController's functions
- use from ConvertInterfaceToInt function in accountsController's functions
- fill datetime value with current datetime on time parse error
- use from config DatetimeFormat in bookMiddleware
- find parent,ancestors and group id in account seeder and set to account
- remove some extra properties from accounts json file
- add parentcode to account code in accounts json file
- remove templateParser file to parser package
- remove templateParser file to parser package
- fill extraAccount in templateParser
- prevent to update default account in accountsController
- prevent to seed repeat tenants data by checking tenant name
- rename some functions name
- add extraAccountTypeId to extraAccount in seederService
- add extraAccountTypeId field to extraAccount model
- rename accountTypesController to extraAccountTypesController
- rename accountService to accountTypeService
- rename account_types json file to extra_account_types
- refactor response file function names
- change AddMember and RemoveMember function to ManagerMembers function in tenantsController
- check error in crate function in tenantsController
- remove unused package and folders from goledger-core directory
- change GeneratePdfReportForBook return type to []byte
- add table to pdf report generator
- add table to pdf report generator
- remove unused codes from api-server file
- add createTenantTable function in seederService
- set XTenantID to api unit tests http request's header
- remove unused comment and codes from bookService
- prevent to delete default accounts in accountsController
- remove misspellings in account model tags for sql
- remove misspellings in account model tags for sql
- add tenant id to update function in memberService
- add tenant id to update function in journalService
- add tenant id to update function in extraAccountService
- add tenant id to finByUserName function in memberService
- add tenant id to update method in bookService
- add tenant id to crud methods in accountService
- remove db input from seed function in seederService
- add sql decimal type to debit and credit filed in transaction model
- remove some pdf junk files
- remove some unique fields from models
- remove some unique fields from models
- add history count to seeder service too seed json files
- add fonts directory to git repo
- add tenant id to seederService
- add tenant id to transactionService unit test methods
- add tenant id to templateService unit test methods
- add tenant id to reportService unit test methods
- add tenant id to memberService unit test methods
- add tenant id to journalService unit test methods
- add tenant id to extraAccountService unit test methods
- add tenant id to bookService unit test methods
- add tenant id to accountService unit test methods
- add tenant id to accountGroupService unit test methods .
- fix tenantMiddleware name misspellings
- change memebers property validations
- set bookId and date range to optional in GeneralJournal service


<a name="v0.0.7"></a>
## [v0.0.7] - 2019-11-23
### Doc
- update version to 0.0.7
- add comments to resportService
- add comments to resportService
- update changelog for version 0.0.6

### Refactor
- add time duration to reportService's terial and balance
- add time duration to reportService's terial and balance
- add usersActionLogs to all controllers
- add logService to journalController
- add logService to journalController
- add logService to extraAccountsController
- add logService to booksController
- add logService to accountsController
- add logService to accountGroupController
- add logService to membersController
- add time period to get account's transaction report to reportService
- add required fields minLength to 1 im models
- add required fields minLength to 1 im models
- add min length to 1 in length models validations
- add min length to 1 in length models validations
- add strings length error check to localization error checker
- add defalt erro code to localization
- add check fields min or max to journal model
- add check fields min or max to accountGroup\ model
- add check fields min or max to book model
- add check fields min or max to member model
- add check fields value length to accountGroup model
- add check fields min or max to book model
- add check fields min or max length to validator
- add not found response to templatesController update function
- add not found response to accountGroupsController update function
- add not found response to membersController update function
- add check inf exits in extra account's delete function
- add validation to booksController update function
- add validation to accountsController update function
- add validation to accountsController update function
- add validation to booksController update function
- add validation to book model
- add validation to book model
- add validation to template model
- add validation to journal model
- add validation to account model
- add db errors localization to membersController
- add all models fields translation in localizations json files
- add localization for database errors in extraAccountsController's create function
- add localization for database errors in accountGroupsController's create function
- add duplicated error key to messageKeys
- add database localiztion error message to loclization package
- accounts data improvement
- fix templateService_test misspelled
- check returned id not to be equal to 0 in testCanCreateNewTransaction test in transactionService_test
- change create function return value to created transaction's id in transactionService
- change create function return value to created transaction's id in transactionService
- check returned id not to be equal to 0 in testCanCreateNewTemplate in templateService_test
- change create function return value to created template's id in templateService
- check returned id not to be equal to 0 in testCanCreateNewSetting in settingService_test
- check returned id not to be equal to 0 in testCanCreateNewSetting in settingService_test
- change create function return value to created seting's id in settingService
- check returned id not to be equal to 0 in testCanCreatePaymentType in paymentTypeService_test
- change create function return value to created paymentType's id in paymentTypeService
- check returned id not to be equal to 0 in testCanCreatePayment in paymentService
- change create function return value to created payment's id in paymentService
- check returned id not to be equal to 0 in testCanCreateMember in memberService
- change create function return value to created member's id in mermberService
- change create function return value to created journal's id in journalService
- change create function return value to created journal's id in journalService
- check returned id not to be equal to 0 in testCanCreateNewHstory in historyService_test
- change create function return value to created history's id in historyService
- check returned id not to be equal to 0 in testCanCreateNewExtraAccount in extraAccountService_test
- change create function return value to created extraAccount's id in extraAccountService
- change create function return type to created extraAccount's id in extraAccountService
- change create function return type to created extraAccount's id in extraAccountService
- check returned id not to be equal to 0 in testCanCreateNewDepartment in departmentService_test
- change create function return type to created department's id in departmentService
- check returned id not to be equal to 0 in testCanCreateNewBook in bookService_test
- change create function return type to created book's id in bookService
- check returned id not to be equal to 0 in testCanCreateNewBankTransaction in banakTransactionService_test
- check returned id not to be equal to 0 in testCanCreateNewBankTransaction in nakTransactionService_test
- change create function return type to created transaction's id in bankTransactionService
- add check id not to be equals to 0 in testCanCreateNewAccountGroup in accountGroupService_test
- change create function return type to created accountGroup's id in accountGroupService
- add check id not to be equals to 0 in testCanCreateNewAccount in accountService_test
- change create function return type to created account's id in accountService
- change create function return type to created account's id in accountService
- set default response message language to farsi


<a name="v0.0.6"></a>
## [v0.0.6] - 2019-11-03
### Doc
- add comment to notificationHelper
- add comment to notificationHelper
- add comments to templateService functions

### Feat
- Ability of inserting a Journal by a Template's Data
- API routes for journal's Template model
- Preload AccountGroup  in trial balance report
- add trialBalance functionality in reportsService
- add report service
- define a middleware to get book object from bookId in url query param and set it in the context
- define template service and template controller
- implementation of journal TemplateParser
- register extra account routes in router
- add extra accounts crud api routes
- add extra accounts crud api routes
- journal validator and journal crud api

### Fix
- in accountsservice.DeleteById function all accounts got removed when an id didn't exists  [#83](https://gitlab.com/dariksoft/goledger/issues/83)
- ExtraAccount feild meta's type set to jsonp.
- add book middleware to the route /journals

### Refactor
- add multilingual response message to templatesController
- add multilingual response message to membersController
- add multilingual response message to journalsController
- add multilingual response message to extraAccountsController
- add multilingual response message to booksController
- add multilingual response message to accountsController
- add multilingual response message to accountGroupController
- change clientSetting datatype to postgres.Jsonb in member model
- change bookId field to BookID in paymentService test
- check error in journal create test in journalServiceTest
- Remove unused field from Transaction Model and fill datetime automatically
- Initialize controllers for members and templates in App struct
- Add fields username and display_name in Member's model
- using http status codes instead of integers
- change and improve  bankTransactionService syntax
- change and improve  departmentService syntax
- change and improve  historyService syntax
- change and improve  paymentService syntax
- change and improve  paymentTypeService syntax
- change and improve t settingService syntax
- change and improve transactionService codes syntax
- change templateService's unit test syntax
- change transaction model relations
- Check trasnaction count before delete an extraAccount Service
- add logMode to unit tests connection string


<a name="v0.0.5"></a>
## [v0.0.5] - 2019-09-26
### Build
- change version in build script

### Doc
- update changelog for v0.0.5
- add comment to update function in accountService

### Fix
- resolve conflicts

### Refactor
- add parent child counts in accountService delete function
- set parent has children field value equal to true when the parent does not have a journal in aacountService update function
- add check account's journal counts in bookService DeleteById function
- check account journal counts in bookService DeleteById function
- add has children check to parent field in bookService update function
- change sequenceValue field defautl value to 1 in seederService


<a name="v0.0.4"></a>
## [v0.0.4] - 2019-09-24
### Debug
- add postgres id sequence generator to seeder service

### Deploy
- include changelog generator configurations

### Docs
- changelog for v0.0.4

### Feat
- Members CRUD API Implementation
- Preload array in findAllGeneric function fix: Account Relation's models
- ad db Debug mode env configuration  to log sql queries into console. fix: main Model id set to type serial
- API routes for Accounts CRUD operations refactor: improvement in GetEnvProperty function test: unit tests for account and accounts group contollers
- API routes for AccountGroup CRUD operations

### Fix
- version's info injection and API empty response

### Refactor
- add has children check in accountService create function
- add has children check in account service create function
- add has children check in account service create function
- add has children check in account service create function
- use grom Updates method to update boolean fields in AccountService update function
- use grom Updates method to update boolean fields in AccountService update function
- chenage ansestors field datatype to pq.Int64Array in Account model
- add findAllGeneric,filters,pagination and sorting to ExtraAccountService_test findAll
- add findAllGeneric to finAll function in ExtraAccountService
- add findAllGeneric to AccountService_test findAll
- add findAllGeneric to memberService_test findAll
- add findAllGeneric to booService_test findAll
- Set default Status to Active for create new book operation

### Reverts
- Merge branch 'unit_tests_db_connection_string' into 'development'


<a name="0.0.3"></a>
## [0.0.3] - 2019-09-04
### Doc
- update change log for version 0.0.3

### Feat
- set information API for route base /
- API information for route /


<a name="0.0.2"></a>
## 0.0.2 - 2019-09-04
### Deploy
- add web client app in docker compose file

### Doc
- change log for version 0.0.2

### Feat
- Parse Filtering object on API Request (POST and Get Method) feat: new endpoint POST /books/search

### Fix
- conversion problem null Sorting instance
- LogManager issue
- Root() stack overflow error

### Improvment
- add code and status keys to books.json file

### Refactor
- Use one function called findAllGeneric for searching in tables instead of repeat some codes in services
- Use one function called findAllGeneric for searching in tables instead of repeat some codes in services
- add filtering to findAll function test in bookServiceTest
- add filtering to member model
- improvement in naming variables. implement caching mechanism for jwks public key
- move commons  package into root. feat: Ordering on api and service layer feat: struct definition for Filtering and Implement Parser in Utils
- add json data to TestCanCreateNewSetting function in  settingService_test
- add json data to keys and params filed in templateService_tests TestCanCreateNewTemplate function
- add pagination to bookService_tests fidAll function
- change CreateLog function name to Log in utils package
- add per_page to pagination service
- improve page numbers in pagination service
- add env check migration property in autoMigrationService
- remove timestamp field from AccountGroup model
- remove timestamp field from Account model
- extends member model from add gorm.Model
- remove timestamp field from Book model
- change IsRoot key to is_root in accounts.json file
- Api response , Responsecodes. and add build scripts
- imprt url improvement
- improvement in booksController and BooksService


[Unreleased]: https://gitlab.com/dariksoft/goledger/compare/v0.0.7...HEAD
[v0.0.7]: https://gitlab.com/dariksoft/goledger/compare/v0.0.6...v0.0.7
[v0.0.6]: https://gitlab.com/dariksoft/goledger/compare/v0.0.5...v0.0.6
[v0.0.5]: https://gitlab.com/dariksoft/goledger/compare/v0.0.4...v0.0.5
[v0.0.4]: https://gitlab.com/dariksoft/goledger/compare/0.0.3...v0.0.4
[0.0.3]: https://gitlab.com/dariksoft/goledger/compare/0.0.2...0.0.3
