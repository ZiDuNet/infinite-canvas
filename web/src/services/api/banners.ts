import { apiGet, apiPut } from "@/services/api/request";

export type Banner = {
    id: string;
    imageUrl: string;
    title: string;
    subtitle: string;
    link: string;
    sort: number;
    enabled: boolean;
    createdAt?: string;
    updatedAt?: string;
};

const asBanners = (value: Banner[] | null | undefined) => (Array.isArray(value) ? value : []);

export async function fetchBanners() {
    return asBanners(await apiGet<Banner[] | null>("/api/banners"));
}

export async function fetchAdminBanners(token?: string) {
    return asBanners(await apiGet<Banner[] | null>("/api/admin/banners", undefined, token));
}

export async function saveAdminBanners(token: string | undefined, items: Banner[]) {
    return asBanners(await apiPut<Banner[] | null>("/api/admin/banners", { items }, token));
}
