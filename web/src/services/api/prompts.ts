import { apiDelete, apiGet, apiPost, compactApiParams } from "@/services/api/request";

export type Prompt = {
    id: string;
    title: string;
    coverUrl: string;
    prompt: string;
    tags: string[];
    category: string;
    githubUrl: string;
    preview: string;
    createdAt: string;
    updatedAt: string;
    source?: string;
    adoptedFrom?: string;
    industries?: string[];
};

export const ALL_PROMPTS_OPTION = "全部";

export type PromptListResponse = {
    items: Prompt[];
    tags: string[];
    categories: string[];
    total: number;
};

export async function fetchPrompts({ keyword = "", tag = [], category = ALL_PROMPTS_OPTION, industry = "", page, pageSize }: { keyword?: string; tag?: string[]; category?: string; industry?: string; page?: number; pageSize?: number } = {}) {
    return apiGet<PromptListResponse>(
        "/api/prompts",
        compactApiParams({
            ...(keyword ? { keyword } : {}),
            ...(tag.length ? { tag } : {}),
            ...(category !== ALL_PROMPTS_OPTION ? { category } : {}),
            ...(industry ? { industry } : {}),
            ...(page ? { page } : {}),
            ...(pageSize ? { pageSize } : {}),
        }),
    );
}

export function formatPromptDate(value: string) {
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? "" : new Intl.DateTimeFormat("zh-CN", { year: "numeric", month: "2-digit", day: "2-digit" }).format(date);
}

/** 行业分类，管理员自建，与同步分组互不干扰。 */
export type PromptIndustry = { id: string; name: string; sort: number };

export async function fetchPromptIndustries() {
    return apiGet<PromptIndustry[]>("/api/prompt-industries");
}

export async function saveAdminPromptIndustry(token: string, item: Partial<PromptIndustry>) {
    return apiPost<PromptIndustry>("/api/admin/prompt-industries", item, token);
}

export async function deleteAdminPromptIndustry(token: string, id: string) {
    return apiDelete<{ deleted: boolean }>(`/api/admin/prompt-industries/${encodeURIComponent(id)}`, token);
}

export async function assignAdminPromptIndustries(token: string, promptId: string, industryIds: string[]) {
    return apiPost<{ saved: boolean }>("/api/admin/prompt-industries/assign", { promptId, industryIds }, token);
}

/** 把同步项复制成手动内容，封面会转存到对象存储。 */
export async function adoptAdminPrompt(token: string, id: string) {
    return apiPost<Prompt>(`/api/admin/prompts/${encodeURIComponent(id)}/adopt`, {}, token);
}

/** 保存提示词库在用户端的展示范围。 */
export async function saveAdminPromptDisplayMode(token: string, displayMode: string) {
    return apiPost<{ displayMode: string }>("/api/admin/prompts/display-mode", { displayMode }, token);
}
