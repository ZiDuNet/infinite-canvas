"use client";

import type { ReactNode } from "react";
import { useEffect, useLayoutEffect, useRef } from "react";
import { usePathname, useRouter } from "next/navigation";
import { App } from "antd";

import { fetchUserConfig } from "@/services/api/user-config";
import { replaceWorkflowChannels } from "@/services/workflow-channel-storage";
import { STORAGE_SYNC_FAILED_EVENT, defaultUserStorageProvider, defaultUserWebDAVStorageProvider, saveUserStorageProvider, saveUserWebDAVStorageProvider } from "@/services/image-storage";
import { defaultConfig, useConfigStore, type AiConfig } from "@/stores/use-config-store";
import { initLocalforageStores } from "@/lib/indexeddb-init";
import { validateUpstreamSession } from "@/lib/newapi-tokens";
import { useThemeStore } from "@/stores/use-theme-store";
import { useUserStore } from "@/stores/use-user-store";
import { useChannelTranslationStore } from "@/stores/use-channel-translation-store";

export function ClientRootInit({ children }: { children: ReactNode }) {
    const { message } = App.useApp();
    const router = useRouter();
    const handledConfigParams = useRef(false);
    const pathname = usePathname();
    const token = useUserStore((state) => state.token);
    const user = useUserStore((state) => state.user);
    const clearSession = useUserStore((state) => state.clearSession);
    const setTheme = useThemeStore((state) => state.setTheme);
    const hydrateUser = useUserStore((state) => state.hydrateUser);
    const adopt = useUserStore((state) => state.adopt);
    const loadPublicSettings = useConfigStore((state) => state.loadPublicSettings);
    const publicSettings = useConfigStore((state) => state.publicSettings);
    const authMode = useConfigStore((state) => state.publicSettings?.auth?.mode ?? "local");
    const channelMode = useConfigStore((state) => state.config.channelMode);
    const updateConfig = useConfigStore((state) => state.updateConfig);
    const openConfigDialog = useConfigStore((state) => state.openConfigDialog);
    const isLoginPage = pathname === "/login" || pathname === "/admin/login";
    const allowedEmbedOrigins = useConfigStore((state) => state.publicSettings?.embed?.allowedOrigins);
    const isTokenDanceCallback = pathname === "/tokendance/callback";
    const adminRemoteTokenRef = useRef("");
    const accountSessionRef = useRef({ token, userId: user?.id || "" });

    useEffect(() => {
        const onSyncFailed = (event: Event) => {
            const detail = (event as CustomEvent<string>).detail;
            message.warning({ key: STORAGE_SYNC_FAILED_EVENT, content: `云端同步失败，已保留原始素材${detail ? `：${detail}` : ""}` });
        };
        window.addEventListener(STORAGE_SYNC_FAILED_EVENT, onSyncFailed);
        return () => window.removeEventListener(STORAGE_SYNC_FAILED_EVENT, onSyncFailed);
    }, [message]);

    useEffect(() => {
        void loadPublicSettings();
    }, [loadPublicSettings]);

    // 启动时把所有 localforage store 建齐，避免不同路由创建数量不同
    // 导致「数据库无法从版本 N 降级」而让素材与同步功能整体失效。
    useEffect(() => {
        void initLocalforageStores();
    }, []);

    useEffect(() => {
        if (!isLoginPage) void hydrateUser();
    }, [hydrateUser, isLoginPage]);
    useEffect(() => {
        if (!isLoginPage) void useChannelTranslationStore.getState().load(user?.id || "guest");
    }, [isLoginPage, user?.id]);

    // 挂在 iframe 里且启用 new-api 账号时，主动向父窗口索要 accessToken 换取本项目 session。
    // newapi 与 embed 共用同一套账号体系，两种模式都走这条链路；local 模式没有上游可比对，
    // 直接跳过，避免每次加载都白试一次被后端拒绝。
    const upstreamAuthEnabled = authMode === "newapi" || authMode === "embed";
    // 跟随宿主的明暗模式。
    //
    // 嵌在 iframe 里时以宿主为准，避免出现「外面深色、里面白」的割裂；
    // 这条监听不依赖 AUTH_MODE，纯主题同步。
    useEffect(() => {
        // 不判断 window.parent：独立访问时收到主题消息也无害，
        // 而这个判断在部分嵌入环境里会误伤，导致 iframe 内也不注册监听。
        const onTheme = (event: MessageEvent) => {
            const data = event.data as { type?: string; mode?: string } | null;
            if (data?.type !== "newapi:theme") return;
            setTheme(data.mode === "light" ? "light" : "dark");
        };

        window.addEventListener("message", onTheme);
        return () => window.removeEventListener("message", onTheme);
    }, [setTheme]);

    // 上游探活：只用来标记「调用 AI 接口需要重新授权」，不清理画布会话。
    //
    // 画布自己的 JWT 有效期 7 天，上游 access token 只有 15 分钟且跨域无法刷新
    // （refresh token 只存在 new-api 的 cookie 里）。两者绑死会让用户每 15 分钟
    // 被踢回登录页，本地画布、素材库这些不依赖上游的功能也跟着不可用。
    useEffect(() => {
        if (!upstreamAuthEnabled || !token) return;
        // 嵌在 iframe 里时不主动探活：宿主可能还没投递 accessToken，
        // 这时探活必然 401，没有诊断价值；iframe 依赖宿主的 newapi:logout。
        if (window.parent !== window) return;
        let active = true;
        void validateUpstreamSession().then((valid) => {
            if (!active || valid) return;
            // 后端已经顺手清掉上游凭据，这里只需让下次 AI 请求走重新授权流程。
            console.info("[newapi] 上游会话已过期，画布本地会话保留");
        });
        return () => {
            active = false;
        };
    }, [upstreamAuthEnabled, token, clearSession, router]);

    useEffect(() => {
        if (!upstreamAuthEnabled) return;
        if (window.parent === window) return;
        window.parent.postMessage({ type: "newapi:ready" }, "*");
        const onMessage = (event: MessageEvent) => {
            // 只接受白名单来源。没有这道校验时，任意页面只要 iframe 嵌入画布
            // 就能投递 newapi:logout 把用户踢下线，或用自己账号的 accessToken
            // 篡改当前会话（会话固定攻击）。
            // 白名单为空表示未配置，此时保留旧行为以免打断既有部署。
            if (allowedEmbedOrigins && allowedEmbedOrigins.length > 0 && !allowedEmbedOrigins.includes(event.origin)) {
                return;
            }
            const data = event.data as { type?: string; accessToken?: string } | null;
            // 父窗口退出登录时同步清理，否则主站已退出、画布仍保持登录态。
            if (data?.type === "newapi:logout") {
                // 宿主首次挂载时也在 bootstrap 收尾里广播一次 logout，
                // 此时画布本来就没有会话，跟着跳登录页会让用户白闪一次。
                // 只有从"已登录"变成"登出"才需要清理并跳转。
                const hadSession = Boolean(useUserStore.getState().token);
                clearSession();
                if (!hadSession) return;

                // 目标页统一编码进 redirect，后面不管谁把会话补回来都读它。
                const current = `${window.location.pathname}${window.location.search}`;
                const target = current && !current.startsWith("/login") ? current : "";
                router.replace(target && target !== "/" ? `/login?redirect=${encodeURIComponent(target)}` : "/login");
                return;
            }
            if (data?.type !== "newapi:session") return;
            // 兼容宿主几种常见写法：accessToken / token / { data: { accessToken } }
            const payload = data as {
                accessToken?: string;
                token?: string;
                data?: { accessToken?: string; token?: string };
            };
            const accessToken =
                payload.accessToken ||
                payload.token ||
                payload.data?.accessToken ||
                payload.data?.token;
            if (!accessToken) return;
            void adopt(accessToken)
                .then(() => {
                    // 只在停留在登录页时才需要跳走；已经在目标页就什么都不做。
                    // 目标页取自 URL 的 redirect，与手动登录共用同一套规则。
                    //
                    // 跳转后不要跟 router.refresh()：它按当前（旧）路由重新取数，
                    // 会把刚 replace 掉的导航又拽回登录页。
                    if (window.location.pathname !== "/login") return;
                    const back = readRedirectTarget(window.location.search);
                    router.replace(back || "/");
                })
                .catch(() => message.error("外部登录失败，请重试或联系管理员"));
        };
        window.addEventListener("message", onMessage);
        return () => window.removeEventListener("message", onMessage);
    }, [upstreamAuthEnabled, adopt, clearSession, isLoginPage, message, router, allowedEmbedOrigins]);

	useEffect(() => {
		if (!token || adminRemoteTokenRef.current === token) return;
		if (isTokenDanceCallback) {
			adminRemoteTokenRef.current = token;
			return;
		}
		if (user?.role !== "admin") return;
		adminRemoteTokenRef.current = token;
		if (channelMode !== "remote") updateConfig("channelMode", "remote");
	}, [channelMode, isTokenDanceCallback, token, updateConfig, user?.role]);

	useLayoutEffect(() => {
		const previous = accountSessionRef.current;
		const userId = user?.id || "";
		if ((previous.token && !token) || (previous.userId && userId && previous.userId !== userId)) {
			useConfigStore.setState({ config: defaultConfig });
		} else {
			updateConfig("workflowSyncTouched", false);
		}
		accountSessionRef.current = { token, userId };
	}, [token, updateConfig, user?.id]);

	useEffect(() => {
        if (isTokenDanceCallback || !token || !user?.id) return;
        const accountToken = token;
        const accountId = user.id;
        const translationRevision = useChannelTranslationStore.getState().revisions[accountId] || 0;
        let canceled = false;
		void fetchUserConfig(accountToken)
			.then(async (payload) => {
				if (canceled || useUserStore.getState().token !== accountToken || useUserStore.getState().user?.id !== accountId) return;
				let workflowsReady = true;
				const syncS3 = payload.modelConfig?.syncStorageConfig === true;
                const syncWebDAV = payload.modelConfig?.syncWebDAVStorageConfig === true;
                if (payload.modelConfig) {
                    const { workflowChannels, channelTranslations, ...modelConfig } = payload.modelConfig;
					await useChannelTranslationStore.getState().replace(accountId, channelTranslations || [], translationRevision);
					if (canceled || useUserStore.getState().token !== accountToken || useUserStore.getState().user?.id !== accountId) return;
					if (workflowChannels !== undefined) {
						try {
							await replaceWorkflowChannels(accountId, workflowChannels);
						} catch {
							workflowsReady = false;
						}
					}
                    if (canceled || useUserStore.getState().token !== accountToken || useUserStore.getState().user?.id !== accountId) return;
					Object.entries(modelConfig)
						.forEach(([key, value]) => updateConfig(key as keyof AiConfig, value as never));
				}
				updateConfig("workflowSyncTouched", workflowsReady);
				updateConfig("syncStorageConfig", syncS3);
                updateConfig("syncWebDAVStorageConfig", syncWebDAV);
                if (syncS3 && payload.storageProvider?.s3) {
                    saveUserStorageProvider({
                        ...defaultUserStorageProvider(),
                        ...payload.storageProvider.s3,
                        type: "s3",
                    });
                }
                if (syncWebDAV && payload.storageProvider?.webdav) {
                    saveUserWebDAVStorageProvider({
                        ...defaultUserWebDAVStorageProvider(),
                        ...payload.storageProvider.webdav,
                        type: "webdav",
                    });
                }
            })
            .catch(() => {});
        return () => {
            canceled = true;
        };
    }, [isTokenDanceCallback, token, updateConfig, user?.id]);

    useEffect(() => {
        if (handledConfigParams.current) return;
        const searchParams = new URLSearchParams(window.location.search);
        const baseUrl = searchParams.get("baseUrl") || searchParams.get("baseurl");
        const apiKey = searchParams.get("apiKey") || searchParams.get("apikey");
        if (!baseUrl && !apiKey) return;
        if (!publicSettings) return;
        handledConfigParams.current = true;
        searchParams.delete("baseUrl");
        searchParams.delete("baseurl");
        searchParams.delete("apiKey");
        searchParams.delete("apikey");
        window.history.replaceState(null, "", `${window.location.pathname}${searchParams.size ? `?${searchParams}` : ""}${window.location.hash}`);
        if (!publicSettings.modelChannel.allowCustomChannel) {
            openConfigDialog(false);
            message.error("后台未允许用户自定义渠道，请联系管理员进行配置");
            return;
        }
        updateConfig("channelMode", "local");
        if (baseUrl) updateConfig("baseUrl", baseUrl);
        if (apiKey) updateConfig("apiKey", apiKey);
        openConfigDialog(false);
    }, [message, openConfigDialog, publicSettings, updateConfig]);

    return <>{children}</>;
}

// readRedirectTarget 从查询串里取出站内回跳目标，和登录页用的是同一套规则。
function readRedirectTarget(search: string): string {
    const value = new URLSearchParams(search).get("redirect") ?? "";
    const cleaned = value.replace(/[\t\n\r]/g, "");
    if (!cleaned.startsWith("/") || cleaned.startsWith("//") || cleaned.startsWith("/\\")) {
        return "";
    }
    return cleaned;
}
