import type { ProjectMember } from "@/features/projects/types";

export function assigneeName(members: ProjectMember[] | undefined, userId: number): string {
  if (!members) return "...";
  return members.find((m) => m.user_id === userId)?.user_name ?? "Mantan anggota";
}
