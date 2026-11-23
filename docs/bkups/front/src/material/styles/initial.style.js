import { makeStyles } from 'tss-react/mui'

const loginPage = {
  container: {
    marginTop: 40,
  },
  secontText: {
    width: 393,
    marginTop: 10,
    marginBottom: 30,
  },
}

const paperModal = makeStyles()(theme => ({
  paper: {
    width: 400,
    height: 300,
  },
  Grid1: {
    flexGrow: 1,
    padding: 10,
    // paddingLeft:50,
    // paddingRight:50,
    marginBottom: 25,
  },
  Grid2: { height: "100%" },
}))

const booksStyle = makeStyles()(theme => ({
  card: { display: "flex" },
  cover: { flexGrow: 3, flexDirection: "row" },
  fab: {
    position: "fixed",
    bottom: theme.spacing(3),
    right: theme.spacing(3),
  },
}))

const inputBookStyles = makeStyles()(theme => ({
  personButton: { marginRight: theme.spacing(2) },
  actionButtons: { color: "#542311" },
}))

const selectBookStyle = makeStyles()(theme => ({
  details: { display: "flex", flexDirection: "column" },
}))

export { loginPage, paperModal, inputBookStyles, booksStyle, selectBookStyle }
