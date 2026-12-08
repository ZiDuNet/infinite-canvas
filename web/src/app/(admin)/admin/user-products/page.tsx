"use client";

import { EyeOutlined, ReloadOutlined } from "@ant-design/icons";
import { Button, Card, Drawer, Empty, Flex, Image, Space, Table, Tag, Tooltip, Typography, message } from "antd";
import { useCallback, useEffect, useState } from "react";

import { apiGet } from "@/services/api/request";
import { useUserStore } from "@/stores/use-user-store";

type UserProductSummary = {
    userId: string;
    username: string;
    imageCount: number;
    videoCount: number;
    canvasCount: number;
    lastActiveAt: string;
};

type UserProductDetail = {
    userId: string;
    images: Array<{ id: string; createdAt: string; title: string; prompt: string; model: string; urls: string[] }>;
    videos: Array<{ id: string; createdAt: string; prompt: string; model: string; status: string; urls: string[] }>;
    canvases: Array<{ id: string; createdAt: string; updatedAt: string }>;
};

export default function AdminUserProductsPage() {
    const token = useUserStore((state) => state.token);
    const [items, setItems] = useState<UserProductSummary[]>([]);
    const [loading, setLoading] = useState(false);
    const [detail, setDetail] = useState<UserProductDetail | null>(null);
    const [detailOpen, setDetailOpen] = useState(false);

    const load = useCallback(async () => {
        if (!token) return;
        setLoading(true);
        try {
            setItems((await apiGet<UserProductSummary[]>("/api/admin/user-products", undefined, token)) || []);
        } catch (error) {
            message.error(error instanceof Error ? error.message : "读取失败");
        } finally {
            setLoading(false);
        }
    }, [token]);

    useEffect(() => {
        void load();
    }, [load]);

    const openDetail = async (userId: string) => {
        if (!token) return;
        setDetailOpen(true);
        setDetail(null);
        try {
            setDetail(await apiGet<UserProductDetail>(`/api/admin/user-products/${encodeURIComponent(userId)}`, undefined, token));
        } catch (error) {
            message.error(error instanceof Error ? error.message : "读取失败");
        }
    };

    return (
        <Flex vertical gap={16}>
            <Card
                title="用户产物"
                extra={
                    <Button icon={<ReloadOutlined />} loading={loading} onClick={() => void load()}>
                        刷新
                    </Button>
                }
            >
                <Typography.Paragraph type="secondary">
                    按用户聚合生成记录。图片与视频只列记录和地址，画布仅列项目 ID 与时间，不展示完整画布内容。
                </Typography.Paragraph>
                <Table
                    rowKey="userId"
                    size="small"
                    loading={loading}
                    dataSource={items}
                    pagination={{ pageSize: 20, showSizeChanger: false }}
                    locale={{ emptyText: "还没有用户产物" }}
                    columns={[
                        {
                            title: "用户",
                            dataIndex: "username",
                            render: (_, item) => (
                                <Space direction="vertical" size={0}>
                                    <Typography.Text>{item.username || "(未知)"}</Typography.Text>
                                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>{item.userId}</Typography.Text>
                                </Space>
                            ),
                        },
                        { title: "图片", dataIndex: "imageCount", width: 90 },
                        { title: "视频", dataIndex: "videoCount", width: 90 },
                        { title: "画布", dataIndex: "canvasCount", width: 90 },
                        { title: "最近活跃", dataIndex: "lastActiveAt", width: 200, render: (value: string) => value || "—" },
                        {
                            title: "操作",
                            width: 90,
                            render: (_, item) => (
                                <Tooltip title="查看产物">
                                    <Button type="text" size="small" icon={<EyeOutlined />} onClick={() => void openDetail(item.userId)} />
                                </Tooltip>
                            ),
                        },
                    ]}
                />
            </Card>

            <Drawer
                open={detailOpen}
                width={780}
                title={detail ? `产物详情 · ${detail.userId}` : "产物详情"}
                onClose={() => setDetailOpen(false)}
            >
                {detail ? (
                    <Flex vertical gap={24}>
                        <section>
                            <Typography.Title level={5}>图片 {detail.images.length}</Typography.Title>
                            {detail.images.length ? (
                                <Flex vertical gap={12}>
                                    {detail.images.map((item) => (
                                        <Card key={item.id} size="small">
                                            <Flex gap={12} align="start">
                                                <Space size={4} wrap style={{ width: 200 }}>
                                                    {item.urls.length ? item.urls.slice(0, 3).map((url) => <Image key={url} src={url} width={60} height={60} style={{ objectFit: "cover", borderRadius: 6 }} />) : <Tag>无地址</Tag>}
                                                </Space>
                                                <Flex vertical gap={4} style={{ minWidth: 0, flex: 1 }}>
                                                    <Typography.Text strong>{item.title || "(无标题)"}</Typography.Text>
                                                    <Typography.Paragraph ellipsis={{ rows: 3 }} type="secondary" style={{ margin: 0, fontSize: 12 }}>
                                                        {item.prompt}
                                                    </Typography.Paragraph>
                                                    <Space size={8} wrap>
                                                        <Tag>{item.model || "—"}</Tag>
                                                        <Typography.Text type="secondary" style={{ fontSize: 12 }}>{item.createdAt}</Typography.Text>
                                                    </Space>
                                                </Flex>
                                            </Flex>
                                        </Card>
                                    ))}
                                </Flex>
                            ) : (
                                <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="没有图片记录" />
                            )}
                        </section>

                        <section>
                            <Typography.Title level={5}>视频 {detail.videos.length}</Typography.Title>
                            {detail.videos.length ? (
                                <Flex vertical gap={12}>
                                    {detail.videos.map((item) => (
                                        <Card key={item.id} size="small">
                                            <Flex gap={12} align="start">
                                                <Space size={4} wrap style={{ width: 200 }}>
                                                    {item.urls.length ? item.urls.slice(0, 2).map((url) => <video key={url} src={url} width={90} height={60} controls style={{ borderRadius: 6 }} />) : <Tag>无地址</Tag>}
                                                </Space>
                                                <Flex vertical gap={4} style={{ minWidth: 0, flex: 1 }}>
                                                    <Typography.Paragraph ellipsis={{ rows: 3 }} type="secondary" style={{ margin: 0, fontSize: 12 }}>
                                                        {item.prompt}
                                                    </Typography.Paragraph>
                                                    <Space size={8} wrap>
                                                        <Tag>{item.model || "—"}</Tag>
                                                        <Tag color="blue">{item.status || "—"}</Tag>
                                                        <Typography.Text type="secondary" style={{ fontSize: 12 }}>{item.createdAt}</Typography.Text>
                                                    </Space>
                                                </Flex>
                                            </Flex>
                                        </Card>
                                    ))}
                                </Flex>
                            ) : (
                                <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="没有视频记录" />
                            )}
                        </section>

                        <section>
                            <Typography.Title level={5}>画布 {detail.canvases.length}</Typography.Title>
                            {detail.canvases.length ? (
                                <Table
                                    rowKey="id"
                                    size="small"
                                    pagination={false}
                                    dataSource={detail.canvases}
                                    columns={[
                                        { title: "项目 ID", dataIndex: "id" },
                                        { title: "创建", dataIndex: "createdAt", width: 180 },
                                        { title: "更新", dataIndex: "updatedAt", width: 180 },
                                    ]}
                                />
                            ) : (
                                <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="没有画布项目" />
                            )}
                        </section>
                    </Flex>
                ) : null}
            </Drawer>
        </Flex>
    );
}
