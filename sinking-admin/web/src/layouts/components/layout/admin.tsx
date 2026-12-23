import React, {useCallback, useEffect, useMemo, useState} from "react";
import {history, Outlet, useLocation, useModel, useSelectedRoutes} from "umi";
import {
    clearRouteCache,
    getFirstMenuWithoutChildren,
    getFullPathByName,
    getMenuItems,
    getParentList,
    historyPush
} from "@/utils/route";
import {createStyles} from 'antd-style';
import Settings from "@/../config/defaultSettings";
import defaultSettings from "@/../config/defaultSettings";
import {admin as adminRoutes, adminPath} from "@/../config/routes";
import {Icon, Layout, useTheme} from "sinking-antd";
import {getPath} from "@/utils/assets";
import {App, Avatar, Col, Popover, Row, Tooltip} from "antd";
import {logout} from "@/service/common/login";
import {deleteHeader} from "@/utils/auth";
import {getMenus} from "@/service/admin/page";
import {AdminPageCode} from "@/utils/permission";


/**
 * 样式
 */
const useRightTopStyles = createStyles(({css, token, isDarkMode}: any): any => {
    return {
        img: {
            marginBottom: "5px",
        },
        nickname: {
            marginLeft: "3px",
            fontSize: "13px",
            color: isDarkMode ? token.colorTextSecondary : "rgb(150,150,150)",
            fontWeight: "bold",
        },
        bottomIconDark: {
            color: isDarkMode ? token.colorTextSecondary : "rgb(150,150,150)",
        },
        pop: css`
            margin-left: 10px;
            margin-right: 20px;
            display: initial;
            padding: 11px 5px;
            border-radius: 10px;
            transition: background-color 0.3s ease;
            cursor: pointer;

            .anticon {
                margin-left: 2px;
                font-size: 10px;
            }
        `,
        box: css`
            &.ant-popover {
                filter: none !important;
            }

            .ant-popover-container {
                padding: 0 !important;
                box-shadow: 0 0 5px 0 rgba(0, 0, 0, 0.15) !important;
                width: 210px;
            }

            .ant-popover-arrow:before {
                background-color: ${token?.colorPrimary} !important;
            }
        `,
        content_top: css`
            height: 70px;
            width: 100%;
            background-color: ${token?.colorPrimary};
            overflow: hidden;
            background-image: url(data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAIgAAACGBAMAAAD0nt8RAAAAD1BMVEVHcEz///////////////8T4DEaAAAABXRSTlMADAYJA8T7L0gAAALASURBVGjezVpbcoMwDCS2DxBhDgC0BwhNDoDb3v9MfaQQMLb1cqfVVz6YjbS7ks2IptnFCOD7RhcDfIafVRgGvqPVJ/IZmoLcD4YqFbuAgAIkrCCKeqYaICsGnP8WxP0bkE05F71hK4EoWvC0YHh9EwN0v93Fr9frs3aefP/PjdA9Pfo3F8xuxRk74LlaTBpLaPOATaRA0A+lBPAB6rBUNy2KVXwmDOF8YwSs3g1Ij8zYVgPi0PYjlGOppJVATmi9BgcZUJDH1PKokzIamwdGVkGDPGEeB2S+jU9lT2/4KFASip4edxgtfpxDidJiIpvmOsoTYfQEI8UPmR3GOFJuOLHGe0o97YYT8fYKNE4jSnYP7mUpH2x292SW0vKtIyQlNAeM4pEzpTQ0E3BAXOpJA4mYqZTcCx+BCRKOOg5JDE+m5AskjVECcfGzJoNRsokFanRkSgpxJlNSiAudEgmIoYPM+AVWAzKQMTzlzUAOwqCkq0FJV8FqBa9NFWzCsBrt2BLbhEEJ1KDE16DE16Ckq0FJV4GSrNc4lGS9xqEk6zUOJVmvcSgB/UAq2GSqAWJq2IQxpQsgpsZcY4h89Jpbf0xSr5kngBeuaSOv3f/9xuQ2LUnP4tanFWlZqfiMID1nHnQZry/Kv/FB3PF9giTz9foyju/vc6Spl7TQHW5IqDaAPBphKhn/hBogbqoAwpv7WRNKue2kkzI/ZoSpzPIjtTWZ1+03BkgfzRPJKdQupmjlo98v1hoVp9AyiGbFKdRSN0Wy1x56C6FLJKsuhiYzYZtleL0iu2zQtoROXQwqM3nlMmmLQWRm7BkHfSJ5mXkL6aAuJiszd5FsBc1Lkpm/ATbqYpIyS1bRcSo35U5dseLfT0rpXt3qE6GtUTjcKj4SWFNRfcPh9Kvs9bLRN7qY1B+k/HCrTeSL24saozF4MR+gwScpYNNOxQAAAABJRU5ErkJggg==);
            background-repeat: no-repeat;
            background-position: right;
            border-top-left-radius: ${token?.borderRadius}px;
            border-top-right-radius: ${token?.borderRadius}px;
            line-height: 70px;
        `,
        ava: {
            height: "40px",
            width: "40px",
            marginLeft: "10px",
        },
        top_text: {
            color: "#fff",
            fontSize: "12px",
            letterSpacing: "1px",
            lineHeight: "100%",
            marginLeft: "8px",
            width: "auto"
        },
        userName: {
            fontSize: "13px",
            marginTop: "18px",
            marginBottom: "10px",
        },
        menuItemLabel: {
            display: "flex",
        },
        menuItemLeadIcon: {
            fontSize: "11px",
        },
        menu: {
            listStyle: "none",
            padding: 0,
            margin: 0,
            userSelect: "none",
            "li:last-of-type": {
                borderTop: "0.5px solid rgba(189, 189, 189, 0.2)",
                borderRadius: "0px 0px " + token.borderRadius + "px " + token.borderRadius + "px",
                height: "45px",
                lineHeight: "45px",
            }
        },
        menuItem: {
            cursor: "pointer",
            letterSpacing: "1px",
            height: "40px",
            lineHeight: "40px",
            fontSize: "12px",
            padding: "0px 15px",
            transition: "background-color 0.3s ease",
            color: isDarkMode ? token.colorTextSecondary : "rgba(0,0,0,0.65)",
            display: "flex",
            justifyContent: "space-between",
            ":hover": {
                backgroundColor: "rgba(0, 0, 0, 0.03)",
            },
            ".anticon": {
                fontSize: "11px",
            },
            "div>.anticon": {
                fontSize: "12.5px",
                marginRight: "7px"
            }
        },
        icon: {
            fontSize: "17px",
            padding: "7px",
            marginRight: "5px",
            cursor: "pointer",
            borderRadius: "5px",
            transition: "background-color 0.3s ease",
            ":hover": {
                backgroundColor: "rgba(0, 0, 0, 0.1)",
            },
            color: isDarkMode ? token.colorTextSecondary : "rgb(150,150,150)"

        },
    };
});


