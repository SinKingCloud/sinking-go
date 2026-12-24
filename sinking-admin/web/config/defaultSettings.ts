/**
 * 默认配置
 */
export default ({
    title: "云上豁者", // 网站标题
    name: "豁者云网络", // 网站名称
    contact: "sinkingcloud@qq.com", // 联系方式
    gateway: process.env.NODE_ENV === "development" ? "http://127.0.0.1:1000" : "", // API 地址
    version: "1.0", // 版本号
    basePath: '/', // 基础路径
    favicons: '/favicon.ico', // 网站图标
    color: "rgb(0, 83, 251)", // 主题颜色
    radius: 0, // 圆角大小
    iconfontUrl: "", // 可选，扩展业务图标时填写 Iconfont 脚本地址或地址数组
});