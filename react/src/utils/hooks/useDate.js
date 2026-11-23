import { useSelector } from 'react-redux'
import moment from 'moment-jalaali'
import { formatDateTime } from '../index'

const DATE_TYPES = {
    miladi:"miladi",
    jalali: "jalali"
}
const DATE_FORMAT = {
    miladi: "YYYY/MM/DD",
    jalali: "jYYYY/jMM/jDD"
}



export default function useDate() {
    const { timeZone, dateType } = useSelector(state => state.view.settings)


    const dateToString = (input) => {
        const date = moment(input)
            // .tz(timeZone.value)
        switch (dateType) {
            case DATE_TYPES.miladi:
                return date.format(DATE_FORMAT.miladi)
            case DATE_TYPES.jalali:
            default:
                return date.format(DATE_FORMAT.jalali)
        }
    }
    const formatDate = (value) => {
        return formatDateTime(new Date(value), timeZone, dateType)
    }

    return {dateToString, formatDate}
}