import moment from 'moment-jalaali'


const formatDateTime = (input, timeZone, dateType, includeTime = false) => {
    let dateFormat;
    const date = moment(input)
        // .tz(timeZone.value)

    switch (dateType) {
        case "miladi":
            dateFormat = "YYYY/MM/DD"
            break;
        case "jalali":
        default:
            dateFormat = "jYYYY/jMM/jDD"
            break;
    }
    return includeTime ? date.format(dateFormat + " HH:mm:ss") : date.format(dateFormat)

}



export {
    formatDateTime
}