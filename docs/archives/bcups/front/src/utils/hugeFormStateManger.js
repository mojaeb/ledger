import React, { useEffect } from 'react'
import './styles.css'

let loading = false;
let pending = false;
const STATUSES = {
  still: 1,
  action: 3
};

export default function App() {
  const [text, setText] = React.useState("");
  const [loadingSubmitButton, setLoadingSubmitButton] = React.useState()
  const [status, setStatus] = React.useState(STATUSES.still);
  const change = (e) => {
    loading = true;
    setText(() => {
      loading = false;
      if (pending) {
        setStatus(STATUSES.action);
        setLoadingSubmitButton(false)
      }
      return e.target.value;
    });
  };

  const save = () => {
    console.log("text is ", text);
  };

  useEffect(() => {
    if (status === STATUSES.action) {
      setStatus(() => {
        return STATUSES.still;
      });
      save();
    }
  }, [status]);

  const submit = (event) => {
    event.preventDefault();
    if (loading) {
      setLoadingSubmitButton(true);
      pending = true;
    } else {
      save();
    }
  };
  return (
    <div className="App">
      <form onSubmit={submit}>
        <input onBlur={change} />
        <div>result is {text}</div>
        {loading ? "t" : "f"}
        <br />

        <button>save {loadingSubmitButton ? "loading ": ""}</button>
      </form>
    </div>
  );
}
