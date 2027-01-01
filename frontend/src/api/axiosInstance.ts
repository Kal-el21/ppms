import axios from "axios";
import { getErrorMessage } from "../lib/errorMessages";

const axiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || "/api/v1",
  headers: {
    "Content-Type": "application/json",
  },
  // withCredentials WAJIB true agar browser menyertakan httpOnly cookie
  // (access token, refresh token, csrf token) di setiap request — tanpa ini,
  // cookie tidak pernah terkirim sama sekali meskipun ada di browser.
  withCredentials: true,
});

function getCSRFTokenFromCookie(): string | null {
  // CSRF cookie SENGAJA tidak httpOnly (lihat backend cookie.go), jadi bisa
  // dibaca di sini untuk disertakan sebagai header di setiap request mutasi.
  const match = document.cookie.match(/(?:^|;\s*)ppms_csrf_token=([^;]*)/);
  return match ? decodeURIComponent(match[1]) : null;
}

axiosInstance.interceptors.request.use((config) => {
  const method = config.method?.toUpperCase();
  if (method && !["GET", "HEAD", "OPTIONS"].includes(method)) {
    const csrfToken = getCSRFTokenFromCookie();
    if (csrfToken) {
      config.headers["X-CSRF-Token"] = csrfToken;
    }
  }
  return config;
});

// Dikirim saat backend memastikan sesi sudah berakhir; AuthContext yang mengarahkan ke login.
export const SESSION_ENDED_EVENT = "ppms:session-ended";

// Endpoint yang 401-nya bukan karena access token kedaluwarsa, jadi tidak perlu refresh.
const NO_REFRESH_URL = /\/auth\/(login|verify-otp|resend-otp|logout)/;

// Satu refresh dipakai bersama oleh semua request yang gagal pada saat yang sama.
let refreshing: Promise<unknown> | null = null;

function refreshSession() {
  refreshing ??= axios
    .post(`${axiosInstance.defaults.baseURL}/auth/refresh`, {}, { withCredentials: true })
    .then((res) => {
      // Tanpa data: tab lain baru saja refresh. Beri waktu sampai cookie dari tab itu terpasang.
      if (!res.data?.data) return new Promise((resolve) => setTimeout(resolve, 500));
    })
    .finally(() => {
      refreshing = null;
    });
  return refreshing;
}

function addFriendlyMessage(error: any) {
  const data = error.response?.data;
  if (data?.code) {
    error.friendlyMessage = getErrorMessage(data.code, data.message, data.fields);
  }
}

axiosInstance.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config;

    // Permintaan berkas (responseType blob) menerima error JSON sebagai Blob juga.
    if (error.response?.data instanceof Blob) {
      error.response.data = await error.response.data.text().then(JSON.parse).catch(() => null);
    }

    addFriendlyMessage(error);

    if (error.response?.data?.code === "PASSWORD_CHANGE_REQUIRED") {
      if (window.location.pathname !== "/ganti-password") {
        window.location.assign("/ganti-password");
      }
    }

    if (error.response?.status === 401 && !originalRequest._retry && !NO_REFRESH_URL.test(originalRequest.url ?? "")) {
      originalRequest._retry = true;

      try {
        // Refresh token dikirim otomatis via cookie (path-scoped ke /api/v1/auth).
        await refreshSession();
      } catch (refreshError: any) {
        // Hanya 401 yang berarti sesi berakhir. Gangguan jaringan atau server diteruskan sebagai
        // error biasa supaya pengguna tidak terlempar ke login.
        if (refreshError.response?.status === 401) {
          window.dispatchEvent(new Event(SESSION_ENDED_EVENT));
          return Promise.reject(error);
        }
        addFriendlyMessage(refreshError);
        return Promise.reject(refreshError);
      }

      return axiosInstance(originalRequest);
    }

    // Masih 401 sesudah refresh berhasil: browser tidak memegang cookie yang sah. Endpoint /auth/
    // dikecualikan karena 401-nya bisa berarti password lama salah.
    if (error.response?.status === 401 && originalRequest._retry && !originalRequest.url?.includes("/auth/")) {
      window.dispatchEvent(new Event(SESSION_ENDED_EVENT));
    }

    return Promise.reject(error);
  }
);

export default axiosInstance;
