import React from "react";
import UserNameInput from "./components/UserNameInputComponents";
import PasswordInput from "./components/PasswordInputComponents";

function App() {
  const [username, setUsername] = React.useState("");
  const [password, setPassword] = React.useState("");

  const usernameClass =
    username.length <= 2 && username.length > 0 ? "input-error" : "";
  const passwordClass =
    password.length <= 2 && password.length > 0 ? "input-error" : "";

  function handleSubmit(event) {
    event.preventDefault();

    if (username.length < 0 || password.length < 0) {
      alert("Invalid username or password");
      return;
    }

    if (username != "admin" && password != "admin123") {
      alert("账号密码错误");
      return;
    }
    alert(`Username: ${username} Password: ${password}`);
    setUsername("");
    setPassword("");
  }

  return (
    <main>
      <h2>Login Form</h2>

      <form onSubmit={handleSubmit}>
        <UserNameInput
          username={username}
          usernameClass={usernameClass}
          setUsername={setUsername}
        ></UserNameInput>
        <br />
        <PasswordInput
          password={password}
          passwordClass={passwordClass}
          setPassword={setPassword}
        ></PasswordInput>
        <br />
        <button type="submit">Login</button>
      </form>
    </main>
  );
}

export default App;
