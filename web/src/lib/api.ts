import type {
  User,
  Song,
  Album,
  Artist,
  Playlist,
  PlayHistory,
  SearchResults,
  Stats,
  Insights,
  Lyrics,
  MediaToken,
  ScanStatus,
  SystemInfo,
  StreamingOptions,
  HomeData,
  FavoritesData,
  AlbumDetail,
  ArtistDetail,
  Page,
  BrowseQuery,
  SongSort,
  AlbumSort,
  ArtistSort,
  PlayerState,
  SavedPlayerState,
  Conversation,
  ConversationMessage,
  Wrapped,
} from "./types";

const API_URL_KEY = "korus_api_url";
const ACCESS_TOKEN_KEY = "korus_access_token";
const REFRESH_TOKEN_KEY = "korus_refresh_token";

export function getApiUrl(): string {
  if (typeof localStorage === "undefined") return "/api";
  return localStorage.getItem(API_URL_KEY) || "/api";
}

export function getAccessToken(): string | null {
  if (typeof localStorage === "undefined") return null;
  return localStorage.getItem(ACCESS_TOKEN_KEY);
}

function getRefreshToken(): string | null {
  if (typeof localStorage === "undefined") return null;
  return localStorage.getItem(REFRESH_TOKEN_KEY);
}

export function setApiUrl(url: string): void {
  localStorage.setItem(API_URL_KEY, url);
}

export function setTokens(access: string, refresh: string): void {
  localStorage.setItem(ACCESS_TOKEN_KEY, access);
  localStorage.setItem(REFRESH_TOKEN_KEY, refresh);
}

export function clearTokens(): void {
  localStorage.removeItem(ACCESS_TOKEN_KEY);
  localStorage.removeItem(REFRESH_TOKEN_KEY);
}

let isRefreshing = false;
let refreshPromise: Promise<boolean> | null = null;

async function refreshTokens(): Promise<boolean> {
  if (isRefreshing && refreshPromise) {
    return refreshPromise;
  }

  const refreshToken = getRefreshToken();
  if (!refreshToken) return false;

  isRefreshing = true;
  refreshPromise = (async () => {
    try {
      const res = await fetch(`${getApiUrl()}/auth/refresh`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: refreshToken }),
      });

      if (!res.ok) {
        clearTokens();
        return false;
      }

      const data = await res.json();
      setTokens(data.access_token, data.refresh_token);
      return true;
    } catch {
      clearTokens();
      return false;
    } finally {
      isRefreshing = false;
      refreshPromise = null;
    }
  })();

  return refreshPromise;
}

let sessionExpired: () => void = () => {};

export function onSessionExpired(handler: () => void): void {
  sessionExpired = handler;
}

export async function refreshSession(): Promise<boolean> {
  const refreshed = await refreshTokens();
  if (!refreshed) sessionExpired();
  return refreshed;
}

export async function authorizedFetch(
  path: string,
  options: RequestInit = {},
): Promise<Response> {
  const send = (token: string | null) =>
    fetch(`${getApiUrl()}${path}`, {
      ...options,
      headers: {
        ...((options.headers as Record<string, string>) || {}),
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
    });

  const token = getAccessToken();
  const res = await send(token);
  if (res.status !== 401 || !token) return res;
  if (!(await refreshSession())) throw new ApiError(401, "Session expired");
  return send(getAccessToken());
}

export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

export async function apiError(res: Response): Promise<ApiError> {
  const body: { error?: string; message?: string } = await res
    .json()
    .catch(() => ({}));
  return new ApiError(res.status, body.error || body.message || res.statusText);
}

async function parse<T>(res: Response): Promise<T> {
  if (!res.ok) throw await apiError(res);
  if (res.status === 204) return {} as T;
  return res.json();
}

function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  return authorizedFetch(path, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...((options.headers as Record<string, string>) || {}),
    },
  }).then((res) => parse<T>(res));
}

function upload<T>(path: string, field: string, file: File): Promise<T> {
  const body = new FormData();
  body.append(field, file);
  return authorizedFetch(path, { method: "POST", body }).then((res) =>
    parse<T>(res),
  );
}

function browse<T, S extends string>(
  kind: string,
  query: BrowseQuery<S>,
  limit: number,
  offset: number,
  signal?: AbortSignal,
) {
  const params = new URLSearchParams({
    sort: query.sort,
    order: query.order,
    limit: String(limit),
    offset: String(offset),
  });
  if (query.q) params.set("q", query.q);
  return request<Page<T>>(`/library/${kind}?${params}`, { signal });
}

function songIds(method: "POST" | "DELETE", path: string, ids: number[]) {
  return request<{ success: boolean }>(path, {
    method,
    body: JSON.stringify({ song_ids: ids }),
  });
}

