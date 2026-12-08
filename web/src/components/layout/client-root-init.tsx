"use client";

import type { ReactNode } from "react";
import { useEffect, useLayoutEffect, useRef } from "react";
import { usePathname, useRouter } from "next/navigation";
import { App } from "antd";

import { fetchUserConfig } from "@/services/api/user-config";
import { replaceWorkflowChannels } from "@/services/workflow-channel-storage";
import { STORAGE_SYNC_FAILED_EVENT, defaultUserStorageProvider, defaultUserWebDAVStorageProvider, saveUserStorageProvider, saveUserWebDAVStorageProvider } from "@/services/image-storage";
import { defaultConfig, useConfigStore, type AiConfig } from "@/stores/use-config-store";
import { validateUpstreamSession } from "@/lib/newapi-tokens";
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

    useEffect(() => {
        if (!isLoginPage) void hydrateUser();
    }, [hydrateUser, isLoginPage]);

    // 挂在 iframe 里且启用 new-api 账号时，主动向父窗口索要 accessToken 换取本项目 session。
    // newapi 与 embed 共用同一套账号体系，两种模式都走这条链路；local 模式没有上游可比对，
    // 直接跳过，避免每次加载都白试一次被后端拒绝。
    const upstreamAuthEnabled = authMode === "newapi" || authMode === "embed";
    // 同域子路径部署（画布挂在 new-api 的 /canvas 下）：
    // 上游的 refresh cookie 会随请求自动发送，直接换会话即可，
    // 既不需要父窗口投递 token，也不需要用户再输一次密码。
    useEffect(() => {
        if (!upstreamAuthEnabled) return;
        if (!process.env.NEXT_PUBLIC_BASE_PATH) return;
        if (token) return;

        let active = true;
        void (async () => {
            try {
                // 绝对路径：不带 basePath，指向 new-api 自己的刷新接口
                const response = await fetch("/api/user/auth/refresh", {
                    method: "POST",
                    credentials: "include",
                });
                if (!response.ok) return;
                const body = (await response.json()) as {
                    success?: boolean;
                    data?: { access_token?: string };
                };
                const accessToken = body?.data?.access_token;
                if (!accessToken || !active) return;
                await adopt(accessToken);
                router.refresh();
            } catch {
                // 没有有效 cookie：停留在登录页，不打扰用户
            }
        })();

        return () => {
            active = false;
        };
    }, [upstreamAuthEnabled, token, adopt, router]);

    // 兜底校验：父窗口没发 newapi:logout 时（比如直接关标签页），
    // 刷新后靠上游凭据探活，失效就清掉本地会话，避免"主站已退出、画布还在登录"。
    useEffect(() => {
        if (!upstreamAuthEnabled || !token) return;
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
