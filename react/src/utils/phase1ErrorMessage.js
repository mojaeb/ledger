const errorKeys = {
    'person group not found': 'person-groups.errors.not-found',
    'person group has child groups or people': 'person-groups.errors.in-use',
    'person group name and code are required': 'person-groups.errors.invalid',
    'person group cannot be its own ancestor': 'person-groups.errors.cycle',
    'person groups can only be assigned to person accounts': 'person-groups.errors.only-people',
    'invalid person credit, commission, or price level settings': 'person-groups.errors.invalid-settings',
    'price level requires a name and at least one purpose': 'price-levels.errors.invalid-level',
    'invalid product price or price range': 'price-levels.errors.invalid-product-price',
    'a maximum of ten sale or purchase price levels is supported': 'price-levels.errors.too-many',
    'price level is assigned to products': 'price-levels.errors.assigned-products',
    'price level is assigned to people': 'price-levels.errors.assigned-people',
    'invoice line price is outside the configured price-level range': 'price-levels.errors.outside-range',
    'invalid cheque book range or bank account': 'cheque-books.errors.invalid-book',
    'cheque number range overlaps an existing cheque book of the same bank account and series': 'cheque-books.errors.overlap',
    'cheque leaf is not unused': 'cheque-books.errors.leaf-not-available',
    'selected cheque leaf is unavailable or belongs to a closed cheque book': 'cheque-books.errors.invalid-leaf',
    'cheque book contains issued cheque leaves': 'cheque-books.errors.book-in-use',
    'the opening period must be finalized before regular operations': 'opening-period.errors.not-finalized',
    'opening journal not found': 'opening-period.errors.journal-not-found',
    'opening journal must contain balanced transactions before finalization': 'opening-period.errors.unbalanced',
    'opening date must be within the fiscal book period': 'opening-period.errors.invalid-date',
    'book is not in the opening period': 'opening-period.errors.not-opening',
    'opening journal cannot be changed after the period starts': 'opening-period.errors.locked',
    'journal date cannot precede the book opening date': 'opening-period.errors.before-opening',
}

export default function phase1ErrorMessage(error, t, namespace) {
    const raw = error?.response?.data?.error ?? error?.response?.data?.message ?? error?.message ?? ''
    const key = errorKeys[String(raw).trim().toLowerCase()]
    return t(key || `${namespace}.errors.generic`)
}
