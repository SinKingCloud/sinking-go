import {API} from "@/../typings";
import {get, post} from "@/utils/request";

/*****  获取网站用户信息  *****/
export async function getAccountInfo(params: API.RequestParams = {}) {
    return get("/admin/person/info", params?.body, params?.onSuccess, params?.onFail, params?.onFinally);
}

/*****  更新密码信息  *****/
export async function updatePassword(params: API.RequestParams = {}) {
    return post("/admin/person/password", params?.body, params?.onSuccess, params?.onFail, params?.onFinally);
}

/*****  查询或清理操作日志  *****/
export async function getLog(params: API.RequestParams = {}) {
    const request = params?.body?.action === "clear" ? post : get;
    return request("/admin/person/log", params?.body, params?.onSuccess, params?.onFail, params?.onFinally);
}
