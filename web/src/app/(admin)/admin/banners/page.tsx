"use client";

import { DeleteOutlined, DownOutlined, EditOutlined, PlusOutlined, ReloadOutlined, SaveOutlined, UpOutlined } from "@ant-design/icons";
import { App, Button, Card, Flex, Form, Image, Input, Modal, Space, Switch, Table, Tag, Tooltip, Typography } from "antd";

import { BannerImageUpload } from "./components/banner-image-upload";
import { useState } from "react";

import type { Banner } from "@/services/api/banners";
import { emptyBannerDraft, useAdminBanners, type BannerDraft } from "./use-admin-banners";

const imageFallback = "/logo.svg";

function draftOf(item: Banner): BannerDraft {
    return { imageUrl: item.imageUrl, title: item.title, subtitle: item.subtitle, link: item.link, enabled: item.enabled };
}

export default function AdminBannersPage() {
    const { modal } = App.useApp();
    const { banners, isLoading, dirty, save, refresh, addBanner, updateBanner, removeBanner, toggleBanner, moveBanner } = useAdminBanners();
    const [form] = Form.useForm<BannerDraft>();
    const [editingIndex, setEditingIndex] = useState<number | null>(null);
    const [editorOpen, setEditorOpen] = useState(false);

    const openEditor = (index: number | null) => {
        form.resetFields();
        form.setFieldsValue(index === null || !banners[index] ? emptyBannerDraft() : draftOf(banners[index]));
        setEditingIndex(index);
        setEditorOpen(true);
    };

    const closeEditor = () => setEditorOpen(false);

    const submitEditor = async () => {
        const value = await form.validateFields();
        const banner: BannerDraft = { imageUrl: value.imageUrl.trim(), title: value.title?.trim() || "", subtitle: value.subtitle?.trim() || "", link: value.link?.trim() || "", enabled: value.enabled ?? true };
        if (editingIndex === null) addBanner(banner);
        else updateBanner(editingIndex, banner);
        setEditorOpen(false);
    };

    const confirmRemove = (index: number) => {
        modal.confirm({
            title: "删除轮播图",
            content: banners[index]?.title || banners[index]?.imageUrl || "未命名轮播图",
            okButtonProps: { danger: true },
            okText: "删除",
            cancelText: "取消",
            onOk: () => removeBanner(index),
        });
    };

    const columns = [
        {
            title: "预览",
            dataIndex: "imageUrl",
            width: 96,
            render: (_: unknown, item: Banner) => <Image src={item.imageUrl} alt={item.title} width={72} height={40} style={{ objectFit: "cover", borderRadius: 6 }} preview={{ mask: "放大" }} fallback={imageFallback} />,
        },
        {
            title: "标题",
            dataIndex: "title",
            width: 180,
            render: (_: unknown, item: Banner, index: number) => (
                <Flex vertical gap={2}>
                    <Typography.Link strong ellipsis style={{ maxWidth: 180, display: "block" }} onClick={() => openEditor(index)}>
                        {item.title || "未命名轮播图"}
                    </Typography.Link>
                    <Typography.Text type="secondary" ellipsis style={{ maxWidth: 180, display: "block" }}>
                        {item.subtitle || "无副标题"}
                    </Typography.Text>
                </Flex>
            ),
        },
        {
            title: "链接",
            dataIndex: "link",
            width: 200,
            render: (_: unknown, item: Banner) =>
                item.link ? (
                    <Typography.Link href={item.link} target="_blank" rel="noreferrer" ellipsis style={{ maxWidth: 200, display: "block" }}>
                        {item.link}
                    </Typography.Link>
                ) : (
                    <Typography.Text type="secondary">未设置</Typography.Text>
                ),
        },
        {
            title: "图片地址",
            dataIndex: "imageUrl",
            width: 200,
            render: (_: unknown, item: Banner) => (
                <Typography.Text type="secondary" ellipsis style={{ maxWidth: 200, display: "block" }} copyable={{ text: item.imageUrl }}>
                    {item.imageUrl}
                </Typography.Text>
            ),
        },
        {
            title: "排序",
            key: "sort",
            width: 96,
            render: (_: unknown, __: Banner, index: number) => (
                <Space size={0}>
                    <Tag style={{ marginInlineEnd: 6 }}>{index + 1}</Tag>
                    <Tooltip title="上移">
                        <Button type="text" size="small" icon={<UpOutlined />} disabled={index === 0} onClick={() => moveBanner(index, -1)} />
                    </Tooltip>
                    <Tooltip title="下移">
                        <Button type="text" size="small" icon={<DownOutlined />} disabled={index === banners.length - 1} onClick={() => moveBanner(index, 1)} />
                    </Tooltip>
                </Space>
            ),
        },
        {
            title: "启用",
            dataIndex: "enabled",
            width: 88,
            render: (_: unknown, item: Banner, index: number) => <Switch size="small" checked={item.enabled} onChange={(checked) => toggleBanner(index, checked)} />,
        },
        {
            title: "操作",
            key: "actions",
            width: 96,
            render: (_: unknown, __: Banner, index: number) => (
                <Space size={4}>
                    <Tooltip title="编辑">
                        <Button type="text" size="small" icon={<EditOutlined />} onClick={() => openEditor(index)} />
                    </Tooltip>
                    <Tooltip title="删除">
                        <Button danger type="text" size="small" icon={<DeleteOutlined />} onClick={() => confirmRemove(index)} />
                    </Tooltip>
                </Space>
            ),
        },
    ];

    return (
        <main style={{ padding: 24 }}>
            <Card variant="borderless">
                <Flex vertical gap={16}>
                    <Flex align="center" justify="space-between" gap={12} wrap>
                        <Flex align="center" gap={12}>
                            <Typography.Title level={5} style={{ margin: 0 }}>
                                首页轮播图
                            </Typography.Title>
                            <Typography.Text type="secondary">共 {banners.length} 张，仅启用项在首页按顺序展示；全部关闭时首页回退到内置兜底图。</Typography.Text>
                            {dirty ? <Tag color="orange">有未保存修改</Tag> : null}
                        </Flex>
                        <Space>
                            <Button icon={<ReloadOutlined />} onClick={refresh} disabled={isLoading}>
                                重新加载
                            </Button>
                            <Button icon={<PlusOutlined />} onClick={() => openEditor(null)}>
                                新增轮播图
                            </Button>
                            <Button type="primary" icon={<SaveOutlined />} loading={isLoading} disabled={!dirty} onClick={save}>
                                保存
                            </Button>
                        </Space>
                    </Flex>
                    <Table<Banner> rowKey={(item) => item.id} size="middle" columns={columns} dataSource={banners} pagination={false} scroll={{ x: 956 }} locale={{ emptyText: "还没有轮播图，点击「新增轮播图」添加" }} />
                </Flex>
            </Card>
            <Modal open={editorOpen} title={editingIndex === null ? "新增轮播图" : "编辑轮播图"} okText="确定" cancelText="取消" width={640} onOk={submitEditor} onCancel={closeEditor}>
                <Form form={form} layout="vertical" initialValues={emptyBannerDraft()}>
                    <Form.Item name="imageUrl" label="图片" rules={[{ required: true, message: "请先上传图片" }]}>
                        <BannerImageUpload />
                    </Form.Item>
                    <Form.Item name="title" label="标题">
                        <Input placeholder="用于展示与无障碍描述" />
                    </Form.Item>
                    <Form.Item name="subtitle" label="副标题">
                        <Input placeholder="可选" />
                    </Form.Item>
                    <Form.Item name="link" label="跳转链接">
                        <Input placeholder="可选，点击轮播图时打开" />
                    </Form.Item>
                    <Form.Item name="enabled" label="启用" valuePropName="checked">
                        <Switch />
                    </Form.Item>
                </Form>
            </Modal>
        </main>
    );
}
