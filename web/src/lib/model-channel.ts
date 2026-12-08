// 渠道下拉可选项：LeeFun 中转置顶并作为新建渠道的默认协议，其余只保留仍在维护的内置渠道。
// baseUrl 不带 /v1：后端 buildOpenAIModelChannelURL 会自动补 /v1，避免拼出 /v1/v1/...。
export const modelChannelProtocols = [
    { value: "leefun", label: "LeeFun 中转", baseUrl: "https://aiapi2.leefun.top" },
    { value: "leefun-video", label: "LeeFun-视频", baseUrl: "https://aiapi2.leefun.top" },
    { value: "openai", label: "OpenAI", baseUrl: "https://api.openai.com" },
    { value: "gemini", label: "Gemini", baseUrl: "https://generativelanguage.googleapis.com" },
    { value: "ark", label: "火山方舟", baseUrl: "https://ark.cn-beijing.volces.com/api/v3", directRequestPlan: true },
    { value: "comfyui", label: "ComfyUI", baseUrl: "" },
] as const;

// 已从下拉下线、但历史渠道数据和既有服务层仍在引用的协议。
// 只参与类型收窄与默认地址表，不再出现在任何选择列表里；后端 handler 保持不动。
const retiredModelChannelProtocols = [
    { value: "grok2api", label: "Grok2API", baseUrl: "" },
    { value: "minimax", label: "MiniMax & METASO", baseUrl: "https://metaso.cn/api/minimax", apiKeyUrl: "https://metaso.cn/minimax-h3/?s=tt" },
    { value: "ucloud", label: "UCloud", baseUrl: "https://cp.compshare.cn", apiKeyUrl: "https://www.compshare.cn/video-studio?ytag=GPU_YY_YX_git-tigerowo/infinite-canvas" },
    { value: "apimart", label: "APIMart", baseUrl: "https://api.apimart.ai/v1", apiKeyUrl: "https://apimart.ai/register?aff=fWMrEv", directRequestPlan: true },
    { value: "88api", label: "88API", baseUrl: "https://88api.net/v1", apiKeyUrl: "https://88api.net/sign-up?aff=25ty" },
    { value: "tokendance", label: "TokenDance", baseUrl: "https://tokendance.space/gateway/v1", directRequestPlan: true },
    { value: "runninghub", label: "RunningHub", baseUrl: "https://www.runninghub.cn" },
    { value: "autodl", label: "AutoDL", baseUrl: "https://autodl.art", directRequestPlan: true },
    { value: "kie", label: "KIE", baseUrl: "https://api.kie.ai/api/v1", directRequestPlan: true },
    { value: "mimo", label: "MiMo", baseUrl: "https://api.xiaomimimo.com", apiKeyUrl: "https://platform.xiaomimimo.com/?ref=JFZQR2" },
] as const;

const knownModelChannelProtocols = [...modelChannelProtocols, ...retiredModelChannelProtocols] as const;

export type ModelChannelProtocol = (typeof knownModelChannelProtocols)[number]["value"];
export type DirectAIProvider = Extract<(typeof knownModelChannelProtocols)[number], { directRequestPlan: true }>["value"];
/** 新建渠道 / 新建任务表单的初始协议。 */
export const defaultModelChannelProtocol: ModelChannelProtocol = "leefun";
export const modelChannelProtocolOptions = modelChannelProtocols.map(({ value, label }) => ({ label, value }));
export const modelChannelDefaultBaseUrls = Object.fromEntries(knownModelChannelProtocols.map(({ value, baseUrl }) => [value, baseUrl])) as Record<ModelChannelProtocol, string>;
export const modelChannelApiKeyUrls = Object.fromEntries(knownModelChannelProtocols.flatMap((protocol) => "apiKeyUrl" in protocol ? [[protocol.value, protocol.apiKeyUrl]] : [])) as Partial<Record<ModelChannelProtocol, string>>;

export const miniMaxImageModels: readonly string[] = ["MiniMax-H3-Image", "MiniMax-H3-Image-Highspeed"];

export function isMiniMaxOfficialBaseUrl(baseUrl = "") {
    try {
        const url = new URL(baseUrl);
        return url.protocol === "https:" && (url.hostname === "api.minimax.cn" || url.hostname === "api.minimax.io");
    } catch {
        return false;
    }
}

export const tokenDanceAppUrl = "https://infinite-canvas";

export function modelChannelAttributionHeaders(protocol: string) {
    return protocol === "tokendance" ? { "X-App-URL": tokenDanceAppUrl } : {};
}

const directRequestProviders: ReadonlySet<string> = new Set(knownModelChannelProtocols.flatMap((protocol) => "directRequestPlan" in protocol && protocol.directRequestPlan === true ? [protocol.value] : []));

export function directAIProviderForProtocol(protocol: string): DirectAIProvider | null {
    return directRequestProviders.has(protocol) ? protocol as DirectAIProvider : null;
}

export function isWorkflowProtocol(protocol: string): protocol is "runninghub" | "comfyui" {
    return protocol === "runninghub" || protocol === "comfyui";
}
