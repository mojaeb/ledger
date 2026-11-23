const convertDotNotationString = (obj, string) => {
    return string.split('.').reduce((acc, curr) => {
        return acc[curr]
    }, obj)
}

export default convertDotNotationString