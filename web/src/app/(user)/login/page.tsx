"use client";

import { LockOutlined, UserOutlined } from "@ant-design/icons";
import { App, Button, Form, Input, Segmented, Space } from "antd";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useEffect, useState } from "react";

import { fetchCurrentUser } from "@/services/api/auth";
import { useConfigStore } from "@/stores/use-config-store";
import { useUserStore } from "@/stores/use-user-store";

// 账号注册统一在 new-api 完成，这里只做指引。
// 优先用后端下发的 SIGNUP_URL（改 env 重启即生效），其次构建期变量，最后默认值。
const SIGNUP_URL_FALLBACK =
    process.env.NEXT_PUBLIC_SIGNUP_URL || "https://aiapi.leefun.top/sign-up";

type LoginFormValues = {
    username: string;
    password: string;
    confirmPassword?: string;
};

// 仅放行站内相对路径，拦截开放重定向。浏览器会忽略 URL 中的 Tab/换行/回车，并把
// //host 或 /\host 解析为协议相对的跨站地址，因此先剥离控制字符，再拒绝 // 与 /\ 前缀。
function safeRedirect(value: string | null): string {
    const cleaned = (value ?? "").replace(/[\t\n\r]/g, "");
    if (!cleaned.startsWith("/") || cleaned.startsWith("//") || cleaned.startsWith("/\\")) {
        return "/";
    }
    return cleaned;
}

export default function LoginPage() {
    return (
        <Suspense fallback={null}>
            <LoginContent />
        </Suspense>
    );
}

