import './setupMoment'
import React, { Suspense } from 'react'
import { createRoot } from 'react-dom/client'
import { Provider as ReduxProvider } from 'react-redux'
import { BrowserRouter } from 'react-router-dom'
import App from './App'
import CustomThemeProvider from './material/themeProvider.material'
import store from './services/store'
import './i18n'
import './sass/style.css'
import Loader from './components/Loader.component'
import MobileDeviceDetectView from './components/MobileDeviceDetectView'
import { MomentDatePickerProvider } from './material/momentDatePicker'
import SnackbarProvider from './material/SnackbarProvider'

const rootElement = document.getElementById('root')

class ErrorBoundary extends React.Component {
  constructor(props) {
    super(props)
    this.state = { error: null }
  }

  static getDerivedStateFromError(error) {
    return { error }
  }

  render() {
    if (this.state.error) {
      return (
        <div style={{ padding: 24, fontFamily: 'sans-serif', direction: 'rtl' }}>
          <h2>خطای runtime در فرانت</h2>
          <pre style={{ whiteSpace: 'pre-wrap' }}>{String(this.state.error)}</pre>
        </div>
      )
    }
    return this.props.children
  }
}

createRoot(rootElement).render(
  <MobileDeviceDetectView>
    <ReduxProvider store={store}>
      <BrowserRouter>
        <CustomThemeProvider>
          <SnackbarProvider>
            <MomentDatePickerProvider>
              <Suspense fallback={<Loader />}>
                <ErrorBoundary>
                  <App />
                </ErrorBoundary>
              </Suspense>
            </MomentDatePickerProvider>
          </SnackbarProvider>
        </CustomThemeProvider>
      </BrowserRouter>
    </ReduxProvider>
  </MobileDeviceDetectView>,
)
