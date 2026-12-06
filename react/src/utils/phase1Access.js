const ROUTE_RESOURCES = {
    'person-groups': ['/v1/person-groups'],
    'price-levels': ['/v1/price-levels'],
    'cheque-books': ['/v1/cheque-books'],
    'opening-period': ['/v1/opening/summary'],
}

const matchesObject = (pattern, path) => {
    if (!pattern) return false
    const escaped = pattern.replace(/[.+?^${}()|[\]\\]/g, '\\$&').replace(/\*/g, '.*')
    return new RegExp(`^${escaped}$`, 'i').test(path)
}

export const resourceForPhase1Route = route => ROUTE_RESOURCES[route]

export const canAccessPhase1Route = (route, policies) => {
    const resources = ROUTE_RESOURCES[route]
    if (!resources || !Array.isArray(policies)) return false
    return policies.some(policy => {
        const action = String(policy.action || '').toLowerCase()
        if (action !== 'get' && action !== '*') return false
        return resources.some(resource => matchesObject(policy.object, resource))
    })
}
