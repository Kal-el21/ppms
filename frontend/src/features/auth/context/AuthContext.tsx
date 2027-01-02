import {
  createContext,
  useContext,
  useState,
  useEffect,
  useCallback,
  type ReactNode,
} from "react";
import axiosInstance, { SESSION_ENDED_EVENT } from "../../../api/axiosInstance";
import { queryClient } from "../../../lib/queryClient";
import type { ApiResponse, User } from "../../../types";

interface AuthContextValue {
  user: User | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  // Terisi kalau profil gagal dimuat karena gangguan, bukan karena sesi berakhir.
  loadError: string | null;
  // Memuat profil dari backend; dipakai saat aplikasi dibuka dan untuk tombol coba lagi.
  loadUser: () => Promise<void>;
  // Dipanggil setelah backend menerima login dan memasang cookie sesi.
  login: () => Promise<void>;
  // updateUser untuk update partial user data di context (setelah edit profile dll)
  // tanpa harus re-fetch dari API.
  updateUser: (partial: Partial<User>) => void;
  logout: () => void;
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  const [loadError, setLoadError] = useState<string | null>(null);

  const loadUser = useCallback(async () => {
    try {
      const res = await axiosInstance.get<ApiResponse<User>>("/me");
      setUser(res.data.data);
      setLoadError(null);
    } catch (error: any) {
      setUser(null);
      setLoadError(
        error.response?.status === 401
          ? null
          : error.friendlyMessage || "Server tidak bisa dihubungi. Periksa koneksi Anda."
      );
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    loadUser();

    const endSession = () => setUser(null);
    window.addEventListener(SESSION_ENDED_EVENT, endSession);
    return () => window.removeEventListener(SESSION_ENDED_EVENT, endSession);
  }, [loadUser]);

  const login = useCallback(async () => {
    // Data akun sebelumnya di tab ini tidak boleh terlihat oleh akun yang baru masuk.
    // Identitas aplikasi sama untuk semua akun dan sedang dipakai di akar aplikasi, jadi dibiarkan.
    queryClient.removeQueries({ predicate: (query) => query.queryKey[0] !== "branding" });
    await loadUser();
  }, [loadUser]);

  const updateUser = useCallback((partial: Partial<User>) => {
    setUser((prev) => (prev ? { ...prev, ...partial } : prev));
  }, []);

  // Muat ulang penuh, supaya semua data akun ini hilang dari memori tab.
  const logout = useCallback(() => window.location.assign("/login"), []);

  return (
    <AuthContext.Provider
      value={{
        user,
        isAuthenticated: !!user,
        isLoading,
        loadError,
        loadUser,
        login,
        updateUser,
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) throw new Error("useAuth must be used within AuthProvider");
  return context;
}