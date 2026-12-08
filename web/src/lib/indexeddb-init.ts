import localforage from "localforage";

/**
 * 所有 localforage 实例共用同一个数据库名 `infinite-canvas`，每个 `storeName`
 * 会多出一个 object store，而 localforage 用 **object store 总数** 作为数据库版本号。
 *
 * 问题在于 store 是按模块按需创建的：只打开首页时可能只创建 7 个，进画布时创建 8 个。
 * 如果浏览器里已经存在版本 8 的库，而当前路由只触发了 7 个，打开就会失败：
 *
 *   The database "infinite-canvas" can't be downgraded from version 8 to version 7.
 *
 * 这会让 IndexedDB 相关功能（素材、生成记录、会话缓存）整体不可用。
 *
 * 修复方式：启动时把所有 store 都创建一遍，让版本号在所有路由下保持一致，
 * 且后续任何新增 store 都是单调递增，不会再出现降级。
 */
const STORE_NAMES = [
    "agent_skills",
    "app_state",
    "channel_translations",
    "creative_workflows",
    "image_files",
    "image_generation_categories",
    "image_generation_logs",
    "image_previews",
    "media_files",
    "video_generation_logs",
    "workflow_channels",
] as const;

let initPromise: Promise<void> | null = null;

/** 创建全部 store，幂等；失败不抛出，避免阻塞页面启动。 */
export function initLocalforageStores(): Promise<void> {
    if (initPromise) return initPromise;

    initPromise = Promise.all(
        STORE_NAMES.map((storeName) =>
            localforage
                .createInstance({ name: "infinite-canvas", storeName })
                .ready()
                .catch(() => undefined),
        ),
    ).then(() => undefined);

    return initPromise;
}