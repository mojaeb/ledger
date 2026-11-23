import React, { useEffect } from 'react'
import { Switch, Route } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useSelector } from 'react-redux'
import BooksPage from './pages/books.page'
import DashboardPage from './pages/dashboard.page'
import ProtectedRoute from './pages/routes/protected.route'
import LoginPage from './pages/login.page'
import mainPage from './pages/main.page'
import Toasts from './components/Toasts.component'
import BusinessesPage from './pages/businesses.page'
import SignOutPage from './components/signout.component'

export default function App() {
  const { i18n } = useTranslation()
  const lang = useSelector((state) => state.view?.settings?.lang || 'fa')

  useEffect(() => {
    i18n.changeLanguage(lang)
  }, [i18n, lang])

  return (
    <>
      <Switch>
        <Route path="/login" component={LoginPage} />
        <Route path="/signout" component={SignOutPage} />
        <ProtectedRoute path="/" exact component={mainPage} />
        <ProtectedRoute path="/panel/" component={DashboardPage} />
        <ProtectedRoute path="/books" component={BooksPage} />
        <ProtectedRoute path="/businesses" component={BusinessesPage} requireTenant={false} />
      </Switch>
      <Toasts />
    </>
  )
}
