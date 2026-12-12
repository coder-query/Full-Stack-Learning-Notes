// 注意：浏览器环境通过 index.html 的 <script> 已全局注入 React/ReactDOM，
// 不能写 import/export（浏览器无 require，babel-standalone 会把 import 编译成 require 导致报错）

function App() {
  const [username, setUsername] = React.useState("");
  const [password, setPassword] = React.useState("");

  function handleSubmit(event) {
    event.preventDefault();
    alert(`Username: ${username}, Password: ${password}`);
    // setUsername("");
    // setPassword("");
  }

  return (
    <>
      <h2>Login Form</h2>
      <form onSubmit={handleSubmit}>
        <input
          className={username && username.length <= 3 ? "input-red-error" : ""}
          type="text"
          placeholder="请输入用户名~"
          value={username}
          onChange={(event) => {
            setUsername(event.target.value);
          }}
        />
        <br />
        <input
          className={password && password.length <= 6 ? "input-red-error" : ""}
          type="password"
          placeholder="请输入密码~"
          value={password}
          onChange={(event) => {
            setPassword(event.target.value);
          }}
        />
        <br />
        <button>Login</button>
      </form>
    </>
  );
}

// 创建根节点并渲染应用
ReactDOM.createRoot(document.getElementById("root")).render(<App />);
