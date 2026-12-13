function AppInput(props) {
  const { inputType, inputValue, inputClassName, inputSetValue } = props;
  return (
    <input
      type={inputType}
      value={inputValue}
      className={inputClassName}
      onChange={(event) => inputSetValue(event.target.value)}
    />
  );
}

export default AppInput;
