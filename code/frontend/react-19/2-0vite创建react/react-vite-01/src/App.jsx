import { useState } from "react";
function App() {
  const [message, setMessage] = useState("Hello, React 19!");
  return (
    <div className="App">
      <h1>{message}</h1>
      <input
        style={{ width: "300px", height: "30px", fontSize: "20px" }}
        type="text"
        onChange={(event) => {
          setMessage(event.target.value);
        }}
      />
      <br
        style={{
          margin: "10px",
        }}
      />
      <header className="App-header">
        <p>
          Edit <code>src/App.jsx</code> and save to reload.
        </p>
      </header>
    </div>
  );
}

export default App;
