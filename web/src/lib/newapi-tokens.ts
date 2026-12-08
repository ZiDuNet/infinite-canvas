import { apiGet, apiPost } from "@/services/api/request";
import { useUserStore } from "@/stores/use-user-store";

/** 密钥列表与完整 key 都走本项目后端代理（/api/newapi/*），由后端代持 new-api 凭据。 */
export type NewApiToken = { id: number; name: string; maskedKey: string };

type RawNewApiToken = { id?: number | string; name?: string; maskedKey?: string; key?: string };

function authToken() {
    const token = useUserStore.getState().token;
    if (!token) throw new Error("登录状态已失效，请重新登录后再读取密钥");
    return token;
}

function tokenList(payload: unknown): RawNewApiToken[] {
    if (Array.isArray(payload)) return payload as RawNewApiToken[];
    const items = (payload as { items?: unknown } | null)?.items;
    return Array.isArray(items) ? items as RawNewApiToken[] : [];
}

async function loadNewApiTokens(): Promise<NewApiToken[]> {
    const payload = await apiGet<unknown>("/api/newapi/tokens", undefined, authToken());
    return tokenList(payload).flatMap((item) => {
        const id = Number(item?.id);
        if (!Number.isFinite(id)) return [];
        return [{ id, name: item.name?.trim() || `密钥 ${id}`, maskedKey: item.maskedKey || item.key || "" }];
    });
}

let tokenListCache: Promise<NewApiToken[]> | null = null;

/** 读取当前登录用户已有的密钥列表，maskedKey 为后端返回的脱敏值；多个输入框共享一次请求。 */
export function fetchNewApiTokens(): Promise<NewApiToken[]> {
    tokenListCache ||= loadNewApiTokens().catch((error) => {
        tokenListCache = null;
        throw error;
    });
    return tokenListCache;
}

/** 用令牌 ID 换取完整 key，用于填充渠道的 API Key。 */
export async function fetchFullTokenKey(id: number): Promise<string> {
    const payload = await apiPost<{ key?: string } | string>(`/api/newapi/tokens/${id}/key`, undefined, authToken());
    const key = typeof payload === "string" ? payload : payload?.key || "";
    if (!key) throw new Error("未能读取完整密钥，请手动输入");
    return key;
}

/**
 * 用后端保存的上游凭据探活，判断主站会话是否还有效。
 *
 * 嵌入场景下面板刷新时调用一次：父窗口若没发 newapi:logout（比如直接关了标签页），
 * 靠这个兜底，避免画布顶着一个已经退出的上游会话继续显示"已登录"。
 */
export async function validateUpstreamSession(): Promise<boolean> {
    try {
        await apiGet<unknown>("/api/newapi/validate", undefined, authToken());
        return true;
    } catch {
        return false;
    }
}
