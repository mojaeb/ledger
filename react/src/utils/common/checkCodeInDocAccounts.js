import { DOC_ACCOUNTS } from '../enums'

export const checkCodeInDocAccounts = (code) => DOC_ACCOUNTS.find((d) => {
    if (d.code === code) {
        return d
    }
})