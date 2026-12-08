"use client";

import { DeleteOutlined, UploadOutlined } from "@ant-design/icons";
import { App, Button, Image, Upload } from "antd";
import { useState } from "react";

import { uploadMediaFile } from "@/services/file-storage";

const MAX_BYTES = 10 * 1024 * 1024;

/**
 * 轮播图上传控件。
 *
 * 不接受手填地址：轮播图要能被所有访客加载，浏览器本地降级出来的 blob URL
 * 在别的机器上打不开，所以这里强制走服务端对象存储，并对本地降级给出明确提示。
 */
export function BannerImageUpload({
    value,
    onChange,
}: {
    value?: string;
    onChange?: (value: string) => void;
}) {
    const { message } = App.useApp();
    const [uploading, setUploading] = useState(false);

    async function handleFile(file: File) {
        if (!file.type.startsWith("image/")) {
            message.error("请选择图片文件");
            return;
        }
        if (file.size > MAX_BYTES) {
            message.error("图片不能超过 10MB");
            return;
        }

        setUploading(true);
        try {
            const uploaded = await uploadMediaFile(file, "banner");
            if (uploaded.url.startsWith("blob:")) {
                message.error("当前没有可用的对象存储，无法生成公网地址，请先在系统设置里配置对象存储");
                return;
            }
            onChange?.(uploaded.url);
            message.success("已上传");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "上传失败");
        } finally {
            setUploading(false);
        }
    }

    return (
        <div className="flex items-start gap-3">
            {value ? (
                <div className="relative">
                    <Image
                        src={value}
                        alt="轮播图预览"
                        width={160}
                        height={90}
                        style={{ objectFit: "cover", borderRadius: 8 }}
                        preview={{ mask: "查看大图" }}
                    />
                    <Button
                        size="small"
                        danger
                        icon={<DeleteOutlined />}
                        className="absolute right-1 top-1"
                        onClick={() => onChange?.("")}
                    />
                </div>
            ) : null}

            <Upload
                accept="image/*"
                showUploadList={false}
                beforeUpload={(file) => {
                    void handleFile(file);
                    // 返回 false 阻止 antd 自行上传，改由上面统一处理
                    return false;
                }}
            >
                <Button icon={<UploadOutlined />} loading={uploading}>
                    {value ? "重新上传" : "上传图片"}
                </Button>
            </Upload>
        </div>
    );
}
