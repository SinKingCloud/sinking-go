import 'umi/typings';

declare global {
namespace API {
    type Route = {
        name?: string;
        title?: string;
        hideBreadCrumb?: boolean;
    };

    /**
     * 快捷请求结构
     */
    type RequestParams = {
        body?: any,
        onSuccess?: (res: Response) => void,
        onFail?: (res: Response) => void,
        onFinally?: () => void
    }

    /**
     * 通用响应
     */
    type Response = {
        code?: number;
        message?: string;
        data?: any;
        request_id?: string;
    }
    /**
     * 网站用户信息
     */
    type WebUser = {
        id?: number;
        avatar?: string;
        nick_name?: string;
        account?: string;
        phone?: string;
        email?: string;
        real_auth?: boolean;
        password?: boolean;
        session?: Session;
    }

    /**
     * 用户信息
     */
    type SystemUser = {
        id?: number;
        avatar?: string;
        nick_name?: string;
        account?: string;
        phone?: string;
        email?: string;
        password?: boolean;
        session?: Session;
    }

    /**
     * 会话信息
     */
    type Session = {
        device?: string;
        ip?: string;
        location?: string;
        login_time?: string;
        expire_time?: string;
    }

    /**
     * 网站信息
     */
    type WebInfo = {
        name?: string;
        title?: string;
        keywords?: string;
        icp?: string;
        police_beian?: string;
        describe?: string;
        contact?: string;
        url?: string;
        logo?: string;
        ui?: UiConfig,
    }

    type UiConfig = {
        user?: Ui;
        admin?: Ui;
    }

    /**
     * 界面信息
     */
    type Ui = {
        watermark?: boolean;
        layout?: string;
        theme?: string;
        color?: string;
        compact?: boolean;
        radius?: number;
    }
}
}

export {};
