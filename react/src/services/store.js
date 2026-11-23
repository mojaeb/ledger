import { applyMiddleware, combineReducers, createStore } from 'redux'
import logger from 'redux-logger'
import { composeWithDevTools } from '@redux-devtools/extension'
import user from './reducers/user.reducer'
import setting from './reducers/setting.reducer'
import view, { initialState as viewInitialState } from './reducers/view.reducer'
import { loadStorage, saveStorage } from './save.storage'
import forms from './reducers/forms.reducer'
import datas from './reducers/datas.reducer'
import events from './reducers/events.reducer'
import JournalReducer from './reducers/journal.reducer'
import ReportsReducer from './reducers/reports.reducer'
import thunk from 'redux-thunk'
import jwtReducer from './reducers/jwt.reducer'

const reducer = combineReducers({
  oidc: jwtReducer,
  view,
  user,
  setting,
  forms,
  datas,
  events,
  journal: JournalReducer,
  reports: ReportsReducer,
})

const preloadedState = {
  view: loadStorage('view') || viewInitialState,
  setting: loadStorage('setting') || {},
}

const store = createStore(
  reducer,
  preloadedState,
  composeWithDevTools(applyMiddleware(logger, thunk)),
)

store.subscribe(() => {
  saveStorage(store.getState().view, 'view')
  saveStorage(store.getState().setting, 'setting')
})

export default store