/**
 * 右侧部分组件
 * @constructor
 */
const RightTop: React.FC = () => {
    /**
     * 全局数据
     */
    const user = useModel("user");//用户信息
    const web = useModel("web");//站点信息
    const theme = useTheme();//主题信息
    const {message, modal} = App.useApp();
    const {
        styles: {
            img,
            nickname,
            bottomIconDark,
            pop,
            content_top,
            ava,
            top_text,
            userName,
            box,
            menu,
            menuItem,
            icon,
            menuItemLabel,
            menuItemLeadIcon
        }
    } = useRightTopStyles();

    /**
     * 退出登录
     */
    const outLogin = async () => {
        message?.loading({content: '正在退出登录', duration: 600000, key: "outLogin"});
        await logout({
            body: {
                is_admin: true,
            },
            onSuccess: (r) => {
                message?.success(r?.message || "退出登录成功")
                deleteHeader()
                user?.setSystem(undefined);
                message?.destroy("outLogin")
                historyPush("/");
            },
            onFail: (r) => {
                message?.error(r?.message || "退出登录失败")
            }
        })
    }

    /**
     * 退出登录确认
     */
    const confirmOutLogin = () => {
        modal.confirm({
            title: "退出登录",
            content: "确定退出当前账号吗？",
            okText: "确 定",
            okButtonProps: {danger: true, type: "default"},
            cancelText: "取 消",
            mask: {
                closable: true,
            },
            onOk: outLogin,
        } as any);
    }

    return <>
        <Tooltip title={theme?.getModeName(theme?.mode as any)}>
            <Icon type={theme?.isDarkMode() ? 'icon-dark' : (theme?.isAutoMode() ? 'icon-auto' : 'icon-light')}
                  className={icon}
                  onClick={() => {
                      theme?.toggle?.();
                  }}/>
        </Tooltip>
        <Popover rootClassName={box} autoAdjustOverflow={false}
                 placement="bottomRight"
                 content={<>
                     <Row className={content_top}>
                         <Col span={6}><Avatar className={ava} src={user?.system?.avatar} alt={user?.system?.nick_name}>
                             {(user?.system?.nick_name || "未设置")}
                         </Avatar></Col>
                         <Col span={16} className={top_text}>
                             <div className={userName}>{user?.system?.nick_name || "未设置"}</div>
                             <div>{(user?.system?.phone || user?.system?.email || user?.system?.account)?.toString() || "未绑定"}</div>
                         </Col>
                     </Row>
                     <ul className={menu}>
                         <li className={menuItem} onClick={() => historyPush("admin.person.info")}>
                             <div className={menuItemLabel}><Icon type="SettingOutlined" className={menuItemLeadIcon}/>账户管理
                             </div>
                             <Icon type="RightOutlined"/>
                         </li>
                         <li className={menuItem} onClick={() => historyPush("admin.person.session")}>
                             <div className={menuItemLabel}><Icon type="DeploymentUnitOutlined"
                                                                  className={menuItemLeadIcon}/>会话管理
                             </div>
                             <Icon type="RightOutlined"/>
                         </li>
                         <li className={menuItem} onClick={() => historyPush("admin.person.log")}>
                             <div className={menuItemLabel}><Icon type="FileTextOutlined"
                                                                  className={menuItemLeadIcon}/>操作日志
                             </div>
                             <Icon type="RightOutlined"/>
                         </li>
                         <li className={menuItem} onClick={confirmOutLogin}>
                             <div className={menuItemLabel}><Icon type="LogoutOutlined" className={menuItemLeadIcon}/>退出登录
                             </div>
                             <Icon type="RightOutlined"/>
                         </li>
                     </ul>
                 </>}>
            <div className={pop}>
                <Avatar className={img} src={user?.system?.avatar} alt={user?.system?.nick_name}>
                    {(user?.system?.nick_name || "未设置")}
                </Avatar>
                <span className={nickname}>{user?.system?.nick_name || "未设置"}</span>
                <Icon className={web?.info?.ui?.admin?.theme == "dark" ? bottomIconDark : ""} type="DownOutlined"/>
            </div>
        </Popover>
    </>
}