export const api = {
  login: (username: string, password: string) =>
    request<{ access_token: string; refresh_token: string; user: User }>(
      "/auth/login",
      {
        method: "POST",
        body: JSON.stringify({ username, password }),
      },
    ),

  register: (username: string, email: string, password: string) =>
    request<{ access_token: string; refresh_token: string; user: User }>(
      "/auth/register",
      {
        method: "POST",
        body: JSON.stringify({ username, email, password }),
      },
    ),

  logout: () =>
    request<{ success: boolean }>("/auth/logout", { method: "POST" }),

  me: () => request<User>("/auth/me"),

  completeOnboarding: () =>
    request<{ success: boolean }>("/auth/onboarded", { method: "POST" }),

  browseSongs: (query: BrowseQuery<SongSort>, limit: number, offset = 0, signal?: AbortSignal) =>
    browse<Song, SongSort>("songs", query, limit, offset, signal),

  browseAlbums: (query: BrowseQuery<AlbumSort>, limit: number, offset = 0, signal?: AbortSignal) =>
    browse<Album, AlbumSort>("albums", query, limit, offset, signal),

  browseArtists: (query: BrowseQuery<ArtistSort>, limit: number, offset = 0, signal?: AbortSignal) =>
    browse<Artist, ArtistSort>("artists", query, limit, offset, signal),

  getSong: (id: number) => request<Song>(`/songs/${id}`),

  getAlbum: (id: number) =>
    request<AlbumDetail>(`/albums/${id}`),

  getArtist: (id: number) =>
    request<ArtistDetail>(`/artists/${id}`),

  search: (q: string, limit = 25, offset = 0) =>
    request<SearchResults>(
      `/search?q=${encodeURIComponent(q)}&limit=${limit}&offset=${offset}`,
    ),

  getArtworkUrl: (id: number, type?: "song" | "album") => {
    let url = `${getApiUrl()}/artwork/${id}`;
    if (type === "album") url += "?type=album";
    return url;
  },

  getArtistImageUrl: (id: number) => `${getApiUrl()}/artist-image/${id}`,

  getMediaToken: (id: number) => request<MediaToken>(`/stream/${id}/token`),

  getStreamUrl: (id: number, token: string, format: string, bitrate?: number) => {
    const params = new URLSearchParams({ token, format });
    if (bitrate) params.set("bitrate", String(bitrate));
    return `${getApiUrl()}/stream/${id}/manifest.m3u8?${params}`;
  },

  getOriginalStreamUrl: (id: number, token: string) =>
    `${getApiUrl()}/stream/${id}?${new URLSearchParams({ token })}`,

  // Download URL for full file download
  getDownloadUrl: (id: number, format?: string, bitrate?: number) => {
    const token = getAccessToken();
    let url = `${getApiUrl()}/download/${id}`;
    const params: string[] = [];
    if (token) params.push(`token=${token}`);
    if (format) params.push(`format=${format}`);
    if (bitrate) params.push(`bitrate=${bitrate}`);
    if (params.length) url += "?" + params.join("&");
    return url;
  },

  getLyrics: (id: number) => request<Lyrics>(`/lyrics/${id}`),

  getStreamingOptions: () => request<StreamingOptions>("/streaming/options"),

  getSettings: () => request<{ shuffle: boolean; repeat: string }>("/settings"),

  updateSettings: (settings: { shuffle: boolean; repeat: string }) =>
    request<{ shuffle: boolean; repeat: string }>("/settings", {
      method: "PUT",
      body: JSON.stringify(settings),
    }),

  getPlayerState: () => request<PlayerState>("/player/state"),

  savePlayerState: (state: SavedPlayerState) =>
    request<{ success: boolean }>("/player/state", {
      method: "PUT",
      body: JSON.stringify(state),
    }),

  getPlaylists: (limit: number, offset = 0, owned = false, signal?: AbortSignal) => {
    const params = new URLSearchParams({ limit: String(limit), offset: String(offset) });
    if (owned) params.set("owned", "true");
    return request<Playlist[]>(`/playlists?${params}`, { signal });
  },

  getPlaylist: (id: number) => request<Playlist>(`/playlists/${id}`),

  createPlaylist: (
    name: string,
    songIds: number[] = [],
    description?: string,
    isPublic = false,
  ) =>
    request<Playlist>("/playlists", {
      method: "POST",
      body: JSON.stringify({
        name,
        description,
        public: isPublic,
        song_ids: songIds,
      }),
    }),

  updatePlaylist: (
    id: number,
    name: string,
    description: string,
    isPublic: boolean,
  ) =>
    request<Playlist>(`/playlists/${id}`, {
      method: "PUT",
      body: JSON.stringify({ name, description, public: isPublic }),
    }),

  uploadPlaylistCover: (id: number, file: File) =>
    upload<{ cover_path: string }>(`/playlists/${id}/cover`, "cover", file),

  // A playlist without its own cover shows its first track's artwork.
  getPlaylistArtworkUrl: (playlist: Playlist): string | undefined => {
    if (playlist.cover_path) return `${getApiUrl()}/playlists/${playlist.id}/cover`;
    if (playlist.first_song_id) return api.getArtworkUrl(playlist.first_song_id);
    return undefined;
  },

  deletePlaylist: (id: number) =>
    request<{ success: boolean }>(`/playlists/${id}`, { method: "DELETE" }),

  addToPlaylist: (playlistId: number, ids: number[]) =>
    songIds("POST", `/playlists/${playlistId}/songs`, ids),

  removeFromPlaylist: (playlistId: number, ids: number[]) =>
    songIds("DELETE", `/playlists/${playlistId}/songs`, ids),

  reorderPlaylist: (playlistId: number, songIds: number[]) =>
    request<{ success: boolean }>(`/playlists/${playlistId}/reorder`, {
      method: "PUT",
      body: JSON.stringify({ song_ids: songIds }),
    }),

  getFavorites: () =>
    request<FavoritesData>("/favorites"),

  favoriteSongs: (ids: number[]) => songIds("POST", "/favorites/songs", ids),

  unfavoriteSongs: (ids: number[]) => songIds("DELETE", "/favorites/songs", ids),

  favoriteAlbum: (id: number) =>
    request<{ success: boolean }>(`/favorites/albums/${id}`, {
      method: "POST",
    }),

  unfavoriteAlbum: (id: number) =>
    request<{ success: boolean }>(`/favorites/albums/${id}`, {
      method: "DELETE",
    }),

  followArtist: (id: number) =>
    request<{ success: boolean }>(`/follows/artists/${id}`, { method: "POST" }),

  unfollowArtist: (id: number) =>
    request<{ success: boolean }>(`/follows/artists/${id}`, {
      method: "DELETE",
    }),

  getHistory: (limit = 50, offset = 0) =>
    request<PlayHistory[]>(`/history?limit=${limit}&offset=${offset}`),

  recordPlay: (
    songId: number,
    durationListened: number,
    completionRate: number,
    source = "web",
  ) =>
    request<{ success: boolean }>("/history", {
      method: "POST",
      keepalive: true,
      body: JSON.stringify({
        song_id: songId,
        duration_listened: durationListened,
        completion_rate: completionRate,
        source,
        timestamp: Math.floor(Date.now() / 1000),
      }),
    }),

  getHome: () =>
    request<HomeData>("/home"),

  getStats: (period = "all_time") =>
    request<Stats>(
      `/stats?period=${period}&utc_offset=${-new Date().getTimezoneOffset()}`,
    ),

  getInsights: () => request<Insights>("/stats/insights"),

  startScan: () =>
    request<{ scan_id: number; status: string }>("/scan", { method: "POST" }),

  getScanStatus: () => request<ScanStatus>("/scan/status"),

  getSystemInfo: () => request<SystemInfo>("/admin/system"),

  cleanupSessions: (olderThanDays: number) =>
    request<{ deleted: number }>("/admin/sessions/cleanup", {
      method: "DELETE",
      body: JSON.stringify({ older_than_days: olderThanDays }),
    }),

  health: () =>
    request<{ status: string; radio_enabled: boolean; timestamp: string }>(
      "/health",
    ),

  getRadio: (songId: number, limit = 20) =>
    request<{ songs: Song[] }>(`/radio/${songId}?limit=${limit}`),

  getArtistRadioSeed: (artistId: number) =>
    request<Song>(`/artists/${artistId}/radio-seed`),

  getAppSettings: () => request<{ radio_enabled: boolean }>("/admin/settings"),

  updateAppSettings: (settings: { radio_enabled?: boolean }) =>
    request<{ radio_enabled: boolean }>("/admin/settings", {
      method: "PUT",
      body: JSON.stringify(settings),
    }),

  getBackupUrl: () => {
    const token = getAccessToken();
    let url = `${getApiUrl()}/admin/database/backup`;
    if (token) url += `?token=${token}`;
    return url;
  },

  getConversations: () =>
    request<{ conversations: Conversation[] }>("/ai/conversations"),

  getConversation: (id: number) =>
    request<{ messages: ConversationMessage[] }>(`/ai/conversations/${id}`),

  deleteConversation: (id: number) =>
    request<{ success: boolean }>(`/ai/conversations/${id}`, { method: "DELETE" }),

  getWrapped: (period: "month" | "year", refresh = false) =>
    request<Wrapped>(`/ai/wrapped?period=${period}${refresh ? "&refresh=1" : ""}`),

  restoreDatabase: (file: File) =>
    upload<{ message: string; safety_backup: string }>(
      "/admin/database/restore",
      "backup",
      file,
    ),
};
