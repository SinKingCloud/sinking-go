import 'umi/typings';

declare namespace API {
    type Route = {
        name?: string;
        title?: string;
        auth?: boolean;
        hideBreadCrumb?: boolean;
    }

    /**
     * 快捷请求结构
     */
    type RequestParams = {
        body?: any,
        onSuccess?: (res) => void,
        onFail?: (res) => void,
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
     * 用户信息
     */
    type UserInfo = {
        account?: any;
        login_ip?: string;
        login_time?: string;
    }
    type Ui = {
        watermark?: boolean;
        layout?: string;
        theme?: string;
        color?: string;
        compact?: boolean;
        radius: number;
    }
    /**
     * 网站信息
     */
    type WebInfo = {
        name?: string;
        logo?: string;
        contact?: string;
        title?: string;
        keywords?: string;
        describe?: string;
        url?: string;
        ui?: Ui,
    }
}

