import React, { useState } from "react"
import { Button } from "@mui/material"
import ParentModal from "./modal/parentModal.component"
import ParentDialog from "./modal/dialogs/parent.dialog.component"

export default function CustomBtn(props) {
  const [status, setStatus] = useState(false)
  const handleShow = () => setStatus(true)
  const handleClose = () => setStatus(false)
  const Parent = props.ismodal === "true" ? ParentModal : ParentDialog
  const keys = Object.keys(props)
  const newProps = keys.reduce((state, current) => {
    if (current !== "children" && current !== "btnType" && current !== "com") {
      state[current] = props[current]
    }
    return state
  }, {})
  return (
    <React.Fragment>
      {React.createElement(
        props.btnType,
        {
          ...newProps,
          onClick: () => {
            handleShow();
            if (props.onClick) {
              props.onClick();
            }
          },
        },
        props.children
      )}
      {React.createElement(
        Parent,
        {
          handleClose,
          handleShow,
          status: status,
        },
        React.createElement(
          props.com,
          {
            handleClose,
            onSuccess: props.onSuccess,
            datas: props.datas,
          },
          null
        )
      )}
    </React.Fragment>
  )
}

CustomBtn.defaultProps = {
  btnType: Button,
  datas: {},
}
