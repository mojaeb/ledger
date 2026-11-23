import viewTypes from '../actions/types/view.action.types'

export const initialState = {
    // dateType:"jalaali",// all date types is "jalaali","miladi","ghamari"
    modalStatus: false,
    tenant: { id: null, timeStamp: 0, zoneAddress: "", },
    displayDirection: false, // true is "LTR" and false  "RTL"
    darkMode: false,
    drawerToggle: false,
    currentRouteName: '',
    selectedBook: {
        status: false,
        name: '',
        id: '',
    },
    tenantSettings: null,
    business: null,
    fontSize: 16,
    settings: {
        lang: 'fa',
        dateType: 'jalaali', // all date types is "jalaali","miladi","ghamari"
        timeZone: {
            value: 'Asia/Tehran',
            label: 'iran standard time ',
        },
    },
}

const view = (state = initialState, action) => {
    switch (action.type) {
        //Tenant ID
        case viewTypes.setTenant:
            return (state = { ...state, tenant: action.tenant, timeStamp: +new Date() })
        //modalStatus
        case viewTypes.setTenantSettings:
            return (state = {...state, tenantSettings: action.settings})
        case viewTypes.openModal:
            return (state = { ...state, modalStatus: true })
        case viewTypes.closeModal:
            return (state = { ...state, modalStatus: false })
        //drawerToggle
        case "CHANGE_LANG_TO_EN":
            return (state = {...state, settings: {...state.settings, lang: 'en'}})
        case viewTypes.openDrawerToggle:
            return (state = { ...state, drawerToggle: true })
        case viewTypes.closeDrawerToggle:
            return (state = { ...state, drawerToggle: false })
        //displayDirection
        case viewTypes.toLTR:
            return (state = { ...state, displayDirection: true })
        case viewTypes.toRTL:
            return (state = { ...state, displayDirection: false })
        //changeLanguage
        case 'SET_ROUTE_NAME':
            return (state = { ...state, currentRouteName: action.route })
        case 'SET_FONT_SIZE':
            return (state = { ...state, fontSize: action.fontSize })
        case viewTypes.changeLang:
            return (state = {
                ...state,
                settings: { ...state.settings, lang: action.payload },
            })
        case 'SET_TIMEZONE':
            return (state = { ...state, timeZone: action.payload })
        //darkMode
        case 'SET_LIGHT':
            return (state = { ...state, darkMode: false })
        case 'SET_DARK':
            return (state = { ...state, darkMode: true })
        //selectedBook
        case 'SET_BOOK':
            return (state = {
                ...state,
                selectedBook: {
                    ...state.selectedBook,
                    status: true,
                    name: action.name,
                    id: action.id,
                },
            })
        case 'SET_BUSINESS':
            return (state = {
                ...state,
                selectedBook: null,
                business: action.business,
            })
        //date type
        case 'SET_DATE_TYPE':
            return (state = { ...state, dateType: action.payload })
        case 'SET_SETTINGS':
            return (state = { ...state, settings: action.payload })
        //default
        default:
            return state
    }
}

export default view
