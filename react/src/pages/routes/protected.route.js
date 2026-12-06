import React from 'react'
import { Redirect, Route, useLocation } from 'react-router-dom'
import { connect } from 'react-redux'
import { Alert, CircularProgress, Stack } from '@mui/material'
import { useTranslation } from 'react-i18next'
import { canAccessPhase1Route } from '../../utils/phase1Access'

function ProtectedRoute(props) {
  const { user, component: ComponentRender, book, tenant, requireTenant = true, phase1Policies, phase1PolicyError, permissionRoute, ...rest } = props
  const location = useLocation()
  const { t } = useTranslation()

  if (!user || user.expired) {
    return (
      <Route
        {...rest}
        render={() => (
          <Redirect
            to={{
              pathname: '/login',
              state: { from: location },
            }}
          />
        )}
      />
    )
  }

  if (requireTenant && ((tenant && !tenant.id) || (tenant && !tenant.zoneAddress))) {
    return (
      <Route
        {...rest}
        render={() => (
          <Redirect
            to={{
              pathname: '/businesses',
              state: { from: location },
            }}
          />
        )}
      />
    )
  }

  if (requireTenant && (!book || !book.id) && location.pathname !== '/books') {
    return (
      <Route
        {...rest}
        render={() => (
          <Redirect
            to={{
              pathname: '/books',
              state: { from: location },
            }}
          />
        )}
      />
    )
  }

  if (permissionRoute) {
    if (phase1PolicyError) {
      return <Route {...rest} render={() => <Alert severity="error">{t('phase1-access.load-error')}</Alert>} />
    }
    if (phase1Policies === null) {
      return <Route {...rest} render={() => <Stack alignItems="center" sx={{ p: 4 }}><CircularProgress /></Stack>} />
    }
    if (!canAccessPhase1Route(permissionRoute, phase1Policies)) {
      return <Route {...rest} render={() => <Alert severity="warning">{t('phase1-access.denied')}</Alert>} />
    }
  }

  return (
    <Route
      {...rest}
      render={(routeProps) => {
        return <ComponentRender {...routeProps} />
      }}
    />
  )
}

function mapStateToProps(state) {
  return {
    book: state.view.selectedBook,
    business: state.view.business,
    tenant: state.view.tenant,
    user: state.oidc.user,
    isLoading: state.oidc.isLoadingUser,
  }
}

function mapDispatchToProps(dispatch) {
  return {
    dispatch,
  }
}

export default connect(
  mapStateToProps,
  mapDispatchToProps,
)(ProtectedRoute)
