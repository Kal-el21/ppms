import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import ProtectedRoute from "./ProtectedRoute";
import { useApplyLanguage } from "@/i18n";
import { useApplyBranding } from "@/features/branding/hooks/useBranding";
import DashboardLayout from "../components/layout/DashboardLayout";
import LoginPage from "../features/auth/pages/LoginPage";
import GantiPasswordPage from "../features/auth/pages/GantiPasswordPage";
import DashboardPage from "../features/dashboard/pages/DashboardPage";
import UsersPage from "../features/users/pages/UsersPage";
import DivisionsPage from "../features/divisions/pages/DivisionsPage";
import RequestListPage from "../features/project-requests/pages/RequestListPage";
import RequestFormPage from "../features/project-requests/pages/RequestFormPage";
import RequestDetailPage from "../features/project-requests/pages/RequestDetailPage";
import ProjectListPage from "../features/projects/pages/ProjectListPage";
import ProjectDetailPage from "../features/projects/pages/ProjectDetailPage";
import AdminCreateProjectPage from "../features/projects/pages/AdminCreateProjectPage";
import DeadlinePage from "../features/projects/pages/DeadlinePage";
import TaskDetailPage from "../features/tasks/pages/TaskDetailPage";
import MilestoneDetailPage from "../features/milestones/pages/MilestoneDetailPage";
import AuditLogPage from "@/features/audit/pages/AuditLogPage";
import ReportingPage from "@/features/reporting/pages/ReportingPage";
import NotificationPreferencesPage from "@/features/notifications/pages/NotificationPreferencesPage";
import SettingsPage from "@/features/settings/pages/SettingsPage";
import BudgetYearSettingsPage from "@/features/budgets/pages/BudgetYearSettingsPage";
import ApprovalWorkflowPage from "@/features/approval/pages/ApprovalWorkflowPage";
import BrandingSettingsPage from "@/features/branding/pages/BrandingSettingsPage";
import ImportExportPage from "@/features/import-export/pages/ImportExportPage";


function AppRouter() {
  useApplyBranding();
  useApplyLanguage();
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />

        <Route element={<ProtectedRoute />}>
          <Route path="/ganti-password" element={<GantiPasswordPage />} />
          <Route element={<DashboardLayout />}>
            <Route path="/dashboard" element={<DashboardPage />} />
            <Route path="/divisions" element={<DivisionsPage />} />
            <Route path="/projects" element={<ProjectListPage />} />
            <Route path="/projects/:id" element={<ProjectDetailPage />} />
            <Route path="/projects/deadline" element={<DeadlinePage />} />
            <Route path="/projects/:projectId/tasks/:taskId" element={<TaskDetailPage />} />
            <Route path="/projects/:projectId/milestones/:milestoneId" element={<MilestoneDetailPage />} />
            <Route path="/notification-preferences" element={<NotificationPreferencesPage />} />
            <Route path="/settings" element={<SettingsPage />} />

            <Route element={<ProtectedRoute allowedRoles={["ADMIN", "USER"]} />}>
              <Route path="/project-requests" element={<RequestListPage />} />
              <Route path="/project-requests/new" element={<RequestFormPage />} />
              <Route path="/project-requests/:id" element={<RequestDetailPage />} />
              <Route path="/project-requests/:id/edit" element={<RequestFormPage />} />
              <Route path="/reporting" element={<ReportingPage />} />
            </Route>

            <Route element={<ProtectedRoute allowedRoles={["ADMIN"]} />}>
              <Route path="/users" element={<UsersPage />} />
              <Route path="/audit-logs" element={<AuditLogPage />} />
              <Route path="/approval-workflows" element={<ApprovalWorkflowPage />} />
              <Route path="/settings/budget-years" element={<BudgetYearSettingsPage />} />
              <Route path="/settings/import-export" element={<ImportExportPage />} />
              <Route path="/settings/branding" element={<BrandingSettingsPage />} />
              <Route path="/projects/new" element={<AdminCreateProjectPage />} />
            </Route>
          </Route>
        </Route>

        <Route path="/" element={<Navigate to="/dashboard" replace />} />
      </Routes>
    </BrowserRouter>
  );
}

export default AppRouter;
