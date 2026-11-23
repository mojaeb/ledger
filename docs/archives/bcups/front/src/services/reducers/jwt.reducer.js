const STORAGE_KEY = 'ledger_jwt_user'

const isExpired = (user) => {
  if (!user) {
    return true
  }
  if (user.expired) {
    return true
  }
  if (user.expires_at) {
    return user.expires_at * 1000 <= Date.now()
  }
  return false
}

const loadUser = () => {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) {
      return null
    }
    const user = JSON.parse(raw)
    if (isExpired(user)) {
      localStorage.removeItem(STORAGE_KEY)
      return null
    }
    return user
  } catch {
    return null
  }
}

export const persistJwtUser = (user) => {
  if (!user) {
    localStorage.removeItem(STORAGE_KEY)
    return
  }
  localStorage.setItem(STORAGE_KEY, JSON.stringify(user))
}

const initialState = {
  user: loadUser(),
  isLoadingUser: false,
}

const jwtReducer = (state = initialState, action) => {
  switch (action.type) {
    case 'JWT_LOGIN_SUCCESS': {
      const user = action.user
      persistJwtUser(user)
      return { ...state, user, isLoadingUser: false }
    }
    case 'JWT_LOGOUT':
      persistJwtUser(null)
      return { ...state, user: null, isLoadingUser: false }
    default:
      return state
  }
}

export const loginSuccess = (payload) => {
  const expiresAt = payload.expires_at || Math.floor(Date.now() / 1000) + (payload.expires_in || 86400)
  return {
    type: 'JWT_LOGIN_SUCCESS',
    user: {
      access_token: payload.access_token,
      token_type: payload.token_type || 'Bearer',
      expires_at: expiresAt,
      expired: false,
      profile: {
        name: payload.username,
        preferred_username: payload.username,
        display_name: payload.display_name,
        role: payload.role,
      },
    },
  }
}

export const logout = () => ({ type: 'JWT_LOGOUT' })

export default jwtReducer
