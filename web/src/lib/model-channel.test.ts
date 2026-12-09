import assert from "node:assert/strict";
import test from "node:test";
import { directAIProviderForProtocol, modelChannelApiKeyUrls, modelChannelDefaultBaseUrls, modelChannelProtocolOptions } from "./model-channel";

test("built-in protocol options keep LeeFun first and drop retired channels", () => {
    assert.deepEqual(modelChannelProtocolOptions, [
        { label: "LeeFun 中转", value: "leefun" },
        { label: "LeeFun-视频", value: "leefun-video" },
        { label: "OpenAI", value: "openai" },
        { label: "Gemini", value: "gemini" },
        { label: "火山方舟", value: "ark" },
        { label: "MiniMax", value: "minimax" },
        { label: "UCloud", value: "ucloud" },
        { label: "MiMo（小米）", value: "mimo" },
        { label: "ComfyUI", value: "comfyui" },
    ]);
});

test("built-in protocols retain all existing default URLs and API Key links", () => {
    assert.deepEqual(modelChannelDefaultBaseUrls, {
        leefun: "https://aiapi2.leefun.top",
        "leefun-video": "https://aiapi2.leefun.top",
        openai: "https://api.openai.com",
        gemini: "https://generativelanguage.googleapis.com",
        ark: "https://ark.cn-beijing.volces.com/api/v3",
        minimax: "https://metaso.cn/api/minimax",
        ucloud: "https://cp.compshare.cn",
        mimo: "https://api.xiaomimimo.com",
        comfyui: "",
        grok2api: "",
        minimax: "https://metaso.cn/api/minimax",
        apimart: "https://api.apimart.ai",
        "88api": "https://88api.net",
        tokendance: "https://tokendance.space/gateway",
        runninghub: "https://www.runninghub.cn",
        autodl: "https://autodl.art",
        kie: "https://api.kie.ai/api/v1",
        mimo: "https://api.xiaomimimo.com",
    });
    assert.deepEqual(modelChannelApiKeyUrls, {
        minimax: "https://metaso.cn/minimax-h3/?s=tt",
        apimart: "https://apimart.ai/register?aff=fWMrEv",
        "88api": "https://88api.net/sign-up?aff=25ty",
        minimax: "https://metaso.cn/minimax-h3/?s=tt",
        ucloud: "https://www.compshare.cn/video-studio?ytag=GPU_YY_YX_git-tigerowo/infinite-canvas",
        mimo: "https://platform.xiaomimimo.com/?ref=JFZQR2",
    });
});

test("public parameter translation eligibility keeps exact protocol matching", () => {
    assert.equal(directAIProviderForProtocol("kie"), "kie");
    assert.equal(directAIProviderForProtocol("apimart"), "apimart");
    assert.equal(directAIProviderForProtocol("autodl"), "autodl");
    assert.equal(directAIProviderForProtocol("ark"), "ark");
    assert.equal(directAIProviderForProtocol("tokendance"), "tokendance");
    for (const protocol of ["leefun", "leefun-video", "openai", "gemini", "comfyui", "grok2api", "minimax", "mimo", "88api", "runninghub", "KIE", " kie ", "APIMart", "ARK", " ark ", "", "unknown"]) {
        assert.equal(directAIProviderForProtocol(protocol), null, protocol);
    }
});
