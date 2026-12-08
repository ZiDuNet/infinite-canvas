"use client";

import { DeleteOutlined, PlusOutlined } from "@ant-design/icons";
import { App, Button, Card, Flex, Form, Input, Modal, Space, Table, Typography } from "antd";
import { useCallback, useEffect, useState } from "react";

import { fetchAdminSettings, saveAdminSettings, type AdminSettings } from "@/services/api/admin";
import { useUserStore } from "@/stores/use-user-store";

type Announcement = { text: string; linkText?: string; linkUrl?: string };

const emptyDraft: Announcement = { text: "", linkText: "", linkUrl: "" };

/**
 * 顶部条幅公告。
 *
 * 数据存在 public settings 里（它本来就是要公开的内容），保存时把整份 settings
 * 回传，因此这里必须基于最近一次加载的结果改写，不能只提交 announcements。
 */
export default function AnnouncementsPage() {
    const { message } = App.useApp();
    const token = useUserStore((state) => state.token);
    const [settings, setSettings] = useState<AdminSettings | null>(null);
    const [items, setItems] = useState<Announcement[]>([]);
    const [loading, setLoading] = useState(true);
    const [saving, setSaving] = useState(false);
    const [editorOpen, setEditorOpen] = useState(false);
    const [editingIndex, setEditingIndex] = useState<number | null>(null);
    const [form] = Form.useForm<Announcement>();

    const load = useCallback(async () => {
        if (!token) return;
        setLoading(true);
        try {
            const data = await fetchAdminSettings(token);
            setSettings(data);
            setItems(data.public.announcements ?? []);
        } catch (error) {
            message.error(error instanceof Error ? error.message : "读取设置失败");
        } finally {
            setLoading(false);
        }
    }, [token, message]);

    useEffect(() => {
        void load();
    }, [load]);

    async function persist(next: Announcement[]) {
        if (!token || !settings) return;
        setSaving(true);
        try {
            const payload: AdminSettings = { ...settings, public: { ...settings.public, announcements: next } };
            await saveAdminSettings(token, payload);
            setSettings(payload);
            setItems(next);
            message.success("已保存");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "保存失败");
        } finally {
            setSaving(false);
        }
    }

    function openEditor(index: number | null) {
        setEditingIndex(index);
        form.setFieldsValue(index === null ? emptyDraft : items[index]);
        setEditorOpen(true);
    }

    async function submitEditor() {
        const value = await form.validateFields();
        const draft: Announcement = {
            text: value.text.trim(),
            linkText: value.linkText?.trim() || "",
            linkUrl: value.linkUrl?.trim() || "",
        };
        // 只有文案没有链接、或只有链接没有文案时，清掉另一半避免出现悬空链接
        if (!draft.linkText || !draft.linkUrl) {
            draft.linkText = "";
            draft.linkUrl = "";
        }

        const next = editingIndex === null
            ? [...items, draft]
            : items.map((item, index) => (index === editingIndex ? draft : item));

        setEditorOpen(false);
        await persist(next);
    }

    async function remove(index: number) {
        await persist(items.filter((_, current) => current !== index));
    }

    async function move(index: number, offset: number) {
        const target = index + offset;
        if (target < 0 || target >= items.length) return;
        const next = [...items];
        [next[index], next[target]] = [next[target], next[index]];
        await persist(next);
    }

    return (
        <Card
            title="顶部公告"
            extra={
                <Button type="primary" icon={<PlusOutlined />} onClick={() => openEditor(null)}>
                    新增公告
                </Button>
            }
        >
            <Typography.Paragraph type="secondary">
                显示在页面顶部，多条时自动轮播。没有公告时整条不展示。留空链接则只显示文案。
            </Typography.Paragraph>

            <Table
                rowKey={(_, index) => String(index)}
                loading={loading}
                dataSource={items}
                pagination={false}
                locale={{ emptyText: "还没有公告，添加一条试试" }}
                columns={[
                    { title: "文案", dataIndex: "text", render: (text: string) => <span style={{ whiteSpace: "pre-wrap" }}>{text}</span> },
                    { title: "链接文字", dataIndex: "linkText", width: 140, render: (text?: string) => text || <Typography.Text type="secondary">—</Typography.Text> },
                    { title: "链接地址", dataIndex: "linkUrl", width: 220, render: (url?: string) => url ? <Typography.Text ellipsis style={{ maxWidth: 200 }} copyable={{ text: url }}>{url}</Typography.Text> : <Typography.Text type="secondary">—</Typography.Text> },
                    {
                        title: "操作",
                        width: 210,
                        render: (_: unknown, __: Announcement, index: number) => (
                            <Space size={4}>
                                <Button size="small" disabled={index === 0} onClick={() => void move(index, -1)}>上移</Button>
                                <Button size="small" disabled={index === items.length - 1} onClick={() => void move(index, 1)}>下移</Button>
                                <Button size="small" onClick={() => openEditor(index)}>编辑</Button>
                                <Button size="small" danger icon={<DeleteOutlined />} onClick={() => void remove(index)}>删除</Button>
                            </Space>
                        ),
                    },
                ]}
            />

            <Modal
                open={editorOpen}
                title={editingIndex === null ? "新增公告" : "编辑公告"}
                okText="保存"
                cancelText="取消"
                confirmLoading={saving}
                onOk={() => void submitEditor()}
                onCancel={() => setEditorOpen(false)}
                destroyOnHidden
            >
                <Form form={form} layout="vertical" initialValues={emptyDraft}>
                    <Form.Item name="text" label="公告文案" rules={[{ required: true, message: "请填写公告文案" }]}>
                        <Input.TextArea rows={3} placeholder="例如：新模型已上线，欢迎体验" />
                    </Form.Item>
                    <Form.Item name="linkText" label="链接文字" extra="留空则整条只显示文案">
                        <Input placeholder="例如：查看详情" />
                    </Form.Item>
                    <Form.Item name="linkUrl" label="链接地址">
                        <Input placeholder="https://..." />
                    </Form.Item>
                </Form>
                <Flex justify="end">
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                        保存后立即对所有访客生效
                    </Typography.Text>
                </Flex>
            </Modal>
        </Card>
    );
}
