import { useAuth } from "@/features/auth/context/AuthContext";
import { useProjectMembers } from "./useProjects";

/** Hak user yang sedang login di project ini, mengikuti aturan role di backend. */
export function useProjectAccess(projectId: number) {
  const { user } = useAuth();
  const { data: members } = useProjectMembers(projectId);
  const role = members?.find((m) => m.user_id === user?.id)?.project_role;
  const isAdmin = user?.system_role === "ADMIN";
  const canManage = isAdmin || role === "PROJECT_MANAGER";
  return { userId: user?.id, role, isAdmin, canManage, canContribute: canManage || role === "MEMBER" };
}
