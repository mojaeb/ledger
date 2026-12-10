import React, { useState } from 'react'
import Avatar from '@mui/material/Avatar'
import Button from '@mui/material/Button'
import CssBaseline from '@mui/material/CssBaseline'
import TextField from '@mui/material/TextField'
import Box from '@mui/material/Box'
import LockOutlinedIcon from '@mui/icons-material/LockOutlined'
import Typography from '@mui/material/Typography'
import { makeStyles } from 'tss-react/mui'
import Container from '@mui/material/Container'
import { useDispatch, useSelector } from 'react-redux'
import { Redirect, useLocation } from 'react-router-dom'
import Axios from 'axios'
import { useSnackbar } from 'notistack'
import { env } from '../env'
import { loginSuccess } from '../services/reducers/jwt.reducer'

import Paper from '@mui/material/Paper'

const useStyles = makeStyles()((theme) => ({
  root: {
    minHeight: '100vh',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    // flat: solid brand band on top, solid canvas below (no gradients)
    background: `linear-gradient(to bottom, ${theme.palette.primary.main} 0, ${theme.palette.primary.main} 38%, ${theme.palette.background.default} 38%, ${theme.palette.background.default} 100%)`,
    padding: theme.spacing(2),
  },
  paper: {
    padding: theme.spacing(4),
    display: 'flex',
    flexDirection: 'column',
    alignItems: 'center',
    width: '100%',
    maxWidth: 420,
    border: `1px solid ${theme.palette.divider}`,
    borderTop: `4px solid ${theme.palette.primary.dark}`,
  },
  avatar: {
    margin: theme.spacing(1),
    backgroundColor: theme.palette.primary.main,
    width: 56,
    height: 56,
  },
  form: {
    width: '100%',
    marginTop: theme.spacing(1),
  },
  submit: {
    margin: theme.spacing(3, 0, 2),
    padding: '10px 0',
  },
  title: {
    fontWeight: 700,
    marginTop: theme.spacing(1),
  },
}))

export default function LoginPage() {
  const { classes } = useStyles()
  const dispatch = useDispatch()
  const location = useLocation()
  const { enqueueSnackbar } = useSnackbar()
  const user = useSelector((state) => state.oidc.user)
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [loading, setLoading] = useState(false)

  if (user && !user.expired) {
    const from = (location.state && location.state.from && location.state.from.pathname) || '/businesses'
    return <Redirect to={from} />
  }

  const handleSubmit = async (event) => {
    event.preventDefault()
    if (!username || !password) {
      enqueueSnackbar('نام کاربری و رمز عبور را وارد کنید', { variant: 'warning' })
      return
    }
    setLoading(true)
    try {
      const res = await Axios.post(`${env.api}auth/login`, { username, password })
      const payload = res.data && res.data.data
      if (!payload || !payload.access_token) {
        throw new Error((res.data && res.data.message) || 'login failed')
      }
      dispatch(loginSuccess(payload))
    } catch (err) {
      const message =
        (err.response && err.response.data && err.response.data.message) ||
        'ورود ناموفق بود'
      enqueueSnackbar(String(message), { variant: 'error' })
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className={classes.root}>
      <CssBaseline />
      <Container component="main" maxWidth="xs" disableGutters>
      <Paper className={classes.paper} elevation={0}>
        <Avatar className={classes.avatar}>
          <LockOutlinedIcon />
        </Avatar>
        <Typography component="h1" variant="h5" className={classes.title}>
          ورود به GoLedger
        </Typography>
        <Typography variant="body2" color="textSecondary" align="center" sx={{ mt: 1 }}>
          سیستم حسابداری و انبارداری
        </Typography>
        <form className={classes.form} onSubmit={handleSubmit} noValidate>
          <TextField
            variant="outlined"
            margin="normal"
            required
            fullWidth
            id="username"
            label="نام کاربری"
            name="username"
            autoComplete="username"
            autoFocus
            value={username}
            onChange={(e) => setUsername(e.target.value)}
          />
          <TextField
            variant="outlined"
            margin="normal"
            required
            fullWidth
            name="password"
            label="رمز عبور"
            type="password"
            id="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          <Button
            type="submit"
            fullWidth
            variant="contained"
            color="primary"
            className={classes.submit}
            disabled={loading}
          >
            {loading ? 'در حال ورود...' : 'ورود'}
          </Button>
        </form>
        <Box mt={2}>
          <Typography variant="body2" color="textSecondary" align="center">
            iman / iman123
          </Typography>
        </Box>
      </Paper>
      </Container>
    </div>
  )
}
