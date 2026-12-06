# Phase 1 master data and opening-period rules

## Person groups

- Groups are tenant-scoped and may be nested.
- A group assigned to a person account must belong to the same tenant.
- A group cannot be its own parent or an ancestor of itself.
- A group with people or child groups cannot be deleted.

## Price levels

- A price level must have a name and at least one purpose: sale or purchase.
- At most ten levels may be configured for each purpose.
- A default level must serve the purpose for which it is marked default. Each person may select a default sale and purchase level.
- Product prices are scoped by product and level. Prices cannot be negative; when both bounds are supplied, minimum must not exceed maximum.
- On a sale invoice that supplies a sale price level, the effective unit price must respect the configured minimum and maximum. Historical invoices are not repriced.

## Cheque books

- A cheque book is attached to a bank extra account and has a positive, ascending range of at most 10,000 leaves.
- A bank account and series cannot have overlapping active ranges.
- A leaf is issued at most once and links to one cheque; unused leaves can be voided. A cheque linked to a leaf cannot be deleted while the linkage is active.

## Opening period

- A new book starts in `opening`; regular journals are blocked until finalization.
- Opening entries are limited to permanent balance-sheet accounts and must balance exactly before the period can start.
- An opening inventory entry records product, warehouse, quantity, and unit cost and creates an opening inventory sheet linked to the opening journal.
- The opening date must fall within the book's fiscal date range. After finalization, the opening journal is locked and the book is `running`.

## Tenant and authorization boundary

- Person-group, price-level, product-price, and cheque-book routes require tenant, member, and policy middleware.
- Storage and lookups execute in the selected tenant schema. A service-level check confirmed a price level created in one local tenant was not visible in another.
