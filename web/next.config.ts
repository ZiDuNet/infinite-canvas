import type { NextConfig } from "next";
import { PHASE_DEVELOPMENT_SERVER } from "next/constants";
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { dirname, resolve } from "node:path";
import { parseChangelog } from "@/lib/release";

const webDir = dirname(fileURLToPath(import.meta.url));
const localVersion = readFileSync(resolve(webDir, "../VERSION"), "utf8").trim() || "dev";
const localChangelog = readFileSync(resolve(webDir, "../CHANGELOG.md"), "utf8");

export default function nextConfig(phase: string): NextConfig {
    const isDev = phase === PHASE_DEVELOPMENT_SERVER;
    const releases = parseChangelog(localChangelog);

    return {
        output: "standalone",
        // 部署在 new-api 同域子路径时设置，例如 /canvas。
        // 不设置则保持根路径部署，行为与现在完全一致。
        basePath: process.env.NEXT_PUBLIC_BASE_PATH || undefined,
        // 开发期允许任意来源：反向代理域名层级不固定（如 newapihuabu.web.dell.4dbim.cc），
        // 写死通配段数会让 Next 拦掉 HMR 与静态资源请求，表现为页面卡住。
        allowedDevOrigins: isDev ? ["*"] : [],
        typescript: {
            ignoreBuildErrors: true,
        },
        env: {
            NEXT_PUBLIC_APP_VERSION: localVersion,
            NEXT_PUBLIC_APP_RELEASES: JSON.stringify(releases),
        },
    };
}
