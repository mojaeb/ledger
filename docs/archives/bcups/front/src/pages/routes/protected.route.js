import React from 'react'
import { Redirect, Route, useLocation } from 'react-router-dom'
import { connect } from 'react-redux'

function ProtectedRoute(props) {
  const { user, component: ComponentRender, book, tenant, requireTenant = true, ...rest } = props
  const location = useLocation()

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
