const { log } = require('node:console');
const fsPromises = require('node:fs/promises')
const path = require('node:path')
// 1.使用promises异步读取文件
const readpromises1 = fsPromises.readFile(path.join(__dirname, '1.txt'), 'utf-8')
const readpromises2 = fsPromises.readFile(path.join(__dirname, '2.txt'), 'utf-8')
Promise.all([readpromises1, readpromises2])
    .then((results) => {
        console.log(results);
    })
    .catch((error) => {
        console.error(error);
    });


console.log('读取文件请求已发送，继续执行其他代码...');
