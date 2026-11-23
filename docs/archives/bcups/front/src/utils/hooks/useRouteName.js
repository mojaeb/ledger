import { useDispatch, useSelector } from 'react-redux'
import { useEffect } from 'react'
import { useTranslation } from 'react-i18next'


export default function useRouteName (props) {
    const routeName = useSelector(state => state.view.currentRouteName)
    const dispatch = useDispatch();
    const {t} = useTranslation();
    const setRouteName = (route, ) => {
        dispatch({type: "SET_ROUTE_NAME", route})
    }
    const setRoute = ({route, translation}) => {
        if (translation) {
            setRouteName(t(`drawer.${route}`))
        } else {
            setRouteName(route)
        }
    }
    useEffect(() => {
        if (props && props.route) {
            if (props.translation) {
                setTimeout(() => setRouteName(t(`drawer.${props.route}`)), 0)
            } else {
                setRouteName(props.route);
            }
        }
    }, [])

    return {setRouteName, routeName, setRoute}
}