import React from 'react'
import { Redirect } from 'react-router-dom'

export default function MainPage() {
  return (
    <div>
      <Redirect to="/panel" />
    </div>
  )
}