function LoginContent() {
    const { message } = App.useApp();
    const router = useRouter();
    const searchParams = useSearchParams();
    const login = useUserStore((state) => state.login);
    const register = useUserStore((state) => state.register);
    const setSession = useUserStore((state) => state.setSession);
    const token = useUserStore((state) => state.token);
    const isReady = useUserStore((state) => state.isReady);
    const isLoading = useUserStore((state) => state.isLoading);
    const linuxDoEnabled = useConfigStore((state) => state.publicSettings?.auth?.linuxDo?.enabled === true);
    const authMode = useConfigStore((state) => state.publicSettings?.auth?.mode ?? "local");
    const signupUrl =
        useConfigStore((state) => state.publicSettings?.auth?.signupUrl) ||
        SIGNUP_URL_FALLBACK;
    // 嵌在宿主页面里说明已经登录过了，不用再引导注册。
    const [embedded, setEmbedded] = useState(false);
    useEffect(() => {
        setEmbedded(window.parent !== window);
    }, []);
    // 仅 local 模式允许在本项目注册，newapi / embed 模式的注册由上游服务管理。
    const allowRegister = useConfigStore((state) => state.publicSettings?.auth?.allowRegister !== false) && authMode === "local";
    const [mode, setMode] = useState<"login" | "register">("login");
    const redirect = safeRedirect(searchParams.get("redirect"));

    useEffect(() => {
        const token = searchParams.get("token");
        const error = searchParams.get("error");
        if (error) message.error(error);
        if (!token) return;
        void fetchCurrentUser(token).then((user) => {
            setSession(token, user);
            message.success("登录成功");
            // 不要在这里调用 router.refresh()：它会重新拉取当前路由
            // （/login），把紧接着的 replace 又拽回登录页。
            router.replace(redirect);
        });
    }, [message, redirect, router, searchParams, setSession]);

    // 已登录访问登录页没有意义，直接去目标页。
    //
    // 这里不能等 isReady：ClientRootInit 在登录页刻意跳过 hydrateUser，
    // isReady 会一直是 false，条件永远不成立。凭 token 是否存在判断即可，
    // 真过期的 token 会在目标页由 hydrateUser 清掉再退回登录页。
    useEffect(() => {
        if (!token) return;
        router.replace(redirect);
    }, [token, redirect, router]);

    useEffect(() => {
        if (!allowRegister && mode === "register") setMode("login");
    }, [allowRegister, mode]);

    const submit = async (values: LoginFormValues) => {
        try {
            if (mode === "register" && !allowRegister) {
                message.error("当前未开放注册");
                return;
            }
            if (mode === "register" && values.password !== values.confirmPassword) {
                message.error("两次输入的密码不一致");
                return;
            }
            const action = mode === "register" ? register : login;
            await action({ username: values.username, password: values.password });
            message.success(mode === "register" ? "注册成功" : "登录成功");
            // 只跳一次，且不要跟 router.refresh()：
            // refresh 会重新拉当前路由（/login），把 replace 的结果覆盖回去。
            router.replace(redirect || "/");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "登录失败");
        }
    };

    return (
        <main className="flex h-full min-h-0 items-center justify-center overflow-y-auto bg-background bg-[radial-gradient(#e5e7eb_1px,transparent_1px)] px-6 py-10 [background-size:16px_16px] dark:bg-[radial-gradient(rgba(245,245,244,.16)_1px,transparent_1px)]">
            <section className="w-full max-w-[420px]">
                <div className="mb-7 text-center">
                    <span
                        className="mx-auto mb-4 block size-12 bg-stone-950 dark:bg-stone-100"
                        style={{
                            mask: "url(/logo.svg) center / contain no-repeat",
                            WebkitMask: "url(/logo.svg) center / contain no-repeat",
                        }}
                        aria-label="工作台"
                    />
                    <h1 className="text-3xl font-semibold tracking-normal text-stone-950 dark:text-stone-100">账号登录</h1>
                    <p className="mt-3 text-base leading-7 text-stone-500 dark:text-stone-400">{authMode === "local" ? "支持账号密码和 Linux.do 登录。" : "支持账号密码登录；从平台内嵌打开时会自动登录。"}</p>
                    {authMode === "local" || embedded ? null : (
                        <p className="mt-2 text-sm text-stone-500 dark:text-stone-400">
                            还没有账号？
                            <a
                                href={signupUrl}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="text-sky-600 hover:underline dark:text-sky-400"
                            >
                                去主站注册
                            </a>
                        </p>
                    )}
                </div>

                <Form<LoginFormValues> layout="vertical" size="large" requiredMark={false} onFinish={submit}>
                    <Form.Item>
                        <Segmented
                            block
                            value={mode}
                            onChange={(value) => setMode(value as "login" | "register")}
                            options={allowRegister ? [{ label: "登录", value: "login" }, { label: "注册", value: "register" }] : [{ label: "登录", value: "login" }]}
                        />
                    </Form.Item>
                    <Form.Item name="username" label={<span className="font-medium text-stone-800 dark:text-stone-200">用户名</span>} rules={[{ required: true, message: "请输入用户名" }]}>
                        <Input prefix={<UserOutlined />} autoComplete="username" />
                    </Form.Item>
                    <Form.Item name="password" label={<span className="font-medium text-stone-800 dark:text-stone-200">密码</span>} rules={[{ required: true, message: "请输入密码" }]}>
                        <Input.Password prefix={<LockOutlined />} autoComplete="current-password" />
                    </Form.Item>
                    {mode === "register" ? (
                        <Form.Item name="confirmPassword" label={<span className="font-medium text-stone-800 dark:text-stone-200">确认密码</span>} rules={[{ required: true, message: "请再次输入密码" }]}>
                            <Input.Password prefix={<LockOutlined />} autoComplete="new-password" />
                        </Form.Item>
                    ) : null}
                    <Space orientation="vertical" size={12} style={{ width: "100%" }}>
                        <Button block type="primary" htmlType="submit" loading={isLoading}>
                            {mode === "register" ? "注册" : "登录"}
                        </Button>
                        {linuxDoEnabled ? (
                            <Button block href={`/api/auth/linux-do/authorize?redirect=${encodeURIComponent(redirect)}`} icon={<img src="/icons/linuxdo.svg" alt="" width={18} height={18} />}>
                                使用 Linux.do 登录
                            </Button>
                        ) : null}
                    </Space>
                </Form>
            </section>
        </main>
    );
}
