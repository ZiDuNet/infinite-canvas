"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { App } from "antd";
import { nanoid } from "nanoid";
import { useEffect, useState } from "react";

import { fetchAdminBanners, saveAdminBanners, type Banner } from "@/services/api/banners";
import { useUserStore } from "@/stores/use-user-store";

export type BannerDraft = Omit<Banner, "id" | "sort" | "createdAt" | "updatedAt">;

export function emptyBannerDraft(): BannerDraft {
    return { imageUrl: "", title: "", subtitle: "", link: "", enabled: true };
}

const draftIdPrefix = "draft-";

export function useAdminBanners() {
    const { message } = App.useApp();
    const queryClient = useQueryClient();
    const token = useUserStore((state) => state.token);
    const clearSession = useUserStore((state) => state.clearSession);
    const [draft, setDraft] = useState<Banner[]>([]);
    const [dirty, setDirty] = useState(false);

    const query = useQuery({
        queryKey: ["admin", "banners", token],
        queryFn: () => fetchAdminBanners(token),
        enabled: Boolean(token),
        retry: false,
        staleTime: Infinity,
        refetchOnWindowFocus: false,
    });

    useEffect(() => {
        if (!query.data) return;
        setDraft(query.data);
        setDirty(false);
    }, [query.data]);

    useEffect(() => {
        if (!query.isError) return;
        const errorMessage = query.error instanceof Error ? query.error.message : "读取轮播图失败";
        message.error(errorMessage);
        if (errorMessage.includes("未登录") || errorMessage.includes("权限不足") || errorMessage.includes("登录状态无效")) clearSession();
    }, [clearSession, message, query.error, query.isError]);

    const saveMutation = useMutation({
        mutationFn: (items: Banner[]) => saveAdminBanners(token, items.map((item) => ({ ...item, id: item.id.startsWith(draftIdPrefix) ? "" : item.id }))),
        onSuccess: async (items) => {
            setDraft(items);
            setDirty(false);
            await queryClient.invalidateQueries({ queryKey: ["admin", "banners"] });
            message.success("轮播图已保存");
        },
        onError: (error) => {
            message.error(error instanceof Error ? error.message : "保存失败");
        },
    });

    const update = (next: Banner[]) => {
        setDraft(next);
        setDirty(true);
    };

    const move = (index: number, step: number) => {
        const target = index + step;
        if (target < 0 || target >= draft.length) return;
        const next = [...draft];
        [next[index], next[target]] = [next[target], next[index]];
        update(next);
    };

    return {
        banners: draft,
        isLoading: query.isFetching || saveMutation.isPending,
        dirty,
        save: () => saveMutation.mutate(draft),
        refresh: () => void query.refetch(),
        addBanner: (banner: BannerDraft) => update([...draft, { ...banner, id: draftIdPrefix + nanoid(), sort: draft.length }]),
        updateBanner: (index: number, banner: BannerDraft) => update(draft.map((item, current) => (current === index ? { ...item, ...banner } : item))),
        removeBanner: (index: number) => update(draft.filter((_, current) => current !== index)),
        toggleBanner: (index: number, enabled: boolean) => update(draft.map((item, current) => (current === index ? { ...item, enabled } : item))),
        moveBanner: move,
    };
}
