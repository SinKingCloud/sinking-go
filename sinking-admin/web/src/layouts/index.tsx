import React, {useEffect, useLayoutEffect} from "react";
import {history, useLocation, useModel, useSelectedRoutes} from "umi";
import {ConfigProvider, Spin} from "antd";
import {getCurrentPath, historyPush} from "@/utils/route";
import {adminPath, userPath} from "../../config/routes";
import {Admin, Index, User} from "@/layouts/components";
import {getHeaders} from "@/utils/auth";
import request from "@/utils/request";
import defaultSettings from "../../config/defaultSettings";
import {setIconfontUrl, Theme, useTheme} from "sinking-antd";
import {createStyles} from "antd-style";
import zhCN from 'antd/locale/zh_CN';

/**
 * 中间件
 * @param ctx context
 * @param next 执行函数
 */
const check = async (ctx: any, next: any) => {
    ctx.req.options.headers = {...ctx.req.options.headers, ...getHeaders()};
    await next();
    const path = getCurrentPath((history as any)?.location?.pathname || "/")?.substring(1);
    if (path == userPath || path == adminPath) {
        if ((ctx.res?.code == 403)) {
            historyPush(path == userPath ? "user.login" : "admin.login");//登陆页面
            return
        }
        if (ctx.res?.code == 401) {
            historyPush("notAllowed");
            return
        }
    }
}
request.use(check);

/**
 * 样式信息
 */
const useStyles = createStyles((): any => {
    return {
        load: {
            width: "100%",
            display: "flex",
            justifyContent: "center",
            alignItems: "center",
            height: "80vh",
        },
    };
});

const ProLayout = () => {
    const {styles: {load}} = useStyles();
    const theme = useTheme();
    const web = useModel("web");
    const location = useLocation();
    const routes = useSelectedRoutes();
    const currentRoute = routes?.at(-1)?.route as API.Route;
    const systemPath = getCurrentPath(location?.pathname)?.substring(1);
    const isLoginPage = location?.pathname?.startsWith("/" + systemPath + "/login");
    const ui = systemPath == adminPath ? web?.info?.ui?.admin : web?.info?.ui?.user;
    const siteTitle = web?.info?.title || defaultSettings.title;
    const title = currentRoute?.title ? `${currentRoute.title} - ${siteTitle}` : siteTitle;

    useLayoutEffect(() => {
        document.title = title;
    }, [title]);

    // 初始化 iconfont 地址
    useEffect(() => {
        if (defaultSettings?.iconfontUrl) {
            setIconfontUrl(defaultSettings.iconfontUrl);
        }
    }, []);

    // 初始化主题
    useLayoutEffect(() => {
        if (ui) {
            if (ui.color) {
                theme?.setColor(ui.color);
            }
            if (typeof ui.radius === "number" && ui.radius >= 0) {
                theme?.setRadius(ui.radius <= 15 ? ui.radius : 0);
            }
            if (ui.compact) {
                theme?.setCompactTheme();
            } else {
                theme?.setDefaultTheme();
            }
        }
    }, [ui]);

    if (!web?.info || !ui) {
        return <Spin spinning={true} size="large" className={load}/>;
    }
    if (!isLoginPage && systemPath == userPath) {
        return <User/>
    }
    if (!isLoginPage && systemPath == adminPath) {
        return <Admin/>
    }
    return <Index/>;
}

export default () => {
    return (
        <ConfigProvider locale={zhCN}>
            <Theme>
                <ProLayout/>
            </Theme>
        </ConfigProvider>
    );
}
