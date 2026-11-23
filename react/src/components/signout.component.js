import React, { useEffect } from 'react'
import Typography from '@mui/material/Typography'
import LinearProgress from '@mui/material/LinearProgress'
import { useDispatch } from 'react-redux'
import { useHistory } from 'react-router-dom'
import { logout } from '../services/reducers/jwt.reducer'

function SignOutPage() {
  const dispatch = useDispatch()
  const history = useHistory()
  const style = {
    display: 'flex',
    flexDirection: 'column',
    justifyContent: 'center',
    alignItems: 'center',
    height: '95vh',
    margin: 0,
    padding: 0,
  }

  useEffect(() => {
    dispatch(logout())
    history.replace('/login')
  }, [dispatch, history])

  return (
    <div style={style}>
      <Typography>در حال خروج &nbsp;</Typography>
      <br />
      <br />
      <div style={{ width: '10%' }}>
        <LinearProgress />
      </div>
    </div>
  )
}

export default SignOutPage
