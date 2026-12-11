// console.log(window)

// 1.类似于window的全局对象
// console.log(global)


// 2.特殊的全局对象
// __dirname当前的文件所在的目录结构(重要)
console.log('__dirname:\t', __dirname)
// // __filename当前目录+文件名称
console.log('__filename:\t', __filename)


// // 3.模块化时具体学习(重要)
console.log('module:\t', module)
console.log('module.path:\t', module.path)
console.log('module.filename:\t', module.filename)

console.log('exports:\t', exports)
console.log('exports == module.exports:\t', exports === module.exports)

// console.log('require:\t', require)


// // 4.常见的全局对象(了解)
console.log('process:\t', process)
console.log('process.env:\t', process.env)
// console.log(process.argv)


// // 5.定时器方法
// // setTimeout(() => {
// //   console.log("setTimeout")
// // }, 2000);
// // setInterval(() => {
// //   console.log("setInterval")
// // }, 3000)

// // 额外补充: Immediate: 立即/立刻
// setImmediate(() => {
//   console.log("setImmediate")
// })

// // 额外执行函数
// process.nextTick(() => {
//   console.log("nextTick")
// })


// // 6.全局对象
console.log('global:\t', global)
console.log('globalThis:\t', globalThis)
console.log('global === globalThis:\t', global === globalThis)

