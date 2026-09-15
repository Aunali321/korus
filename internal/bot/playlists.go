package bot

import (
	"context"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"

	"github.com/Aunali321/korus/internal/bot/player"
	"github.com/Aunali321/korus/internal/bot/ui"
)

func (b *Bot) playlists(ctx context.Context, e *handler.CommandEvent, _ discord.SlashCommandInteractionData) (discord.MessageUpdate, error) {
	account, err := b.accounts.Get(ctx, e.User().ID.String())
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	playlists, err := account.Client.Playlists(ctx)
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	return ui.Playlists(playlists), nil
}

func (b *Bot) playlistView(ctx context.Context, e *handler.CommandEvent, data discord.SlashCommandInteractionData) (discord.MessageUpdate, error) {
	account, err := b.accounts.Get(ctx, e.User().ID.String())
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	target, err := resolvePlaylist(ctx, account.Client, data.String("name"))
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	playlist, err := account.Client.Playlist(ctx, target.ID)
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	return ui.Playlist(playlist), nil
}

func (b *Bot) playlistCreate(ctx context.Context, e *handler.CommandEvent, data discord.SlashCommandInteractionData) (discord.MessageUpdate, error) {
	account, err := b.accounts.Get(ctx, e.User().ID.String())
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	playlist, err := account.Client.CreatePlaylist(ctx, data.String("name"), nil)
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	return ui.Note(ui.ColorSuccess, "Created **%s** `#%d`", ui.Escape(playlist.Name), playlist.ID), nil
}

func (b *Bot) playlistAdd(ctx context.Context, e *handler.CommandEvent, data discord.SlashCommandInteractionData) (discord.MessageUpdate, error) {
	account, err := b.accounts.Get(ctx, e.User().ID.String())
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	playlist, err := resolvePlaylist(ctx, account.Client, data.String("playlist"))
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	song, err := resolveSong(ctx, account.Client, data.String("song"))
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	if err := account.Client.AddPlaylistSong(ctx, playlist.ID, song.ID); err != nil {
		return discord.MessageUpdate{}, err
	}
	return ui.Note(ui.ColorSuccess, "Added **%s** to **%s**", ui.Escape(song.Title), ui.Escape(playlist.Name)), nil
}

func (b *Bot) playlistRemove(ctx context.Context, e *handler.CommandEvent, data discord.SlashCommandInteractionData) (discord.MessageUpdate, error) {
	account, err := b.accounts.Get(ctx, e.User().ID.String())
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	target, err := resolvePlaylist(ctx, account.Client, data.String("playlist"))
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	playlist, err := account.Client.Playlist(ctx, target.ID)
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	song, err := matchPlaylistSong(playlist, data.String("song"))
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	if err := account.Client.RemovePlaylistSong(ctx, playlist.ID, song.ID); err != nil {
		return discord.MessageUpdate{}, err
	}
	return ui.Note(ui.ColorSuccess, "Removed **%s** from **%s**", ui.Escape(song.Title), ui.Escape(playlist.Name)), nil
}

func (b *Bot) saveQueuePrompt(e *handler.ComponentEvent) error {
	if _, _, err := b.savableQueue(e.Ctx, e); err != nil {
		return e.CreateMessage(ui.CreateEphemeral(b.render(err)))
	}
	return e.Modal(ui.SaveQueue())
}

func (b *Bot) saveQueue(ctx context.Context, e *handler.ModalEvent) (discord.MessageUpdate, error) {
	account, snapshot, err := b.savableQueue(ctx, e)
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	songIDs := make([]int64, 0, len(snapshot.Queue)+1)
	songIDs = append(songIDs, snapshot.Current.Song.ID)
	for _, track := range snapshot.Queue {
		songIDs = append(songIDs, track.Song.ID)
	}
	playlist, err := account.Client.CreatePlaylist(ctx, e.Data.Text(ui.FieldPlaylistName), songIDs)
	if err != nil {
		return discord.MessageUpdate{}, err
	}
	return ui.Note(ui.ColorSuccess, "Saved %d tracks to **%s** `#%d`", playlist.SongCount, ui.Escape(playlist.Name), playlist.ID), nil
}

func (b *Bot) savableQueue(ctx context.Context, e caller) (Account, player.Snapshot, error) {
	active, err := b.viewed(e)
	if err != nil {
		return Account{}, player.Snapshot{}, err
	}
	snapshot := active.Snapshot()
	if !snapshot.Playing {
		return Account{}, player.Snapshot{}, userError("Nothing is playing.")
	}
	account, err := b.accounts.Get(ctx, e.User().ID.String())
	if err != nil {
		return Account{}, player.Snapshot{}, err
	}
	// Song ids belong to the session's library and mean nothing on another server.
	if account.BaseURL != active.Source().BaseURL() {
		return Account{}, player.Snapshot{}, userError("This session plays from another Korus server, so its queue cannot be saved to your account.")
	}
	return account, snapshot, nil
}
