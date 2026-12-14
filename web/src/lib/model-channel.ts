// 渠道下拉可选项：LeeFun 中转置顶并作为新建渠道的默认协议，其余只保留仍在维护的内置渠道。
// baseUrl 不带 /v1：后端 buildOpenAIModelChannelURL 会自动补 /v1，避免拼出 /v1/v1/...。
export const modelChannelProtocols = [
    { value: "leefun", label: "LeeFun 中转", baseUrl: "https://aiapi2.leefun.top" },
    { value: "leefun-video", label: "LeeFun-视频", baseUrl: "https://aiapi2.leefun.top" },
    { value: "openai", label: "OpenAI", baseUrl: "https://api.openai.com" },
    { value: "gemini", label: "Gemini", baseUrl: "https://generativelanguage.googleapis.com" },
    { value: "ark", label: "火山方舟", baseUrl: "https://ark.cn-beijing.volces.com/api/v3", directRequestPlan: true },
    { value: "minimax", label: "MiniMax", baseUrl: "https://metaso.cn/api/minimax", apiKeyUrl: "https://metaso.cn/minimax-h3/?s=tt" },
    { value: "ucloud", label: "UCloud", baseUrl: "https://cp.compshare.cn", apiKeyUrl: "https://www.compshare.cn/video-studio?ytag=GPU_YY_YX_git-tigerowo/infinite-canvas" },
    { value: "mimo", label: "MiMo（小米）", baseUrl: "https://api.xiaomimimo.com", apiKeyUrl: "https://platform.xiaomimimo.com/?ref=JFZQR2" },
    { value: "comfyui", label: "ComfyUI", baseUrl: "" },
] as const;

