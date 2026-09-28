export interface Artist {
    id: number;
    name: string;
    bio?: string;
    image_path?: string;
    mbid?: string;
    external_id?: string;
    created_at?: string;
}

export interface Album {
    id: number;
    title: string;
    artist_id: number | null;
    artist?: Artist | null;
    cover_path?: string;
    year?: number;
    mbid?: string;
    created_at?: string;
}

export interface Song {
    id: number;
    title: string;
    album_id: number;
    album?: Album;
    artists?: Artist[];
    duration?: number;
    track_number?: number;
    file_path?: string;
    lyrics?: string;
    lyrics_synced?: string;
    mbid?: string;
}

export interface Playlist {
    id: number;
    name: string;
    description?: string;
    public: boolean;
    user_id: number;
    cover_path?: string;
    first_song_id?: number;
    owner: { id: number; username: string };
    songs?: Song[];
    song_count: number;
    created_at: string;
}

export interface User {
    id: number;
    username: string;
    email: string;
    role: 'user' | 'admin';
    onboarded: boolean;
    created_at?: string;
}

export interface PlayHistory {
    id: number;
    user_id: number;
    song_id: number;
    song: Song;
    played_at: string;
    duration_listened: number;
    completion_rate: number;
    source?: string;
}

export interface Page<T> {
  items: T[];
  total: number;
}

export type SortOrder = 'asc' | 'desc';
export type SongSort = 'added' | 'title' | 'artist' | 'album' | 'year' | 'random';
export type AlbumSort = 'added' | 'title' | 'artist' | 'year';
export type ArtistSort = 'added' | 'name';

export interface BrowseQuery<S extends string> {
  sort: S;
  order: SortOrder;
  q: string;
}

export interface PlayerState {
  current_song_id: number | null;
  songs: Song[];
  queue_index: number;
  progress: number;
}

// A queued song. The key tells apart the same song queued more than once.
export interface QueueEntry {
  key: number;
  song: Song;
}

export interface SavedPlayerState {
  current_song_id: number | null;
  queue: number[];
  queue_index: number;
  progress: number;
}

export interface Conversation {
  id: number;
  title: string;
  created_at: string;
  updated_at: string;
}

export interface ConversationMessage {
  role: 'user' | 'assistant';
  content: string;
}

export interface Wrapped {
  html: string;
  period_type: string;
  period_key: string;
  cached: boolean;
}

export interface HomeData {
  recent_plays: Song[];
  on_repeat: Song[];
  new_additions: Album[];
}

export interface FavoritesData {
  songs: Song[];
  albums: Album[];
  artists: Artist[];
}

export type AlbumDetail = Album & { songs: Song[] };

export interface ArtistDetail {
  id: number;
  name: string;
  bio?: string;
  image_path?: string;
  mbid?: string;
  albums: Album[];
  songs: Song[];
}

export interface SearchResults {
    songs: Song[];
    albums: Album[];
    artists: Artist[];
    playlists: Playlist[];
}

export interface Bucket {
    label: string;
    value: number;
}

export interface ListeningPatterns {
    by_hour: Bucket[];
    by_day: Bucket[];
    by_month: Bucket[];
}

export interface DiscoveryStats {
    new_artists: number;
    new_songs: number;
    exploration_rate: number;
}

export interface Stats {
    period: { start: string; end: string };
    total_plays: number;
    total_duration: number;
    unique_songs: number;
    unique_artists: number;
    unique_albums: number;
    top_songs: Array<{ song: Song; play_count: number; total_time: number; avg_completion: number }>;
    top_artists: Array<{ artist: Artist; play_count: number; total_time: number; unique_songs: number }>;
    top_albums: Array<{ album: Album; play_count: number; total_time: number; completion_rate: number }>;
    top_genres: Array<{ genre: string; play_count: number }>;
    listening_patterns: ListeningPatterns;
    discovery: DiscoveryStats;
}

export interface Insights {
    current_streak: number;
    longest_streak: number;
}

export interface ScanStatus {
    status: 'idle' | 'running' | 'completed' | 'failed';
    phase: 'idle' | 'scanning' | 'enriching' | 'processing' | 'reconciling' | 'cleanup' | 'playlists' | 'completed';
    progress: number;
    total: number;
    current_file?: string;
    started_at?: string;
    completed_at?: string;
}

export interface SystemInfo {
    version: string;
    uptime: number;
    database_size: number;
    total_songs: number;
    total_albums: number;
    total_artists: number;
    total_users: number;
    media_root: string;
    go_version: string;
    hostname: string;
}

export interface MediaToken {
    token: string;
    expires_at: string;
}

export interface Lyrics {
    lyrics: string;
    synced: string;
    source: string;
}

export type RepeatMode = 'off' | 'one' | 'all';

export interface StreamingFormat {
    format: string;
    bitrates: number[];
    mime_type: string;
}

export interface StreamingOptions {
    formats: StreamingFormat[];
    ffmpeg_available: boolean;
    original_enabled: boolean;
    hls_enabled: boolean;
}

export type StreamingPreset = 'original' | 'lossless' | 'very_high' | 'high' | 'medium' | 'low' | 'custom';

export interface StreamingQuality {
    preset: StreamingPreset;
    format?: string;
    bitrate?: number;
}

export function getArtistNames(song: Song): string {
    if (song.artists && song.artists.length > 0) {
        return song.artists.map(a => a.name).join(', ');
    }
    return 'Unknown Artist';
}

// Album artist label. Returns the artist name when the album has a single
// owning artist, or "Various Artists" when the album is a compilation
// (artist_id is explicitly null, signalling multiple distinct primary
// artists across the album's songs). Note: `=== null` (not `== null`) so
// that a partial Album payload missing the artist_id field falls through
// to "Unknown Artist" rather than misleadingly claiming "Various Artists".
export function getAlbumArtistName(album: { artist?: Artist | null; artist_id?: number | null } | null | undefined): string {
    if (!album) return 'Unknown Artist';
    if (album.artist?.name) return album.artist.name;
    if (album.artist_id === null) return 'Various Artists';
    return 'Unknown Artist';
}

export function getAlbumSubtitle(album: Album): string {
  return [getAlbumArtistName(album), album.year].filter(Boolean).join(' • ');
}

export function countLabel(count: number, noun: string): string {
  return `${count} ${noun}${count === 1 ? '' : 's'}`;
}

export function timeAgo(timestamp: string): string {
  const date = new Date(timestamp);
  const diff = Date.now() - date.getTime();
  const mins = Math.floor(diff / 60000);
  const hours = Math.floor(diff / 3600000);
  const days = Math.floor(diff / 86400000);

  if (mins < 1) return 'Just now';
  if (mins < 60) return `${mins}m ago`;
  if (hours < 24) return `${hours}h ago`;
  if (days < 7) return `${days}d ago`;
  return date.toLocaleDateString();
}
