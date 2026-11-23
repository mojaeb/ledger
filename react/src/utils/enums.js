export const journalTypes = {
    opening: 1,
    closing: 2,
    normal: 3,
}

export const THEME_TYPES = {
    darkType: 'dark',
    lightType: 'light'
}

export const PER_PAGES = [
    10,
    25,
    50,
    100
]


export const INCOME_EXPENSE  = {
    "incomes": "incomes",
    "expenses" : "expenses",
}

export const DRAWER_WIDTH = 250

export const ACCOUNT_TYPES = [
    {name: "group", index: 0},
    {name: "general-account", index: 1},
    {name: "account", index: 2},
    {name: "extra-account", index: 3},
]

export const ACCOUNT_LEVELS = {
    group: 0,
    parent: 1,
    general: 2,
    extra: 3
}


export const EXTRA_ACCOUNT_TYPES = {
    person: "person",
    bank: "bank",
    expense: "expense",
    cash: "cash",
    income: "income",
    other: "other",
    salary: "salary"
}



export const DOC_ACCOUNTS = [
    {
        account: 'passing_docs_account_code',
        code: 12030003,
        visibleExtraAccount: true,
        extraAccountType: 'person'
    }, {
        account: 'payable_docs_account_code',
        code: 15010001,
        visibleExtraAccount: false,
        fillBankMetaProperties: true
    }, {
        account: 'receivable_docs_account_code',
        code: 12030001,
        visibleExtraAccount: false
    },
]