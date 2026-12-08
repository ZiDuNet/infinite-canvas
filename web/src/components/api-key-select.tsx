"use client";

import { useEffect, useMemo, useState } from "react";
import { Input, Select, message } from "antd";

import { fetchFullTokenKey, fetchNewApiTokens, type NewApiToken } from "@/lib/newapi-tokens";

const manualValue = "__manual__";

/**
 * API Key 输入：默认下拉列出当前登录用户已有的 new-api 密钥（名称 + 脱敏 key），
 * 选中后自动填入完整 key；下拉最后一项「手动输入」切回原始输入框。
 */
export function ApiKeySelect({ value, onChange, placeholder = "API Key", className, disabled }: { value?: string; onChange?: (value: string) => void; placeholder?: string; className?: string; disabled?: boolean }) {
    const [tokens, setTokens] = useState<NewApiToken[]>([]);
    const [loading, setLoading] = useState(true);
    const [fetchingKey, setFetchingKey] = useState(false);
    const [manual, setManual] = useState(Boolean(value));

    useEffect(() => {
        let active = true;
        void fetchNewApiTokens()
            .then((items) => {
                if (!active) return;
                setTokens(items);
                if (!items.length) setManual(true);
            })
            .catch(() => {
                if (active) setManual(true);
            })
            .finally(() => {
                if (active) setLoading(false);
            });
        return () => {
            active = false;
        };
    }, []);

    const options = useMemo(() => [
        ...tokens.map((token) => ({ value: String(token.id), label: `${token.name} · ${token.maskedKey}` })),
        { value: manualValue, label: "手动输入" },
    ], [tokens]);

    const selectToken = async (selected: string) => {
        if (selected === manualValue) {
            setManual(true);
            return;
        }
        setFetchingKey(true);
        try {
            onChange?.(await fetchFullTokenKey(Number(selected)));
            setManual(false);
        } catch (error) {
            message.error(error instanceof Error ? error.message : "读取密钥失败");
        } finally {
            setFetchingKey(false);
        }
    };

    if (manual || !tokens.length) {
        return (
            <Input.Password
                className={className}
                value={value || ""}
                placeholder={placeholder}
                disabled={disabled || loading}
                onChange={(event) => onChange?.(event.target.value)}
            />
        );
    }

    return (
        <Select
            className={className}
            placeholder={value ? "已选择密钥，可重新选择" : "选择已有密钥"}
            options={options}
            loading={loading || fetchingKey}
            disabled={disabled}
            onChange={(selected: string) => void selectToken(selected)}
        />
    );
}
