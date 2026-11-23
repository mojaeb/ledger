import { withStyles as tssWithStyles } from 'tss-react/mui'

function isStyleDefinition(value) {
  if (typeof value === 'function') {
    return true
  }
  if (typeof value === 'object' && value !== null) {
    return typeof value.$$typeof !== 'symbol'
  }
  return false
}

export function withStyles(first, second) {
  if (second !== undefined) {
    return tssWithStyles(first, second)
  }

  if (isStyleDefinition(first)) {
    return (Component) => tssWithStyles(Component, first)
  }

  return tssWithStyles(first)
}

export default withStyles
