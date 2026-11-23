import React from "react"
import moment from "moment-jalaali"
import { useSelector } from "react-redux"

export default function DateField(props) {
  const { timeZone, dateType } = useSelector(state => state.view.settings)
  switch (dateType) {
    case "miladi":
      return (
        <span>
          {moment(props.value)
            .tz(timeZone.value)
            .format("YYYY/MM/DD HH:mm:ss")}
        </span>
      )
    case "jalaali":
    default:
      return (
        <span>
          {moment(props.value)
            .tz(timeZone.value)
            .format("jYYYY/jMM/jDD HH:mm:ss")}
        </span>
      )
  }
}
