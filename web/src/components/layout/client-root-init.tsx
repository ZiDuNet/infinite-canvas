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

    // 兜底校验：父窗口没发 newapi:logout 时（比如直接关标签页），
    // 刷新后靠上游凭据探活，失效就清掉本地会话，避免"主站已退出、画布还在登录"。
    useEffect(() => {
        if (!upstreamAuthEnabled || !token) return;
        // 嵌在 iframe 里时不主动探活：宿主可能还没把 accessToken 投递过来，
        // 这时探活必然 401，清掉会话会让画布闪一下登录页。iframe 场景依赖
        // 宿主的 newapi:logout 消息，探活只用于直接访问。
        if (window.parent !== window) return;
        let active = true;
        void validateUpstreamSession().then((valid) => {
            if (!active || valid) return;
            clearSession();
            router.replace("/login");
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
            const data = event.data as { type?: string; accessToken?: string } | null;
            // 父窗口退出登录时同步清理，否则主站已退出、画布仍保持登录态。
            if (data?.type === "newapi:logout") {
                clearSession();
                router.replace("/login");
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
                    if (isLoginPage) router.replace("/");
                    router.refresh();
                })
                .catch(() => message.error("外部登录失败，请重试或联系管理员"));
        };
        window.addEventListener("message", onMessage);
        return () => window.removeEventListener("message", onMessage);
    }, [upstreamAuthEnabled, adopt, clearSession, isLoginPage, message, router]);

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
