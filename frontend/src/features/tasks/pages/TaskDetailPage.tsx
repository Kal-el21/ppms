import { useParams, useNavigate } from "react-router-dom";
import { useState } from "react";
import { useTaskDetail, useUpdateTask, useDeleteTask, useAssignTaskUsers, useAddTaskComment, useTaskComments } from "../hooks/useTasks";
import { Button } from "../../../components/ui/button";
import { Input } from "../../../components/ui/input";
import { Label } from "../../../components/ui/label";
import { Card, CardContent, CardHeader, CardTitle } from "../../../components/ui/card";
import { StatusBadge, getStatusColor } from "../../../components/ui/status-badge";
import { EmptyState } from "../../../components/shared/EmptyState";
import { CardSkeleton } from "../../../components/ui/skeleton";
import { ConfirmDeleteDialog } from "@/components/shared/ConfirmDeleteDialog";
import { useProjectMembers } from "@/features/projects/hooks/useProjects";
import { useProjectAccess } from "@/features/projects/hooks/useProjectAccess";
import { AssigneePicker } from "../components/AssigneePicker";
import { assigneeName } from "../assigneeName";
import type { Task } from "../types";
import { useFormat } from "@/features/branding/hooks/useFormat";

const notFoundIcon = (
  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
    <path d="M9 11l3 3L22 4M21 12v7a2 2 0 01-2 2H5a2 2 0 01-2-2V5a2 2 0 012-2h11" />
  </svg>
);

export default function TaskDetailPage() {
  const { dateTime } = useFormat();
  const { projectId, taskId } = useParams();
  const pId = Number(projectId);
  const tId = Number(taskId);
  const navigate = useNavigate();

  const { data: task, isLoading } = useTaskDetail(pId, tId);
  const { mutate: updateTask, isPending: updating } = useUpdateTask(pId);
  const { mutate: deleteTask, isPending: deleting } = useDeleteTask(pId);
  const { mutate: assignUsers, isPending: assigning } = useAssignTaskUsers(pId);
  const { data: members } = useProjectMembers(pId);
  const { canManage, canContribute } = useProjectAccess(pId);
  const { mutate: addComment, isPending: addingComment } = useAddTaskComment(pId, tId);
  const { data: comments } = useTaskComments(pId, tId);

  // Salinan task saat edit dimulai; versinya dipakai untuk mendeteksi perubahan orang lain.
  const [editing, setEditing] = useState<Task | null>(null);
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [editingAssignees, setEditingAssignees] = useState(false);
  const [newComment, setNewComment] = useState("");
  const [deleteOpen, setDeleteOpen] = useState(false);

  if (isLoading) return <CardSkeleton />;
  if (!task) {
    return (
      <EmptyState
        icon={notFoundIcon}
        title="Task tidak ditemukan"
        description="Task yang Anda cari mungkin telah dihapus atau tidak tersedia."
      />
    );
  }

  const startEdit = () => {
    setTitle(task.title);
    setDescription(task.description || "");
    setEditing(task);
  };

  const handleSave = () => {
    if (!editing || !title.trim()) return;
    // Backend mengganti semua field task, jadi field yang tidak diedit di sini ikut dikirim.
    updateTask(
      {
        taskId: tId,
        payload: {
          title,
          description,
          priority: editing.priority,
          milestone_id: editing.milestone_id,
          start_date: editing.start_date,
          due_date: editing.due_date,
          version: editing.version,
        },
      },
      { onSuccess: () => setEditing(null) }
    );
  };

  const handleDelete = () => {
    setDeleteOpen(true);
  };

  const confirmDelete = () => {
    deleteTask(tId, { onSuccess: () => navigate(-1) });
    setDeleteOpen(false);
  };

  const handleAssign = (added: number[], removed: number[]) => {
    assignUsers({ taskId: tId, added, removed }, { onSuccess: () => setEditingAssignees(false) });
  };

  const handleAddComment = () => {
    if (!newComment.trim()) return;
    addComment(newComment, { onSuccess: () => setNewComment("") });
  };

  return (
    <div className="space-y-6">
      <div className="flex items-start justify-between">
        <h1 className="text-[20px] font-semibold tracking-tight m-0">Task #{task.id} — {task.title}</h1>
      </div>

      <Card>
        <CardHeader><CardTitle>Details</CardTitle></CardHeader>
        <CardContent>
          {!editing ? (
            <div className="space-y-4">
              <div className="flex flex-wrap items-center gap-2">
                <StatusBadge color={getStatusColor(task.status)}>{task.status}</StatusBadge>
                <StatusBadge color={getStatusColor(task.priority)}>{task.priority}</StatusBadge>
              </div>
              <div>
                <p className="text-[12.5px] text-ink-tertiary mb-1">Description</p>
                <p className="text-[13.5px] text-ink-primary m-0">{task.description}</p>
              </div>
            </div>
          ) : (
            <fieldset disabled={updating} className="min-w-0 space-y-3">
              <div>
                <Label>Title</Label>
                <Input value={title} onChange={(e) => setTitle(e.target.value)} />
              </div>
              <div>
                <Label>Description</Label>
                <Input value={description} onChange={(e) => setDescription(e.target.value)} />
              </div>
              <div className="flex gap-2">
                <Button onClick={handleSave}>Save</Button>
                <Button variant="outline" onClick={() => setEditing(null)}>Cancel</Button>
              </div>
            </fieldset>
          )}

          {canManage && (
            <div className="mt-4 flex gap-2">
              <Button onClick={() => (editing ? setEditing(null) : startEdit())}>{editing ? "Close" : "Edit Task"}</Button>
              <Button variant="danger" onClick={handleDelete} disabled={deleting}>Delete</Button>
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader><CardTitle>Assignees</CardTitle></CardHeader>
        <CardContent>
          {editingAssignees ? (
            <AssigneePicker
              members={members}
              value={task.assignee_ids}
              saving={assigning}
              onSave={handleAssign}
              onCancel={() => setEditingAssignees(false)}
            />
          ) : (
            <div className="flex items-center justify-between gap-3">
              <p className="text-[13.5px] text-ink-primary m-0">
                {task.assignee_ids.length ? task.assignee_ids.map((id) => assigneeName(members, id)).join(", ") : "Belum ada assignee"}
              </p>
              {canManage && <Button variant="outline" onClick={() => setEditingAssignees(true)}>Ubah assignee</Button>}
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader><CardTitle>Comments</CardTitle></CardHeader>
        <CardContent>
          <div className="space-y-3">
            {(comments?.data || []).map((c) => (
              <div key={c.id} className="border-b border-border pb-2">
                <p className="text-[12.5px] text-ink-primary m-0">
                  <strong>{c.user_name}</strong> — {dateTime(c.created_at)}
                </p>
                <p className="text-[13px] text-ink-secondary m-0 mt-0.5">{c.comment}</p>
              </div>
            ))}

            {canContribute && (
              <div className="mt-3">
                <Input placeholder="Add comment..." value={newComment} onChange={(e) => setNewComment(e.target.value)} />
                <div className="mt-2"><Button onClick={handleAddComment} disabled={addingComment}>Add Comment</Button></div>
              </div>
            )}
          </div>
        </CardContent>
      </Card>

      <ConfirmDeleteDialog
        open={deleteOpen}
        title="Hapus task"
        description="Apakah Anda yakin ingin menghapus task ini?"
        onConfirm={confirmDelete}
        onCancel={() => setDeleteOpen(false)}
        isDeleting={deleting}
      />
    </div>
  );
}
