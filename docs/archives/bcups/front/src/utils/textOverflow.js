

export default function textOverflow(text, len, endChar="...") {
    return `${text.substr(0, len)} ${text.length > len ? endChar : ''}`
}