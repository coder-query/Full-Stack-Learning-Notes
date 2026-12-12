/*
  1. Bind the input/select to the states
  2. Change the circle styles based on the states

  tips: circle size and rotate style:
  height: 0px,
  width: 0px,
  lineHeight: 0px,
  transform: `rotate(0deg)`,
*/

// 数字输入兜底：非法输入返回 0，并把结果限制在 [min, max] 区间内
function clampNum(value, min, max) {
  const num = Number(value); // 空字符串会被 Number() 转成 0
  if (Number.isNaN(num)) return 0;
  return Math.min(Math.max(num, min), max);
}

function MyApp() {
  const [isPurple, setIsPurple] = React.useState(false);
  const [textColor, setTextColor] = React.useState("");
  const [circleSize, setCircleSize] = React.useState(150);
  const [circleRotate, setCircleRotate] = React.useState(0);

  // 用数组 + filter 组装类名，避免出现多余空格
  // 注意：style.css 里定义的是 .purple（不是 .bg-purple），否则勾选后不会变紫
  const circleClassName = ["circle", isPurple && "purple", textColor]
    .filter(Boolean)
    .join(" ");

  return (
    <main>
      <label>
        Purple
        <input
          type="checkbox"
          checked={isPurple}
          onChange={() => setIsPurple((prev) => !prev)}
        />
      </label>

      <label>
        text color
        <select
          value={textColor}
          onChange={(e) => setTextColor(e.target.value)}
        >
          {/* 受控 select 由 value 决定选中项，option 上写 selected 会触发 React 警告 */}
          <option value="">White</option>
          <option value="text-black">Black</option>
          <option value="text-orange">Orange</option>
        </select>
      </label>

      <label>
        Circle Size
        <input
          type="number"
          min="0"
          max="500"
          value={circleSize}
          onChange={(e) => setCircleSize(clampNum(e.target.value, 0, 500))}
        />
      </label>

      <label>
        Circle Rotate
        <input
          type="number"
          min="-360"
          max="360"
          value={circleRotate}
          onChange={(e) => setCircleRotate(clampNum(e.target.value, -360, 360))}
        />
      </label>

      <div
        className={circleClassName}
        style={{
          height: `${circleSize}px`,
          width: `${circleSize}px`,
          lineHeight: `${circleSize}px`,
          transform: `rotate(${circleRotate}deg)`,
        }}
      >
        Hi!
      </div>
    </main>
  );
}

const appEl = document.querySelector("#app");
const root = ReactDOM.createRoot(appEl);

root.render(<MyApp />);
