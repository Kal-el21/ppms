import { useState } from "react";
import { Navigate, Outlet, useLocation } from "react-router-dom";
import { useAuth } from "../features/auth/context/AuthContext";
import { Button } from "../components/ui/button";
import type { SystemRole } from "../types";

interface ProtectedRouteProps {
  allowedRoles?: SystemRole[];
}

function PageLoader() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-surface-secondary">
      <div className="flex flex-col items-center gap-3">
        <div className="h-8 w-8 rounded-lg bg-gradient-to-br from-primary-600 to-danger-600 animate-pulse" />
        <p className="text-[13px] text-ink-tertiary">Memuat...</p>
      </div>
    </div>
  );
}

function LoadFailed({ message, onRetry }: { message: string; onRetry: () => Promise<void> }) {
  const [retrying, setRetrying] = useState(false);
  const retry = async () => {
    setRetrying(true);
    await onRetry();
    setRetrying(false);
  };

  return (
    <div role="alert" className="flex min-h-screen flex-col items-center justify-center gap-3 bg-surface-secondary p-6 text-center">
      <p className="text-[15px] font-semibold m-0">Halaman belum bisa dimuat</p>
      <p className="text-[13px] text-ink-secondary m-0">{message}</p>
      <Button variant="primary" onClick={retry} disabled={retrying}>{retrying ? "Memuat..." : "Coba lagi"}</Button>
    </div>
  );
}

export default function ProtectedRoute({ allowedRoles }: ProtectedRouteProps) {
  const { isAuthenticated, isLoading, loadError, loadUser, user } = useAuth();
  const { pathname, search } = useLocation();

  if (isLoading) return <PageLoader />;

  if (loadError) return <LoadFailed message={loadError} onRetry={loadUser} />;

  if (!isAuthenticated) return <Navigate to="/login" replace state={{ from: pathname + search }} />;

  if (user?.must_change_password && pathname !== "/ganti-password") {
    return <Navigate to="/ganti-password" replace />;
  }

  if (allowedRoles && user && !allowedRoles.includes(user.system_role)) {
    return <Navigate to="/dashboard" replace />;
  }

  return <Outlet />;
}