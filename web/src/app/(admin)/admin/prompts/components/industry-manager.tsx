"use client";

import { DeleteOutlined, PlusOutlined } from "@ant-design/icons";
import { Button, Flex, Input, Modal, Space, Table, Typography, message } from "antd";
import { useEffect, useState } from "react";

import { useUserStore } from "@/stores/use-user-store";
import { deleteAdminPromptIndustry, fetchPromptIndustries, saveAdminPromptIndustry, type PromptIndustry } from "@/services/api/prompts";

/** 行业分类管理弹窗：管理员自建的展示分类，与同步分组互不影响。 */
export function IndustryManager({ open, onClose }: { open: boolean; onClose: () => void }) {
    const token = useUserStore((state) => state.token);
    const [items, setItems] = useState<PromptIndustry[]>([]);
    const [name, setName] = useState("");
    const [loading, setLoading] = useState(false);

    useEffect(() => {
        if (!open) return;
        void fetchPromptIndustries()
            .then((result) => setItems(result || []))
            .catch(() => undefined);
    }, [open]);

    async function reload() {
        setItems((await fetchPromptIndustries()) || []);
    }

    async function add() {
        if (!token || !name.trim()) return;
        setLoading(true);
        try {
            await saveAdminPromptIndustry(token, { name: name.trim(), sort: items.length });
            setName("");
            await reload();
            message.success("分类已添加");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "添加失败");
        } finally {
            setLoading(false);
        }
    }

    async function remove(id: string) {
        if (!token) return;
        setLoading(true);
        try {
            await deleteAdminPromptIndustry(token, id);
            await reload();
            message.success("分类已删除");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "删除失败");
        } finally {
            setLoading(false);
        }
    }

    return (
        <Modal open={open} title="行业分类" width={560} onCancel={onClose} footer={null} destroyOnHidden>
            <Flex vertical gap={12}>
                <Typography.Text type="secondary">用户端会按这里的分类筛选提示词，可以配合批量标注整理同步内容。</Typography.Text>
                <Space.Compact style={{ width: "100%" }}>
                    <Input value={name} placeholder="例如：电商、建筑设计、人像摄影" onChange={(event) => setName(event.target.value)} onPressEnter={() => void add()} />
                    <Button type="primary" icon={<PlusOutlined />} loading={loading} onClick={() => void add()}>
                        添加
                    </Button>
                </Space.Compact>
                <Table
                    size="small"
                    rowKey="id"
                    dataSource={items}
                    pagination={false}
                    locale={{ emptyText: "还没有行业分类" }}
                    columns={[
                        { title: "名称", dataIndex: "name" },
                        { title: "排序", dataIndex: "sort", width: 80 },
                        {
                            title: "操作",
                            width: 80,
                            render: (_, item) => <Button danger type="text" size="small" icon={<DeleteOutlined />} onClick={() => void remove(item.id)} />,
                        },
                    ]}
                />
            </Flex>
        </Modal>
    );
}