/**
 * 样式信息
 */
const useSKLayoutStyles = createStyles(({token}): any => {
    return {
        color: {
            color: token?.colorPrimary
        },
        menuColor: {
            ">.ant-menu-item>.ant-menu-item-icon,>.ant-menu-submenu>.ant-menu-submenu-title>.ant-menu-item-icon": {
                color: token?.colorPrimaryHover + " !important",
            },
        },
        collapsedImg: {
            width: "35px",
        },
        collapsedLogo: {
            fontSize: "27px",
        },
        unCollapsed: {
            overflow: "hidden",
            position: "absolute",
            display: "inline-flex",
            ">span": {
                fontSize: "27px",
            },
            ">img": {
                width: "35px",
                float: "left"
            },
            ">div": {
                fontSize: "25px",
                marginLeft: "5px",
                fontWeight: "bolder",
                float: "left",
                lineHeight: "35px",
                whiteSpace: "nowrap",
            }
        },
    };
});

/**
 * 后台系统
 */
const SKLayout: React.FC = () => {
    /**
     * 全局信息
     */
    const user = useModel("user");
    const web = useModel("web");
    const location = useLocation();
    const match = useSelectedRoutes();
    const [loading, setLoading] = useState(true);
    const {styles: {color, menuColor, collapsedImg, unCollapsed, collapsedLogo}} = useSKLayoutStyles();
    const currentRoute = match?.at(-1)?.route as API.Route;
    const routeName = currentRoute?.name || "";
    const siteName = web?.info?.name;
    const siteLogo = web?.info?.logo;
    const themeColor = web?.info?.ui?.admin?.color || defaultSettings?.color;
    const watermark = Boolean(web?.info?.ui?.admin?.watermark);
    const year = new Date().getFullYear();
    const onNavigate = useCallback((path: string) => history.push(path), []);
    const waterMark = useMemo(() => watermark ? [user?.system?.nick_name, user?.system?.email] : "", [watermark, user?.system?.nick_name, user?.system?.email]);
    const headerRight = useMemo(() => <RightTop/>, []);
    const footer = useMemo(() => <>©{year} All Right Revered {siteName || Settings?.title}</>, [year, siteName]);
    const renderCollapsedLogo = useCallback(() => siteLogo ? <img
        src={siteLogo || getPath("logo.svg")} alt={siteName} className={collapsedImg}/> :
        <Icon type="icon-logo" style={{color: themeColor}} className={collapsedLogo}/>, [siteLogo, siteName, themeColor, collapsedImg, collapsedLogo]);
    const renderUnCollapsedLogo = useCallback(() => <div className={unCollapsed}>
        {siteLogo ? <img src={siteLogo || getPath("logo.svg")} alt={siteName || Settings?.title}/> :
            <Icon type="icon-logo" style={{color: themeColor}}/>}
        <div style={{color: themeColor}}>{siteName || Settings?.title}</div>
    </div>, [siteLogo, siteName, themeColor, unCollapsed]);
    const siteUrl = web?.info?.url;
    const menuBottomBtnIcon = useMemo(() => <Icon type="icon-computer" className={color}/>, [color]);
    const menuBottomBtnText = useMemo(() => <>&nbsp;&nbsp;系统前台</>, []);
    const onMenuBottomBtnClick = useCallback(() => {
        if (siteUrl) window.open(siteUrl);
    }, [siteUrl]);


    /**
     * 菜单数据
     */
    const [adminMenus, setAdminMenus] = useState<any[]>([]);
    const adminRouteMap = useMemo(() => {
        const map = new Map<string, any>();
        const fillRouteMap = (routes: any[]) => {
            routes?.forEach((item: any) => {
                if (item?.name) {
                    map.set(item.name, item);
                }
                if (item?.routes && item?.routes?.length > 0) {
                    fillRouteMap(item.routes);
                }
            });
        };
        fillRouteMap(adminRoutes || []);
        return map;
    }, []);
    const adminIndexMenu = useMemo(() => {
        const routeItem = adminRoutes?.[0] || {};
        return {
            path: getFullPathByName(routeItem?.name),
            title: routeItem?.title,
            name: routeItem?.name,
            icon: routeItem?.icon,
            component: routeItem?.component,
        };
    }, []);
    const visibleAdminMenus = useMemo(() => [
        adminIndexMenu,
        ...adminMenus.filter((item: any) => item?.name !== adminIndexMenu?.name),
    ], [adminIndexMenu, adminMenus]);
    const currentMenus = useMemo(() => getMenuItems(visibleAdminMenus, '/' + adminPath, true), [visibleAdminMenus]);
    const currentMenusWithHidden = useMemo(() => getMenuItems(visibleAdminMenus, '/' + adminPath, false), [visibleAdminMenus]);
    const localMenusWithHidden = useMemo(() => getMenuItems(adminRoutes, '/' + adminPath, false), []);
    const transformAdminMenus = (menus: any[]): any[] => {
        if (!Array.isArray(menus) || menus.length <= 0) {
            return [];
        }
        return menus.reduce((list: any[], item: any) => {
            if (!item?.code) {
                return list;
            }
            const routeItem = adminRouteMap.get(item?.code);
            const current: any = {
                path: routeItem?.name ? getFullPathByName(routeItem?.name) : item?.code,
                title: item?.name || routeItem?.title || item?.code,
                name: item?.code,
                icon: item?.icon || routeItem?.icon,
            };
            if (item?.type == 0) {
                current.routes = transformAdminMenus(item?.children || []);
            } else if (routeItem?.component) {
                current.component = routeItem.component;
            }
            list.push(current);
            return list;
        }, []);
    };

    /**
     * 计算面包屑数据
     */
    const breadCrumbItems = useMemo(() => {
        if (!location?.pathname) return [];
        const menuItems = getParentList(currentMenusWithHidden, routeName, "admin-remote");
        const items = menuItems.length > 0 ? menuItems : getParentList(localMenusWithHidden, routeName, "admin-local");
        const temp = [{
            title: "首页",
            onClick: () => {
                historyPush(getFirstMenuWithoutChildren(currentMenus)?.name || AdminPageCode.INDEX);
            },
        }];
        const handleItemClick = (x: any) => {
            if (x?.children && x?.children?.length > 0) {
                historyPush(getFirstMenuWithoutChildren(x?.children)?.name || AdminPageCode.INDEX);
            } else {
                historyPush(x?.name || AdminPageCode.INDEX);
            }
        };
        items.forEach((x) => {
            temp.push({
                title: x?.label,
                onClick: () => handleItemClick(x),
            });
        });
        return temp;
    }, [currentMenus, currentMenusWithHidden, localMenusWithHidden, location?.pathname, routeName]);

    /**
     * 初始化数据
     */
    useEffect(() => {
        setLoading(true);
        clearRouteCache();
        user?.refreshSystemUser(async (data: any) => {
            if (!data) {
                historyPush("admin.login");
                return;
            }
            await getMenus({
                onSuccess: (res) => {
                    setAdminMenus(transformAdminMenus(res?.data || []));
                },
                onFinally: () => {
                    setLoading(false);
                }
            })
        });
    }, []);

    return (
        <Layout loading={loading || !user?.system}
                pathname={location?.pathname}
                matchedRoutes={match || []}
                onNavigate={onNavigate}
                breadCrumbItems={breadCrumbItems}
                hideBreadCrumb={currentRoute?.hideBreadCrumb}
                waterMark={waterMark}
                menus={currentMenus}
                menuClassNames={menuColor}
                layout={web?.info?.ui?.admin?.layout != "left" ? "horizontal" : "inline"}
                flowLayout={web?.info?.ui?.admin?.layout != "left"}
                menuTheme={web?.info?.ui?.admin?.theme == "dark" ? "dark" : "light"}
                footer={footer}
                menuBottomBtnIcon={menuBottomBtnIcon}
                menuBottomBtnText={menuBottomBtnText}
                onMenuBottomBtnClick={onMenuBottomBtnClick}
                headerHidden={false}
                headerFixed={false}
                headerRight={headerRight}
                menuCollapsedWidth={60}
                menuUnCollapsedWidth={210}
                collapsedLogo={renderCollapsedLogo}
                unCollapsedLogo={renderUnCollapsedLogo}>
            <Outlet/>
        </Layout>
    );
}


export default SKLayout;