// 已从下拉下线、但历史渠道数据和既有服务层仍在引用的协议。
// 只参与类型收窄与默认地址表，不再出现在任何选择列表里；后端 handler 保持不动。
const retiredModelChannelProtocols = [
    { value: "grok2api", label: "Grok2API", baseUrl: "" },
    { value: "apimart", label: "APIMart", baseUrl: "https://api.apimart.ai", apiKeyUrl: "https://apimart.ai/register?aff=fWMrEv", directRequestPlan: true },
    { value: "88api", label: "88API", baseUrl: "https://88api.net", apiKeyUrl: "https://88api.net/sign-up?aff=25ty" },
    { value: "tokendance", label: "TokenDance", baseUrl: "https://tokendance.space/gateway", directRequestPlan: true },
    { value: "runninghub", label: "RunningHub", baseUrl: "https://www.runninghub.cn" },
    { value: "autodl", label: "AutoDL", baseUrl: "https://autodl.art", directRequestPlan: true },
    { value: "kie", label: "KIE", baseUrl: "https://api.kie.ai/api/v1", directRequestPlan: true },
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

export type ProtocolFilterKey = "all" | "recommended" | "general" | "workflow";

export type PresetChannelCard = {
    id: string;
    name: string;
    protocol: ModelChannelProtocol;
    baseUrl: string;
    apiKeyUrl?: string;
    icon?: string;
    invertInDark?: boolean;
    description?: string;
    category: Exclude<ProtocolFilterKey, "all">;
};

export const presetChannelCards: PresetChannelCard[] = [
    // LeeFun AI 是本 fork 的默认中转，放在推荐位最前。
    { id: "leefun", name: "LeeFun AI", protocol: "leefun", baseUrl: "https://aiapi2.leefun.top", icon: "/logo.svg", invertInDark: true, description: "本站中转，支持文图音视频全模型", category: "recommended" },
    { id: "leefun-video", name: "LeeFun-视频", protocol: "leefun-video", baseUrl: "https://aiapi2.leefun.top", icon: "/logo.svg", invertInDark: true, description: "视频专用通道，支持首尾帧与参考素材", category: "recommended" },
    { id: "openai", name: "OpenAI", protocol: "openai", baseUrl: "https://api.openai.com", icon: "/icons/openai.svg", invertInDark: true, category: "general" },
    { id: "gemini", name: "Gemini", protocol: "gemini", baseUrl: "https://generativelanguage.googleapis.com", icon: "/icons/gemini.svg", category: "general" },
    { id: "grok2api", name: "Grok2API", protocol: "grok2api", baseUrl: "", icon: "/icons/grok.svg", invertInDark: true, category: "general" },
    { id: "minimax", name: "MiniMax", protocol: "minimax", baseUrl: "https://api.minimax.cn", apiKeyUrl: "https://platform.minimaxi.com/user-center/basic-information/interface-key", icon: "/icons/minimax.svg", category: "recommended" },
    { id: "ark", name: "火山方舟", protocol: "ark", baseUrl: "https://ark.cn-beijing.volces.com/api/v3", icon: "/icons/doubao.svg", category: "recommended" },
    { id: "mimo", name: "MiMo", protocol: "mimo", baseUrl: "https://api.xiaomimimo.com", apiKeyUrl: "https://platform.xiaomimimo.com/?ref=JFZQR2", icon: "/icons/xiaomi.svg", invertInDark: true, category: "recommended" },
    { id: "ucloud", name: "UCloud", protocol: "ucloud", baseUrl: "https://cp.compshare.cn", apiKeyUrl: "https://www.compshare.cn/video-studio?ytag=GPU_YY_YX_git-tigerowo/infinite-canvas", icon: "https://raw.githubusercontent.com/tigerowo/infinite-canvas/main/assets/compshare.svg", description: "H3 图视频，768P 仅 0.08 元/秒", category: "recommended" },
    { id: "metaso", name: "METASO", protocol: "minimax", baseUrl: "https://metaso.cn/api/minimax", apiKeyUrl: "https://metaso.cn/minimax-h3/?s=tt", icon: "https://gcore.jsdelivr.net/gh/tigerowo/infinite-canvas@v0.8.5/assets/metaso.png", description: "H3 图视频，768P 仅 0.09 元/秒", category: "recommended" },
    { id: "tokendance", name: "TokenDance", protocol: "tokendance", baseUrl: "https://tokendance.space/gateway", icon: "https://tokendance.space/TokenDance%E5%93%81%E7%89%8C%E5%9B%BE%E6%A0%87-%E9%BB%91%E8%89%B2%E5%BA%95.svg", description: "稳定支持主流文图音视频模型，SD 2 mini 低至 0.09 元/秒", category: "recommended" },
    { id: "infistar", name: "无限星河", protocol: "openai", baseUrl: "https://infistar.cc", apiKeyUrl: "https://www.infistar.cc/register?aff=U7BN42KW&ref_source=link", icon: "https://infistar.cc/header-logo.svg", description: "品牌模型低至官方价 0.1 折", category: "recommended" },
    { id: "apimart", name: "APIMart", protocol: "apimart", baseUrl: "https://api.apimart.ai", apiKeyUrl: "https://apimart.ai/register?aff=fWMrEv", category: "recommended" },
    { id: "autodl", name: "AutoDL", protocol: "autodl", baseUrl: "https://autodl.art", category: "recommended" },
    { id: "runninghub", name: "RunningHub", protocol: "runninghub", baseUrl: "https://www.runninghub.cn", category: "workflow" },
    { id: "comfyui", name: "ComfyUI", protocol: "comfyui", baseUrl: "", category: "workflow" },
    { id: "kie", name: "KIE", protocol: "kie", baseUrl: "https://api.kie.ai/api", category: "recommended" },
];

export const protocolFilterOptions: Array<{ key: ProtocolFilterKey; label: string }> = [
    { key: "all", label: "全部" },
    { key: "recommended", label: "快捷接入" },
    { key: "general", label: "通用协议" },
    { key: "workflow", label: "工作流" },
];

export function protocolHostLabel(baseUrl: string, workflow: boolean) {
    if (!baseUrl) return workflow ? "本地 / 自定义工作流服务" : "自定义服务地址";
    try {
        return new URL(baseUrl).host;
    } catch {
        return baseUrl;
    }
}
