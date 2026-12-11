function App() {
  const [inputText, setInputText] = React.useState("");
  function handleInputChange(event) {
    let changeText = event.target.value;
    setInputText(changeText);
    console.log(changeText);
  }
  return (
    <>
      <h1>Hello, world!</h1>
      input: <input type="text" onChange={handleInputChange} />
      <br />
      数据：{inputText}
    </>
  );
}

const root = ReactDOM.createRoot(document.getElementById("root"));
root.render(<App />);
