import { useLocation } from 'react-router-dom'

export function useQuery() {
    return new URLSearchParams(useLocation().search)
}
export default function useGetQueryParams(params) {
    const queryParams = useQuery()
    if (typeof params === 'string') {
        return queryParams.get(params)
    } else if (Array.isArray(params)) {
        return params.map(e => {
            return {key: e, value: queryParams.get(e)}
        })
    }
}